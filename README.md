# 9xADN

**Create, replicate, and govern your own digital organisms.**

9xADN is a local app for Windows, macOS and Linux (the download is named `xen-node`) to create, switch, pause, hibernate, export and govern personal **digital organisms (`.9x`)** on your own authorized devices. A digital organism is a local entity with its own name, mission, human rules and memory, which desktop AI assistants (Claude Desktop, Grok Build and other desktop assistants that support local MCP servers) can read and work with, always through your approval.

What it replicates between your devices is encrypted `.9x` data only, never executables. There is no mandatory account and no telemetry.

- Website: [9xadn.com/en](https://9xadn.com/en/)
- Downloads: [9xadn.com/xen-node](https://9xadn.com/xen-node/)
- How it works: [9xadn.com/en/how-it-works](https://9xadn.com/en/how-it-works/)
- Status: [9xadn.com/en/status](https://9xadn.com/en/status/)
- Signals: [9xadn.com/en/signals](https://9xadn.com/en/signals/)
- Latest release: [xen-node-v0.03.0](https://github.com/qtorb/9xadn-web/releases/tag/xen-node-v0.03.0)

The current test release is **v0.03.0**. It is free.

## Where the ideas come from

- **Letta AI**: persistent shared memory across desktop assistants, versioned history, and `read_only` human rules that AI assistants can read but never modify.
- **ARTEX**: the model proposes, the harness enforces; knowledge and intent are kept separate (`leases`); secrets are isolated; and every proposed action needs your explicit sign-off in a local approval panel over MCP.

## What v0.03.0 includes today

**Digital organism creator and manager**

- A local registry (`organismes.json`) lists your organisms. From the panel you can create an organism from scratch or from a template, switch between organisms, and pause, hibernate or delete one.
- Each organism has a lifecycle state: active, paused or hibernated.
- Each new organism keeps its own isolated local memory.
- Backward compatible: your existing memory stays intact inside the starter organism `multi-llm-context`.

**3 free starter templates**

1. **Multi-LLM Context**: *“Change your AI, not your mind.”* Shared criteria and approvals across Claude Desktop, Grok Build and other local MCP clients.
2. **Project / Client Guardian**: starter rules for checking pricing, scope and decisions.
3. **Personal Sentinel**: starter rules for local folder hygiene and blocking secret leaks.

Any organism can be exported as a clean `.9x-template.json` file and imported again. An exported template contains only the name, mission and human rules: no private notes, history or secrets. If a rule contains something that looks like a secret, the export is refused.

**Human rules and the approval panel**

- `read_only` human rules, in the style of Letta AI: only you can create, change or delete them in the panel. Assistants receive them over MCP marked as read-only and cannot modify them.
- When an organism is paused or hibernated, MCP writes, leases and proposals for it are refused until you activate it again.
- Proposed actions wait in the local panel. Only you approve or reject them; an assistant never approves its own proposal.
- Shared `.9x` memory with automatic local version history, so changes can be compared and restored.

**Setup and languages**

- A guided setup on first run, and one-click MCP setup for Claude Desktop and Grok Build that first saves a dated backup of the assistant’s configuration.
- The panel is available in English (default), Catalan and Spanish.

## Honest limits

- 9xADN is cooperative MCP governance, not an antivirus or an operating-system sandbox. Your approval covers only what assistants propose through 9xADN. If an assistant acts directly on your disk outside 9xADN, 9xADN does not stop it.
- Multi-device end-to-end sync currently covers the initial starter organism (`multi-llm-context`). Additional organisms stay local to the computer where you created them for now.
- v0.03.0 is an unsigned test release. Windows SmartScreen or macOS Gatekeeper may warn the first time you open it.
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
