# VMBridge · 0.6.0 preview

**Keep your Windows editor. Send reviewed files to an existing Linux VM, run a saved setup, and bring the results back.** · [简体中文](README.zh-CN.md)

VMBridge is a controlled execution and acceptance layer between Windows and a Linux guest, not an IDE, a VM manager, or a general-purpose agent. Python is the primary workflow; Maven and custom scripts remain secondary. AI is optional and limited to single-shot text diagnosis: there is no chat loop, no agent, and no automatic tool execution. The core workflow works with AI offline.

![The running VMBridge app connected to an Ubuntu guest with the shipping sample selected; private host identifiers and the local path are redacted](docs/assets/core-workflow.png)

*Screenshot from the running 0.6.0 preview; personal host identifiers and the local path are masked.*

[Why VMBridge](docs/COMPARISON.md) · [Roadmap](docs/ROADMAP.md) · [Validation](docs/VALIDATION.md) · [Contributing](CONTRIBUTING.md) · [Security](SECURITY.md)

> **Release status:** 0.6.0 is an unsigned focused preview, published as a GitHub prerelease on 2026-12-25. Download the archive from [GitHub Releases](https://github.com/JayChin0129/VMBridge/releases/tag/v0.6.0). Check [docs/VALIDATION.md](docs/VALIDATION.md) for the exact verification record and limits.

## Why VMBridge

- **Keep your editor and the VM you already have.** Edit a dedicated project folder on a fixed Windows drive, then connect to an already-running Linux guest over SSH and SFTP. VMBridge does not provision VMs, install a guest daemon, or run a local web backend.
- **Review before files cross the boundary.** The first upload lists the eligible files that will be sent. Later syncs compare both copies with a common baseline: conflicts block the transfer, deletions are not propagated, and an approved local replacement keeps a backup. A tracked guest-side text change is pulled only after its diff is reviewed.
- **Review the run, then check what changed.** Python is the primary workflow, with interpreter and virtual-environment checks, optional approved dependency installation, a visible step plan, bounded logs, and an exit status. Changed files under the result rules can be previewed and retrieved into a separate `VMBridge-results/` folder. Maven and custom scripts remain secondary run setups.

## Quick start

Download the unsigned Windows x64 archive from [GitHub Releases](https://github.com/JayChin0129/VMBridge/releases/tag/v0.6.0), verify it against the included SHA-256 file, extract it, and run `VMBridge.exe`. WebView2 is required. To build from this checkout instead, install PowerShell 7, Go 1.27.5, Node 24, npm, and Python 3, then run:

```powershell
pwsh ./build.ps1
```

The build creates `build/VMBridge.exe`; it is generated output and is not present in a fresh clone. Close a running VMBridge before rebuilding. Test commands are in [CONTRIBUTING.md](CONTRIBUTING.md).

1. Launch the built app and open a dedicated local folder, or choose **Open example**. The bundled [shipping example](examples/shipping) is copied to a separate editable folder; its `main.py` runs three unittest checks and deliberately starts with one failing free-shipping boundary check. You can inspect local files and review edits before connecting.
2. Start a trusted Linux guest with SSH and SFTP. Connect through VMware Workstation discovery or an SSH endpoint, verify the host fingerprint independently, then review and approve the first upload. Environment check (Doctor) can report host and connection prerequisites without changing them.
3. Open **Run setup**, review the generated Python plan, and choose **Run & verify**; the first run may ask for several approvals. For the shipping example, the new setup starts with `main.py`, `python3`, and result rule `output/`, with `.venv` off because there are no declared dependencies. The first run intentionally fails one of the three unittest checks and exits with status 1; the failed new setup is saved automatically. Fix the free-shipping boundary in `main.py`, review and confirm that local edit, then rerun the saved setup. A successful run writes `output/shipping.csv`, which you can preview and pull from **Results** into its own `VMBridge-results/` subfolder.

Environment check is a read-only first stop: it inspects the active SSH/SFTP connection and the tools the primary workflow needs. The screenshot below is from the same running preview against the recorded Ubuntu guest.

![VMBridge Environment check showing SSH, SFTP, Python and pip available, with venv, Java and Maven not detected](docs/assets/environment-check.png)

## The core loop

**Local project → reviewed sync → structured run setup → logs and exit status → review and retrieve results.**

| Stage | What is reviewable |
| --- | --- |
| Local workspace | Project folder, eligible files, local text edits, diff, and backup |
| Guest execution | Host key, bound VM/project, first upload, later sync changes, and Python run-setup steps |
| Acceptance | Bounded log tail, exit status, result rules, changed artifact list, and separate retrieval |

Maven and custom script run setups are retained but sit outside the primary first-run path. Windows Maven/Wrapper packaging is deferred for now. The default interface also removes general chat and agent workflows, history and memory, VM metrics, service forwarding, snapshots, and thread management. Terminal and direct command execution are not in the supported renderer binding; the old engine code stays outside the supported interface. See [CHANGELOG.md](CHANGELOG.md) and [docs/ROADMAP.md](docs/ROADMAP.md).

## Optional diagnosis only

AI is off by default. The only model-backed feature in the focused preview is an optional **single-shot text diagnosis** (`AssistOnce`) of text you explicitly supply. It returns text only: it does not call tools, run commands, change files, or start an agent loop, and it keeps no chat history or memory. Read the input before sending it. Pattern-based redaction can miss secrets, so do not send credentials. Details are in [docs/PRIVACY.md](docs/PRIVACY.md).

## Comparison at a glance

| Nearby category | Examples | VMBridge's position |
| --- | --- | --- |
| Remote IDE or native Linux environment | VS Code Remote Development, WSL | VMBridge is not an editor. It keeps the Windows project local and makes transfer, execution, and acceptance explicit. |
| Reproducible environments | DevPod, Coder | VMBridge does not build environments or provision containers; it connects to an existing VM. |
| VM lifecycle | Vagrant, Multipass | VMBridge does not create, provision, or reset VMs. |
| Fast synchronization | Mutagen | VMBridge offers reviewed, baseline-aware sync tied to execution and acceptance, not the fastest continuous mirror. |
| AI coding agents | OpenCode, OpenHands, Cline | VMBridge is not an autonomous coding agent. Its optional model use is a single text diagnosis with no automatic tools. |

See [docs/COMPARISON.md](docs/COMPARISON.md) for the detailed positioning and non-goals. Other projects' star counts and feature sets change over time; they are not quality scores.

## Validation and boundaries

Verification status lives in [docs/VALIDATION.md](docs/VALIDATION.md). One owner-authorized check on an Ubuntu 22.04.5 guest passed real SSH/SFTP upload, the deliberate Python failure, a reviewed local fix, a passing rerun and CSV pull; a GitHub-hosted clean-clone build also passed. Creating a venv, installing dependencies, Linux Maven, external model requests and a wider guest matrix remain unverified. Do not treat loopback fixtures as a real guest result.

- Use a dedicated project folder on a fixed drive, a trusted disposable Linux guest, and an unprivileged guest account. This is not a sandbox for untrusted repositories.
- Builds, scripts, dependency installation, and external editors can execute code with your Windows or guest account's privileges and may access the network. Turning AI offline does not stop those processes from using the network.
- Key-pattern redaction, file exclusions, and conflict checks are heuristics with limits. Do not rely on them as a substitute for reviewing files and output. Backups and retrieved results are not a distributed rollback system.
- The preview is unsigned. VMBridge is not a backup product.

The trust assumptions are described in the [threat model](docs/THREAT-MODEL.md) and [SECURITY.md](SECURITY.md).

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md) before changing code or docs. Use the issue templates for reproducible bugs and concrete workflow proposals; report security or privacy problems privately as described in [SECURITY.md](SECURITY.md), not in a public issue. General questions and contributions are welcome in English or Chinese.

[MIT License](LICENSE) · [Third-party notices are generated into the build](scripts/notices.ps1) · [Changelog](CHANGELOG.md)
