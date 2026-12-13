package web

import (
	"errors"
	"net/http"
	"net/mail"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/myotakuden/otakuden/internal/db"
	"github.com/myotakuden/otakuden/internal/views"
)

const postsPerPage = 9

func (a *App) home(w http.ResponseWriter, r *http.Request) {
	rows, err := a.Q.ListFeaturedPosts(r.Context())
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	cards := make([]views.PostCard, len(rows))
	for i, p := range rows {
		cards[i] = views.PostCard{Title: p.Title, Slug: p.Slug, Summary: p.Summary, CoverURL: p.CoverUrl,
			Category: deref(p.CategoryName), Date: a.fmtDate(p.PublishedAt), ReadMin: readMinutes(p.Body)}
	}
	a.track(r, nil)
	a.render(w, r, http.StatusOK, views.Home(views.HomePage{
		Latest:     cards,
		Subscribed: r.URL.Query().Get("subscribed") == "1",
	}))
}

func (a *App) postsIndex(w http.ResponseWriter, r *http.Request) {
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
		a.serverError(w, r, err)
		return
	}
	rows, err := a.Q.ListPublishedPosts(ctx, db.ListPublishedPostsParams{
		CategorySlug: catArg, Search: qArg,
		Lim: postsPerPage, Off: int32((page - 1) * postsPerPage),
	})
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	cats, err := a.Q.ListCategories(ctx)
	if err != nil {
		a.serverError(w, r, err)
		return
	}

	d := views.PostsPage{ActiveCat: cat, Query: q, Page: page,
		TotalPages: int((total + postsPerPage - 1) / postsPerPage)}
	for _, c := range cats {
		d.Categories = append(d.Categories, views.Category{Name: c.Name, Slug: c.Slug})
	}
	for _, p := range rows {
		d.Posts = append(d.Posts, views.PostCard{Title: p.Title, Slug: p.Slug, Summary: p.Summary, CoverURL: p.CoverUrl,
			Category: deref(p.CategoryName), Date: a.fmtDate(p.PublishedAt), ReadMin: readMinutes(p.Body)})
	}

	// Don't count every keystroke of the search box as a page view.
	if r.Header.Get("HX-Trigger") != "search-form" {
		a.track(r, nil)
	}
	a.render(w, r, http.StatusOK, views.Posts(d))
}

func (a *App) postShow(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	p, err := a.Q.GetPublishedPostBySlug(ctx, r.PathValue("slug"))
	if errors.Is(err, pgx.ErrNoRows) {
		a.notFound(w, r)
		return
	} else if err != nil {
		a.serverError(w, r, err)
		return
	}
	related, err := a.Q.ListRelatedPosts(ctx, db.ListRelatedPostsParams{PostID: p.ID, CategoryID: p.CategoryID})
	if err != nil {
		a.serverError(w, r, err)
		return
	}

	d := views.PostPage{
		PostCard: views.PostCard{Title: p.Title, Slug: p.Slug, Summary: p.Summary, CoverURL: p.CoverUrl,
			Category: deref(p.CategoryName), Date: a.fmtDate(p.PublishedAt), ReadMin: readMinutes(p.Body)},
		BodyHTML: markdownToHTML(p.Body),
		Score:    p.Score,
	}
	for _, rp := range related {
		d.Related = append(d.Related, views.PostCard{Title: rp.Title, Slug: rp.Slug, CoverURL: rp.CoverUrl, Category: deref(rp.CategoryName)})
	}
	a.track(r, &p.ID)
	a.render(w, r, http.StatusOK, views.Post(d))
}

func (a *App) subscribe(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	email := strings.ToLower(strings.TrimSpace(r.PostFormValue("email")))
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || len(email) > 254 {
		if isHTMX(r) {
			a.render(w, r, http.StatusOK, views.SubscribeForm("That email doesn't look right — try again?"))
			return
		}
		http.Redirect(w, r, "/#community", http.StatusSeeOther)
		return
	}
	if err := a.Q.CreateSubscriber(r.Context(), email); err != nil {
		a.serverError(w, r, err)
		return
	}
	if isHTMX(r) {
		a.render(w, r, http.StatusOK, views.SubscribeDone())
		return
	}
	http.Redirect(w, r, "/?subscribed=1#community", http.StatusSeeOther)
}
