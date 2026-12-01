# apps/web

Public demo site for JobRadar. Next.js 16 on Cloudflare Workers (OpenNext adapter).

```
browser ──► Worker (this app) ──Cloudflare Tunnel──► gateway (Go) ──► Temporal / Postgres
              │  GitHub + Google OAuth (arctic), signed session cookie (jose)
              │  Turnstile bot check, D1: one demo run per account
              └  pdf.js reads the CV in the browser; only text is sent
```

The gateway bearer token lives only in the Worker. Browsers never talk to the gateway.

## Routes

| Route | What it does |
|---|---|
| `/` | Landing page |
| `/demo` | Sign in, fill the profile form, upload CV, start a run |
| `/run` | Live progress (SSE) and ranked jobs with drafts |
| `GET /api/auth/{github,google}` | Start OAuth |
| `GET /api/auth/{provider}/callback` | Finish OAuth, set session |
| `POST /api/demo` | Turnstile check, create demo profile, start workflow, record in D1 |
| `GET /api/runs/{id}/events` | Relay the gateway's SSE stream (owner only) |
| `GET /api/results` | Ranked jobs for the caller's run |

## Local

Needs the compose stack running (from the repo root: `docker compose --env-file .env -f deploy/compose/compose.yaml up -d`).

```
npm install
cp .dev.vars.example .dev.vars        # set SESSION_SECRET, GATEWAY_TOKEN and OAuth apps
npm run db:migrate:local
npm run dev                           # http://localhost:3001 (3000 is Grafana)
npm run preview                       # real Worker build on http://localhost:8787
```

OAuth callback URLs: `http://localhost:3001/api/auth/github/callback` and
`http://localhost:3001/api/auth/google/callback` (swap the host for production).
Google is optional: without `GOOGLE_CLIENT_ID` its button and route are off, GitHub alone works.
The Turnstile keys in `.dev.vars.example` are Cloudflare's always-pass test keys.

No OAuth apps yet? With `DEV_LOGIN=1` in `.dev.vars` the sign-in page shows **Local test
sign-in** (`/api/auth/dev`): a fresh test account per click, served only on localhost.
Production never sets `DEV_LOGIN`.

## Deploy your own

You need a Cloudflare account, the backend stack on a machine you control, and a way for the
Worker to reach its gateway over HTTPS. The committed `wrangler.jsonc` values belong to the
upstream project: replace all of them.

1. **Gateway URL.** Expose only port 8080. [`deploy/cloudflare/tunnel.yml`](../../deploy/cloudflare/tunnel.yml)
   publishes it through a Cloudflare Tunnel on a domain in your account; put a Cloudflare
   Access service-token policy on that hostname.
2. **OAuth and bot check.** Create a GitHub OAuth app (Google optional) with the callback
   `<APP_URL>/api/auth/github/callback`, and a Turnstile widget for your Worker's hostname.
3. **Config.** In `wrangler.jsonc` set `APP_URL`, `REPO_URL` and `TURNSTILE_SITE_KEY` in
   `vars`, and the D1 id printed by the first command below.
4. **Deploy.** Set secrets one by one. Do not bulk-upload `.dev.vars`: it holds `DEV_LOGIN`
   and test keys.

```
npx wrangler d1 create jobradar-web
npm run db:migrate
npm run deploy                               # creates the Worker
npx wrangler secret put SESSION_SECRET       # then GATEWAY_URL, GATEWAY_TOKEN,
                                             # GITHUB_CLIENT_ID, GITHUB_CLIENT_SECRET,
                                             # TURNSTILE_SECRET_KEY, CF_ACCESS_CLIENT_ID/SECRET
```

Then check from another network: sign-in lands on `/demo`; a run streams progress; a second
run answers 409; `/api/results` signed out answers 404; `/api/auth/dev` answers 404; with the
backend stopped the site says it is offline. Set `DEMO_DAILY_CAP` on the backend to what your
LLM quota can pay for.
