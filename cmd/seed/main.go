// Command seed fills the database with sample data for development:
// posts in every category, newsletter subscribers and 90 days of visitor
// statistics, so every page of the site and admin area has something to show.
//
//	go run ./cmd/seed            add sample data (refuses if posts already exist)
//	go run ./cmd/seed -reset     delete all posts, subscribers and statistics first
//
// Your admin account and the categories are never touched.
// Don't run this on the live site.
package main

import (
	"context"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"math"
	"math/rand/v2"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/myotakuden/otakuden/internal/db"
	"github.com/myotakuden/otakuden/internal/db/migrations"
)

func main() {
	reset := flag.Bool("reset", false, "delete all posts, subscribers and statistics before seeding")
	days := flag.Int("days", 90, "how many days of visitor statistics to create")
	flag.Parse()

	log := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if err := run(log, *reset, *days); err != nil {
		log.Error("seeding failed", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger, reset bool, days int) error {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return errors.New("DATABASE_URL is not set")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return err
	}
	if tz := strings.TrimSpace(os.Getenv("TIMEZONE")); tz != "" {
		cfg.ConnConfig.RuntimeParams["timezone"] = tz
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("can't reach the database: %w", err)
	}

	// Make sure the tables exist, in case the app has never been started.
	goose.SetBaseFS(migrations.FS)
	goose.SetLogger(goose.NopLogger())
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	sqlDB := stdlib.OpenDBFromPool(pool)
	if err := goose.UpContext(ctx, sqlDB, "."); err != nil {
		return err
	}
	sqlDB.Close()

	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	q := db.New(tx)

	if reset {
		if _, err := tx.Exec(ctx, `TRUNCATE page_views, posts, subscribers RESTART IDENTITY`); err != nil {
			return err
		}
		log.Info("deleted existing posts, subscribers and statistics")
	} else {
		var n int64
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM posts`).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return fmt.Errorf("the database already has %d posts; run with -reset to replace them with sample data", n)
		}
	}

	rng := rand.New(rand.NewPCG(2026, 12)) // fixed, so every run gives the same data
	now := time.Now()

	posts, err := seedPosts(ctx, tx, q, now)
	if err != nil {
		return err
	}
	subs, err := seedSubscribers(ctx, tx, rng, now, days)
	if err != nil {
		return err
	}
	views, err := seedPageViews(ctx, tx, rng, now, days, posts)
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	log.Info("sample data added", "posts", len(samplePosts), "visible_now", len(posts), "subscribers", subs, "page_views", views)
	return nil
}

// ----- Posts -----

type samplePost struct {
	title, slug, category, summary, body string
	score                                *int16
	featured                             bool
	status                               string // "published" or "draft"
	daysAgo                              int    // negative = scheduled in the future
}

type seededPost struct {
	id          int64
	slug        string
	publishedAt time.Time
	popularity  float64 // how often it gets visited, relative to other posts
}

func score(n int16) *int16 { return &n }

var samplePosts = []samplePost{
	{
		title: "Starfall Academy is the best surprise of the season", slug: "starfall-academy-review",
		category: "anime-reviews", score: score(9), featured: true, status: "published", daysAgo: 3,
		summary: "A magic-school show that looks generic on paper and turns out to be anything but.",
		body: `I went into **Starfall Academy** expecting another magic-school show. Twelve episodes later, it's my favourite of the season.

## What works

- The animation in the night-sky duels is gorgeous.
- Rin and Kaito actually *talk* to each other instead of misunderstanding everything for drama.
- The soundtrack. Put it on while you work, thank me later.

## What doesn't

The middle arc drags a little, and the tournament episodes could have been one episode shorter.

> "A star only falls because it was brave enough to shine." — Headmistress Aoi

If you skip one show this season, don't make it this one.`,
	},
	{
		title: "Iron Lantern: pretty, loud, and a little empty", slug: "iron-lantern-review",
		category: "anime-reviews", score: score(6), status: "published", daysAgo: 12,
		summary: "The mecha fights are stunning. The story around them, less so.",
		body: `**Iron Lantern** has some of the best mecha animation I've seen in years. Every fight is a feast.

The problem is everything between the fights. The pilots are one-note, and the war they're fighting never feels real.

## Verdict

Watch the fights on YouTube, read the plot summary, and you've had 90% of the experience.`,
	},
	{
		title: "Tea House at the End of the Line is pure comfort", slug: "tea-house-end-of-the-line-review",
		category: "anime-reviews", score: score(8), status: "published", daysAgo: 27,
		summary: "Slice-of-life at its gentlest: a tiny tea house, a last train, and a lot of feelings.",
		body: `Some shows want to thrill you. **Tea House at the End of the Line** just wants you to sit down and have a cup of tea.

Each episode follows one passenger who misses the last train and ends up in Grandma Fumi's tea house. That's it. That's the show. And it's wonderful.

Best watched late at night, with an actual cup of tea.`,
	},
	{
		title: "5 manga to read if you miss slow-burn romance", slug: "slow-burn-romance-manga",
		category: "manga-picks", status: "published", daysAgo: 6,
		summary: "No love triangles, no amnesia, just two people slowly figuring it out.",
		body: `Slow-burn romance is my comfort genre. Here are five I keep coming back to:

1. **Paper Cranes in Winter**: two rival calligraphers, one shared studio.
2. **The Lighthouse Keeper's Daughter**: quiet, coastal, devastating.
3. **Overtime Hearts**: office romance done *right*.
4. **Second Spring**: a romance between two widowers in their sixties. Yes, really. It's beautiful.
5. **Ramen After Midnight**: food manga that happens to be a love story.

Got a recommendation? Tell me on Instagram!`,
	},
	{
		title: "Underrated horror manga for spooky season", slug: "underrated-horror-manga",
		category: "manga-picks", status: "published", daysAgo: 48,
		summary: "Skip the obvious picks. These will keep you up at night.",
		body: `Everyone knows the classics. These are the ones nobody talks about:

- **The Hollow Apartment**: a building where one room is never on the floor plan.
- **Static Bloom**: flowers that grow out of old TVs. Don't ask. Just read it.
- **Night Shift at Kurogane Hospital**: medical drama, until it isn't.

Read them with the lights on.`,
	},
	{
		title: "Haul: my biggest figure order ever arrived", slug: "biggest-figure-haul",
		category: "figure-hauls", status: "published", daysAgo: 9,
		summary: "Six boxes, one very confused delivery driver, and zero regrets.",
		body: `After three months of waiting, the pre-orders finally landed. Here's what came in:

| Figure | Scale | Verdict |
|---|---|---|
| Rin (Starfall Academy) | 1/7 | Stunning paint on the cape |
| Mecha unit "Lantern-03" | 1/100 | Heavy, solid, glorious |
| Grandma Fumi nendoroid | — | I cried a little |

**Tip:** always check the box corners before you sign for the delivery.

![My shelf, slightly fuller](https://picsum.photos/seed/otakuden-haul/1200/700)`,
	},
	{
		title: "How I display figures without them gathering dust", slug: "figure-display-tips",
		category: "figure-hauls", status: "published", daysAgo: 63,
		summary: "Glass cabinets, LED strips and the one cleaning tool I can't live without.",
		body: `Dust is the enemy. Here's my setup after five years of collecting:

## The cabinet

A glass cabinet with doors. Open shelves look nice for a week, then everything is grey.

## Lighting

Warm LED strips along the top edge. Avoid direct sunlight: it fades paint faster than you'd think.

## Cleaning

A soft makeup brush and a small air blower. Never use wet wipes on painted figures.`,
	},
	{
		title: "My winter watchlist: 8 shows I'm starting this season", slug: "winter-watchlist",
		category: "watchlists", status: "published", daysAgo: 1,
		summary: "Sequels, newcomers and one very weird cooking show.",
		body: `The new season is here! What I'm watching:

1. Starfall Academy season 2 (obviously)
2. Moonlit Bakery
3. Code Name: Origami
4. The Last Ronin of Neo-Edo
5. Cat Café Detective Agency
6. Skyline Couriers
7. Hanami High
8. Cooking With Dragons, which might be the strangest premise of the year

I'll post first impressions after episode 3 of each.`,
	},
	{
		title: "Best anime for people who have never watched anime", slug: "anime-for-beginners",
		category: "watchlists", status: "published", daysAgo: 85,
		summary: "Send this list to that one friend who says anime 'isn't for them'.",
		body: `Everyone has that friend. Here's what to show them:

- **Tea House at the End of the Line**: short, gentle, no prior knowledge needed.
- **Iron Lantern**: if they like action movies.
- **Cat Café Detective Agency**: cosy mystery, perfect for a lazy Sunday.

Start with one episode. Don't binge them a whole season on day one.`,
	},
	{
		title: "Starfall Academy season 2 confirmed for spring", slug: "starfall-academy-season-2",
		category: "news", status: "published", daysAgo: 0,
		summary: "Same studio, same director, and a brand new trailer.",
		body: `It's official: **Starfall Academy** returns this spring with the same studio and director.

The new trailer teases the rival academy from the manga's second arc. Expect more night-sky duels and, hopefully, more Headmistress Aoi.

I'll be covering every episode here. Sign up for the newsletter so you don't miss a review!`,
	},
	{
		title: "Every anime convention in Southeast Asia next year", slug: "conventions-next-year",
		category: "news", status: "published", daysAgo: 33,
		summary: "Dates, cities and what to expect, all in one list.",
		body: `I've collected every big convention in the region for next year. Plan your trips (and your budget) early!

## Indonesia

Jakarta and Bandung both have big events, usually in the second half of the year.

## Singapore and Malaysia

Expect the biggest guest lists and the longest queues.

I'll update this post as dates are confirmed.`,
	},
	{
		title: "Memes of the week: the tournament arc strikes again", slug: "memes-tournament-arc",
		category: "memes", status: "published", daysAgo: 15,
		summary: "When the plot stops for 14 episodes so everyone can fight.",
		body: `This week's best memes, lovingly collected from the community.

![Meme 1](https://picsum.photos/seed/otakuden-meme1/900/600)

![Meme 2](https://picsum.photos/seed/otakuden-meme2/900/600)

Send me yours on Instagram for next week's roundup!`,
	},
	{
		title: "Moonlit Bakery: first impressions", slug: "moonlit-bakery-first-impressions",
		category: "anime-reviews", status: "published", daysAgo: -3,
		summary: "Three episodes in. Is it worth staying up for?",
		body: `*Scheduled post: this appears on the site automatically on its publish date.*

Three episodes in, and **Moonlit Bakery** has already made me hungry twice.`,
	},
	{
		title: "Draft: ranking every opening song of the year", slug: "opening-songs-ranking",
		category: "watchlists", status: "draft",
		summary: "Still arguing with myself about number one.",
		body: `*Work in progress, not visible on the site.*

1. ???
2. ???`,
	},
}

func seedPosts(ctx context.Context, tx pgx.Tx, q *db.Queries, now time.Time) ([]seededPost, error) {
	cats, err := q.ListCategories(ctx)
	if err != nil {
		return nil, err
	}
	catIDs := map[string]int64{}
	for _, c := range cats {
		catIDs[c.Slug] = c.ID
	}

	var out []seededPost
	for i, p := range samplePosts {
		var catID *int64
		if id, ok := catIDs[p.category]; ok {
			catID = &id
		}
		var publishedAt *time.Time
		if p.status == "published" {
			t := now.AddDate(0, 0, -p.daysAgo).Add(-time.Duration(i) * 37 * time.Minute)
			publishedAt = &t
		}
		id, err := q.CreatePost(ctx, db.CreatePostParams{
			Title:       p.title,
			Slug:        p.slug,
			Summary:     p.summary,
			Body:        p.body,
			CoverUrl:    fmt.Sprintf("https://picsum.photos/seed/%s/1200/675", p.slug),
			CategoryID:  catID,
			Status:      p.status,
			Featured:    p.featured,
			Score:       p.score,
			PublishedAt: publishedAt,
		})
		if err != nil {
			return nil, fmt.Errorf("post %q: %w", p.slug, err)
		}
		if publishedAt != nil && !publishedAt.After(now) {
			pop := 1.0 / float64(i+2) // earlier posts in the list are more popular
			if p.featured {
				pop *= 2
			}
			out = append(out, seededPost{id: id, slug: p.slug, publishedAt: *publishedAt, popularity: pop})
		}
	}
	// Backdate created/updated so the admin list looks lived-in.
	if _, err := tx.Exec(ctx, `
		UPDATE posts SET created_at = COALESCE(published_at, now()) - interval '2 days',
		                 updated_at = COALESCE(LEAST(published_at, now()), now())`); err != nil {
		return nil, err
	}
	return out, nil
}

// ----- Subscribers -----

var firstNames = []string{"aya", "budi", "citra", "dimas", "eka", "fajar", "gita", "hana", "indra", "joko",
	"kirana", "lina", "maya", "nanda", "oki", "putri", "rizky", "sari", "taufik", "wulan", "yuki", "zahra"}
var mailDomains = []string{"example.com", "example.org", "example.net", "mail.example.com"}

func seedSubscribers(ctx context.Context, tx pgx.Tx, rng *rand.Rand, now time.Time, days int) (int, error) {
	seen := map[string]bool{}
	var rows [][]any
	for len(rows) < 140 {
		name := firstNames[rng.IntN(len(firstNames))]
		email := fmt.Sprintf("%s%d@%s", name, rng.IntN(999), mailDomains[rng.IntN(len(mailDomains))])
		if seen[email] {
			continue
		}
		seen[email] = true
		// More sign-ups recently, as the site grows.
		ago := time.Duration(math.Pow(rng.Float64(), 1.6) * float64(days) * float64(24*time.Hour))
		rows = append(rows, []any{email, now.Add(-ago)})
	}
	n, err := tx.CopyFrom(ctx, pgx.Identifier{"subscribers"}, []string{"email", "created_at"}, pgx.CopyFromRows(rows))
	return int(n), err
}

// ----- Visitor statistics -----

type weighted struct {
	name   string
	weight float64
}

var sources = []weighted{
	{"Instagram", 30}, {"TikTok", 24}, {"Direct", 16}, {"Google search", 14},
	{"YouTube", 6}, {"Discord", 4}, {"X / Twitter", 3}, {"Reddit", 2}, {"Facebook", 1},
}
var devices = []weighted{{"Phone", 72}, {"Desktop", 23}, {"Tablet", 5}}

func pick(rng *rand.Rand, items []weighted) string {
	var total float64
	for _, it := range items {
		total += it.weight
	}
	r := rng.Float64() * total
	for _, it := range items {
		if r < it.weight {
			return it.name
		}
		r -= it.weight
	}
	return items[len(items)-1].name
}

// Visits cluster in the evening; index = hour of day.
var hourWeights = []float64{2, 1, 1, 1, 1, 1, 2, 3, 4, 4, 4, 5, 6, 5, 4, 4, 5, 6, 8, 10, 11, 10, 7, 4}

func randomHour(rng *rand.Rand) int {
	var total float64
	for _, w := range hourWeights {
		total += w
	}
	r := rng.Float64() * total
	for h, w := range hourWeights {
		if r < w {
			return h
		}
		r -= w
	}
	return 20
}

func seedPageViews(ctx context.Context, tx pgx.Tx, rng *rand.Rand, now time.Time, days int, posts []seededPost) (int, error) {
	if days < 1 {
		return 0, nil
	}
	var rows [][]any
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	for d := days - 1; d >= 0; d-- {
		day := today.AddDate(0, 0, -d)
		// Traffic grows over time, with busier weekends and some noise.
		growth := 1 - float64(d)/float64(days)
		visitors := 25 + growth*110
		if wd := day.Weekday(); wd == time.Saturday || wd == time.Sunday {
			visitors *= 1.35
		}
		visitors *= 0.8 + rng.Float64()*0.4
		if d == 0 {
			visitors *= float64(now.Hour()+1) / 24 // only part of today has happened
		}

		for v := 0; v < int(visitors); v++ {
			hash := randomHash(rng)
			source, device := pick(rng, sources), pick(rng, devices)
			start := day.Add(time.Duration(randomHour(rng))*time.Hour + time.Duration(rng.IntN(3600))*time.Second)
			if start.After(now) {
				start = day.Add(time.Duration(rng.Int64N(int64(now.Sub(day)) + 1)))
			}

			pages := 1 // about half the visitors leave after one page
			if rng.Float64() > 0.5 {
				pages = 2 + rng.IntN(4)
			}
			t := start
			for p := 0; p < pages; p++ {
				path, postID := randomPage(rng, posts, t)
				src := source
				if p > 0 {
					src = "Internal" // clicks within the site
				}
				rows = append(rows, []any{path, postID, hash, src, device, t})
				t = t.Add(time.Duration(20+rng.IntN(240)) * time.Second)
				if t.After(now) {
					break
				}
			}
		}
	}

	// A few people on the site right now, for the "live" counter.
	for i := 0; i < 3+rng.IntN(4); i++ {
		path, postID := randomPage(rng, posts, now)
		rows = append(rows, []any{path, postID, randomHash(rng), pick(rng, sources), pick(rng, devices),
			now.Add(-time.Duration(rng.IntN(240)) * time.Second)})
	}

	n, err := tx.CopyFrom(ctx, pgx.Identifier{"page_views"},
		[]string{"path", "post_id", "visitor_hash", "source", "device", "created_at"}, pgx.CopyFromRows(rows))
	return int(n), err
}

// randomPage picks the home page, the post list, or a post that was already published at time t.
func randomPage(rng *rand.Rand, posts []seededPost, t time.Time) (string, *int64) {
	r := rng.Float64()
	if r < 0.25 {
		return "/", nil
	}
	if r < 0.35 {
		return "/posts", nil
	}
	var total float64
	for _, p := range posts {
		if !p.publishedAt.After(t) {
			total += p.popularity
		}
	}
	if total == 0 {
		return "/", nil
	}
	x := rng.Float64() * total
	for _, p := range posts {
		if p.publishedAt.After(t) {
			continue
		}
		if x < p.popularity {
			id := p.id
			return "/posts/" + p.slug, &id
		}
		x -= p.popularity
	}
	return "/", nil
}

func randomHash(rng *rand.Rand) string {
	b := make([]byte, 8)
	for i := range b {
		b[i] = byte(rng.IntN(256))
	}
	return hex.EncodeToString(b)
}
