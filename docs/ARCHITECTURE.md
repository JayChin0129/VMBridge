# Architecture · VMBridge 0.6

Go and Wails v2 embed a React, TypeScript and Vite bundle in WebView2. The desktop host owns file and network capabilities. No listening HTTP backend, telemetry or guest agent is required. ModelBridge is development tooling only.

## State and trust

| Module | Responsibility |
| --- | --- |
| main.go, privacy.go | Single instance, task owner, cancellation, Credential Manager, version-compatible DPAPI envelope and outbound audit |
| workspace.go, guard_windows.go | Local catalog, per-VM links, pinned Windows handles, directory identity, path policy, reviewed edits and exclusive writes |
| projects.go, detect.go, bridge.go | Initial SFTP binding, filtering, manifests, three-way comparison, pending review tokens and tracked text pull |
| adapter_info.go, profiles.go | Pure detection, profile validation, fixed step compilation, ownership checks, approval, progress and bounded logs |
| java.go, artifacts.go, external.go | Fixed Maven presets, manifest inspection, per-run result comparison, IDE launch and system integration |
| ssh.go, services.go, vm.go | Host key verification, channels, PTY, temporary TCP forwarding, procfs samples, discovery and experimental checkpoints |
| agent.go, limits.go, model.go | Structured tools, context reduction, exact grants, provider-scoped history, HTTP policy, streaming and compatible retries |
| ui | Desktop interaction, bilingual status, profile forms, AI draft allowlist, deterministic diagnosis and lazy xterm.js |

A local catalog record can be created without SSH. A connected VM has a distinct linked project ID, conversation set, remote folder and sync baseline. Local templates can seed a new guest link. Profiles are scoped to project, root identity, guest binding and remote path. Rebinding invalidates old targets. Removal retains detached restore handles. The state poll excludes file hashes and inactive account memory.

## Operation lifecycle

One active operation holds the app's ownership slot. Modal decisions use an opaque ID and a short-lived channel. Disconnect cancels work and clears session state. PTY, low-frequency metrics and a temporary reverse listener have dedicated connection lifetimes. Their channels share the authenticated transport. A human terminal or external editor can still race an operation. Transfers are per file, with no distributed rollback.

A plan is compiled from typed values, never a transcript. Python selects the interpreter, proposes virtual environment setup and checks dependencies. Maven selects Windows packaging, guest packaging or an existing JAR. Script profiles pick one interpreter and synced relative path. The engine rechecks change status, requires explicit approval for changes and execution, streams a bounded tail, records the exit code and compares selected artifact hashes. Successful trial runs may be saved once. A listener is a reachability signal only. RunProject and RunSteps are populated by the engine under the application lock. The progress trail never parses process output. Guest environment references are validated names. An approved run checks for their presence in a child shell before launching the entry point.

AI drafts can fill a subset of profile fields. They cannot grant installation, Windows execution, pull or forwarding. The model receives an explicit metadata allowlist. Compression preserves the need to review cloud tool evidence. Transport policy and JSON filtering run before each POST. Local storage uses the Windows user's DPAPI context and an exclusive temporary file. Long-lived secrets remain in Windows Credential Manager.
