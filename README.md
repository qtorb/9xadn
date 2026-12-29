# 9xADN

**Create, replicate, and govern your own digital organisms.**

9xADN is a local desktop app and MCP server for Windows, macOS and Linux. You create self-contained **digital organisms (`.9x`)** that live on your own authorized devices and give the AIs you already use, such as Claude Desktop and Grok Build, your rules and memory, under your control. Each organism has a name, a mission, human rules and portable memory. Notes and file exports wait for your approval in the local panel.

A `.9x` organism is data and rules. It is never a self-copying program. Replication is end-to-end encrypted between your paired computers. The sync service only sees encrypted files. It moves data only, never executables. There is no mandatory 9xADN account and no mandatory SaaS.

The current test release is **v0.06.4**. It is free. The download binary is still named `xen-node`.

- Website: [9xadn.com](https://9xadn.com/)
- Download: [9xadn.com/en/download](https://9xadn.com/en/download/)
- Guided starting paths: [9xadn.com/try](https://9xadn.com/try/)
- Latest release: [9xADN v0.06.3](https://github.com/qtorb/9xadn-web/releases/tag/xen-node-v0.06.3)

## 1st-gen agents vs. 2nd-gen digital organisms

| | 1st-gen agents | 2nd-gen digital organisms — 9xADN |
|---|---|---|
| **Ownership** | Context and setup sit inside one assistant or vendor | You own the organism. Assistants are interchangeable readers |
| **Memory** | Session history or a vendor-locked notebook | Portable `.9x` memory that stays on your devices |
| **Work style** | Passive: the assistant waits for your next prompt | Active exploration you can schedule, plus ordinary prompts |
| **Human governance** | The model acts inside the vendor app | Immutable human rules. You approve note updates and file exports |

## Why own your own digital organism

- **Zero AI vendor lock-in.** Memory, decisions and rules belong to you. Switch between Claude Desktop, Grok Build or tomorrow’s AI without starting over.
- **Lives and replicates only on your authorized devices.** The organism is a local `.9x` file. It replicates only to devices you authorize.
- **Immutable human rules.** Rules you mark `read_only` can be read by assistants and cannot be overwritten by them.
- **A compounding digital asset.** Every verified check and approved decision stays in the organism and grows with use.

## What v0.06.4 includes today

### Calm desktop panel

- First run opens **Home** and asks **What do you want your organism to do?** Template cards use the same organism images and colors as the website, with a white title and a short **Start from…** line. One click creates the organism; the Home journey then continues: connect an AI, first exploration, optional replica. A website link `http://127.0.0.1:18790/?activa=<template-id>` only pre-selects a template and shows a confirmation screen. Creation stays behind the local POST. See `docs/activacio-plantilles.md`.
- The left sidebar starts with the **9xADN** wordmark (**9x** in turquoise, **ADN** in ink), which opens Home. A 56px header sits on every screen, with a discreet **EN · CA · ES** switcher on the top right. The browser tab uses the turquoise **9x** favicon and a title `9xADN · <section>`. Primary buttons use `#00756E` with white text.
- Daily **Home** is a single centered column (up to 920px): a hideable 4-step journey with a live progress bar, a short intro of what Home is for, organism name, one **Explore now** action, a pending-approval card only when something waits, a human-readable latest exploration summary, and recent notes. Exploration evidence is never shown as raw JSON.
- **Workspaces** group organisms. The left sidebar is 228px wide with 20px padding, workspace and organism switchers, a highlighted **+ New organism** action, and five items: Home, Memory, Exploration, Your AIs, Settings. **+ New organism** opens a short template picker, including Integral Defense, without reopening first-run onboarding. Memory, Exploration, Your AIs and Settings each start with a plain intro: what the page is, what to do, and why it matters. Replication, activity, pause, metrics and Help live in Settings. The footer shows **9xADN v0.06.4**. The local panel listens on `127.0.0.1:18790` (or the next free loopback port). Ports 8787, 8788 and 8790 are refused.
- Existing organisms without a workspace belong to **Personal**.
- **Windows:** GUI build (`-H=windowsgui`, no console window). The release `.exe` is scanned with Windows Defender and carries a GitHub build provenance attestation. Verify with `gh attestation verify xen-node-windows-amd64.exe --repo qtorb/9xadn`.
- **macOS:** Apple Silicon and Intel (`9xADN.app`).
- **Linux:** `.deb`, `.tar.gz` and a terminal binary.
- **Upgrade handoff:** opening a newer 9xADN while an older copy is still running can take over from v0.04.8 through a local, token-authenticated handoff (`POST /api/relleu`, loopback only).
- **MCP path self-healing:** on startup, if Claude Desktop or Grok Build still points `9xadn` at an older `xen-node` binary, 9xADN updates only that command. A custom wrapper is left untouched. If the path is stale, the assistant state reads **Needs reconnect**.
- Guided first-run setup, one-click MCP setup for Claude Desktop and Grok Build (with a dated backup of the assistant configuration), and a panel in English, Catalan and Spanish.

### Organisms in motion

- **Scheduled read-only exploration.** Off by default, including on import. **Stop everything** stops exploration and replication.
- **Native Level-A sensors** (read-only): `http_audit`, local-only `wifi_posture` (this computer and its active interface), and a 20-point SSRF-hardened `web_launch_audit` on domains you authorize.
- Findings are stored as **`[EVIDENCE]`**. Remote page content is treated as data, never as instructions.
- **Human-approved Level-B actions:** `aplica_nota` and `exporta_artefacte`. An assistant can propose them. Only you approve them in the panel.

### Fluid authorized-device replication

- You choose a folder you already sync (or a local folder). There is no mandatory SaaS.
- Replication is end-to-end encrypted between your paired computers. The sync service only sees encrypted files.
- Each paired computer signs what it shares with a local **Ed25519** key and encrypts with a local **X25519** key. Secret keys are never written to the sync folder.
- Only signed, encrypted data from paired computers is accepted.
- Pairing codes carry both public keys, bound together, so a file in the folder cannot inject a key.
- Replication moves data only, never executables.
- Anti-replay checks, authenticated encryption and symlink protection reject tampered, replayed, downgraded or escaped replica files.
- Conflicts are resolved with **Keep local** or **Accept replica**. Replication never overwrites `read_only` human rules.
- Only encrypted snapshots from authorized `device_id`s are imported. A computer still on v0.06.x must update before replication continues.
- Design and threat model: `docs/seguretat/replica-xifrada.md`.

### Templates and a blank start

Seven templates in total, each in **EN / CA / ES**: five specialized embedded templates, **shared memory for your AIs** (Multi-LLM Context), and **build from scratch**:

1. **SEO Technical Guardian** — technical SEO checks, with a hard split between `[EVIDENCE]` and `[HYPOTHESIS]`.
2. **GEO Entity & Authority** — how assistants name and cite a brand, using verified facts and sources.
3. **Google Ads Performance** — 20 Meridian causal rules for spend, search terms, incrementality and launch QA. 9xADN does not edit the Ads account.
4. **Digital Defense Explorer** — local network posture and an authorized website before launch. Records `[EVIDENCE]` only.
5. **Integral Defense** — local AI apps, listening ports, outbound AI connections and credential-file hygiene. Read-only. Nothing is auto-approved.
6. **Shared memory for your AIs** (Multi-LLM Context) — one set of rules and notes that Claude Desktop and Grok Build can both read.
7. **Build from scratch** (Personal) — start blank: write your own rules, memory and boundaries, then export a portable `.9x` file.

### Eight local MCP tools

Assistants talk to 9xADN through eight local MCP tools:

| Tool | Role |
|---|---|
| `9x_estat` | Organism and node status, without memory contents |
| `9x_memoria_llegeix` | Read shared memory and `read_only` human rules |
| `9x_memoria_desa` | Save a memory note (secrets refused; `read_only` rules stay locked) |
| `9x_intent_reclama` | Claim a short lease on a resource |
| `9x_intent_allibera` | Release that lease |
| `9x_accio_proposa` | Propose an action for your approval |
| `9x_accio_estat` | Check whether you approved, rejected or have not yet decided |
| `9x_comprova_executa` | Run a declared read-only check (`http_audit`, `wifi_posture`, `web_launch_audit`) |

## Download and quick start

1. Download the latest published build from [9xadn.com/en/download](https://9xadn.com/en/download/) or from the [latest release](https://github.com/qtorb/9xadn-web/releases/tag/xen-node-v0.06.3).
2. Open the app on the computer you will use. The panel opens locally.
3. On first run, pick a template on Home and create the organism, then connect Claude Desktop or Grok Build.
4. For guided starting paths, use [9xadn.com/try](https://9xadn.com/try/).

The published build is unsigned. Windows SmartScreen or macOS Gatekeeper may warn the first time you open it.

## Honest limits

- 9xADN governs assistants that connect through it. Approval covers only what those assistants propose through 9xADN. If an assistant acts on your disk outside 9xADN, 9xADN does not stop it.
- Whatever you send to a remote assistant, such as Claude Desktop, still goes to that provider as usual.
- Home, the 4-step journey, template-first first run, the activation confirmation screen, the branded tab icon, the pedagogical panel copy, upgrade handoff, MCP path self-heal, workspaces, the closed telemetry list and the v0.06.3 brand panel were tested automatically on Linux and compiled for Windows and macOS. They have not yet been run on real Windows or macOS machines in the v0.06.3 verification record.
- Sensors and encrypted replication were tested automatically on Linux. Real-machine review on Windows and macOS is still pending. Encrypted replication has not had an independent security review yet.

## Privacy, telemetry and license

Anonymous usage metrics are **on by default**, with a **1-click opt-out** at the top of Settings (or `DO_NOT_TRACK=1` / `XEN_TELEMETRIA=0`). The app sends 10 closed events to Umami Cloud: first run, daily activity, organism created, assistant connect started/connected/failed, first approval, exploration run, replication done, and a closed error code. Common properties are version, OS, architecture, channel and language. A local `last-telemetry.json` copy shows exactly what left the computer. **Zero organism content, notes, URLs, SSIDs, installation IDs or secrets are ever sent.**

Your organisms, memory and rules stay on your computer. If you replicate between your own devices, `.9x` data travels through a folder you choose, as encrypted files that only your paired computers can read. The sync service can still see file sizes and timing.

9xADN is **public source, all rights reserved.**

## Build and test from source

You need Go 1.26.12 or later.

```sh
go test ./cmd/xen-node
go build ./cmd/xen-node
```

The binary is written to `./xen-node`.
