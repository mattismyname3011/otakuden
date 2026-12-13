package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/mail"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/myotakuden/otakuden/internal/db"
)

// ----- JSON API for the Next.js frontend -----
//
// The public pages are rendered by the Next.js app in frontend/, which reads
// everything it shows from these endpoints. The admin area stays in Go.

const postsPerPage = 9

type apiSocialLink struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type apiSite struct {
	HeroTitle      string          `json:"heroTitle"`
	HeroText       string          `json:"heroText"`
	FooterText     string          `json:"footerText"`
	ContactEmail   string          `json:"contactEmail"`
	HeroImageFront string          `json:"heroImageFront"`
	HeroImageBack  string          `json:"heroImageBack"`
	HeroTextColor  string          `json:"heroTextColor"`
	Social         []apiSocialLink `json:"social"`
}

type apiPostCard struct {
	Title        string     `json:"title"`
	Slug         string     `json:"slug"`
	Summary      string     `json:"summary"`
	CoverURL     string     `json:"coverUrl"`
	Category     string     `json:"category"`
	CategorySlug string     `json:"categorySlug"`
	Date         string     `json:"date"`        // formatted for display, e.g. "2 Jan 2026"
	PublishedAt  *time.Time `json:"publishedAt"` // for SEO tags
	ReadMin      int        `json:"readMin"`
}

type apiCategory struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type apiPostList struct {
	Posts      []apiPostCard `json:"posts"`
	Categories []apiCategory `json:"categories"`
	Page       int           `json:"page"`
	TotalPages int           `json:"totalPages"`
}

type apiPost struct {
	apiPostCard
	BodyHTML  string        `json:"bodyHtml"` // Markdown rendered by Go; raw HTML in posts is not allowed
	Score     *int16        `json:"score"`
	UpdatedAt time.Time     `json:"updatedAt"`
	Related   []apiPostCard `json:"related"`
}

type apiSitemapEntry struct {
	Slug      string    `json:"slug"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (a *App) apiSite(w http.ResponseWriter, r *http.Request) {
	s := a.siteInfo(r.Context())
	out := apiSite{
		HeroTitle: s.HeroTitle, HeroText: s.HeroText, FooterText: s.FooterText, ContactEmail: s.ContactEmail,
		HeroImageFront: s.HeroImageFront, HeroImageBack: s.HeroImageBack, HeroTextColor: s.HeroTextColor,
		Social: []apiSocialLink{},
	}
	for _, l := range s.Social {
		out.Social = append(out.Social, apiSocialLink{Name: l.Name, URL: l.URL})
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *App) apiFeaturedPosts(w http.ResponseWriter, r *http.Request) {
	rows, err := a.Q.ListFeaturedPosts(r.Context())
	if err != nil {
		a.apiError(w, r, err)
		return
	}
	out := []apiPostCard{}
	for _, p := range rows {
		out = append(out, a.card(p.Title, p.Slug, p.Summary, p.CoverUrl, p.CategoryName, p.CategorySlug, p.PublishedAt, p.Body))
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *App) apiPosts(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	cat := strings.TrimSpace(r.URL.Query().Get("category"))
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(q) > 100 {
		q = q[:100]
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	page = max(page, 1)

	var catArg, qArg *string
	if cat != "" {
		catArg = &cat
	}
	if q != "" {
		qArg = &q
	}
	total, err := a.Q.CountPublishedPosts(ctx, db.CountPublishedPostsParams{CategorySlug: catArg, Search: qArg})
	if err != nil {
		a.apiError(w, r, err)
		return
	}
	rows, err := a.Q.ListPublishedPosts(ctx, db.ListPublishedPostsParams{
		CategorySlug: catArg, Search: qArg,
		Lim: postsPerPage, Off: int32((page - 1) * postsPerPage),
	})
	if err != nil {
		a.apiError(w, r, err)
		return
	}
	cats, err := a.Q.ListCategories(ctx)
	if err != nil {
		a.apiError(w, r, err)
		return
	}

	out := apiPostList{Posts: []apiPostCard{}, Categories: []apiCategory{}, Page: page,
		TotalPages: int((total + postsPerPage - 1) / postsPerPage)}
	for _, c := range cats {
		out.Categories = append(out.Categories, apiCategory{Name: c.Name, Slug: c.Slug})
	}
	for _, p := range rows {
		out.Posts = append(out.Posts, a.card(p.Title, p.Slug, p.Summary, p.CoverUrl, p.CategoryName, p.CategorySlug, p.PublishedAt, p.Body))
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *App) apiPost(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	p, err := a.Q.GetPublishedPostBySlug(ctx, r.PathValue("slug"))
	if errors.Is(err, pgx.ErrNoRows) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	} else if err != nil {
		a.apiError(w, r, err)
		return
	}
	related, err := a.Q.ListRelatedPosts(ctx, db.ListRelatedPostsParams{PostID: p.ID, CategoryID: p.CategoryID})
	if err != nil {
		a.apiError(w, r, err)
		return
	}
	out := apiPost{
		apiPostCard: a.card(p.Title, p.Slug, p.Summary, p.CoverUrl, p.CategoryName, p.CategorySlug, p.PublishedAt, p.Body),
		BodyHTML:    markdownToHTML(p.Body),
		Score:       p.Score,
		UpdatedAt:   p.UpdatedAt,
		Related:     []apiPostCard{},
	}
	for _, rp := range related {
		out.Related = append(out.Related, apiPostCard{Title: rp.Title, Slug: rp.Slug, CoverURL: rp.CoverUrl, Category: deref(rp.CategoryName)})
	}
	writeJSON(w, http.StatusOK, out)
}

func (a *App) apiSitemap(w http.ResponseWriter, r *http.Request) {
	rows, err := a.Q.ListSitemapPosts(r.Context())
	if err != nil {
		a.apiError(w, r, err)
		return
	}
	out := []apiSitemapEntry{}
	for _, p := range rows {
		out = append(out, apiSitemapEntry{Slug: p.Slug, UpdatedAt: p.UpdatedAt})
	}
	writeJSON(w, http.StatusOK, out)
}

// apiSubscribe adds an email to the newsletter. It takes JSON {"email": "…"}.
func (a *App) apiSubscribe(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	var in struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Something went wrong. Please try again."})
		return
	}
	email, ok := cleanEmail(in.Email)
	if !ok {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "That email doesn't look right — try again?"})
		return
	}
	if err := a.Q.CreateSubscriber(r.Context(), email); err != nil {
		a.apiError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// subscribe is the same for browsers without JavaScript: a plain form post.
func (a *App) subscribe(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	email, ok := cleanEmail(r.PostFormValue("email"))
	if !ok {
		http.Redirect(w, r, "/?subscribe_error=1#community", http.StatusSeeOther)
		return
	}
	if err := a.Q.CreateSubscriber(r.Context(), email); err != nil {
		a.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/?subscribed=1#community", http.StatusSeeOther)
}

func cleanEmail(s string) (string, bool) {
	email := strings.ToLower(strings.TrimSpace(s))
	addr, err := mail.ParseAddress(email)
	return email, err == nil && addr.Address == email && len(email) <= 254
}

// apiTrack records a page view. The browser sends it after each page loads,
// so the visitor's real IP and browser are used, and logged-in admins are
// skipped. It takes JSON {"path": "/posts/x?ref=ig", "referrer": "…"}.
func (a *App) apiTrack(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	var in struct {
		Path     string `json:"path"`
		Referrer string `json:"referrer"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	u, err := url.Parse(in.Path)
	if err != nil || !strings.HasPrefix(u.Path, "/") || len(u.Path) > 300 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	var postID *int64
	if slug, ok := strings.CutPrefix(u.Path, "/posts/"); ok && slug != "" {
		id, err := a.Q.PostIDBySlugPublished(r.Context(), slug)
		if err != nil {
			w.WriteHeader(http.StatusNoContent) // not a real post: don't count it
			return
		}
		postID = &id
	}
	a.track(r, u.Path, trafficSource(u.Query(), in.Referrer, r.Host), postID)
	w.WriteHeader(http.StatusNoContent)
}

func (a *App) card(title, slug, summary, cover string, catName, catSlug *string, published *time.Time, body string) apiPostCard {
	return apiPostCard{Title: title, Slug: slug, Summary: summary, CoverURL: cover,
		Category: deref(catName), CategorySlug: deref(catSlug), Date: a.fmtDate(published),
		PublishedAt: published, ReadMin: readMinutes(body)}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func (a *App) apiError(w http.ResponseWriter, r *http.Request, err error) {
	a.Log.Error("api error", "method", r.Method, "path", r.URL.Path, "err", err)
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Something went wrong on our side."})
}
