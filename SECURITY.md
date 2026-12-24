# Security and privacy

This preview is intended for the user's own development VMs. Use a dedicated, unprivileged guest account. Treat guest software, files, prompts, model output and remote terminal control sequences as untrusted. Report issues privately to the maintainer with synthetic reproduction data. Never attach credentials, workspace JSON, terminal dumps or VM images.

## Boundaries

- The Go process owns SSH, host-key checks, approvals, credential access and VMware operations. First use and changed fingerprints require independent verification. A changed key cannot receive the saved password automatically. A manually trusted replacement can inherit local history, so never reuse an identity for a different guest.
- Windows Credential Manager stores generic entries under VMBridge/ssh/ and VMBridge/model/. Private keys remain at their local paths. A key is scoped to the configured model URL. Other software running as the same Windows user may access credentials. The SSH guest receives authentication material appropriate to the selected method, never the provider key.
- %APPDATA%\VMBridge\workspace.json contains plaintext addresses, usernames, key paths, fingerprints, model settings, environment notes, redacted task excerpts, action types, return codes and checkpoint associations. Protect it and exclude it from sharing. To reset, close the app, remove that file and remove corresponding VMBridge entries from Windows Credential Manager. Old entries may remain after configuration changes. VMware snapshots must be managed separately.
- No app telemetry. Chat sends the prompt and system instructions. Tool modes additionally share matching facts, model tool arguments and bounded results with the configured endpoint. A tool may look up other local facts by exact name. Never store secrets in memory, URLs or prompts. Pattern redaction is incomplete, especially for partial files and encoded data. Check requested paths and commands before approval.
- Chat cannot execute. Assist auto-runs only fixed system checks, exact allowed command strings and local memory lookup. Other operations including arbitrary file reads require approval. Agent can reuse an explicitly approved identical operation once. Duplicate and round limits apply. Model text cannot approve actions. Terminal commands are entered by the user directly and have full SSH account privileges. No sudo automation. Shell quoting cannot protect against dangerous commands that you approve.
- Stop cancels local work and attempts to interrupt a running channel. Detached jobs may survive. A failed or interrupted snapshot can still complete in VMware. Verify manually. The 5 GiB free-space floor only checks the VMX volume and does not estimate required space. Snapshot rollback can destroy work. Keep independent backups.

See [Go SSH](https://pkg.go.dev/golang.org/x/crypto/ssh) and [Windows credential API](https://learn.microsoft.com/en-us/windows/win32/api/wincred/nf-wincred-credwritew).
## 0.2.0 data changes

Workspace JSON now retains redacted user prompts and assistant replies, project names and latest remote paths in plaintext. A follow-up shares up to five clipped prior turns with the current provider, even after changing models. Project context includes its name and latest remote path. Upload sends only reviewed files over the authenticated SFTP channel. Exclusions are best-effort. Review the manifest for secrets and avoid selecting broad directories. No automatic rollback or cleanup.
## 0.4.0

Full access lets the model execute subsequent commands without further review under the SSH account, including network access and destructive changes. Never enable it on untrusted input. Windows upload and snapshot restore are separate. Budget stops may persist clipped, redacted tool evidence in plaintext for continuation. Continuing shares that evidence with the selected provider and requires fresh approvals.

## 0.5.0 project boundary

The plaintext workspace now includes local folder paths, per-file SHA-256 baselines, command text and the most recent clipped result per project. The AI metadata allowlist excludes the local path, baseline and run log. Clicking Ask AI drafts an excerpt. Review it before submission. The model can still request guest file reads under the configured policy.

Sync compares after a user request. A fixed GNU sha256sum command checks guest paths, with SFTP reads as fallback. Avoid concurrent writers. Per-file checks and temporary replacements cannot prevent all races or undo partial transfers. The VM and host are assumed to be under your control. Ignore rules are best effort. The app does not perform malware scanning. Review project scripts including package hooks and Make targets before running. The command review dialog authorizes direct SSH execution independently from the AI tool policy. No VM snapshot is created automatically by manual runs. The local .vmbridge-*.bak original can contain sensitive source. Local originals, backup files and embedded demo copies are not removed by project deletion.
