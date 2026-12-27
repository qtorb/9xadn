# 9xADN

**Create, replicate, and govern your own digital organisms.**

9xADN is a local app for Windows, macOS and Linux (the download is named `xen-node`) to create, switch, pause, hibernate, export and govern personal **digital organisms (`.9x`)** on your own authorized devices. A digital organism is a local entity with its own name, mission, human rules and memory, which desktop AI assistants (Claude Desktop, Grok Build and other desktop assistants that support local MCP servers) can read and work with, always through your approval.

What it replicates between your own authorized devices is encrypted `.9x` data in transit only, never executables. Files stored locally rely on your operating system’s disk encryption. There is no mandatory account. Since v0.04.6, anonymous usage metrics are off by default. You can opt in from Settings → Privacy (5 events, screens and clicks only: never your rules, notes, domains or files). DO_NOT_TRACK=1 or XEN_TELEMETRIA=0 still block sending even if you opt in.

- Website: [9xadn.com/en](https://9xadn.com/en/)
- Downloads: [9xadn.com/xen-node](https://9xadn.com/xen-node/)
- How it works: [9xadn.com/en/how-it-works](https://9xadn.com/en/how-it-works/)
- Status: [9xadn.com/en/status](https://9xadn.com/en/status/)
- Signals: [9xadn.com/en/signals](https://9xadn.com/en/signals/)
- Latest release: [xen-node-v0.04.3](https://github.com/qtorb/9xadn-web/releases/tag/xen-node-v0.04.3)

The current test release is **v0.04.3**. It is free.

## Where the ideas come from

- **[Letta AI](https://docs.letta.com/guides/agents/memory-blocks)**: persistent shared memory across desktop assistants, versioned history, `read_only` human rules that AI assistants can read but never modify, and memory organized in `core` and `archive` tiers.
- The model proposes, the harness enforces: knowledge and intent are kept separate (`leases`); secrets are isolated; and every proposed action needs your explicit sign-off in a local approval panel over MCP.

## What v0.04.3 includes today

**Digital organism creator and manager**

- A local registry (`organismes.json`) lists your organisms. From the panel you can create an organism from scratch or from a template, switch between organisms, and pause, hibernate or delete one.
- Each organism has a lifecycle state: active, paused or hibernated.
- You can edit an organism’s name, mission and declarative traits (style, topics and traits) from the local panel.
- Each organism keeps its own isolated memory, leases and rejections, so several organisms never collide.
- Per-organism MCP routing: MCP tools accept an optional `organisme` parameter (by default, the active organism).
- Rejected proposals, including the “Reconsider if…” condition you wrote, are returned to assistants so they learn from your rejections.
- Backward compatible: your existing memory stays intact inside the starter organism `multi-llm-context`.

**Templates, full `.9x` packages and sync**

- **3 free starter templates**, exportable as a clean `.9x-template.json` file (schema v1) and importable again. An exported template contains only the name, mission and human rules: no private notes, history or secrets. If a rule contains something that looks like a secret, the export is refused.
- **Full `.9x` organism package export and import** (schema v2): identity, traits, human rules, memory (including read-only marks, project, bi-temporal fields and tiers), rejections, declarative governance and lifecycle state. Data only, never code.
- **Multi-organism end-to-end sync** between your own devices: metadata, traits, human rules and memory of every organism, including deletions, travel encrypted. A paused or hibernated organism is never overwritten by sync.

**Live starter templates**

1. **Multi-LLM Context**: *“Change your AI, not your mind.”* Shared criteria and approvals across Claude Desktop, Grok Build and other local MCP clients.
2. **Project / Client Guardian**: actively checks for contradictions. If an assistant tries to overwrite an active price, scope, deadline or decision with a different value, the write is refused (`contradiccio_detectada`) and the assistant is asked to propose the change with evidence for your approval.
3. **Personal Sentinel**: watches local folder copies and respects pause and hibernation (if every sentinel organism is paused or hibernated, no folder copy is proposed or run). Before a watched text file is proposed or copied, it is checked for real secrets; if one is found, the copy is blocked and an alert (`secret_detectat`) is recorded.

Each organism can also carry declarative governance: a list of allowed MCP tools and whether proposals must include evidence.

- **Per-assistant minimum access** (`acces_assistents`): for each assistant (Claude Desktop, Grok Build, other, or all), you can limit what `9x_memoria_llegeix` returns to `core` memory and to allowed projects, and hide amounts and email addresses in the response. The files on disk are never changed, and each filtered read is recorded in the Coverage Ledger with counts only.

**Memory and governance**

- `read_only` human rules, in the style of Letta AI: only you can create, change or delete them in the panel. Assistants receive them over MCP marked as read-only and cannot modify them. Every edit or deletion is kept in a versioned history (`regles-historial.json`) visible in the panel.
- Bi-temporal memory: each entry can carry `valid_from`, `valid_until` and `superseded_by`. Expired or superseded entries are marked, never deleted, and assistants can query memory as it was on a given date with `as_of`.
- `core` vs. `archive` tiers: assistants read `core` memory by default (plus the number of archived entries) and reach `archive` entries only through a search or on request.
- Deterministic local consolidation, with no model involved: 9xADN detects expired, duplicated or superseded entries and repeated rejections (which it proposes to promote to a `read_only` human rule), and only suggests changes. Nothing changes until you press Apply or Discard in the panel.
- A local **Coverage Ledger** (`harness-decisions.json`) records each governance decision of the harness and the rule that allowed, blocked or held it, with secrets removed. It stays on your computer.
- When an organism is paused or hibernated, MCP writes, leases and proposals for it are refused until you activate it again.
- Proposed actions wait in the local panel, optionally with the evidence the assistant provides. Only you approve or reject them; an assistant never approves its own proposal.
- Shared `.9x` memory with automatic local version history, so changes can be compared and restored.

**Setup and languages**

- A guided setup on first run, and one-click MCP setup for Claude Desktop and Grok Build that first saves a dated backup of the assistant’s configuration.
- The panel is available in English (default), Catalan and Spanish.

## Honest limits

- 9xADN is cooperative MCP governance, not an antivirus or an operating-system sandbox. Your approval covers only what assistants propose through 9xADN. If an assistant acts directly on your disk outside 9xADN, 9xADN does not stop it.
- Custom declarative governance (allowed tools, required evidence and the guardian or sentinel checks you changed) is not yet synced between devices. On another device, a synced organism uses the default governance of its source template. It does travel inside a full `.9x` package export and import.
- v0.04.3 is an unsigned test release. Windows SmartScreen or macOS Gatekeeper may warn the first time you open it.
- Verification on real Windows and macOS computers is still pending.
- Whatever you send to a remote assistant, such as Claude, still goes to that provider as usual.

## Build and test from source

`cmd/xen-node` uses only the Go standard library. You need Go 1.26.12 or later.

```sh
go test ./...
go build ./cmd/xen-node
```

The binary is written to `./xen-node`.

## License

The source code is public. **All rights reserved for now**: no open-source license has been chosen yet.
