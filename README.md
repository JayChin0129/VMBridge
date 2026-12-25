# VMBridge · 0.6.0 preview

**Develop on Windows. Run on Linux.** · [简体中文](README.zh-CN.md)

A local-first AI development workspace for Windows x64 and Linux guests. Keep editing in IntelliJ IDEA, PyCharm or VS Code. Open a folder before connecting a VM. Review the sync, run a saved profile, then bring the results back. This workflow works with AI offline.

**Your Code. Your Machine. Your Rules.**

## Try your project

1. Start `build/VMBridge.exe` (or `VMBridge.exe` from the extracted bundle) on Windows with WebView2. Choose a dedicated folder on a fixed drive, or drop it into the window. Review files and proposed edits locally.
2. Connect a running VMware guest or enter an SSH endpoint. Verify the exact host fingerprint independently. The guest needs SSH and SFTP. No guest AI installation or background agent is required.
3. Review the first upload, or create only the guest directory for a Windows Maven build. Check exclusions and avoid secrets. Later syncs compare the common version and both copies.
4. Choose **Profiles**. Select a script or Maven build, review the plan and test it. After a successful run you can save it. **Run** starts the default profile in one click. New uploads, execution and higher-risk steps still require review.
5. Inspect logs and local diagnostics. Preview changed results, then confirm retrieval. A tracked guest text fix uses a separate diff and backup.

| Workflow | What the preview supports |
| --- | --- |
| Python | Entry selection, interpreter and virtual environment checks, approved pip operations, bounded result discovery |
| Java | Maven on Windows or Linux, optional Windows wrapper, executable JAR selection and upload, foreground execution and port indication |
| Custom | A synced script with an approved guest interpreter, separate arguments and optional guest variable names |
| Windows–Linux service bridge | Inspect one selected Windows TCP port. Explicitly forward a loopback service through a temporary reverse SSH tunnel |
| Bring your own AI | Offline by default, loopback-only local AI, or a compatible cloud API. Review filtered request bodies and optionally approve each submission |
| AI-assisted diagnostics | Review a short error draft or select a source excerpt. A JSON profile proposal opens an editable form. Only a user-started plan runs |

## Build and limitations

Use PowerShell 7, Go 1.27.5, Node 24, npm and Python 3 on Windows x64. Run `./build.ps1`. Keep the executable, license and third-party notices together. The preview is unsigned.

Windows programs and project builds have the user's privileges. Review third-party code and downloads separately. Only trusted guests should receive files or forwarded services. VMware snapshots remain experimental. Local validation used real Windows tools with loopback SSH/SFTP and model fixtures. Live Linux, external providers and snapshot restore require separate validation.

[Quick start](docs/QUICKSTART.md) · [Privacy](docs/PRIVACY.md) · [Security](SECURITY.md) · [Architecture](docs/ARCHITECTURE.md) · [Validation](docs/VALIDATION.md) · [MIT](LICENSE)
