# VMBridge

**Write on Windows. Test in Linux. Bring back the fix.** · [简体中文](../README.zh-CN.md)

VMBridge links a Windows project folder to a Linux VM you already have. Keep your editor. Review the files that changed, run a test over SSH, and pull a guest-side fix back into the original folder as a reviewed diff.

**Windows x64 · VMware Workstation · MIT · 0.5.0 preview**

```mermaid
flowchart LR
    A[Windows folder] -->|Reviewed changes| B[Linux VM]
    B --> C[Run tests]
    C -->|Failure| D[Review with AI]
    D -->|Approved fix| B
    C -->|Pass| E[Review file diff]
    E -->|Pull one file| A
```

No AI installation inside the guest. Sync, testing, reviewing diffs and pulling changes work without a model key.

## Try a failing test

1. Start a Linux VM with OpenSSH, SFTP and Python 3. On Windows 10/11 x64 with WebView2, open **VMBridge.exe**. For automatic IP discovery enable VMware Tools or open-vm-tools. Manual SSH addresses work too.
2. Enter an SSH username, port and password or absolute local key path. Independently verify the host key from the guest console. For Ed25519, use `ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub`. Match the negotiated key type.
3. Click **Try example**. This creates a private local copy of the [shipping example](../examples/shipping). Review the two files, then bind and upload.
4. Click **Sync & test**. Confirm `python3 -m unittest discover`. One of three checks should fail. Delivery should be free at exactly $50.00.
5. Choose **Ask AI to diagnose** to draft an editable prompt. Review it, send it and approve the guest-side edit if appropriate. Alternatively, in the guest copy of main.py change `> 5000` to `>= 5000` yourself.
6. Run the guest tests again. Once they pass, open **Compare & pull**, inspect the changed line, and confirm the Windows replacement. The previous file is backed up beside the original.

## Use your own project

Drop one folder on the sidebar, name the project, check the file list and confirm the binding. Each binding creates a fresh guest directory. Keep using **Sync & test** for incremental transfers. Legacy 0.4 projects need one new binding. Their existing guest directories are left intact.

| Action | What happens |
| --- | --- |
| Sync & test | Compare both copies against a saved SHA-256 baseline. Upload added or locally changed files after review. Conflicts and missing tracked guest files block pushes. |
| Run guest copy | Review an editable command, then execute it in the guest project directory. See the exit code, elapsed time and bounded output. No model call. |
| Ask AI | Stage a short log excerpt and command in the composer. The provider receives the request only after you send. |
| Pull change | Individually review tracked guest edits. Keep a local backup before replacing the file. |

Suggestions cover Python, Node.js, Go, Maven, Gradle, Rust and Make. Dependencies are not installed automatically. Use a trusted noninteractive command, up to 45 seconds. Project scripts can execute arbitrary code. Success means the command exited with zero. It does not guarantee test coverage.

**Boundaries** · User-triggered sync, no background mirror. No automatic deletions. Extra guest files may affect results. Newly created guest files are not imported. Pull supports tracked UTF-8 text up to 96 KiB and 3,000 line breaks. Empty directories, links, dotfiles, common keys and some dependencies are skipped. Root .gitignore and .vmbridgeignore patterns are applied on a best-effort basis. Check the list for secrets. Limit 10,000 files / 512 MiB. Existing-file replacement requires OpenSSH POSIX rename support.

## AI and safety

Configure an OpenAI-compatible base URL, model and optional key from the model menu. Presets include OpenAI, DeepSeek, Ollama and LM Studio. Only loopback HTTP is allowed. Use Chat for questions, Assist for fixed checks or Always ask for per-tool review. Full access grants broader guest authority for one task, including network and file changes. Project sync and pull have their own confirmations.

VM memory retains environment facts and project conversations. Model tasks have adjustable limits and bounded history. Manual PTY input stays separate. VMware checkpoints are experimental, may consume substantial disk space and cannot replace backups. Revert discards later changes.

## Build

On Windows x64 with PowerShell 7, Go 1.27.5, Node 24, npm and WebView2, run `./build.ps1`. Python 3 on PATH enables the end-to-end example test. The build installs locked frontend dependencies, tests, bundles the UI, runs Go tests and vet and creates build/VMBridge.exe with notices. The UI must be built before standalone Go tests.

[Security](../SECURITY.md) · [Architecture](ARCHITECTURE.md) · [Validation](VALIDATION.md) · [Contributing](../AGENTS.md) · [MIT](LICENSE)

Unsigned local preview. The automated integration fixture uses a loopback SSH/SFTP server. Live provider, guest and snapshot testing remains separate.
