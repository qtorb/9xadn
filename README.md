<h2 align="center">9xADN</h2>

<h1 align="center">Create, replicate, and govern your own digital organisms.</h1>

**9xADN gives the AIs you already use, such as Claude Desktop and Grok Build, your rules and memory, under your control.** It is a free local app and MCP server for Windows, macOS and Linux.

Each **digital organism** lives on your devices and holds a mission, your rules and its memory. You decide what your AIs can read. Your AIs can save and update unprotected notes directly; proposed actions, such as file exports, require your approval. No 9xADN account is required. Available in English, Catalan and Spanish.

<div align="center">

[**Download**](#download-9xadn) · [**Get started**](#your-first-organism-in-4-steps) · [**Connect your AI**](#connect-your-ai) · [**Website**](https://9xadn.com/en/) · [**Català**](https://9xadn.com/ca/) · [**Español**](https://9xadn.com/es/)

![9xADN v0.06.9 showing colourful templates for creating a digital organism](docs/images/9xadn-templates-en.png)

</div>

[![Listed on mcpservers.org](https://mcpservers.org/badge.svg)](https://mcpservers.org/servers/qtorb/9xadn)

## Download 9xADN

Current release: [**v0.06.9**](https://github.com/qtorb/9xadn-web/releases/tag/xen-node-v0.06.9) (test release).

| Windows | macOS | Linux |
|---|---|---|
| [**Download for Windows**](https://github.com/qtorb/9xadn-web/releases/download/xen-node-v0.06.9/xen-node-windows-amd64.exe) (64-bit) | [**Download for Apple Silicon**](https://github.com/qtorb/9xadn-web/releases/download/xen-node-v0.06.9/9xADN-macos-apple-silicon.zip)<br>[**Download for Intel**](https://github.com/qtorb/9xadn-web/releases/download/xen-node-v0.06.9/9xADN-macos-intel.zip) | [**Download for Debian / Ubuntu**](https://github.com/qtorb/9xadn-web/releases/download/xen-node-v0.06.9/9xADN-linux-amd64.deb)<br>[**Download for other Linux**](https://github.com/qtorb/9xadn-web/releases/download/xen-node-v0.06.9/9xADN-linux-amd64.tar.gz) |
| Open the downloaded `.exe`. | Unzip and move **9xADN.app** to Applications. | x64. For Debian or Ubuntu: `sudo apt install ./9xADN-linux-amd64.deb`. Otherwise, extract the archive and run `install-desktop.sh`. |

**macOS, first open:** 9xADN is signed ad hoc but not yet notarized by Apple, so macOS asks you to approve it once. Try to open the app, then go to **System Settings > Privacy & Security** and choose **Open Anyway**. On older versions of macOS, you can also **right-click > Open**.

**Windows, first open:** the Windows executable is not code-signed. If SmartScreen shows "Windows protected your PC", choose **More info > Run anyway**.

<details>
<summary>Verify your download</summary>

Compare your file with [SHA256SUMS.txt](https://github.com/qtorb/9xadn-web/releases/download/xen-node-v0.06.9/SHA256SUMS.txt).

- macOS or Linux: `shasum -a 256 <file>` (or `sha256sum <file>` on Linux)
- Windows PowerShell: `Get-FileHash .\xen-node-windows-amd64.exe -Algorithm SHA256`

The Windows executable also has a GitHub build provenance attestation:

```sh
gh attestation verify xen-node-windows-amd64.exe --repo qtorb/9xadn
```

Standalone command-line binaries are on the [release page](https://github.com/qtorb/9xadn-web/releases/tag/xen-node-v0.06.9). The executable's technical name is `xen-node`.

</details>

## Your first organism in 4 steps

1. **Create an organism.** Open 9xADN and choose a template, such as shared memory for your AIs, SEO, or a blank start. The panel opens locally in your browser.
2. **Connect your AI.** Open **Your AIs** and connect Claude Desktop or Grok Build in one click. 9xADN keeps a backup of that client's configuration.
3. **Run your first exploration.** Choose **Explore now** on Home and review the findings. Your AIs can now read the organism's rules and memory.
4. **Replicate to another computer (optional).** Follow the **Replica on another computer** step on Home.

Home shows your progress with a progress bar. For more guided starting points, see [Try 9xADN](https://9xadn.com/try/).

## What you control

- **Your memory.** AIs can save new notes and update unprotected notes directly, without asking for approval. Secrets are refused.
- **Your rules and protected notes.** Only you change your human rules. You can mark any note as read-only in **Memory**, and view and restore its recent versions. Direct AI writes to protected notes are refused. You also set what each connected AI can access.
- **Your decisions.** When an AI proposes a change to a protected note or another action, such as exporting a file, the proposal waits in the local panel until you approve or reject it.
- **Your devices.** An organism replicates only to computers you authorize. Replication transfers data only, never executable programs.
- **Your choice of AI.** Keep the same rules and memory when you switch between Claude Desktop, Grok Build or another compatible AI.

## Connect your AI

### Claude Desktop

1. Download [**9xADN-0.06.9.mcpb**](https://github.com/qtorb/9xadn-web/releases/download/xen-node-v0.06.9/9xADN-0.06.9.mcpb).
2. Double-click the file, or open it with Claude Desktop, and choose **Install**.
3. Start a conversation and ask Claude to read your 9xADN rules.

The extension includes the 9xADN MCP server and uses the same default data folder as the desktop app. Install the desktop app as well to create organisms and review approvals in the panel. If you already connected Claude Desktop from **Your AIs**, use one of the two methods to avoid adding 9xADN twice.

### Other MCP clients

For Grok Build and other clients that support local MCP over stdio, add the following to the client's configuration. Replace the path with the full path to your 9xADN executable.

```json
{
  "mcpServers": {
    "9xadn": {
      "command": "/usr/bin/xen-node",
      "args": ["mcp"]
    }
  }
}
```

| System | Typical executable path |
|---|---|
| Windows | `C:/Users/you/Downloads/xen-node-windows-amd64.exe` |
| macOS | `/Applications/9xADN.app/Contents/MacOS/xen-node` |
| Linux | `/usr/bin/xen-node` (.deb) or `/home/you/.local/bin/xen-node` (.tar.gz) |

`xen-node mcp` needs no additional arguments: it opens the app's default data folder on each system.

Listed in the official MCP Registry as [**io.github.qtorb/9xadn**](https://registry.modelcontextprotocol.io/v0/servers?search=9xadn). Agents can also discover it through the [9xADN AI catalog](https://9xadn.com/.well-known/ai-catalog.json).

### MCP tools and prompt

| Tool | What it does |
|---|---|
| `9x_estat` | Read organism and app status, without memory contents |
| `9x_memoria_llegeix` | Read shared memory and read-only human rules |
| `9x_memoria_desa` | Save or update an unprotected note immediately, without approval; secrets are refused and writes to read-only notes are blocked |
| `9x_intent_reclama` | Claim a short temporary lease so two AIs do not work on the same resource at once |
| `9x_intent_allibera` | Release that lease |
| `9x_accio_proposa` | Propose an action, such as changing a protected note or exporting a file, for your approval in the panel |
| `9x_accio_estat` | Check whether a proposal is approved, rejected or pending |
| `9x_comprova_executa` | Run a declared read-only check (`http_audit`, `wifi_posture` or `web_launch_audit`) |

| Prompt | What it does |
|---|---|
| `consulta_criteris` | Ask the AI to read your current rules and exceptions before working; accepts an optional `projecte` (project name) |

## Privacy and telemetry

Your organisms, memory and rules are stored on your computer. 9xADN does not require an account or a cloud service.

**Anonymous usage metrics are on by default**, with a **1-click opt-out** at the top of **Settings**. You can also set `DO_NOT_TRACK=1` or `XEN_TELEMETRIA=0`.

- The app sends 10 defined events to Umami Cloud: first run, daily activity, organism created, AI connection started/connected/failed, first approval, exploration run, replication done, and a predefined error code.
- Events include the app version, operating system, architecture, channel and language. A local `last-telemetry.json` copy shows what was sent.
- These metrics never include organism content, notes, URLs, Wi-Fi network names, installation IDs or secrets.

Anything you share with a remote AI provider, such as Claude, still goes to that provider as usual. See the [privacy notice](https://9xadn.com/en/privacy/).

## Security

- **Local only.** The 9xADN panel runs locally and listens only on the loopback address `127.0.0.1` (port 18790, or the next available port). MCP clients connect through local stdio. Replication uses a folder you choose.
- **End-to-end encrypted replication.** Replication uses **X25519 + XChaCha20-Poly1305** encryption and **Ed25519** signatures. Only your paired computers can read the replicated data, and private keys never enter the sync folder. The sync service can still see file sizes and timing.
- **Upgrading from an earlier version.** Computers paired before **v0.06.4** must re-pair once to use encrypted replication. Update both computers first.
- **You stay in charge.** Scheduled exploration is off by default, and **Stop everything** stops exploration and replication.

**Limits:** 9xADN governs only what connected AIs do through 9xADN. It cannot stop an AI that accesses your disk directly outside 9xADN. Local files rely on your operating system's permissions and disk encryption. The encrypted replication design has not yet had an independent security review.

Details: [encrypted replication design](docs/seguretat/replica-xifrada.md) · [template activation](docs/activacio-plantilles.md).

## Build from source

Requires Go 1.26.12 or later.

```sh
git clone https://github.com/qtorb/9xadn.git
cd 9xadn
go test ./cmd/xen-node
go build -o xen-node ./cmd/xen-node
```

## License

**Public source, all rights reserved.**

© 2026 Albert Garcia Pujadas. See the [terms of use](https://9xadn.com/en/terms/).

---

[9xadn.com](https://9xadn.com/en/) · [Català](https://9xadn.com/ca/) · [Español](https://9xadn.com/es/) · [Releases](https://github.com/qtorb/9xadn-web/releases) · [Report an issue](https://github.com/qtorb/9xadn/issues)
