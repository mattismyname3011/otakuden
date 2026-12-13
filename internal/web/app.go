// Package web holds the HTTP handlers: the public site and the admin area.
package web

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/a-h/templ"
	"github.com/alexedwards/scs/v2"

	"github.com/myotakuden/otakuden/internal/config"
	"github.com/myotakuden/otakuden/internal/db"
	"github.com/myotakuden/otakuden/internal/views"
)

// App holds everything the handlers need.
type App struct {
	Q        *db.Queries
	Sessions *scs.SessionManager
	Cfg      config.Config
	Loc      *time.Location
	Log      *slog.Logger
	Static   fs.FS

	limiter *loginLimiter
	siteMu  sync.RWMutex
	site    *views.Site // cached settings + social links; nil = load again
}

// Routes lists every page of the site. Go's standard router matches
// "METHOD /path/{param}" patterns.
func (a *App) Routes() http.Handler {
	a.limiter = newLoginLimiter(10, 15*time.Minute)
	if css, err := fs.ReadFile(a.Static, "css/app.css"); err == nil {
		sum := sha256.Sum256(css)
		views.CSSVersion = hex.EncodeToString(sum[:6])
	}
	mux := http.NewServeMux()

	// Files
	mux.Handle("GET /static/", http.StripPrefix("/static/", cacheFor(time.Hour, http.FileServerFS(a.Static))))
	mux.Handle("GET /uploads/", http.StripPrefix("/uploads/", cacheFor(24*time.Hour, noDirListing(http.FileServer(http.Dir(a.Cfg.UploadDir))))))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })

	// JSON API for the public site (the Next.js app in frontend/).
	mux.HandleFunc("GET /api/site", a.apiSite)
	mux.HandleFunc("GET /api/posts/featured", a.apiFeaturedPosts)
	mux.HandleFunc("GET /api/posts", a.apiPosts)
	mux.HandleFunc("GET /api/posts/{slug}", a.apiPost)
	mux.HandleFunc("GET /api/sitemap", a.apiSitemap)
	mux.HandleFunc("POST /api/subscribe", a.apiSubscribe)
	mux.HandleFunc("POST /api/track", a.apiTrack)
	mux.HandleFunc("POST /subscribe", a.subscribe) // newsletter form without JavaScript

	// Login
	mux.HandleFunc("GET /admin/login", a.loginPage)
	mux.HandleFunc("POST /admin/login", a.login)
	mux.HandleFunc("POST /admin/logout", a.logout)

	// Admin (login required)
	admin := func(h http.HandlerFunc) http.Handler { return a.requireAdmin(h) }
	mux.Handle("GET /admin/{$}", admin(a.dashboard))
	mux.Handle("GET /admin/posts", admin(a.adminPosts))
	mux.Handle("GET /admin/posts/new", admin(a.newPost))
	mux.Handle("POST /admin/posts", admin(a.createPost))
	mux.Handle("GET /admin/posts/{id}/edit", admin(a.editPost))
	mux.Handle("POST /admin/posts/{id}", admin(a.updatePost))
	mux.Handle("POST /admin/posts/{id}/delete", admin(a.deletePost))
	mux.Handle("POST /admin/preview", admin(a.preview))
	mux.Handle("GET /admin/stats", admin(a.statsPage))
	mux.Handle("GET /admin/stats/live", admin(a.statsLive))
	mux.Handle("GET /admin/subscribers", admin(a.subscribers))
	mux.Handle("GET /admin/categories", admin(a.categoriesPage))
	mux.Handle("POST /admin/categories", admin(a.createCategory))
	mux.Handle("POST /admin/categories/{id}", admin(a.updateCategory))
	mux.Handle("POST /admin/categories/{id}/move", admin(a.moveCategory))
	mux.Handle("POST /admin/categories/{id}/delete", admin(a.deleteCategory))
	mux.Handle("GET /admin/social", admin(a.socialPage))
	mux.Handle("POST /admin/social", admin(a.createSocialLink))
	mux.Handle("POST /admin/social/{id}", admin(a.updateSocialLink))
	mux.Handle("POST /admin/social/{id}/move", admin(a.moveSocialLink))
	mux.Handle("POST /admin/social/{id}/delete", admin(a.deleteSocialLink))
	mux.Handle("GET /admin/settings", admin(a.settingsPage))
	mux.Handle("POST /admin/settings/site", admin(a.saveSiteSettings))
	mux.Handle("POST /admin/settings/images", admin(a.saveHeroImages))
	mux.Handle("POST /admin/settings/account", admin(a.saveAccount))

	// Everything else
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { a.notFound(w, r) })

	// Middleware runs from the bottom up: recover → log → headers → origin check → session.
	var h http.Handler = mux
	h = a.Sessions.LoadAndSave(h)
	h = http.NewCrossOriginProtection().Handler(h) // blocks form posts from other websites (CSRF)
	h = securityHeaders(h)
	h = a.logRequests(h)
	h = a.recoverPanics(h)
	return h
}

// render writes a page. It renders into a buffer first, so a template error
// becomes a clean 500 page instead of half a page.
func (a *App) render(w http.ResponseWriter, r *http.Request, status int, c templ.Component) {
	var buf bytes.Buffer
	ctx := views.WithSite(r.Context(), a.siteInfo(r.Context()))
	if err := c.Render(ctx, &buf); err != nil {
		a.serverError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	buf.WriteTo(w)
}

func (a *App) serverError(w http.ResponseWriter, r *http.Request, err error) {
	a.Log.Error("server error", "method", r.Method, "path", r.URL.Path, "err", err)
	http.Error(w, "Something went wrong on our side. Please try again.", http.StatusInternalServerError)
}

func (a *App) notFound(w http.ResponseWriter, r *http.Request) {
	a.render(w, r, http.StatusNotFound, views.NotFound())
}

// redirect works for normal requests and for htmx requests.
func redirect(w http.ResponseWriter, r *http.Request, to string) {
	if isHTMX(r) {
		w.Header().Set("HX-Redirect", to)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	http.Redirect(w, r, to, http.StatusSeeOther)
}

func isHTMX(r *http.Request) bool { return r.Header.Get("HX-Request") == "true" }

// ----- Middleware -----

func (a *App) recoverPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				w.Header().Set("Connection", "close")
				a.Log.Error("panic", "path", r.URL.Path, "value", v)
				http.Error(w, "Something went wrong on our side.", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int)        { s.status = code; s.ResponseWriter.WriteHeader(code) }
func (s *statusRecorder) Unwrap() http.ResponseWriter { return s.ResponseWriter }

func (a *App) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		if strings.HasPrefix(r.URL.Path, "/static/") || r.URL.Path == "/healthz" {
			return
		}
		a.Log.Info("request", "method", r.Method, "path", r.URL.Path, "status", rec.status, "took", time.Since(start).Round(time.Millisecond))
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' https: data:; "+
			"style-src 'self' https://fonts.googleapis.com; font-src https://fonts.gstatic.com; "+
			"script-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'")
		next.ServeHTTP(w, r)
	})
}

func cacheFor(d time.Duration, next http.Handler) http.Handler {
	v := "public, max-age=" + itoa(int64(d.Seconds()))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", v)
		next.ServeHTTP(w, r)
	})
}

func noDirListing(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "" || strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}
