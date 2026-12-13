package web

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/myotakuden/otakuden/internal/db"
	"github.com/myotakuden/otakuden/internal/views"
)

const maxCoverSize = 8 << 20 // 8 MB

func (a *App) dashboard(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	counts, err := a.Q.PostCounts(ctx)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	subs, err := a.Q.CountSubscribers(ctx)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	now := time.Now()
	week, err := a.Q.StatsSummary(ctx, db.StatsSummaryParams{FromTime: now.AddDate(0, 0, -7), ToTime: now})
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	posts, err := a.adminPostRows(r, 5)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	a.render(w, r, http.StatusOK, views.AdminDashboard(views.Dashboard{
		Published: counts.Published, Scheduled: counts.Scheduled, Drafts: counts.Drafts,
		Subscribers: subs, VisitorsWeek: week.Visitors, Posts: posts,
	}))
}

func (a *App) adminPosts(w http.ResponseWriter, r *http.Request) {
	posts, err := a.adminPostRows(r, 500)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	a.render(w, r, http.StatusOK, views.AdminPosts(posts))
}

func (a *App) adminPostRows(r *http.Request, limit int32) ([]views.AdminPostRow, error) {
	rows, err := a.Q.ListAllPosts(r.Context(), limit)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	out := make([]views.AdminPostRow, len(rows))
	for i, p := range rows {
		status := "Draft"
		date := a.fmtDate(&p.UpdatedAt)
		if p.Status == "published" && p.PublishedAt != nil {
			status = "Published"
			if p.PublishedAt.After(now) {
				status = "Scheduled"
			}
			date = a.fmtDate(p.PublishedAt)
		}
		out[i] = views.AdminPostRow{ID: p.ID, Title: p.Title, Slug: p.Slug, Category: deref(p.CategoryName), Status: status, Date: date}
	}
	return out, nil
}

func (a *App) newPost(w http.ResponseWriter, r *http.Request) {
	d := views.Editor{Status: "draft"}
	if err := a.fillCategories(r, &d); err != nil {
		a.serverError(w, r, err)
		return
	}
	a.render(w, r, http.StatusOK, views.AdminEditor(d))
}

func (a *App) editPost(w http.ResponseWriter, r *http.Request) {
	p, ok := a.loadPost(w, r)
	if !ok {
		return
	}
	d := views.Editor{
		ID: p.ID, Title: p.Title, Slug: p.Slug, Summary: p.Summary, Body: p.Body,
		BodyHTML: markdownToHTML(p.Body), CoverURL: p.CoverUrl, Featured: p.Featured,
		Status: p.Status, Saved: r.URL.Query().Get("saved") == "1",
	}
	if p.CategoryID != nil {
		d.CategoryID = *p.CategoryID
	}
	if p.Score != nil {
		d.Score = strconv.Itoa(int(*p.Score))
	}
	if p.PublishedAt != nil {
		d.PublishAt = p.PublishedAt.In(a.Loc).Format("2006-01-02T15:04")
	}
	if err := a.fillCategories(r, &d); err != nil {
		a.serverError(w, r, err)
		return
	}
	a.render(w, r, http.StatusOK, views.AdminEditor(d))
}

func (a *App) createPost(w http.ResponseWriter, r *http.Request) {
	in, _, ok := a.readPostForm(w, r, 0)
	if !ok {
		return
	}
	id, err := a.Q.CreatePost(r.Context(), db.CreatePostParams{
		Title: in.Title, Slug: in.Slug, Summary: in.Summary, Body: in.Body, CoverUrl: in.CoverUrl,
		CategoryID: in.CategoryID, Status: in.Status, Featured: in.Featured, Score: in.Score, PublishedAt: in.PublishedAt,
	})
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/admin/posts/%d/edit?saved=1", id), http.StatusSeeOther)
}

func (a *App) updatePost(w http.ResponseWriter, r *http.Request) {
	existing, ok := a.loadPost(w, r)
	if !ok {
		return
	}
	in, _, ok := a.readPostForm(w, r, existing.ID)
	if !ok {
		return
	}
	err := a.Q.UpdatePost(r.Context(), db.UpdatePostParams{
		ID: existing.ID, Title: in.Title, Slug: in.Slug, Summary: in.Summary, Body: in.Body, CoverUrl: in.CoverUrl,
		CategoryID: in.CategoryID, Status: in.Status, Featured: in.Featured, Score: in.Score, PublishedAt: in.PublishedAt,
	})
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	if in.CoverUrl != existing.CoverUrl {
		a.removeUpload(existing.CoverUrl)
	}
	http.Redirect(w, r, fmt.Sprintf("/admin/posts/%d/edit?saved=1", existing.ID), http.StatusSeeOther)
}

func (a *App) deletePost(w http.ResponseWriter, r *http.Request) {
	p, ok := a.loadPost(w, r)
	if !ok {
		return
	}
	if err := a.Q.DeletePost(r.Context(), p.ID); err != nil {
		a.serverError(w, r, err)
		return
	}
	a.removeUpload(p.CoverUrl)
	redirect(w, r, "/admin/posts")
}

// preview returns the Markdown as HTML for the live preview in the editor.
func (a *App) preview(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	io.WriteString(w, markdownToHTML(r.PostFormValue("body")))
}

func (a *App) subscribers(w http.ResponseWriter, r *http.Request) {
	rows, err := a.Q.ListSubscribers(r.Context(), 1000)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	total, err := a.Q.CountSubscribers(r.Context())
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	out := make([]views.SubscriberRow, len(rows))
	for i, s := range rows {
		out[i] = views.SubscriberRow{Email: s.Email, Date: a.fmtDate(&s.CreatedAt)}
	}
	a.render(w, r, http.StatusOK, views.AdminSubscribers(out, total))
}

// ----- Helpers -----

func (a *App) loadPost(w http.ResponseWriter, r *http.Request) (db.Post, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		a.notFound(w, r)
		return db.Post{}, false
	}
	p, err := a.Q.GetPost(r.Context(), id)
	if errors.Is(err, pgx.ErrNoRows) {
		a.notFound(w, r)
		return db.Post{}, false
	} else if err != nil {
		a.serverError(w, r, err)
		return db.Post{}, false
	}
	return p, true
}

func (a *App) fillCategories(r *http.Request, d *views.Editor) error {
	cats, err := a.Q.ListCategories(r.Context())
	if err != nil {
		return err
	}
	for _, c := range cats {
		d.Categories = append(d.Categories, views.EditorCategory{ID: c.ID, Name: c.Name})
	}
	return nil
}

// readPostForm checks the editor form. If something is wrong it shows the
// form again with an error message and returns ok=false.
func (a *App) readPostForm(w http.ResponseWriter, r *http.Request, id int64) (db.CreatePostParams, views.Editor, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, maxCoverSize+(2<<20))
	var in db.CreatePostParams
	d := views.Editor{ID: id}

	if err := r.ParseMultipartForm(1 << 20); err != nil {
		d.Error = "The upload is too big. Cover images can be up to 8 MB."
		a.fillCategories(r, &d)
		a.render(w, r, http.StatusRequestEntityTooLarge, views.AdminEditor(d))
		return in, d, false
	}

	in.Title = strings.TrimSpace(r.FormValue("title"))
	in.Summary = strings.TrimSpace(r.FormValue("summary"))
	in.Body = r.FormValue("body")
	in.Featured = r.FormValue("featured") == "1"
	in.CoverUrl = r.FormValue("cover_url")
	if r.FormValue("remove_cover") == "1" {
		in.CoverUrl = ""
	}
	in.Status = "draft"
	if r.FormValue("action") == "publish" {
		in.Status = "published"
	}

	// Fill the editor in case we need to show it again.
	d.Title, d.Summary, d.Body, d.BodyHTML = in.Title, in.Summary, in.Body, markdownToHTML(in.Body)
	d.Slug, d.Score, d.PublishAt, d.Featured, d.CoverURL = r.FormValue("slug"), r.FormValue("score"), r.FormValue("publish_at"), in.Featured, in.CoverUrl
	d.Status = in.Status
	a.fillCategories(r, &d)

	fail := func(msg string) (db.CreatePostParams, views.Editor, bool) {
		d.Error = msg
		a.render(w, r, http.StatusUnprocessableEntity, views.AdminEditor(d))
		return in, d, false
	}

	if in.Title == "" {
		return fail("Please give the post a title.")
	}
	if len(in.Title) > 200 {
		return fail("The title is too long (200 characters max).")
	}

	if v := r.FormValue("category_id"); v != "" {
		cid, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return fail("Please pick a category from the list.")
		}
		in.CategoryID = &cid
		d.CategoryID = cid
	}

	if v := strings.TrimSpace(r.FormValue("score")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 || n > 10 {
			return fail("The score must be a number from 0 to 10.")
		}
		s := int16(n)
		in.Score = &s
	}

	if v := strings.TrimSpace(r.FormValue("publish_at")); v != "" {
		t, err := time.ParseInLocation("2006-01-02T15:04", v, a.Loc)
		if err != nil {
			return fail("The publish date isn't valid.")
		}
		in.PublishedAt = &t
	} else if in.Status == "published" {
		now := time.Now()
		in.PublishedAt = &now
	}

	slug := slugify(r.FormValue("slug"))
	if slug == "" {
		slug = slugify(in.Title)
	}
	if slug == "" {
		slug = "post"
	}
	unique, err := a.uniqueSlug(r, slug, id)
	if err != nil {
		a.serverError(w, r, err)
		return in, d, false
	}
	in.Slug = unique
	d.Slug = unique

	// A new cover image replaces the old one.
	if file, hdr, err := r.FormFile("cover"); err == nil {
		defer file.Close()
		if hdr.Size > maxCoverSize {
			return fail("Cover images can be up to 8 MB.")
		}
		url, err := a.saveUpload(file)
		if err != nil {
			return fail(err.Error())
		}
		in.CoverUrl = url
	} else if !errors.Is(err, http.ErrMissingFile) {
		return fail("The cover image couldn't be read. Please try again.")
	}

	return in, d, true
}

// uniqueSlug adds -2, -3… if another post already uses the address.
func (a *App) uniqueSlug(r *http.Request, base string, selfID int64) (string, error) {
	slug := base
	for i := 2; i < 100; i++ {
		id, err := a.Q.PostIDBySlug(r.Context(), slug)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && id == selfID) {
			return slug, nil
		}
		if err != nil {
			return "", err
		}
		slug = fmt.Sprintf("%s-%d", base, i)
	}
	return "", errors.New("could not find a free web address for this post")
}

var allowedImages = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
	"image/gif":  ".gif",
}

// saveUpload stores an image in UPLOAD_DIR/covers and returns its URL.
// The file type is checked from its contents, not its name.
func (a *App) saveUpload(f io.Reader) (string, error) {
	head := make([]byte, 512)
	n, err := io.ReadFull(f, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
		return "", errors.New("the cover image couldn't be read")
	}
	head = head[:n]
	ext, ok := allowedImages[http.DetectContentType(head)]
	if !ok {
		return "", errors.New("cover images must be JPG, PNG, WebP or GIF")
	}

	dir := filepath.Join(a.Cfg.UploadDir, "covers")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", errors.New("the upload folder isn't writable")
	}
	rnd := make([]byte, 12)
	rand.Read(rnd)
	name := hex.EncodeToString(rnd) + ext
	out, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		return "", errors.New("the image couldn't be saved")
	}
	defer out.Close()
	if _, err := out.Write(head); err != nil {
		return "", errors.New("the image couldn't be saved")
	}
	if _, err := io.Copy(out, f); err != nil {
		return "", errors.New("the image couldn't be saved")
	}
	return "/uploads/covers/" + name, nil
}

func (a *App) removeUpload(url string) {
	name, ok := strings.CutPrefix(url, "/uploads/covers/")
	if !ok || name == "" || strings.ContainsAny(name, `/\`) {
		return
	}
	os.Remove(filepath.Join(a.Cfg.UploadDir, "covers", name))
}
