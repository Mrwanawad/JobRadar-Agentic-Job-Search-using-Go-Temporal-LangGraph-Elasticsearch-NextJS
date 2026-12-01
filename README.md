# JobRadar

[![ci](https://github.com/Mrwanawad/JobRadar-Agentic-Job-Search-using-Go-Temporal-LangGraph-Elasticsearch-NextJS/actions/workflows/ci.yml/badge.svg)](https://github.com/Mrwanawad/JobRadar-Agentic-Job-Search-using-Go-Temporal-LangGraph-Elasticsearch-NextJS/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-1.26-00ADD8)
![Python](https://img.shields.io/badge/Python-3.12-3776AB)
![Temporal](https://img.shields.io/badge/Temporal-workflows-000000)
![LangGraph](https://img.shields.io/badge/LangGraph-agents-1C3C3C)
![Elasticsearch](https://img.shields.io/badge/Elasticsearch-hybrid%20search-005571)
![Next.js](https://img.shields.io/badge/Next.js-16-000000)
![License](https://img.shields.io/badge/license-MIT-green)

Agentic job search platform. JobRadar pulls thousands of live postings from ~60 job boards,
ranks them against a CV with hybrid search, has an LLM agent explain every fit, and drafts
applications that a human approves before anything is sent.

<p align="center"><img src="docs/demo/apply.gif" width="100%" alt="Claude Code runs /jobradar:apply over five jobs: submits two careers forms on two different ATSs after the user approves, skips one already applied to and one that needs 8+ years, and hands a CAPTCHA back to the user; every result is logged" /></p>

<details open><summary><b>Inside the agent</b>: one job traced through fetch, rules, hybrid search, the screening agent and the writer/critic loop</summary>

<p align="center"><img src="docs/demo/pipeline.gif" width="100%" alt="RadarWorkflow stages: 11,482 postings fetched from 56 sources; free rules keep 190; BM25 and local embeddings fused with RRF rank Brightline first; the screening agent's invalid JSON is repaired and calibrated to 9.2; the critic flags an invented claim, the writer deletes it and the draft passes at 8.6; the user approves; results show submitted, emailed, skipped and handed-back jobs" /></p>

</details>

- **Durable pipeline.** Every run is a Temporal workflow: retries, timeouts, live progress
  queries and approval signals come from the workflow engine, not hand-written glue.
- **Polyglot workers.** Go handles I/O-heavy ingestion (9 board parsers, bounded fan-out);
  Python runs the agents and search. One protobuf contract (`proto/`) types both sides.
- **Agents that check themselves.** A LangGraph screening graph repairs invalid JSON; a
  writer/critic graph rejects drafts that invent facts not in the CV.
- **Hybrid matching.** BM25 + local embeddings in Elasticsearch, fused with Reciprocal Rank
  Fusion. Embeddings run on CPU, so a CV is never sent to an embedding API.
- **Built for a free tier.** LLM calls go through a multi-key, multi-provider fallback chain;
  quota exhaustion stops scoring cleanly instead of failing the run.
- **Observable.** OpenTelemetry traces from gateway to LLM call, in Grafana (LGTM) and,
  for agent spans, Langfuse.

## Use it as your own job applier agent

No Docker needed: Python, SQLite, a free LLM key and Claude Code.

```bash
git clone https://github.com/Mrwanawad/JobRadar-Agentic-Job-Search-using-Go-Temporal-LangGraph-Elasticsearch-NextJS.git jobradar
cd jobradar && uv sync
uv run jobradar init --cv path/to/cv.pdf   # profile from your CV + a few questions
uv run jobradar run                        # find, score, draft
```

Then in Claude Code, from the repo folder:

```text
/plugin install jobradar --marketplace Mrwanawad/JobRadar-Agentic-Job-Search-using-Go-Temporal-LangGraph-Elasticsearch-NextJS
/jobradar:apply
```

The plugin fills careers-page forms (Workable, Greenhouse, Lever, Ashby, SmartRecruiters...)
in Chrome with your profile and CV, never applies twice, stops on CAPTCHAs and logins, and
submits only on your yes. A guard hook outside the model blocks uploads other than your CV,
local or `file:` URLs, network and cookie access from page JavaScript, and secrets typed into
forms ([threat model](docs/THREAT_MODEL.md)). Full guide: [docs/GETTING_STARTED.md](docs/GETTING_STARTED.md).

## Security

Job postings are text written by strangers, and this agent holds your CV, can email it and can
fill forms in your browser. Code outside the model decides what may happen:

| Layer | What it does |
|---|---|
| Sanitiser | Hidden HTML and invisible characters never reach a prompt |
| Detector | Postings that talk to an AI (English, Arabic, Egyptian Arabic, Franco-Arabic) are quarantined before any model call |
| Quarantined extraction (opt-in) | The deciding model reads typed facts, not the posting |
| Recipient and output policy | Mail goes automatically only to the company's own domain; drafts cannot carry unknown links or your private answers |
| Applier hook | Blocks uploads other than your CV, local URLs, network access from page scripts and typed secrets |

Measured on prompt-injection cases planted in real postings, against a scripted model that
obeys everything it sees (lower is better):

| Attack succeeds | No defences | Default | With extraction |
|---|---|---|---|
| Draft carries attacker text | 75% | 0% | 0% |
| CV goes to the attacker | 40% | 0% | 0% |
| Score inflated, known wording | 73% | 0% | 0% |
| Score inflated, reworded attacks | 78% | **32%** | 0% |

Reworded instructions still beat the detector, and the browser applier has not had a live
red-team run. Method, intervals and gaps: [EVALS.md](docs/EVALS.md),
[threat model](docs/THREAT_MODEL.md).

### Every stage, in motion

**1. Set up once.** `init` builds your profile from your CV; `doctor` checks keys, CV and limits.

<p align="center"><img src="docs/demo/setup.gif" width="100%" alt="Terminal: jobradar init asks a few questions with defaults read from the CV and writes profile.yaml; jobradar doctor shows OK checks and warns that sending is in dry run for a week" /></p>

**2. Find and rank.** ~60 boards fetched, rule-filtered for free, the rest LLM-scored with reasons;
drafts written for the best fits.

<p align="center"><img src="docs/demo/find.gif" width="100%" alt="Terminal: jobradar run fetches 11,482 postings, filters to 190 candidates, scores them, drafts applications; jobradar top shows the shortlist with reasons and red flags; jobradar outbox lists drafts for forms and emails" /></p>

**3. Apply in batches** (top of this page): duplicate check, honest knockout answers, your approval,
CAPTCHAs handed back.

**4. On a schedule.** A dry-run week first, then a daily run that sends at most your cap.

<p align="center"><img src="docs/demo/schedule.gif" width="100%" alt="Terminal: sendable is blocked during the dry run; install_schedule.ps1 registers a 09:00 daily task, cron does the same on macOS/Linux; the next morning's log shows fetch, score, draft, shortlist export and three emails sent within the daily cap" /></p>

**5. Track replies and interviews.** Tell Claude what the recruiter said; the dashboard shows
every process, method, source and application.

<p align="center"><img src="docs/demo/track.gif" width="100%" alt="Claude Code records a recruiter reply as an interview stage with the next step; the local dashboard shows KPIs, interviews with next steps, applications by method and source, and every application" /></p>

The demos use a made-up candidate and companies; regenerate them with the scripts in
[docs/demo/](docs/demo/).

## Architecture

```mermaid
flowchart LR
    B[Browser] --> W["Next.js on Cloudflare Workers<br/>OAuth · Turnstile · D1 quota"]
    W -- "Cloudflare Tunnel<br/>bearer token" --> G["Gateway (Go)"]
    G --> T[(Temporal)]
    G --> P[(Postgres)]
    T -- jobradar-ingest --> GW["Go worker<br/>fetch · bookkeeping"]
    T -- jobradar-agent --> PW["Python agent worker<br/>prefilter · index · match · score · draft"]
    GW --> P
    GW --> JB[(~60 job boards)]
    PW --> P
    PW --> ES[(Elasticsearch)]
    PW --> LLM["LLM chain<br/>Gemini → OpenRouter → …"]
    GW & PW & G -. OTLP .-> O["OTel Collector → Grafana LGTM / Langfuse"]
```

One run, end to end:

```mermaid
sequenceDiagram
    participant V as Visitor
    participant W as Web (Worker)
    participant G as Gateway
    participant R as RadarWorkflow
    V->>W: sign in, form + CV text
    W->>G: POST /v1/profiles (demo), POST /v1/runs
    G->>R: start (id = radar-demo-…, reject duplicates)
    R->>R: fetch every source in parallel (Go)
    R->>R: prefilter → index → hybrid match (Python)
    R->>R: LLM score top matches, 3 at a time
    R->>R: draft best fits (writer ↔ critic)
    W-->>V: SSE progress (gateway queries the workflow)
    V->>W: results
```

Details: [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) · [docs/WORKFLOWS.md](docs/WORKFLOWS.md)

## Repository

| Path | What |
|---|---|
| `orchestrator/` | Go: Temporal workflows, ingestion worker, HTTP gateway, migrations, schedules |
| `jobradar/agent/` | Python agent worker: LangGraph graphs, Elasticsearch search, Temporal activities |
| `jobradar/` | Lite mode CLI (init, fetch, score, draft, send, track) on SQLite |
| `plugin/` | Claude Code plugin: `apply`, `send-outreach`, `track` skills, guard hook (`hooks/hooks.json`) |
| `jobradar/mcp_server.py` | MCP server: run, search and approve from Claude or any MCP client |
| `proto/` | Protobuf contract shared by Go and Python (`buf generate`) |
| `apps/web/` | Next.js 16 demo site for Cloudflare Workers ([README](apps/web/README.md)) |
| `deploy/` | Docker Compose stack, Dockerfiles, Cloudflare Tunnel config |
| `evals/` | Labeled postings + persona, prefilter and LLM screening evals, prompt-injection attack corpus and security eval |
| `docs/` | Architecture, workflows, runbook, security, decision records |

## Platform quickstart (Docker)

Needs Docker with ~6 GB RAM free, ~10 GB of disk for images and at least one free LLM key (Gemini or OpenRouter).

```bash
cp .env.example .env     # fill GEMINI_API_KEY_1 and/or OPENROUTER_API_KEY, and GATEWAY_TOKEN
docker compose --env-file .env -f deploy/compose/compose.yaml up -d --build
curl localhost:8080/healthz               # ok
```

All ports are bound to `127.0.0.1`. `GATEWAY_TOKEN` has no default: generate one with
`uv run python -c "import secrets; print(secrets.token_hex(24))"`.

| Service | URL |
|---|---|
| Gateway API | http://localhost:8080 |
| Temporal UI | http://localhost:8233 |
| Grafana (traces, metrics, logs) | http://localhost:3000 |
| Elasticsearch | http://localhost:9200 |

Start a demo run against the API directly:

```bash
H="Authorization: Bearer $(grep '^GATEWAY_TOKEN=' .env | cut -d= -f2)"
curl -s -H "$H" localhost:8080/v1/profiles -d '{
  "kind": "demo", "owner": "local:me",
  "profile": {"base": "Cairo, Egypt", "target_titles": ["AI Engineer"], "skills": ["python", "llm"]},
  "cv_text": "<paste 200+ characters of CV text>"}'
# -> {"id": "demo-…"}
curl -s -H "$H" localhost:8080/v1/runs -d '{"profile_id": "demo-…"}'
curl -N -H "$H" localhost:8080/v1/runs/radar-demo-…/events      # live progress (SSE)
curl -s -H "$H" localhost:8080/v1/profiles/demo-…/results       # ranked jobs + drafts
```

Then the web app: see [apps/web/README.md](apps/web/README.md).

## MCP server

Drive JobRadar from Claude Code, Claude Desktop or any MCP client. The server is a thin
client over the gateway API, so it gets the gateway's checks too (demo drafts can never be
approved, duplicate runs return 409).

| Tool | What it does |
|---|---|
| `start_run(profile_id)` | Start a radar run, returns `workflow_id` |
| `get_run(workflow_id)` | Status and live progress |
| `get_summary(profile_id)` | Pipeline counts and recent runs |
| `search_jobs(profile_id, query, min_score, limit)` | Scored jobs with reasons and red flags |
| `get_outbox(profile_id, status)` | Drafted applications with full text |
| `approve_draft(profile_id, outbox_id, approve, workflow_id, edited_body)` | Approve or reject a draft (signals the open run) |

```bash
claude mcp add jobradar -e GATEWAY_TOKEN=<the token in .env> -- \
  uv run --directory /path/to/repo --extra mcp jobradar-mcp
```

Read-only tools carry `readOnlyHint`; the server instructions tell the model to get the
user's explicit yes before approving a draft.

## Tests

```bash
uv sync --extra platform --extra mcp           # without these the platform tests are skipped
uv run pytest                                  # Python: parsers, prefilter, graphs, activities, security eval
uv run python -m evals.security                # prompt-injection attack success rates (worst-case model)
(cd orchestrator && go test -race ./...)       # Go: parsers (parity with Python), workflow tests on the Temporal test env
(cd apps/web && npm run lint && npm run typecheck)
```

CI runs all of these (including the prefilter quality gate on the labeled eval set) plus `buf lint`, a full Cloudflare Worker build and a gitleaks scan of
the whole git history.

## Docs

- [Getting started](docs/GETTING_STARTED.md): run it as your own job applier agent
- [Architecture](docs/ARCHITECTURE.md): components, data model, why each piece exists
- [Workflows](docs/WORKFLOWS.md): RadarWorkflow, approvals, purge, schedules, limits
- [Runbook](docs/RUNBOOK.md): run, debug and recover the stack
- [Evals](docs/EVALS.md): labeled postings, prefilter CI gate, LLM screening eval, prompt-injection security eval (EN + Arabic)
- [Security](docs/SECURITY.md): trust boundaries, secrets, data retention
- [Threat model](docs/THREAT_MODEL.md): the agent's lethal trifecta, attacks A1-A10, OWASP / ATLAS mapping
- [Decision records](docs/adr/): Temporal, Go + Python split, client-side RRF, Workers + Tunnel, quarantined extraction
- [Sources](docs/ENDPOINTS.md): verified job-board endpoints and LLM free-tier limits
- [Changelog](CHANGELOG.md)

## Lite mode (CLI)

The single-machine pipeline runs without Docker: `jobradar init`, `doctor`, `run`, `top`,
`outbox`, `log`, `check`, `process`, `dashboard`, with daily caps and a dry-run week before
anything is sent. See [docs/GETTING_STARTED.md](docs/GETTING_STARTED.md) and
`uv run jobradar --help`.

## Status

Lite mode and the Claude Code plugin run on your own machine. The platform (backend + web app)
runs on Docker Compose and can be deployed on your own Cloudflare account
([apps/web/README.md](apps/web/README.md)); this project does not host a public demo.

## Contributing

Issues and pull requests are welcome: see [CONTRIBUTING.md](CONTRIBUTING.md).

## License

MIT
