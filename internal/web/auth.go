package web

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/myotakuden/otakuden/internal/db"
	"github.com/myotakuden/otakuden/internal/views"
)

const sessionAdminKey = "adminID"

// A bcrypt hash of a random password, used so a login for an unknown email
// takes as long as one for a real account.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("not-a-real-password"), bcrypt.DefaultCost)

func (a *App) loginPage(w http.ResponseWriter, r *http.Request) {
	if a.Sessions.GetInt64(r.Context(), sessionAdminKey) != 0 {
		http.Redirect(w, r, "/admin/", http.StatusSeeOther)
		return
	}
	a.render(w, r, http.StatusOK, views.Login("", ""))
}

func (a *App) login(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	email := strings.TrimSpace(r.PostFormValue("email"))
	password := r.PostFormValue("password")
	ip := a.clientIP(r)

	if !a.limiter.allow(ip) {
		a.render(w, r, http.StatusTooManyRequests, views.Login(email, "Too many attempts. Please wait 15 minutes and try again."))
		return
	}

	admin, err := a.Q.GetAdminByEmail(r.Context(), email)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		a.serverError(w, r, err)
		return
	}
	hash := dummyHash
	if err == nil {
		hash = []byte(admin.PasswordHash)
	}
	if bcrypt.CompareHashAndPassword(hash, []byte(password)) != nil || err != nil {
		a.limiter.fail(ip)
		a.render(w, r, http.StatusUnauthorized, views.Login(email, "Wrong email or password."))
		return
	}

	// New session ID after login, to prevent session fixation.
	if err := a.Sessions.RenewToken(r.Context()); err != nil {
		a.serverError(w, r, err)
		return
	}
	a.limiter.reset(ip)
	a.Sessions.Put(r.Context(), sessionAdminKey, admin.ID)
	http.Redirect(w, r, "/admin/", http.StatusSeeOther)
}

func (a *App) logout(w http.ResponseWriter, r *http.Request) {
	if err := a.Sessions.Destroy(r.Context()); err != nil {
		a.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
}

// requireAdmin sends visitors who aren't logged in to the login page.
func (a *App) requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if a.Sessions.GetInt64(r.Context(), sessionAdminKey) == 0 {
			redirect(w, r, "/admin/login")
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// EnsureAdmin creates the first admin from ADMIN_EMAIL / ADMIN_PASSWORD
// if there is no admin yet.
func EnsureAdmin(ctx context.Context, q *db.Queries, email, password string) (created bool, err error) {
	n, err := q.CountAdmins(ctx)
	if err != nil || n > 0 {
		return false, err
	}
	if email == "" || len(password) < 10 {
		return false, errors.New("no admin account yet: set ADMIN_EMAIL and ADMIN_PASSWORD (10+ characters) and restart")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return false, err
	}
	return true, q.CreateAdmin(ctx, db.CreateAdminParams{Email: email, PasswordHash: string(hash)})
}

// clientIP returns the visitor's IP. Behind a reverse proxy (Caddy), the real
// IP is in X-Forwarded-For — only trusted when TRUST_PROXY is on.
func (a *App) clientIP(r *http.Request) string {
	if a.Cfg.TrustProxy {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			return strings.TrimSpace(parts[len(parts)-1])
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// loginLimiter allows a few failed logins per IP address in a time window.
type loginLimiter struct {
	mu     sync.Mutex
	max    int
	window time.Duration
	hits   map[string][]time.Time
}

func newLoginLimiter(max int, window time.Duration) *loginLimiter {
	return &loginLimiter{max: max, window: window, hits: map[string][]time.Time{}}
}

func (l *loginLimiter) recent(ip string) []time.Time {
	cutoff := time.Now().Add(-l.window)
	kept := l.hits[ip][:0]
	for _, t := range l.hits[ip] {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) == 0 {
		delete(l.hits, ip)
		return nil
	}
	l.hits[ip] = kept
	return kept
}

func (l *loginLimiter) allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.recent(ip)) < l.max
}

func (l *loginLimiter) fail(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.hits[ip] = append(l.recent(ip), time.Now())
}

func (l *loginLimiter) reset(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.hits, ip)
}
