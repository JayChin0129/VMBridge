# Threat model · VMBridge 0.6 preview

This is a scoped model for the default 0.6 UI and its supported workflows, not a claim of general security. It covers local file work, approved SSH/SFTP project sync, typed run setups, read-only Doctor checks, the bundled sample and explicit single-shot text diagnosis. Legacy experiments are outside this model.

## Assets and trust assumptions

**Assets:** Windows source and other local files; SSH and model credentials; guest files, processes and data; sync baselines, results, backups and workspace records.

**Assume trustworthy:** a dedicated workspace on a fixed drive; a trusted, disposable Linux guest; an ordinary, unprivileged SSH account; the endpoint and project toolchain chosen by the user. The user reviews diffs, commands and request text before confirming them.

**Treat as untrusted data:** model output, source and configuration, scripts, build plugins, logs, terminal control sequences and remote responses. Approved commands run with the SSH account's privileges; the user is responsible for what they approve.

## Intended guarantees and limits

- **Local path boundary.** VMBridge authorizes a dedicated fixed-drive root, pins its handles, checks canonical paths, refuses reparse points and hard links in its own workspace operations, and rejects stale root identities, edits and review tokens (`guard_windows.go`, `workspace.go`). The bundled sample is a deliberate exception: `Example` writes only embedded files to a new directory under `Documents/VMBridge/examples` and is not uploaded or run automatically (`demo.go`). The guard does not inspect or restrict other programs running as the user.
- **Reviewed local writes and sync.** Local text edits require a diff and keep a backup. Sync uses SHA-256 and a three-way comparison; conflicting or missing tracked files block a normal sync. Pushes verify the source and use temporary files; pulled text requires a reviewed diff and is written with a backup (`bridge.go`, `guard_windows.go`). Transfers are per file and are not a concurrency-control or backup system.
- **Host identity.** SSH checks a pinned host fingerprint; a changed key does not automatically reuse the saved password. Project bindings include VM ID, SSH user and fingerprint (`ssh.go`, `bridge.go`). A reused VMX path can still point to a different machine; the user must verify the guest.
- **Typed execution and approvals.** Run setups compile typed values into fixed steps; historical model text is never executed. Local edits, uploads, dependency installation, project builds, legacy Windows build selections, direct guest commands, execution and guest pulls retain separate decisions (`profiles.go`, `workspace.go`, `bridge.go`, `external.go`). Saved settings do not carry approval. Stop is best-effort and may leave detached jobs or partial transfers.
- **Optional AI is narrow and offline by default.** `AssistOnce` is one text-diagnosis request: it builds a system message and one user message, disables tools, attaches no project metadata, chat history, environment memory, VM facts or local source, and writes no chat history or workspace record (`assist.go`). Policy is checked again at request time; Strict shows the filtered body before POST; local-only mode uses loopback without proxies or redirects (`main.go`, `privacy.go`, `model.go`). This limits what the product sends; it does not make the submitted text harmless or the answer correct.
- **Fixed helpers.** Doctor takes no user text or model input and runs a constant capability probe for the host platform, SSH/SFTP and seven tool checks (Python, pip, venv, Java, Maven, sha256sum, awk); only recognized, bounded version lines are reported (`doctor.go`). It is a readiness check, not a security scan. The sample copies only the two embedded Python files and still requires normal review before upload or execution (`demo.go`).
- **Local storage.** SSH passwords and model keys are kept in Windows Credential Manager. Workspace JSON is protected with DPAPI and written through an exclusive, validated temporary file (`privacy.go`, `main.go`). Neither store isolates software or administrators running as the same Windows user.

## Not guaranteed and out of scope

- Same-Windows-account malware, administrators, debuggers, compromised Windows, unusual filesystems and non-VMBridge writers. Concurrent edits can race between checks; local pinned handles narrow, but do not eliminate, races.
- Safety of approved Windows or guest programs. Maven, Wrapper, IDE, scripts, package managers, plugins and dependencies can execute arbitrary code, read guest files or environment values and access the network. The guest is not a security boundary against its own other users, root, hostile sshd configuration or a compromised machine.
- Complete secret detection or redaction. Exclusions, NUL checks and regex filters are heuristic and can both miss and over-match; encoded, split, unlabelled or unknown data is a particular risk. Logs, errors and build output may reveal sensitive data. Review every excerpt.
- Undo, rollback and availability. There is no distributed transaction or guaranteed remote cancellation. A failed write can leave a backup and partial file; deleted tracked files are not removed from the guest; ignored or previously uploaded files can remain. Keep independent backups.
- General Chat/Ask/Assist/Agent tool loops, AI drafting of run setups, history reuse, environment memory, live metrics, reverse forwarding, VMware snapshots and thread management are not supported 0.6 features. Legacy source in the tree is outside this model. No MCP integration is implemented; adding one would require a new threat review.

## Control to evidence

| Control | Code | Tests | Documentation |
| --- | --- | --- | --- |
| Workspace root, path, hard-link and reparse-point boundaries | `guard_windows.go` (`lockRoot`, `guardedHandle`); `workspace.go` (`workspace`, `ReadLocal`, `ReviewLocal`, `ApplyLocal`) | `TestWorkspaceBoundary`, `TestReplacedRoot`, `TestReparseBoundary` | `SECURITY.md`, `docs/VALIDATION.md` |
| Reviewed edits, backups and exclusive result writes | `guard_windows.go` (`replace`); `workspace.go` (`ApplyLocal`); `artifacts.go` (`retrieve`) | `TestWorkspaceBoundary` | `SECURITY.md` |
| Sync state, conflict checks, reviewed push and pull | `bridge.go` (`status`, `compare`, `pushOne`, `pullOne`, `ApplyBridge`); `projects.go` (`BindFolder`) | `TestCompareRules`, `TestBridgeRoundTrip` | `SECURITY.md` |
| Host-key pin and changed-key behavior | `ssh.go` (`Connect`) | `TestLoopback` | `SECURITY.md` |
| Typed run setup plans and approval decisions | `profiles.go` (`makePlan`, `confirmStep`, `executeProfile`); `agent.go` (`approve`, `Decide`) | `TestVerifiedDraft`, `TestSalesAnalysis`, `TestPermissions` | `SECURITY.md`, `docs/ARCHITECTURE.md` |
| Default offline, request policy, filtering and Strict review | `main.go` (`newApp`); `privacy.go` (`checkModel`, `review`, `filter`); `model.go` (`validate`, `request`) | `TestPrivacyModes`, `TestLoopback` | `SECURITY.md`, `docs/PRIVACY.md` |
| One-shot diagnosis: no tools, history, memory, metadata or persistence | `assist.go` (`AssistOnce`, `assistSystemPrompt`) | `TestAssistOnceOffline`, `TestAssistOnceLocal`, `TestAssistOnceRejectsInvalidInput`, `TestAssistOnceStrictApproval`; `ui/state.test.ts` (`keeps one-shot diagnosis independent from old history and memory`) | `SECURITY.md`, `docs/PRIVACY.md`, `docs/ARCHITECTURE.md` |
| Doctor fixed probes and bounded version parsing | `doctor.go` (`Doctor`, `doctorProbe`, `parseDoctorTools`, `safeDoctorVersion`) | `TestDoctorOffline`, `TestDoctorBusy`, `TestDoctorConnected`, `TestParseDoctorTools` | `SECURITY.md`, `docs/ARCHITECTURE.md` |
| Bundled sample extraction | `demo.go` (`Example`, `extractDemo`) | `TestExampleRejectsBeforeDocuments`, `TestExtractDemoPrivateCopies` | `SECURITY.md`, `docs/ARCHITECTURE.md` |
| DPAPI envelope and credential separation | `privacy.go` (`protect`, `readWorkspace`, `saveWorkspace`); `main.go` (`secretKey`, `secret`, `storeSecret`) | `TestDPAPIFailureClosed`, `TestLoopback` | `SECURITY.md`, `docs/PRIVACY.md` |
| Bounded output and best-effort secret screening | `ssh.go` (`capped`, `execSSH`); `profiles.go` (`runOutput`); `privacy.go` (`filter`); `detect.go` (`scanSource`) | `TestContext`, `TestSensitiveTail`, `TestPrivacyModes`, `TestIgnoreAndDetect` | `SECURITY.md`, `docs/PRIVACY.md` |

These are regression tests and local fixture checks, not an independent audit or proof of live-guest behavior. See [validation](VALIDATION.md) for the verified environment and remaining gaps.
