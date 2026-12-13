package web

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/myotakuden/otakuden/internal/db"
	"github.com/myotakuden/otakuden/internal/views"
)

// ----- Recording visits -----
//
// Each public page view is saved with an anonymous visitor ID: a hash of
// the IP address, browser and today's date mixed with SECRET_KEY. The same
// person counts as one visitor per day, but the IP itself is never stored.

// track records a page view. path is the page that was viewed, source where
// the visitor came from (see trafficSource). The visitor's IP and browser come
// from r, which is the visitor's own request (the page-view beacon).
func (a *App) track(r *http.Request, path, source string, postID *int64) {
	ua := r.UserAgent()
	if isBot(ua) || a.Sessions.GetInt64(r.Context(), sessionAdminKey) != 0 {
		return // don't count bots, or yourself while logged in
	}
	day := time.Now().In(a.Loc).Format("2006-01-02")
	sum := sha256.Sum256([]byte(a.Cfg.SecretKey + "|" + day + "|" + a.clientIP(r) + "|" + ua))

	v := db.InsertPageViewParams{
		Path:        path,
		PostID:      postID,
		VisitorHash: hex.EncodeToString(sum[:8]),
		Source:      source,
		Device:      deviceType(ua),
	}
	// Save in the background so the response isn't slowed down.
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := a.Q.InsertPageView(ctx, v); err != nil {
			a.Log.Warn("could not record page view", "err", err)
		}
	}()
}

func isBot(ua string) bool {
	ua = strings.ToLower(ua)
	if ua == "" {
		return true
	}
	for _, s := range []string{"bot", "crawl", "spider", "slurp", "preview", "curl", "wget", "python", "go-http", "headless", "monitor"} {
		if strings.Contains(ua, s) {
			return true
		}
	}
	return false
}

func deviceType(ua string) string {
	switch {
	case strings.Contains(ua, "iPad") || strings.Contains(ua, "Tablet"):
		return "Tablet"
	case strings.Contains(ua, "Mobi") || strings.Contains(ua, "Android") || strings.Contains(ua, "iPhone"):
		return "Phone"
	default:
		return "Desktop"
	}
}

var knownSources = []struct{ match, name string }{
	{"instagram", "Instagram"}, {"tiktok", "TikTok"}, {"youtube", "YouTube"}, {"youtu.be", "YouTube"},
	{"google", "Google search"}, {"bing", "Bing search"}, {"duckduckgo", "DuckDuckGo"},
	{"discord", "Discord"}, {"facebook", "Facebook"}, {"fb.", "Facebook"},
	{"t.co", "X / Twitter"}, {"twitter", "X / Twitter"}, {"x.com", "X / Twitter"},
	{"reddit", "Reddit"}, {"whatsapp", "WhatsApp"}, {"threads", "Threads"},
}

// trafficSource works out where a visitor came from. Links with ?ref=tiktok
// (or utm_source) win; otherwise the Referer header is used.
// trafficSource names where a visitor came from: a ?ref= or ?utm_source= in
// the page address wins, then the referring site. host is this site's own
// host, so clicks between pages count as "Internal".
func trafficSource(q url.Values, ref, host string) string {
	if r := firstNonEmpty(q.Get("ref"), q.Get("utm_source")); r != "" {
		return nameSource(strings.ToLower(r), r)
	}
	if ref == "" {
		return "Direct"
	}
	u, err := url.Parse(ref)
	if err != nil || u.Host == "" {
		return "Direct"
	}
	if u.Host == host {
		return "Internal"
	}
	h := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	return nameSource(h, h)
}

func nameSource(s, fallback string) string {
	for _, k := range knownSources {
		if strings.Contains(s, k.match) {
			return k.name
		}
	}
	if len(fallback) > 40 {
		fallback = fallback[:40]
	}
	return fallback
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}
	return ""
}

// ----- Statistics page -----

var statRanges = []string{"today", "7d", "30d", "90d"}

func (a *App) statsLive(w http.ResponseWriter, r *http.Request) {
	n, err := a.Q.LiveVisitors(r.Context())
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	a.render(w, r, http.StatusOK, views.LiveVisitors(n))
}

func (a *App) statsPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	rng := r.URL.Query().Get("range")
	now := time.Now().In(a.Loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, a.Loc)

	var from time.Time
	var bucket, prevName string
	switch rng {
	case "today":
		from, bucket, prevName = today, "hour", "yesterday"
	case "30d":
		from, bucket, prevName = today.AddDate(0, 0, -29), "day", "previous 30 days"
	case "90d":
		from, bucket, prevName = today.AddDate(0, 0, -89), "week", "previous 90 days"
	default:
		rng = "7d"
		from, bucket, prevName = today.AddDate(0, 0, -6), "day", "previous 7 days"
	}
	prevFrom := from.Add(-now.Sub(from))

	cur, err := a.Q.StatsSummary(ctx, db.StatsSummaryParams{FromTime: from, ToTime: now})
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	prev, err := a.Q.StatsSummary(ctx, db.StatsSummaryParams{FromTime: prevFrom, ToTime: from})
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	curPages, err := a.Q.VisitsPerVisitor(ctx, db.VisitsPerVisitorParams{FromTime: from, ToTime: now})
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	prevPages, err := a.Q.VisitsPerVisitor(ctx, db.VisitsPerVisitorParams{FromTime: prevFrom, ToTime: from})
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	curSign, err := a.Q.SignupsSince(ctx, db.SignupsSinceParams{FromTime: from, ToTime: now})
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	prevSign, err := a.Q.SignupsSince(ctx, db.SignupsSinceParams{FromTime: prevFrom, ToTime: from})
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	timeline, err := a.Q.StatsTimeline(ctx, db.StatsTimelineParams{Bucket: bucket, FromTime: from})
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	top, err := a.Q.TopPosts(ctx, from)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	sources, err := a.Q.TopSources(ctx, from)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	devices, err := a.Q.DeviceSplit(ctx, from)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	live, err := a.Q.LiveVisitors(ctx)
	if err != nil {
		a.serverError(w, r, err)
		return
	}

	note := "vs " + prevName
	curBounce, prevBounce := bounceRate(curPages), bounceRate(prevPages)
	d := views.Stats{
		Range: rng, Ranges: statRanges, Live: live, HasData: cur.Views > 0,
		KPIs: []views.KPI{
			countKPI("Visitors", cur.Visitors, prev.Visitors, note),
			countKPI("Page views", cur.Views, prev.Views, note),
			ratioKPI("Pages per visitor", ratio(cur.Views, cur.Visitors), ratio(prev.Views, prev.Visitors), note),
			bounceKPI(curBounce, prevBounce, note),
			countKPI("Newsletter sign-ups", curSign, prevSign, note),
		},
		Bars: a.buildBars(timeline, from, now, bucket),
	}
	for _, t := range top {
		d.TopPosts = append(d.TopPosts, views.ShareRow{Label: t.Title, Count: t.Views})
	}
	var srcTotal, devTotal int64
	for _, s := range sources {
		srcTotal += s.Visitors
	}
	for _, s := range sources {
		d.Sources = append(d.Sources, views.ShareRow{Label: s.Source, Count: s.Visitors, Percent: percent(s.Visitors, srcTotal)})
	}
	for _, s := range devices {
		devTotal += s.Visitors
	}
	for _, s := range devices {
		d.Devices = append(d.Devices, views.ShareRow{Label: s.Device, Count: s.Visitors, Percent: percent(s.Visitors, devTotal)})
	}
	a.render(w, r, http.StatusOK, views.AdminStats(d))
}

// buildBars fills in empty hours/days/weeks so the chart has no gaps,
// then works out where each bar goes in the SVG.
func (a *App) buildBars(rows []db.StatsTimelineRow, from, now time.Time, bucket string) []views.Bar {
	byStart := map[int64]db.StatsTimelineRow{}
	for _, row := range rows {
		byStart[row.BucketStart.Unix()] = row
	}

	start := from
	step := func(t time.Time) time.Time { return t.Add(time.Hour) }
	label := func(t time.Time) string { return t.Format("15:00") }
	switch bucket {
	case "day":
		step = func(t time.Time) time.Time { return t.AddDate(0, 0, 1) }
		label = func(t time.Time) string { return t.Format("2 Jan") }
	case "week":
		// Weeks start on Monday, like PostgreSQL's date_trunc('week').
		offset := (int(start.Weekday()) + 6) % 7
		start = start.AddDate(0, 0, -offset)
		step = func(t time.Time) time.Time { return t.AddDate(0, 0, 7) }
		label = func(t time.Time) string { return "w/c " + t.Format("2 Jan") }
	}

	var bars []views.Bar
	var maxViews int64 = 1
	for t := start; !t.After(now); t = step(t) {
		row := byStart[t.Unix()]
		bars = append(bars, views.Bar{Label: label(t), Visitors: row.Visitors, Views: row.Views})
		maxViews = max(maxViews, row.Views)
	}
	n := len(bars)
	if n == 0 {
		return nil
	}
	slot := 1000.0 / float64(n)
	width := slot * 0.62
	every := int(math.Ceil(float64(n) / 8))
	for i := range bars {
		b := &bars[i]
		x := float64(i)*slot + (slot-width)/2
		vh := 236 * float64(b.Views) / float64(maxViews)
		ih := 236 * float64(b.Visitors) / float64(maxViews)
		b.X, b.W = f1(x), f1(width)
		b.ViewsY, b.ViewsH = f1(240-vh), f1(vh)
		b.VisitorsY, b.VisitorsH = f1(240-ih), f1(ih)
		b.ShowLabel = i%every == 0
	}
	return bars
}

func f1(v float64) string { return fmt.Sprintf("%.1f", v) }

func percent(part, total int64) int {
	if total == 0 {
		return 0
	}
	return int(math.Round(float64(part) * 100 / float64(total)))
}

func ratio(a, b int64) float64 {
	if b == 0 {
		return 0
	}
	return float64(a) / float64(b)
}

// bounceRate is the share of visitors who looked at only one page.
func bounceRate(pagesPerVisitor []int64) float64 {
	if len(pagesPerVisitor) == 0 {
		return 0
	}
	single := 0
	for _, p := range pagesPerVisitor {
		if p == 1 {
			single++
		}
	}
	return float64(single) / float64(len(pagesPerVisitor))
}

func change(cur, prev float64) (string, bool) {
	if prev == 0 {
		if cur == 0 {
			return "—", true
		}
		return "New", true
	}
	pct := (cur - prev) / prev * 100
	return fmt.Sprintf("%+.0f%%", pct), pct >= 0
}

func countKPI(label string, cur, prev int64, note string) views.KPI {
	c, up := change(float64(cur), float64(prev))
	return views.KPI{Label: label, Value: formatCount(cur), Change: c, Up: up, Note: note}
}

func ratioKPI(label string, cur, prev float64, note string) views.KPI {
	c, up := change(cur, prev)
	return views.KPI{Label: label, Value: fmt.Sprintf("%.1f", cur), Change: c, Up: up, Note: note}
}

// For bounce rate, going down is good.
func bounceKPI(cur, prev float64, note string) views.KPI {
	c, up := change(cur, prev)
	return views.KPI{Label: "Bounce rate", Value: fmt.Sprintf("%.0f%%", cur*100), Change: c, Up: !up || c == "—" || c == "New", Note: note}
}
