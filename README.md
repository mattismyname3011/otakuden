# My Otaku Den

The website for My Otaku Den: a blog with posts, a newsletter sign-up, an admin
area and built-in visitor statistics.

**Stack:** public site in Next.js (React + Tailwind CSS, rendered on the server for
SEO) · admin area and JSON API in Go (templ + htmx) · PostgreSQL · Caddy · Docker

```
Browser ─► Caddy ─┬─ /admin, /api, /uploads, /static, /subscribe ─► Go (app)
                  └─ every other page ────────────────────────────► Next.js (web) ─► Go /api
```

**Contents**

1. [Quick start](#1-quick-start)
2. [First-time setup, step by step](#2-first-time-setup-step-by-step)
3. [Everyday commands](#3-everyday-commands)
4. [Sample data](#4-sample-data)
5. [Using the admin area](#5-using-the-admin-area)
6. [Visitor statistics](#6-visitor-statistics)
7. [What's inside the project](#7-whats-inside-the-project)
8. [Changing the code](#8-changing-the-code)
9. [Developing without Docker](#9-developing-without-docker)
10. [Going live](#10-going-live)
11. [Backups and restoring](#11-backups-and-restoring)
12. [Troubleshooting](#12-troubleshooting)
13. [Ideas for next steps](#13-ideas-for-next-steps)

---

## 1. Quick start

If you already have Docker Desktop and know your way around:

```bash
cp .env.example .env          # fill in the values (see section 2)
docker compose up -d --build
```

- Site: **http://localhost:8080**
- Admin: **http://localhost:8080/admin**. Log in with `ADMIN_EMAIL` / `ADMIN_PASSWORD` from `.env`.

---

## 2. First-time setup, step by step

### 2.1 Install Docker

Install [Docker Desktop](https://www.docker.com/products/docker-desktop/) and start it.
That's all you need to run the site. Go, PostgreSQL and the rest are inside the containers.

### 2.2 Create your `.env` file

`.env` holds your passwords and secrets. It is **never** committed to git and should
never be shared. Make a copy of the example:

```bash
cp .env.example .env                 # macOS / Linux / Git Bash
Copy-Item .env.example .env          # Windows PowerShell
```

Then open `.env` and replace every placeholder:

| Setting | What to put there |
|---|---|
| `POSTGRES_PASSWORD` | Database password. **Letters and numbers only** (it goes inside a URL). |
| `SECRET_KEY` | Random text, at least 32 characters. Used to anonymise visitor IDs. |
| `ADMIN_EMAIL` | The email you'll log in to the admin area with. |
| `ADMIN_PASSWORD` | Your admin password, at least 10 characters. |
| `TIMEZONE` | Your timezone for dates and statistics, e.g. `Asia/Jakarta`, `Asia/Makassar`, `Asia/Singapore`. |

Generate the random values with either of these:

```bash
# macOS / Linux / Git Bash
openssl rand -hex 16     # → POSTGRES_PASSWORD
openssl rand -hex 32     # → SECRET_KEY
```

```powershell
# Windows PowerShell
function New-Hex($n) { $b = New-Object byte[] $n; [Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($b); -join ($b | ForEach-Object { $_.ToString('x2') }) }
New-Hex 16     # → POSTGRES_PASSWORD
New-Hex 32     # → SECRET_KEY
```

> **Important:** `POSTGRES_PASSWORD`, `ADMIN_EMAIL` and `ADMIN_PASSWORD` are only used
> **the first time** the database is created. Changing them in `.env` later does
> **not** change the existing database or admin account. To change your login, use
> **Settings** in the admin area. To change the database password, see
> [Troubleshooting](#12-troubleshooting).

### 2.3 Start the site

```bash
docker compose up -d --build
```

The first build takes a few minutes. On start, the app:

1. waits for the database,
2. creates or updates the database tables (the "migrations"),
3. creates your admin account from `ADMIN_EMAIL` / `ADMIN_PASSWORD`, if there isn't one yet.

Check that it's running:

```bash
docker compose ps             # both "app" and "db" should be "Up"
docker compose logs -f app    # look for "My Otaku Den is running"  (Ctrl+C to stop watching)
```

### 2.4 Log in and set up your site

Open **http://localhost:8080/admin**, log in, and go through this checklist:

1. **Settings**: change the home page headline and introduction, the footer text and
   the contact email (it starts as `hello@example.com`).
2. **Social links**: replace the four example links with your real profiles.
3. **Categories**: rename, reorder or add categories to fit your content.
4. **Posts → + New post**: write your first post.

Want to see the site full of content first? Load the [sample data](#4-sample-data).

---

## 3. Everyday commands

Run these in the project folder.

| Command | What it does |
|---|---|
| `docker compose up -d --build` | Start, or rebuild after changing code |
| `docker compose ps` | Show what's running |
| `docker compose logs -f app` | Watch the app's log |
| `docker compose restart app` | Restart the app only |
| `docker compose down` | Stop. Posts, subscribers and images are **kept** |
| `docker compose down -v` | Stop **and delete all data**. Careful! |

If you have `make` installed: `make up`, `make logs`, `make down`, `make seed` and
`make seed-reset` do the same things.

---

## 4. Sample data

For trying out the site on your own computer, you can fill the database with:

- 14 posts across all categories: reviews with scores, one featured, one scheduled and one draft
- 140 newsletter subscribers with made-up `@example.com` addresses
- 90 days of visitor statistics, so the Statistics page has charts

```bash
docker compose exec app /app/seed          # add sample data (or: make seed)
docker compose exec app /app/seed -reset   # delete ALL posts, subscribers and statistics first (or: make seed-reset)
docker compose exec app /app/seed -days 30 # only 30 days of statistics
```

- Without `-reset` it refuses to run if there are already posts, so it can't mix
  with real ones.
- Your admin account, categories, social links and settings are never touched.
- To remove the sample data again, see [Troubleshooting](#12-troubleshooting).

> **Never run the seed on the live site.** `-reset` deletes every post.

---

## 5. Using the admin area

Everything is at **/admin** (login required).

| Page | Address | What you can do |
|---|---|---|
| Overview | `/admin` | Post counts, subscribers, visitors this week, recent posts |
| Posts | `/admin/posts` | Write, edit, schedule and delete posts |
| Statistics | `/admin/stats` | Visitors, page views, top posts, traffic sources, devices |
| Categories | `/admin/categories` | Add, rename, reorder and delete categories |
| Subscribers | `/admin/subscribers` | Everyone who signed up for the newsletter |
| Social links | `/admin/social` | The "Find us everywhere" buttons and the footer links |
| Settings | `/admin/settings` | Site texts, home page cards, and your own login email and password |

### Writing posts

Posts are written in **Markdown**:

| You type | You get |
|---|---|
| `## Heading` | a heading |
| `**bold**` / `*italic*` | **bold** / *italic* |
| `> quote` | a quote block |
| `[link text](https://…)` | a link |
| `![description](https://…)` | an image |
| `- item` or `1. item` | a list |

The preview under the editor updates as you type.

- **Save draft** keeps the post hidden. **Publish** puts it live.
- **Publish date in the future:** the post is scheduled and appears by itself on that date.
- **Cover image:** JPG, PNG, WebP or GIF, up to 8 MB.
- **Web address:** made from the title if you leave it empty, e.g. `/posts/my-first-review`.
- **Score** (0–10) adds a verdict box at the end of a review. Leave it empty for other posts.
- **Feature on home page** puts the post first in "Fresh from the Den".

### Deleting posts

Click **Delete** next to a post on the Posts page or the Overview, or **Delete post**
at the bottom of the editor. You're asked to confirm first. Deleting is permanent: the
post, its cover image and its address are gone, and it disappears from the sitemap.
Its past visits stay in the statistics. To hide a post without losing it, open it and
click **Save draft** instead.

### Categories

- The order here is the order of the filter buttons on the Posts page and in the editor.
  Use ↑ and ↓ to change it.
- Deleting a category **keeps its posts**; they just have no category afterwards.

> The six boxes in "What we post" on the home page are fixed text in
> `frontend/app/page.tsx`. They don't change when you edit categories.

### Social links

- You can type `instagram.com/yourname`; `https://` is added for you.
- With no links at all, the "Find us everywhere" section is hidden and "Follow us"
  buttons go to the newsletter sign-up instead.

### Settings

- **Site texts:** home page headline and introduction, footer text and contact email.
  Leave the contact email empty to hide it. Changes are live immediately.
- **Home page cards:** a picture for each of the two tilted cards next to the headline,
  and the colour of the welcome text. Remove a picture to show the built-in design.
- **Your account:** change your login email and/or password. Your current password is
  always needed. After too many wrong attempts you have to wait 15 minutes.

---

## 6. Visitor statistics

The app counts visits itself, so no Google Analytics is needed.

- Each visitor gets an anonymous **daily** ID: a scrambled mix of IP, browser, date and
  `SECRET_KEY`. **No IP addresses are stored.**
- Bots, and your own visits while logged in, are not counted.
- Each page sends a small "page view" message to `/api/track` from the browser, so
  visitors with JavaScript turned off aren't counted.
- "Live" shows visitors from the last 5 minutes.

**Tip:** add `?ref=` to the links in your bios so you can see which platform sends
visitors, e.g. `https://myotakuden.com/?ref=tiktok` or `?ref=instagram`.

---

## 7. What's inside the project

```
cmd/
  server/main.go          starts everything: database, migrations, web server
  seed/main.go            the sample-data tool (section 4)
internal/
  config/                 reads settings from .env
  db/
    migrations/           database tables, run automatically at startup
    queries/              the SQL queries: edit these…
    *.go                  …and sqlc turns them into Go code here (don't edit by hand)
  views/                  the admin pages (.templ files), turned into *_templ.go
  web/                    handlers: what happens when someone opens a page
    api.go                JSON API for the public site, newsletter sign-up
    admin.go              dashboard, write/edit/delete posts, subscribers
    site.go               categories, social links, settings
    auth.go               admin login
    stats.go              visitor tracking + statistics page
web/
  styles/input.css        admin colours and fonts
  static/                 built admin CSS, htmx, logo and icons (used by both sites)
frontend/                 the public site (Next.js, React, Tailwind)
  app/                    one folder per page: page.tsx is the page
    layout.tsx            header, footer and SEO defaults for every page
    page.tsx              home
    posts/page.tsx        all posts, with filters and search
    posts/[slug]/page.tsx one post
    sitemap.ts, robots.ts for search engines
    globals.css           colours, fonts and post text styling
  components/             pieces used on several pages
  lib/api.ts              reads data from the Go API
  Dockerfile              how the web image is built
.env.example              template for your .env
Dockerfile                how the Go app image is built
docker-compose.yml        Caddy + web + app + database
docker-compose.prod.yml   HTTPS on ports 80/443 for the live server
Caddyfile                 which requests go to Go and which to Next.js
Makefile                  shortcuts (make up, make seed, …)
```

### Public pages

| Address | Page |
|---|---|
| `/` | Home |
| `/posts` | All posts, with category filters and search |
| `/posts/your-post` | One post |
| `/sitemap.xml`, `/robots.txt` | For search engines |

Every public page has its own title, description, canonical address and social
preview tags (the picture and title shown when a link is shared). Post pages also
include structured data, so Google can show the date and image in search results.

---

## 8. Changing the code

After any code change, rebuild with `docker compose up -d --build`. The Docker build
turns `.templ` files into Go, builds the CSS and builds the Next.js site by itself.

### What to edit

| To change… | Edit |
|---|---|
| Home page texts other than headline/intro (e.g. "What we post") | `frontend/app/page.tsx` |
| Public header and footer | `frontend/components/SiteHeader.tsx`, `SiteFooter.tsx` |
| Home page cards | `frontend/components/HeroCards.tsx` |
| Admin sidebar | `internal/views/admin_layout.templ` |
| Logo and favicon | Replace the files in `web/static/` (`logo-mark.png` in the header, `logo.png` for link previews, `favicon-32.png`, `icon-192.png`, `icon-512.png`, `apple-touch-icon.png`) and `frontend/public/favicon.ico`. Keep the same names and sizes |
| Colours and fonts | `frontend/app/globals.css` (public site) and `web/styles/input.css` (admin), the `@theme` block in each |
| Database queries | `internal/db/queries/*.sql`, then run sqlc (below) |

### Generated code

Two kinds of files are generated. Don't edit them by hand:

- `internal/views/*_templ.go` comes from the `.templ` files: `go tool templ generate`
- `internal/db/*.sql.go` and `models.go` come from the `.sql` files: `sqlc generate`

The Docker build runs templ for you, but **not sqlc**. After editing `.sql` queries or
migrations, run sqlc yourself and commit the result. The easiest way, which also works
on Windows, is with Docker:

```bash
docker run --rm -v "$(pwd):/src" -w /src sqlc/sqlc:1.31.1 generate
```

(In Git Bash on Windows, put `MSYS_NO_PATHCONV=1` in front and use `$(pwd -W)`.
In PowerShell, use `${PWD}` instead of `$(pwd)`.)

### Changing the database (migrations)

Never edit a migration that has already run. Add a new file with the next number
instead, e.g. `internal/db/migrations/00003_add_tags.sql`:

```sql
-- +goose Up
ALTER TABLE posts ADD COLUMN tags TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE posts DROP COLUMN tags;
```

It runs automatically the next time the app starts. Then run sqlc (above) so the Go
code knows about the change.

---

## 9. Developing without Docker

This is faster for lots of small changes. You need:

- [Go 1.26+](https://go.dev/dl/)
- [Node.js 24+](https://nodejs.org/) for the public site
- the [Tailwind standalone tool](https://github.com/tailwindlabs/tailwindcss/releases), saved as `tailwindcss` on your PATH
- PostgreSQL: either your own, or the `db` container with its port opened

To use the `db` container, add a port to the `db` service in `docker-compose.yml`
(`127.0.0.1` keeps it reachable from your computer only):

```yaml
  db:
    ports:
      - "127.0.0.1:5432:5432"
```

Then in `.env`, uncomment and fill in the last two lines, using your real
`POSTGRES_PASSWORD`:

```
DATABASE_URL=postgres://otakuden:YOUR_POSTGRES_PASSWORD@localhost:5432/otakuden?sslmode=disable
UPLOAD_DIR=./uploads
```

Run it, in two terminals:

```bash
docker compose up -d db
make run        # Go: generates code, builds CSS, starts on http://localhost:8080 (admin at /admin)
make web        # Next.js: the public site on http://localhost:3000, reloads as you edit
```

Open the public site at http://localhost:3000. It reads its data from Go on port 8080
(change with `API_URL`).

Without `make` (e.g. Windows):

```bash
go tool templ generate
tailwindcss -i web/styles/input.css -o web/static/css/app.css --minify
go run ./cmd/server     # needs the .env values set as environment variables
```

> Stop the Docker site first (`docker compose stop caddy app web`), because Caddy also
> uses port 8080.

---

## 10. Going live

1. Rent a small Linux server (VPS) and install Docker on it.
2. Point your domain's DNS **A record** (for both `myotakuden.com` and `www`) at the
   server's IP address.
3. Copy the project to the server (without your local `.env`).
4. On the server, create a **new** `.env` with **new** passwords and secrets (section 2.2),
   plus your domain:

   ```
   SITE_ADDRESS=myotakuden.com, www.myotakuden.com
   SITE_URL=https://myotakuden.com
   ```

   `SITE_ADDRESS` is what Caddy answers to; `SITE_URL` is the address used in SEO
   tags and the sitemap.
5. Submit `https://myotakuden.com/sitemap.xml` in Google Search Console.
6. Start everything:

   ```bash
   docker compose -f docker-compose.yml -f docker-compose.prod.yml up -d --build
   ```

Caddy gets a free HTTPS certificate automatically. The production file also:

- turns on secure cookies (`SECURE_COOKIES`),
- moves Caddy from port 8080 to ports 80 and 443.

It needs Docker Compose 2.24 or newer. Only ports 80 and 443 (and SSH) need to be open
in the server's firewall.

**Before you announce the site:**

- [ ] Logged in and changed Settings, Social links and Categories
- [ ] Did **not** run the seed. If you did, run `/app/seed -reset`, then delete the
      posts, or start over with an empty database
- [ ] Set up backups (section 11)

**Updating the live site** after code changes: copy the new code to the server and run
the same `up -d --build` command. Your data is kept.

---

## 11. Backups and restoring

Your data lives in two Docker volumes: `pgdata` (the database) and `uploads` (cover
images). Back up both regularly, and keep copies somewhere other than the server.

**Database backup:**

```bash
docker compose exec -T db pg_dump -U otakuden otakuden > backup-$(date +%F).sql
```

**Restore a backup** into an empty database. This **replaces** what's there:

```bash
docker compose down -v                  # deletes all current data!
docker compose up -d db
docker compose exec -T db psql -U otakuden -d otakuden < backup-2026-12-13.sql
docker compose up -d --build
```

**Cover images backup:**

```bash
docker compose cp app:/app/uploads ./uploads-backup
```

---

## 12. Troubleshooting

**The site doesn't open at localhost:8080**
Run `docker compose ps` and `docker compose logs app web caddy`. If port 8080 is already
used by another program, change `"8080:80"` under `caddy` in `docker-compose.yml` to e.g.
`"8081:80"`, set `SITE_URL=http://localhost:8081` in `.env`, and open http://localhost:8081.

**"POSTGRES_PASSWORD" / "SECRET_KEY must be at least 32 characters" errors**
A value in `.env` is missing or too short. Fix it and run `docker compose up -d`.

**The app keeps logging "waiting for the database…" or "password authentication failed"**
The password in `.env` doesn't match the database. This happens when `POSTGRES_PASSWORD`
was changed after the database was first created. Set it in the database too:

```bash
docker compose exec db psql -U otakuden -d otakuden -c "ALTER USER otakuden PASSWORD 'the-new-password-from-env'"
docker compose up -d
```

**Forgot the admin password**
Delete the admin account. The app creates a new one from `ADMIN_EMAIL` /
`ADMIN_PASSWORD` in `.env` on the next start:

```bash
docker compose exec db psql -U otakuden -d otakuden -c "DELETE FROM admins; TRUNCATE sessions;"
docker compose restart app
```

**"Too many attempts" on the login page**
Wait 15 minutes, or restart the app (`docker compose restart app`).

**Git Bash on Windows: `exec: "C:/Program Files/Git/app/seed": no such file`**
Git Bash rewrites paths that start with `/`. Put `MSYS_NO_PATHCONV=1` in front of the
command, or use PowerShell:

```bash
MSYS_NO_PATHCONV=1 docker compose exec app /app/seed
```

**A code change doesn't show up**
Rebuild: `docker compose up -d --build`. If you changed `.sql` files, run sqlc first
(section 8). If styles look old, press Ctrl+F5 to skip the browser's cache.

**Remove the sample data but keep everything else**

```bash
docker compose exec db psql -U otakuden -d otakuden -c "TRUNCATE page_views, posts, subscribers RESTART IDENTITY"
```

This also deletes real posts, subscribers and statistics, if you have any.

**Start completely fresh**
`docker compose down -v`, then `docker compose up -d --build`. This deletes all posts,
subscribers, images and settings.

---

## 13. Ideas for next steps

- **Send the newsletter:** subscribers are saved, but emails aren't sent yet. Connect
  a service like Brevo, MailerLite or Resend, or export the list from the database.
- **Editor extras:** tags, a formatting toolbar, and a drag-and-drop cover image.
- **Image storage:** covers are saved in a Docker volume on the server. For a bigger
  site, move them to Cloudflare R2.
- **Countries in statistics:** needs a GeoIP database (e.g. MaxMind GeoLite2).
- **About and Contact pages:** add `frontend/app/about/page.tsx`, using
  `frontend/app/not-found.tsx` as a simple starting point.
