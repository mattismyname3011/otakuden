# Putting My Otaku Den online

This guide takes you from "it works on my computer" to a live site with HTTPS.
**On the server it is one command**: `deploy/setup.sh` installs everything, writes
your settings file and starts the site.

**Total time:** about 20 minutes, most of it waiting.

---

## What you need

| | |
|---|---|
| **A VPS** | Ubuntu 24.04 or 22.04 (Debian 12 works too). **2 GB RAM** recommended; 1 GB works because the script adds swap, but the build is slower. 20 GB disk. Any provider: DigitalOcean, Vultr, Hetzner, Contabo, IDCloudHost, Biznet Gio… |
| **A domain** | e.g. `myotakuden.com`, with access to its DNS settings |
| **SSH access** | the server's IP address and root password (or SSH key), from your provider's email or panel |

---

## Step 1 — Point your domain at the server

Do this first: DNS can take a few minutes (sometimes an hour) to update, and HTTPS
only works once it has.

In your domain provider's DNS settings, add two **A records** with your server's IP:

| Type | Name | Value |
|---|---|---|
| A | `@` | `YOUR_SERVER_IP` |
| A | `www` | `YOUR_SERVER_IP` |

If there are already A records for `@` or `www` (e.g. a "parking" page), change them
instead of adding new ones.

---

## Step 2 — Send the code to the server

Run these on **your computer**, in the project folder (Git Bash or PowerShell).
Make sure everything you want online is committed first (`git status` shows nothing).

```bash
git archive -o otakuden.tar.gz HEAD
scp otakuden.tar.gz root@YOUR_SERVER_IP:
```

This packs exactly what's in git: **not** your `.env`, uploaded images or the
database. The server gets its own.

> **Prefer GitHub?** Push the repository to a private GitHub repo, then on the server
> run `git clone https://github.com/YOU/otakuden.git ~/otakuden` instead of the
> `tar` command in step 3. GitHub asks for your username and a
> [personal access token](https://github.com/settings/tokens) as the password.
> Updates then come with `git pull` (see "Updating the site").

---

## Step 3 — Run the setup on the server

Log in to the server from your computer:

```bash
ssh root@YOUR_SERVER_IP
```

Then, **on the server**:

```bash
mkdir -p ~/otakuden && tar -xzf otakuden.tar.gz -C ~/otakuden && cd ~/otakuden
sudo bash deploy/setup.sh
```

The script asks five questions:

| Question | Example | Notes |
|---|---|---|
| Your domain | `myotakuden.com` | without `https://` or `www` |
| Also use www? | `y` | `www.myotakuden.com` works too |
| Admin login email | `you@gmail.com` | for logging in to `/admin` |
| Admin password | *(press Enter)* | Enter generates a strong one and shows it once. **Save it.** |
| Timezone | `Asia/Jakarta` | for post dates and statistics |

Then it does everything else by itself:

1. installs Docker,
2. adds swap memory if the server is small,
3. opens ports 80 and 443 if the `ufw` firewall is on,
4. writes `.env` with random database password and secret key,
5. checks that your domain points to the server,
6. builds and starts the database, Go backend, Next.js site and Caddy (HTTPS).

The first build takes **3–10 minutes**. At the end you see:

```
Done! Your site is live:
  Site:  https://myotakuden.com
  Admin: https://myotakuden.com/admin
```

---

## Step 4 — Set up the site

Open `https://myotakuden.com/admin`, log in, and go through:

- [ ] **Settings → Site texts:** headline, introduction, footer, contact email
- [ ] **Settings → Home page cards:** upload your two card pictures and pick the text colour
- [ ] **Social links:** your real Instagram, TikTok, YouTube, Discord… (the defaults are placeholders)
- [ ] **Categories:** rename or add to match what you post
- [ ] **Posts:** write and publish your first post
- [ ] **Google:** add your site to [Google Search Console](https://search.google.com/search-console)
      and submit `https://myotakuden.com/sitemap.xml`

> Don't run the sample-data tool (`/app/seed`) on the live server: it adds fake posts.

---

## Everyday commands

Run these on the server, inside `~/otakuden`:

| To… | Run |
|---|---|
| **Update the site** after code changes | see below |
| **Back up** database + images | `sudo bash deploy/backup.sh` |
| See if everything is running | `docker compose ps` |
| Watch the logs | `docker compose logs -f app web caddy` |
| Restart everything | `docker compose -f docker-compose.yml -f docker-compose.prod.yml restart` |

### Updating the site

Commit your changes on your computer, then:

```bash
# on your computer
git archive -o otakuden.tar.gz HEAD
scp otakuden.tar.gz root@YOUR_SERVER_IP:

# on the server
tar -xzf ~/otakuden.tar.gz -C ~/otakuden && sudo bash ~/otakuden/deploy/update.sh
```

(With GitHub: push from your computer, then just run `sudo bash ~/otakuden/deploy/update.sh`
on the server; it pulls the new code by itself.)

Your posts, images, settings and `.env` are kept.

### Backups

`deploy/backup.sh` saves the database and all uploaded images to
`~/otakuden/backups/<date>/` and keeps the last 14. A backup on the same server doesn't
help if the server dies, so copy them to your computer now and then:

```bash
# on your computer
scp -r root@YOUR_SERVER_IP:~/otakuden/backups ./otakuden-backups
```

**Automatic daily backup** at 3 a.m. (run once on the server):

```bash
(crontab -l 2>/dev/null; echo "0 3 * * * cd /root/otakuden && bash deploy/backup.sh >> backups.log 2>&1") | crontab -
```

**Restoring** a backup: see README section 11.

---

## The `.env` file

`setup.sh` writes it for you. If you'd rather fill it in by hand, copy the template and
edit it **before** running the script (the script keeps an existing `.env`):

```bash
cp deploy/env.production.example .env
nano .env
```

| Setting | What it is |
|---|---|
| `POSTGRES_PASSWORD` | database password; letters and numbers only (`openssl rand -hex 16`) |
| `SECRET_KEY` | 32+ random characters (`openssl rand -hex 32`) |
| `ADMIN_EMAIL`, `ADMIN_PASSWORD` | your admin login, created on the first start only |
| `TIMEZONE` | e.g. `Asia/Jakarta`, `Asia/Makassar`, `Asia/Singapore` |
| `SITE_ADDRESS` | the domain(s) Caddy serves, e.g. `"myotakuden.com, www.myotakuden.com"` |
| `SITE_URL` | your main address, e.g. `https://myotakuden.com` |

> **Don't change `POSTGRES_PASSWORD` after the first start**: the database keeps the
> old one. And changing `ADMIN_PASSWORD` later does nothing; change it under
> Admin → Settings → Your account.

---

## Moving your local posts to the server (optional)

The server starts empty. To copy what you made locally instead:

Run the "your computer" part in **Git Bash** (PowerShell's `>` would save the file in
the wrong text encoding).

```bash
# on your computer, in the project folder
docker compose exec -T db pg_dump -U otakuden otakuden > local.sql
docker compose cp app:/app/uploads ./uploads-local
scp -r local.sql uploads-local root@YOUR_SERVER_IP:~/

# on the server, in ~/otakuden (replaces everything on the server!)
C="docker compose -f docker-compose.yml -f docker-compose.prod.yml"
$C stop app web
$C exec -T db psql -U otakuden -d otakuden -c "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"
$C exec -T db psql -U otakuden -d otakuden < ~/local.sql
docker run --rm -v otakuden_uploads:/u -v ~/uploads-local:/src alpine \
  sh -c "cp -a /src/. /u/ && chown -R 65532:65532 /u"
$C start app web
```

Your local admin account comes along too, so log in with your **local** email and password.

---

## Troubleshooting

| Problem | Fix |
|---|---|
| Browser says "not secure" or the site doesn't open | DNS isn't pointing at the server yet. Check with `ping myotakuden.com`: it must show your server's IP. Then `docker compose restart caddy`. Watch `docker compose logs caddy`. |
| Build stops with "killed" or "out of memory" | Run `free -h`. If there's no swap, run the setup script again (it adds swap), or pick a 2 GB server. |
| `ssh` says "Permission denied" | Use the root password from your provider, or reset it in their control panel. |
| "Compose is too old" | `curl -fsSL https://get.docker.com \| sh`, then run the setup again. |
| Forgot the admin password | README section 12, "Forgot the admin password". |
| Port 80/443 blocked | Open them in your provider's firewall (control panel), not only on the server. |
| A code change doesn't show up | Did you commit before `git archive`? Only committed files are sent. |
