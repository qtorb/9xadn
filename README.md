# 9xADN

**Change your AI, not your mind.**

9xADN is a local app for Windows, macOS and Linux (the download is named `xen-node`) that gives AI assistants (Claude Desktop, Grok Build and other desktop assistants that support local MCP servers) a shared memory on your computer, stored in `.9x` files. It also gives you a local panel where you approve or reject the actions those assistants propose through 9xADN. There is no mandatory account and no telemetry.

- Website: [9xadn.com](https://9xadn.com)
- Download: [9xadn.com/xen-node](https://9xadn.com/xen-node/)
- How it works: [9xadn.com/en/how-it-works](https://9xadn.com/en/how-it-works/)
- Latest release: [github.com/qtorb/9xadn-web/releases/latest](https://github.com/qtorb/9xadn-web/releases/latest)
- What is real today: [9xadn.com/en/status](https://9xadn.com/en/status/)

The current test release is **v0.02.11**. It is free.

## What v0.02.11 includes today

**Local shared `.9x` memory**

- What one assistant saves, another can read, with no copy and paste. Each entry records which assistant wrote it.
- Structured rules with a project, the rule and an optional exception, stored as a normal note so assistants read the rule and its exception together.
- Protected notes: assistants can read them but not overwrite them.
- An optional project filter, in the MCP memory read and as a filter bar in the panel. It is voluntary, not an access control.
- One-click Markdown summary of the selected rules and notes, to paste into ChatGPT web, Gemini web or send to a collaborator.
- Automatic local version history for each note or rule, with a Before / Now comparison and a restore that is itself saved, so it can be undone. Deleted notes can be recovered.

**Cooperative MCP approval panel**

- 7 MCP tools: status, shared memory (read and save), reservations (claim and release) and actions (propose and check status).
- When an assistant connects, the MCP server sends the standard `instructions` field asking it to read your saved rules and exceptions before working on a project. It also offers the `consulta_criteris` prompt, and the panel has a “Copy assistant instruction” button.
- Proposed actions wait in the panel. Only you approve or reject them; the assistant never approves its own proposal.
- Reject works in one click. The optional «Reconsider if…» condition is under “Reject with condition…”, and rejections are saved locally.
- A deterministic local «Why did this happen again?» diagnostic that runs only on your computer, with no external model and no network.
- Strictly local usage counters, stored only on your computer, never sent anywhere, and reset in one click.
- “Pause coordination” suspends coordination that goes through 9xADN. It does not close your assistants.

**Setup and languages**

- A 4-step guided setup on first run, and one-click MCP setup for Claude Desktop and Grok Build that first saves a dated backup of the assistant’s configuration.
- The panel interface is available in English, Catalan and Spanish.

## Honest limits

- 9xADN is not an antivirus or an operating-system sandbox. Your approval covers only what assistants propose through 9xADN. If an assistant has direct access to your disk outside 9xADN, 9xADN does not stop it.
- v0.02.11 is an unsigned test release. Windows SmartScreen or macOS Gatekeeper may warn the first time you open it.
- ChatGPT on the web and Gemini on the web have no direct local MCP connection today. You can copy the Markdown summary across manually.
- Validation on real Windows and macOS computers is still pending.
- Whatever you send to a remote assistant, such as Claude or ChatGPT, still goes to that provider as usual.

## Build and test from source

`cmd/xen-node` uses only the Go standard library. You need Go 1.26.12 or later.

```sh
go test ./...
go build ./cmd/xen-node
```

The binary is written to `./xen-node`.

## License

The source code is public. **All rights reserved for now**: no open-source license has been chosen yet.
