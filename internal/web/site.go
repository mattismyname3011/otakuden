package web

import (
	"context"
	"errors"
	"net/http"
	"net/mail"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/myotakuden/otakuden/internal/db"
	"github.com/myotakuden/otakuden/internal/views"
)

// ----- Site info (settings + social links) for every page -----
//
// Loaded once and kept in memory; saving on the Settings or Social links
// page clears it so the next page view loads the new values.

func (a *App) siteInfo(ctx context.Context) views.Site {
	a.siteMu.RLock()
	s := a.site
	a.siteMu.RUnlock()
	if s != nil {
		return *s
	}

	site := views.DefaultSite
	set, err := a.Q.GetSiteSettings(ctx)
	if err != nil {
		a.Log.Warn("could not load site settings", "err", err)
		return site // try again on the next request
	}
	links, err := a.Q.ListSocialLinks(ctx)
	if err != nil {
		a.Log.Warn("could not load social links", "err", err)
		return site
	}
	site = views.Site{
		HeroTitle: set.HeroTitle, HeroText: set.HeroText, FooterText: set.FooterText, ContactEmail: set.ContactEmail,
		HeroImageFront: set.HeroImageFront, HeroImageBack: set.HeroImageBack, HeroTextColor: set.HeroTextColor,
	}
	for _, l := range links {
		site.Social = append(site.Social, views.SocialLink{Name: l.Name, URL: l.Url})
	}
	a.siteMu.Lock()
	a.site = &site
	a.siteMu.Unlock()
	return site
}

func (a *App) clearSiteCache() {
	a.siteMu.Lock()
	a.site = nil
	a.siteMu.Unlock()
}

// ----- Categories -----

func (a *App) categoriesPage(w http.ResponseWriter, r *http.Request) {
	notices := map[string]string{"added": "Category added.", "saved": "Category saved.", "deleted": "Category deleted."}
	a.renderCategories(w, r, http.StatusOK, views.CategoriesPage{Notice: notices[r.URL.Query().Get("done")]})
}

func (a *App) renderCategories(w http.ResponseWriter, r *http.Request, status int, d views.CategoriesPage) {
	rows, err := a.Q.ListCategoriesWithCounts(r.Context())
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	for _, c := range rows {
		d.Rows = append(d.Rows, views.CategoryRow{ID: c.ID, Name: c.Name, Slug: c.Slug, Posts: c.PostCount})
	}
	a.render(w, r, status, views.AdminCategories(d))
}

func (a *App) createCategory(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	name, slug, msg, err := a.readCategoryForm(r, 0)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	if msg != "" {
		a.renderCategories(w, r, http.StatusUnprocessableEntity, views.CategoriesPage{
			Error: msg, NewName: r.PostFormValue("name"), NewSlug: r.PostFormValue("slug"),
		})
		return
	}
	if err := a.Q.CreateCategory(r.Context(), db.CreateCategoryParams{Name: name, Slug: slug}); err != nil {
		a.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin/categories?done=added", http.StatusSeeOther)
}

func (a *App) updateCategory(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	c, ok := a.loadCategory(w, r)
	if !ok {
		return
	}
	name, slug, msg, err := a.readCategoryForm(r, c.ID)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	if msg != "" {
		a.renderCategories(w, r, http.StatusUnprocessableEntity, views.CategoriesPage{Error: msg})
		return
	}
	if err := a.Q.UpdateCategory(r.Context(), db.UpdateCategoryParams{ID: c.ID, Name: name, Slug: slug}); err != nil {
		a.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin/categories?done=saved", http.StatusSeeOther)
}

func (a *App) moveCategory(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	c, ok := a.loadCategory(w, r)
	if !ok {
		return
	}
	rows, err := a.Q.ListCategoriesWithCounts(r.Context())
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	ids := make([]int64, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	for i, id := range moveID(ids, c.ID, r.PostFormValue("dir")) {
		if err := a.Q.SetCategoryOrder(r.Context(), db.SetCategoryOrderParams{ID: id, SortOrder: int32(i + 1)}); err != nil {
			a.serverError(w, r, err)
			return
		}
	}
	http.Redirect(w, r, "/admin/categories", http.StatusSeeOther)
}

func (a *App) deleteCategory(w http.ResponseWriter, r *http.Request) {
	c, ok := a.loadCategory(w, r)
	if !ok {
		return
	}
	// Posts in this category are kept; they just lose their category.
	if err := a.Q.DeleteCategory(r.Context(), c.ID); err != nil {
		a.serverError(w, r, err)
		return
	}
	redirect(w, r, "/admin/categories?done=deleted")
}

func (a *App) loadCategory(w http.ResponseWriter, r *http.Request) (db.Category, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		a.notFound(w, r)
		return db.Category{}, false
	}
	c, err := a.Q.GetCategory(r.Context(), id)
	if errors.Is(err, pgx.ErrNoRows) {
		a.notFound(w, r)
		return db.Category{}, false
	} else if err != nil {
		a.serverError(w, r, err)
		return db.Category{}, false
	}
	return c, true
}

// readCategoryForm checks the name and web address. msg is a message for the
// admin if something is wrong; err is for database problems.
func (a *App) readCategoryForm(r *http.Request, selfID int64) (name, slug, msg string, err error) {
	ctx := r.Context()
	name = formText(r, "name")
	if name == "" {
		return "", "", "Please give the category a name.", nil
	}
	if utf8.RuneCountInString(name) > 60 {
		return "", "", "The category name is too long (60 characters max).", nil
	}
	slug = slugify(r.PostFormValue("slug"))
	if slug == "" {
		slug = slugify(name)
	}
	if slug == "" {
		return "", "", "Please give the category a web address, using letters and numbers.", nil
	}

	id, err := a.Q.CategoryIDByName(ctx, name)
	if err == nil && id != selfID {
		return "", "", "There is already a category called “" + name + "”.", nil
	} else if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", "", "", err
	}
	id, err = a.Q.CategoryIDBySlug(ctx, slug)
	if err == nil && id != selfID {
		return "", "", "Another category already uses the web address “" + slug + "”.", nil
	} else if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", "", "", err
	}
	return name, slug, "", nil
}

// ----- Social links -----

func (a *App) socialPage(w http.ResponseWriter, r *http.Request) {
	notices := map[string]string{"added": "Link added.", "saved": "Link saved.", "deleted": "Link removed."}
	a.renderSocial(w, r, http.StatusOK, views.SocialPage{Notice: notices[r.URL.Query().Get("done")]})
}

func (a *App) renderSocial(w http.ResponseWriter, r *http.Request, status int, d views.SocialPage) {
	links, err := a.Q.ListSocialLinks(r.Context())
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	for _, l := range links {
		d.Rows = append(d.Rows, views.SocialRow{ID: l.ID, Name: l.Name, URL: l.Url})
	}
	a.render(w, r, status, views.AdminSocial(d))
}

func (a *App) createSocialLink(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	name, link, msg := readSocialForm(r)
	if msg != "" {
		a.renderSocial(w, r, http.StatusUnprocessableEntity, views.SocialPage{
			Error: msg, NewName: r.PostFormValue("name"), NewURL: r.PostFormValue("url"),
		})
		return
	}
	if err := a.Q.CreateSocialLink(r.Context(), db.CreateSocialLinkParams{Name: name, Url: link}); err != nil {
		a.serverError(w, r, err)
		return
	}
	a.clearSiteCache()
	http.Redirect(w, r, "/admin/social?done=added", http.StatusSeeOther)
}

func (a *App) updateSocialLink(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	l, ok := a.loadSocialLink(w, r)
	if !ok {
		return
	}
	name, link, msg := readSocialForm(r)
	if msg != "" {
		a.renderSocial(w, r, http.StatusUnprocessableEntity, views.SocialPage{Error: msg})
		return
	}
	if err := a.Q.UpdateSocialLink(r.Context(), db.UpdateSocialLinkParams{ID: l.ID, Name: name, Url: link}); err != nil {
		a.serverError(w, r, err)
		return
	}
	a.clearSiteCache()
	http.Redirect(w, r, "/admin/social?done=saved", http.StatusSeeOther)
}

func (a *App) moveSocialLink(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	l, ok := a.loadSocialLink(w, r)
	if !ok {
		return
	}
	links, err := a.Q.ListSocialLinks(r.Context())
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	ids := make([]int64, len(links))
	for i, x := range links {
		ids[i] = x.ID
	}
	for i, id := range moveID(ids, l.ID, r.PostFormValue("dir")) {
		if err := a.Q.SetSocialLinkOrder(r.Context(), db.SetSocialLinkOrderParams{ID: id, SortOrder: int32(i + 1)}); err != nil {
			a.serverError(w, r, err)
			return
		}
	}
	a.clearSiteCache()
	http.Redirect(w, r, "/admin/social", http.StatusSeeOther)
}

func (a *App) deleteSocialLink(w http.ResponseWriter, r *http.Request) {
	l, ok := a.loadSocialLink(w, r)
	if !ok {
		return
	}
	if err := a.Q.DeleteSocialLink(r.Context(), l.ID); err != nil {
		a.serverError(w, r, err)
		return
	}
	a.clearSiteCache()
	redirect(w, r, "/admin/social?done=deleted")
}

func (a *App) loadSocialLink(w http.ResponseWriter, r *http.Request) (db.SocialLink, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		a.notFound(w, r)
		return db.SocialLink{}, false
	}
	l, err := a.Q.GetSocialLink(r.Context(), id)
	if errors.Is(err, pgx.ErrNoRows) {
		a.notFound(w, r)
		return db.SocialLink{}, false
	} else if err != nil {
		a.serverError(w, r, err)
		return db.SocialLink{}, false
	}
	return l, true
}

// readSocialForm checks the platform name and link. A link without
// https:// in front gets it added, so "instagram.com/me" works too.
func readSocialForm(r *http.Request) (name, link, msg string) {
	name = formText(r, "name")
	link = formText(r, "url")
	if name == "" {
		return "", "", "Please enter the platform name, e.g. Instagram."
	}
	if utf8.RuneCountInString(name) > 40 {
		return "", "", "The platform name is too long (40 characters max)."
	}
	if link == "" {
		return "", "", "Please enter the link to your profile."
	}
	if !strings.Contains(link, "://") {
		link = "https://" + link
	}
	u, err := url.Parse(link)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || !strings.Contains(u.Host, ".") || len(link) > 300 {
		return "", "", "That link doesn't look right. It should look like https://instagram.com/yourname."
	}
	return name, u.String(), ""
}

// moveID moves id one place up or down in ids and returns the new order.
func moveID(ids []int64, id int64, dir string) []int64 {
	for i, x := range ids {
		if x != id {
			continue
		}
		j := i - 1
		if dir == "down" {
			j = i + 1
		}
		if j >= 0 && j < len(ids) {
			ids[i], ids[j] = ids[j], ids[i]
		}
		break
	}
	return ids
}

// ----- Settings -----

func (a *App) settingsPage(w http.ResponseWriter, r *http.Request) {
	d := views.SettingsPage{}
	switch r.URL.Query().Get("done") {
	case "site":
		d.SiteNotice = "Saved. The changes are live on your site."
	case "images":
		d.ImagesNotice = "Saved. The home page cards are updated."
	case "account":
		d.AccountNotice = "Your account has been updated."
	}
	a.renderSettings(w, r, http.StatusOK, d, true)
}

// renderSettings shows the settings page. With fill, the site texts are
// loaded from the database; otherwise d already holds what the admin typed.
func (a *App) renderSettings(w http.ResponseWriter, r *http.Request, status int, d views.SettingsPage, fill bool) {
	ctx := r.Context()
	if fill {
		set, err := a.Q.GetSiteSettings(ctx)
		if err != nil {
			a.serverError(w, r, err)
			return
		}
		d.HeroTitle, d.HeroText, d.FooterText, d.ContactEmail = set.HeroTitle, set.HeroText, set.FooterText, set.ContactEmail
		d.HeroImageFront, d.HeroImageBack, d.HeroTextColor = set.HeroImageFront, set.HeroImageBack, set.HeroTextColor
	}
	if d.AdminEmail == "" {
		admin, err := a.Q.GetAdmin(ctx, a.Sessions.GetInt64(ctx, sessionAdminKey))
		if err != nil {
			a.serverError(w, r, err)
			return
		}
		d.AdminEmail = admin.Email
	}
	a.render(w, r, status, views.AdminSettings(d))
}

func (a *App) saveSiteSettings(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 16384)
	d := views.SettingsPage{
		HeroTitle:    formText(r, "hero_title"),
		HeroText:     formText(r, "hero_text"),
		FooterText:   formText(r, "footer_text"),
		ContactEmail: strings.ToLower(formText(r, "contact_email")),
	}
	switch {
	case d.HeroTitle == "":
		d.SiteError = "Please enter a home page headline."
	case utf8.RuneCountInString(d.HeroTitle) > 120:
		d.SiteError = "The headline is too long (120 characters max)."
	case utf8.RuneCountInString(d.HeroText) > 400:
		d.SiteError = "The introduction is too long (400 characters max)."
	case utf8.RuneCountInString(d.FooterText) > 200:
		d.SiteError = "The footer text is too long (200 characters max)."
	case d.ContactEmail != "" && !validEmail(d.ContactEmail):
		d.SiteError = "The contact email doesn't look right."
	}
	if d.SiteError != "" {
		a.renderSettings(w, r, http.StatusUnprocessableEntity, d, false)
		return
	}
	err := a.Q.UpdateSiteSettings(r.Context(), db.UpdateSiteSettingsParams{
		HeroTitle: d.HeroTitle, HeroText: d.HeroText, FooterText: d.FooterText, ContactEmail: d.ContactEmail,
	})
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	a.clearSiteCache()
	http.Redirect(w, r, "/admin/settings?done=site", http.StatusSeeOther)
}

// saveHeroImages handles the pictures for the two home page cards. Each card
// can get a new picture, or have its picture removed to show the built-in
// design again. Replaced or removed files are deleted from disk.
func (a *App) saveHeroImages(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 2*maxCoverSize+(2<<20))
	ctx := r.Context()
	set, err := a.Q.GetSiteSettings(ctx)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	fail := func(status int, msg string) {
		a.renderSettings(w, r, status, views.SettingsPage{ImagesError: msg}, true)
	}
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		fail(http.StatusRequestEntityTooLarge, "The upload is too big. Each picture can be up to 8 MB.")
		return
	}

	front, back := set.HeroImageFront, set.HeroImageBack
	var saved []string // new files, deleted again if something fails
	pick := func(field, current string) (string, bool) {
		if file, hdr, err := r.FormFile(field); err == nil {
			defer file.Close()
			if hdr.Size > maxCoverSize {
				fail(http.StatusUnprocessableEntity, "Each picture can be up to 8 MB.")
				return "", false
			}
			url, err := a.saveUpload(file)
			if err != nil {
				fail(http.StatusUnprocessableEntity, err.Error())
				return "", false
			}
			saved = append(saved, url)
			return url, true
		} else if !errors.Is(err, http.ErrMissingFile) {
			fail(http.StatusUnprocessableEntity, "The picture couldn't be read. Please try again.")
			return "", false
		}
		if r.FormValue("remove_"+field) == "1" {
			return "", true
		}
		return current, true
	}
	cleanup := func() {
		for _, u := range saved {
			a.removeUpload(u)
		}
	}
	color := ""
	if r.FormValue("hero_text_color_auto") != "1" {
		color = strings.ToLower(formText(r, "hero_text_color"))
		if !hexColor.MatchString(color) {
			fail(http.StatusUnprocessableEntity, "Please pick a text colour with the colour picker.")
			return
		}
	}

	var ok bool
	if front, ok = pick("hero_image_front", front); !ok {
		cleanup()
		return
	}
	if back, ok = pick("hero_image_back", back); !ok {
		cleanup()
		return
	}

	if err := a.Q.UpdateHeroImages(ctx, db.UpdateHeroImagesParams{HeroImageFront: front, HeroImageBack: back, HeroTextColor: color}); err != nil {
		cleanup()
		a.serverError(w, r, err)
		return
	}
	if set.HeroImageFront != front {
		a.removeUpload(set.HeroImageFront)
	}
	if set.HeroImageBack != back {
		a.removeUpload(set.HeroImageBack)
	}
	a.clearSiteCache()
	http.Redirect(w, r, "/admin/settings?done=images", http.StatusSeeOther)
}

func (a *App) saveAccount(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	ctx := r.Context()
	admin, err := a.Q.GetAdmin(ctx, a.Sessions.GetInt64(ctx, sessionAdminKey))
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	email := strings.ToLower(formText(r, "email"))
	newPw := r.PostFormValue("new_password")
	fail := func(status int, msg string) {
		a.renderSettings(w, r, status, views.SettingsPage{AdminEmail: email, AccountError: msg}, true)
	}

	// The current password is checked first, with the same limit on
	// wrong guesses as the login page.
	ip := a.clientIP(r)
	if !a.limiter.allow(ip) {
		fail(http.StatusTooManyRequests, "Too many wrong passwords. Please wait 15 minutes and try again.")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(r.PostFormValue("current_password"))) != nil {
		a.limiter.fail(ip)
		fail(http.StatusUnprocessableEntity, "Your current password isn't right.")
		return
	}

	if !validEmail(email) {
		fail(http.StatusUnprocessableEntity, "The login email doesn't look right.")
		return
	}
	if email != admin.Email {
		other, err := a.Q.GetAdminByEmail(ctx, email)
		if err == nil && other.ID != admin.ID {
			fail(http.StatusUnprocessableEntity, "Another admin already uses that email.")
			return
		} else if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			a.serverError(w, r, err)
			return
		}
	}

	hash := admin.PasswordHash
	if newPw != "" {
		switch {
		case len(newPw) < 10:
			fail(http.StatusUnprocessableEntity, "The new password needs at least 10 characters.")
			return
		case len(newPw) > 72:
			fail(http.StatusUnprocessableEntity, "The new password is too long (72 characters max).")
			return
		case newPw != r.PostFormValue("confirm_password"):
			fail(http.StatusUnprocessableEntity, "The two new passwords don't match.")
			return
		}
		h, err := bcrypt.GenerateFromPassword([]byte(newPw), 12)
		if err != nil {
			a.serverError(w, r, err)
			return
		}
		hash = string(h)
	}

	if err := a.Q.UpdateAdminLogin(ctx, db.UpdateAdminLoginParams{ID: admin.ID, Email: email, PasswordHash: hash}); err != nil {
		a.serverError(w, r, err)
		return
	}
	a.limiter.reset(ip)
	// New session ID after changing login details.
	if err := a.Sessions.RenewToken(ctx); err != nil {
		a.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin/settings?done=account", http.StatusSeeOther)
}

// hexColor matches colours from <input type="color">, like #ffcc00.
var hexColor = regexp.MustCompile(`^#[0-9a-f]{6}$`)

func validEmail(s string) bool {
	addr, err := mail.ParseAddress(s)
	return err == nil && addr.Address == s && len(s) <= 254
}

// formText reads a form field without surrounding spaces. Invalid characters
// (text that isn't UTF-8) are dropped, since the database would refuse them.
func formText(r *http.Request, field string) string {
	return strings.TrimSpace(strings.ToValidUTF8(r.PostFormValue(field), ""))
}

// themeCSS serves the colours chosen in Settings. The link to it includes the
// colour, so a new colour is a new address and is never stale in a cache.
func (a *App) themeCSS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Write([]byte(views.ThemeCSS(a.siteInfo(r.Context()))))
}
