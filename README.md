# My-Portfolio
My personal Blog/Portfolio for anyone to view :D

## Running locally

```bash
make run
```

The site runs at http://localhost:8080. View counts are saved in `data/site.db`.

## Deploying for free (Render + Turso)

Render's free tier wipes local files whenever the app restarts or wakes from
sleep, so view counts are kept in a free [Turso](https://turso.tech) database
instead. Everything else is rebuilt from `content/` on every start.

### 1. Create the Turso database

1. Sign up at https://turso.tech and install the CLI (`curl -sSfL https://get.tur.so/install.sh | bash`), then run `turso auth login`.
2. Create a database: `turso db create my-zi-space`
3. Get its URL: `turso db show my-zi-space --url` (looks like `libsql://my-zi-space-<you>.turso.io`)
4. Create a token: `turso db tokens create my-zi-space`

Keep the token secret: never commit it.

### 2. Deploy on Render

1. Push this repo to GitHub.
2. In the Render dashboard choose **New > Blueprint** and pick the repo. Render reads `render.yaml` and builds the `Dockerfile` on the free plan.
3. When asked, fill in:
   - `SITE_URL`: your site's address, e.g. `https://my-zi-space.onrender.com` (no trailing slash)
   - `TURSO_DATABASE_URL`: the URL from step 1.3
   - `TURSO_AUTH_TOKEN`: the token from step 1.4
4. After the deploy, the log should say `view counts are stored in Turso`.

Every push to GitHub redeploys the site. Free apps sleep when idle, so the
first visit after a while takes a few seconds.

### Existing view counts

To copy the counts you have locally into Turso, run
`sqlite3 data/site.db .dump page_views` and paste the `INSERT` lines into `turso db shell my-zi-space`.
