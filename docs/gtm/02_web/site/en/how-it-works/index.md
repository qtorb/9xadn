Canonical: https://9xadn.com/en/how-it-works/
Updated: 2026-12-23

# How an organism works inside

At the centre is a small, predictable core that makes the decisions. Around it, everything that touches the world: the sources, the memory, the backup and, if it ever arrives, AI. Every outer piece can be swapped or switched off without the organism losing who it is. Today the engine is tested on Wikidata, its test bench. Since 21 Dec, the first organism has been reading real GitHub projects, read-only.

Hexagonal architecture (ports and adapters). The core doesn’t know where data comes from or where it’s stored: it only receives observations and returns decisions.

## A day in the life of an organism, in seven steps

Once a day the organism wakes up, checks where it was and chooses what to focus on in the GitHub repositories you gave it. Nobody tells it where to look. Whatever it finds, or doesn’t, is written down.

- 1 — cycle a day, at a fixed time — If the server was down, the cycle runs when it comes back and is marked as recovered.

- 40 — requests per cycle, at most — A small, fixed budget: it respects GitHub and forces the organism to choose where to look.

- 0 — decisions made by an AI — Where it looks and what it proposes is decided by the core with written rules. Today the organism runs without any AI model.

- It wakes up — A system timer starts it. Only the outer layer reads the clock; the core receives the day as data. — systemd — Clock port

- It remembers where it was — It reads its log and replays it from the start: what it has looked at, what it has proposed, how you answered and how much budget is left. — Log port — Replay

- It says what it needs to see — The core doesn’t go looking for anything. It says what it wants to look at, and the outer layer reads it from the GitHub API, with reads only: the repository, CI runs, commits, PRs, issues and dependency alerts. From the text of issues it only extracts the file names mentioned in it. It never stores that text, the comments or the code of changes. — Need — GitHub API (GET) — Source port

- It picks where to look — It has an agenda of its own: it decides what to look at again and what to leave alone. It scores the candidates with versioned rules that weigh differently depending on each organism’s starting judgement. Ties are settled by a fixed seed, not by chance. — Step — quality gate — versioned rules

- It decides how the cycle ends — Proposal — one of the four detectors fires, with the evidence; three per cycle at most — Go on — it looks at one more thing, if budget remains — No finding — nothing worth it today, and it says so — Source failed — it couldn’t reach the source, and says so differently

- It writes it in the log — It appends the decision and the observations it used. It never overwrites: every write checks the previous version. If there’s a proposal, it notes which detector made it and where it is, with the GitHub link as evidence. — Log port — Pages port

- You have your say — “Yes”, “not now” or “noise”. Your answer also goes into the log and weighs on the next cycles. The next day the organism goes back to step 1.

## Why you can trust it

Trust isn’t asked for: it’s built with mechanisms anyone can check. Every promise below has a piece of code or a test watching over it.

### Reproducible, byte for byte

Same log, same observations and same seed give exactly the same journey. The log stores what the organism saw, so replaying it needs no network even if the repository has changed.

A verification command reruns the whole journey from scratch and compares it with the log.

### Every proposal has a reason

Proposals come from four fixed detectors: CI on the main branch red for a day or more, a high or critical dependency alert open for two days or more, a PR with no activity for seven days or more, and an issue that cites a file changed after it. If none fires, it says so. The browser beta can’t read the alerts: that needs the owner’s permission.

Rules and detectors carry a version and a fingerprint: if they change, the log knows.

### AI isn’t in charge

The organism works without AI. If it ever has some, AI will only draft the text of a proposal from the evidence. Whatever it writes is marked as presentation and never goes back to the core as fact.

The drafting port is swappable and defaults to a template with no AI.

### The memory is yours

In the beta with an account, your organism will live on 9xADN’s server and we will be able to read its log. You’ll be able to take it with you as a file whenever you like: we’re still building that, and we won’t open without it.

Sign-up with an account isn’t open yet. When it opens: accounts with two-step verification (2FA) and password recovery from day one.

### It only reads what you give it

The organism only reads the GitHub repositories on its list, and only with reads: it doesn’t write, comment or run anything. It never goes over 40 requests per cycle, and every proposal links to its source.

If a source isn’t on the allowed list, the cycle doesn’t read it.

### The architecture polices itself

If anyone makes the core import network, disk or clock, an automated test fails. Every change goes through race-detection tests, randomised-input tests, a real browser and a dependency vulnerability check.

arch_test.go, go test -race, fuzzing, Playwright and govulncheck on every change.

## The stack, top to bottom

The same Go core runs in three places: in your browser (compiled to WebAssembly, which is what the beta uses), on the test server and in the simulation lab. Few components, and none without a use today.

### Where the organism lives

Three doors into the same core

Installable web app (PWA)React 19 + TypeScriptService worker, works offlineDaily server (CLI)Simulation lab

### Core and use cases

Pure Go, no network, disk or clock

GoGo → WebAssemblyversioned rulesseeded tie-break (PCG)log replay

### Memory and backup

On 9xADN’s server or, in the beta without an account, in your browser

IndexedDB (browser)local files (server)WebCrypto AES-256-GCM.9x backup.9x v2 in blocks

### Sources

The repositories you choose

GitHub, read-onlyWikidata bench (lab)synthetic test graphoptional, swappable AI

### Test server

For the first real organism, during the December trial

VPS in the EU (Strasbourg)Ubuntu 26.04 LTSsandboxed systemdkey-only SSHinbound firewall closed

Pieces with a dashed border are in progress or planned. Since 21 Dec, the first organism has been reading GitHub from this server, read-only. The server also hosts the app, at app.9xadn.com.

Based on the code and technical documents in the 9xADN repository (exploration engine, hexagonal architecture, server deployment and app design), as of December 2026. Lab figures come from synthetic data and show technical capability, not value for people.

---
Beta with an account: I’ll tell you when it opens https://9xadn.com/en/how-it-works/#llista · hola@9xadn.com
