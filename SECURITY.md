# Security and privacy · 0.6 preview

VMBridge narrows selected file, execution and privacy risks; it is not a sandbox or a guarantee that project code is safe. The trust assumptions, provided controls and explicit non-guarantees are in the [threat model](docs/THREAT-MODEL.md). Only the workflows exposed by the default 0.6 UI and described in the [quick start](docs/QUICKSTART.md) are the supported surface.

Report security problems privately to the maintainer (for example through GitHub's private vulnerability-reporting feature if available), not a public issue. Use synthetic reproductions; exclude real workspace files, paths, logs, terminal transcripts, VM images and credentials.

## Supported 0.6 surface

The UI focuses on local workspace review, approved sync, run setups for Python, Maven and custom scripts, bounded logs and reviewed result retrieval. Optional AI is limited to a single text diagnosis. The read-only Doctor and embedded sample are convenience tools; they do not widen the guarantees here.

These are not supported 0.6 features: general Chat/Ask/Assist/Agent tool loops, AI drafting of run setups, chat-history reuse, environment memory, live VM metrics, reverse TCP forwarding, VMware snapshots and thread management. Legacy source for those experiments may remain in the tree, but it is not a default or supported path. Do not enable, expose or rely on it as part of the 0.6 security claims without a new review.

## Windows

- Authorize a dedicated folder on a fixed drive. The backend checks volume, file ID and creation time, denies special paths, refuses reparse points and hard links, and pins directory and file handles during operations. It rechecks canonical paths and root/edit identities and rejects stale edits and review tokens. These controls constrain VMBridge's own file operations only.
- Sync excludes hidden items, selected credential and cache names, detected secret patterns and NUL-containing files. Rules are heuristic: inspect the manifest before upload and do not rely on exclusions to remove secrets. Ignore files never delete previously uploaded copies. Do not edit the same files concurrently from another process.
- Small local text edits require a reviewed diff (up to 96 KiB / 3000 lines). An original is renamed to a same-directory `.vmbridge-*.bak` file, including on deletion. A failure can leave the backup and an incomplete new file; restore manually. Result retrieval uses unique subdirectories and exclusive creation. Opening CSV, archives or code externally may interpret or execute unsafe content.
- Same-account malware, elevated processes, unusual filesystems, debuggers and concurrent writers are outside this boundary. Local Maven, Wrapper, IDE and default applications run as the Windows user and may execute project code. Review the repository, dependency sources, selected executable and PATH first. The single-shot AI path has no Windows shell or file-write tool.

## Host and execution

- Independently verify the SSH host fingerprint on first use and investigate any change. A changed key cannot automatically use the saved password. Project bindings include VM ID, SSH user and host fingerprint; a reused VMX path can still identify a different machine. Use only a trusted, disposable guest and an ordinary, unprivileged SSH account.
- Run setups compile typed values into fixed steps; they never replay model or chat text. Dependency installation, project builds, direct guest commands and execution are separately reviewed. Windows Maven/Wrapper packaging is deferred, while legacy saved selections that remain visible keep their Windows-build review. Successful trial runs may be saved, but saved settings never carry approval into a later run. Stop cancels the operation and requests interruption; SSH servers may ignore signals, so detached jobs and partial transfers can remain. Verify the guest before retrying.
- Approved commands run with the SSH account's privileges. Guest scripts, build plugins and child processes can read their environment, access guest files and use the network. Guest variable references store names only and check that exported names are non-empty. Values never enter the run setup or review text, but the program or its logs may reveal them. Arguments must not contain secrets.
- Optional AI is a single text-diagnosis request with no tools. It receives no automatically attached chat history, environment memory, VM facts or local source files and does not execute commands or write chat history. You can place a command, a truncated log or selected text in the request; check the excerpt before sending. Model output, project files, logs and terminal control sequences are untrusted. See [privacy controls](docs/PRIVACY.md).
- VMBridge has no telemetry, listening HTTP backend or guest daemon. SSH, package managers, build tools, external programs and a locally hosted model process can use the network independently of the offline switch.

## Storage and model requests

Windows Credential Manager holds SSH passwords and model API keys under `VMBridge/ssh/` and `VMBridge/model/`. Workspace JSON is protected with DPAPI for the current Windows user; other software under that same account may still decrypt it. The first successful save writes the protected format after validating a temporary file, and older VMBridge versions cannot read it. Back up the old workspace before upgrading. A decryption failure does not reset the original. Removing a project does not erase guest files, results, backups or credentials.

AI is offline by default: offline mode blocks model requests made by the product, while package managers, builds, external programs and a local model process can still use the network. Cloud endpoints require HTTPS. Local-only mode permits loopback addresses only and pins `localhost` to `127.0.0.1` without proxies or redirects. Strict mode shows each filtered request body before POST, including compatible retries. The byte count covers the JSON body, not headers, TLS or provider billing. Pattern-based filtering is best-effort and can miss encoded, split, unlabelled or unknown secrets; it also produces false positives. Do not enter real credentials. A request already submitted cannot be recalled by Stop.
