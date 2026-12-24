# Architecture and product scope

The Windows WebView2 host embeds the Vite build. Wails binds Go methods to the local UI. No listening HTTP service is needed. Go was selected for a portable cross-module build with CGO disabled, native Windows credential access, SSH channels and cancellation. Rust and the MSVC toolchain were not required. The package manager lockfiles pin dependencies.

| Area | Responsibility |
| --- | --- |
| main.go | Single instance, desktop bindings, exclusive task lifecycle, JSON replacement, Windows Credential Manager |
| vm.go | Provider.Discover, registry-based vmrun lookup, running VMX paths, network checks, task snapshot and revert |
| ssh.go | SHA-256 pins, authenticated sessions, keepalive, environment probe, PTY with resize, bounded per-command channels |
| model.go | HTTPS or local loopback, no redirects, SSE deltas, usage, compatible fallback and connection test |
| agent.go | Schema validation, bounded fact selection, decisions tied to a pending operation, cancellation, results and summaries |
| ui | React views, profile merge, diagnostics, bilingual controls and lazy terminal bundle |

Discovery uses the normalized VMX path hash. Manual profiles receive random IDs. Moving a VM creates a new identity. Replacement at the same path still requires verifying the host key. Active task ownership prevents concurrent target switching. Manual terminal input has a separate channel, but both can affect the same guest files. New conversations start fresh. Follow-ups reuse a bounded number of prior turns from the same conversation. JSON is appropriate for one local user and small profiles.

## Short comparison

| Project | Implementation and documented emphasis | License |
| --- | --- | --- |
| [7Shell](https://github.com/7wdn/7shell) | Rust and Tauri, SSH, SFTP, containers and Workstation operations | Apache-2.0 |
| [NebuShell](https://github.com/SoySauceJYZ/NebuShell) | Electron, integrated SSH, Monaco, SFTP and a confirming operations agent | MIT |
| [Clide](https://dlbury.github.io/clide/) | Tauri 2, Rust and Next.js, external agents sharing a terminal through MCP | MIT |
| [Termlet](https://github.com/termlet/termlet/blob/main/README.en.md) | Rust and GPUI, SSH with CLI access for AI tools | AGPL-3.0-or-later |

VMBridge binds a request to a running VM and can associate an approved checkpoint with that request. Its manual terminal stays separate. No competitor code or assets were imported.
## 0.2.0 changes

projects.go manages per-VM projects, native folder preview and SFTP copies. agent.go reuses up to five clipped turns scoped to the project and conversation. Legacy tasks use their task ID as the thread root. Offline chat has its own local history. No approvals are shared between turns.

## Project Bridge

- detect.go reads root ignore rules, hashes bounded files and proposes fixed commands. demo.go copies the embedded examples/shipping project into a new application data directory.
- projects.go handles initial SFTP binding. bridge.go scopes each operation to the current guest fingerprint and account. A scan compares local, remote and common hashes. It retains an opaque review token and keeps manifests out of the polling response. Same content advances the baseline. Local-only changes can be pushed. Guest-only edits require a reviewed diff to pull. Both-changed paths need manual reconciliation. Deletions do not propagate.
- ui/Bridge.tsx handles project details, reviews, run results and drafting AI troubleshooting requests. Direct project runs do not call an LLM. Model metadata uses an explicit allowlist.
