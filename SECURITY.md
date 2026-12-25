# Security and privacy · 0.6 preview

Use a trusted, disposable development guest and an unprivileged account. Report problems privately with synthetic reproductions. Exclude workspace files, paths, terminal transcripts, VM images and all credentials.

## Windows

- Authorize a dedicated fixed-drive folder. The Go backend checks its volume, file ID and creation time, denies special paths, opens components without following reparse points and pins directories during operations. File handles are checked for canonical path, type and link count. Operations reject stale identities, edits and review tokens.
- Sync excludes hidden items, selected keys, credential and cache names, detected secrets and NUL-containing files. Rules are heuristic. Inspect the manifest and avoid concurrent writers. Ignore files control upload separately from local access. Previously uploaded copies remain on the guest even after exclusions change.
- Small local text changes require a diff. Originals move to a same-directory `.vmbridge-*.bak` file, including on deletion. A write failure may leave the backup and an incomplete new file. Restore manually. Pulled results use unique subdirectories and exclusive creation. CSV, spreadsheets, archives and code may be hazardous when opened externally.
- These checks constrain VMBridge file operations. Same-user malware, elevated processes, unusual filesystems and concurrent changes remain risks. Local Maven, Wrapper, IDE and default applications can execute code as the Windows user. Review the repository, dependency sources, selected executable and PATH first. No arbitrary Windows shell tool is exposed to the model.

## Host and execution

- Verify fingerprints independently at first use and after a change. A saved password cannot automatically authenticate a changed key. Binding uses VM ID, SSH user and host fingerprint. Account or key changes isolate environment context. A reused VMX path can still identify a different machine. Avoid reusing profiles for unrelated guests.
- Model tools accept schema-checked calls. Chat has no execution. Assist only auto-approves fixed probes, exact read-only command strings and enabled memory lookups. Agent may repeat an identical approved action within a task. Other shell commands need review. Commands the user approves have SSH account privileges. Treat model output, tools, logs, project files and terminal control sequences as untrusted.
- Profile plans never execute historical model text. Dependency installation and project builds can fetch and execute code. The saved settings convey no continuing approval. Optional guest variable references check nonempty exported names before execution. Profile arguments must contain no secrets. Guest scripts, plugins and child processes may read or log their environment. Direct guest commands, tracked file pull and reverse forwarding have separate consent. Stop cancels work and attempts to interrupt the foreground channel. SSH servers may ignore signals. Detached jobs and partially completed transfers can remain.
- One temporary TCP tunnel targets a selected Windows IPv4 loopback service. VMBridge verifies the listener owner and the guest loopback binding via Linux procfs. Server configuration can override the requested address. Unverified listeners are rejected before data relay. Other users on the guest may access loopback. Use service authentication. The application does not configure firewalls, database users or network exposure.
- VMware snapshots are experimental. Check space independently. The minimum free-space check does not estimate snapshot size. Restore requires typed confirmation and can destroy guest changes. Neither Windows files nor external databases are covered. Keep independent backups.

## Storage and model requests

See [privacy controls](docs/PRIVACY.md). Windows Credential Manager holds generic entries under VMBridge/ssh/ and VMBridge/model/. DPAPI protects the local workspace on save. Other software under the same Windows account may still gain access. Credentials and guest copies may survive record removal. A request already submitted cannot be recalled by Stop.
