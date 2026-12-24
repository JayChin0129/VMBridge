# VMBridge handoff

Read docs/VALIDATION.md first. Windows x64, Go/Wails v2 with embedded React. Keep this workspace AI-first. No guest daemon, local web server, analytics or automatic publication.

- Use PowerShell 7 and ./build.ps1. Use Go from PATH on a fresh clone. Close the running application before replacing its executable.
- For focused checks run npm.cmd test and npm.cmd run build in ui, then go test -count=1 . and go vet . in the root. VMBRIDGE_LIVE=1 opts into local vmrun discovery plus SSH host key acquisition without login. Never snapshot or revert a real VM during automated tests.
- Keep credentials out of files, logs, remote commands, fixtures and issue reports. Preserve exact host verification, VM identity checks, locked task ownership, default-deny shell approvals, cancellation, bounded context and structured tool calls. Re-run the loopback tests for changes to these boundaries.
- Generated output lives under build and ui/dist. Keep third-party notices with distributions. Do not publish automatically.

For the 0.5 bridge, retain per-host binding and never marshal an entire Project to the model. Keep a separate confirmation for pull and direct execution. TestBridgeRoundTrip uses Python 3 from PATH, temporary folders and a loopback server. Run the intentional failure example only as described, never as part of an unqualified Python test-discovery job.
