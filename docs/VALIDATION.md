# Validation · 0.6.0 focused preview

Observed on Windows x64 on 2026-12-25 in the `refocus/v0.6-core` worktree.
These are local observations, not a claim that GitHub Actions has run or that
every Linux guest/tool path works. The 0.5 validation record remains in Git
history; it is not evidence for this focused scope.

## Reproduce on Windows x64

Use PowerShell 7, Go 1.27.5, Node 24, npm, Python 3 and WebView2. From a fresh
clone use Go on `PATH`; this checkout also has a private tool copy at
`.tools/go/bin`. Close VMBridge before replacing its executable.

```powershell
./build.ps1 -IncludeMavenFixtures
./scripts/test-maven.ps1
```

The build runs `npm ci`, the Vitest suite, TypeScript/Vite, Go tests under the
Maven opt-in, `go vet`, the production Go build, third-party notices, and the
release-document copy. Without the switch, `TestMavenRun` skips. The Maven
fixture needs JDK tools, `mvn.cmd`, and the cached plugins named in
[RELEASING.md](RELEASING.md); it never downloads missing dependencies.

`TestGuestVariableCheckWithGitShell` uses only its temporary script and
synthetic environment values. `TestBridgeRoundTrip` runs the repository's
shipping example only in a temporary folder and expects its deliberate first
failure. Never run broad Python test discovery over the checkout. The
`VMBRIDGE_LIVE=1` check in the regular test suite remains limited to local
VMware discovery and host-key negotiation before login. Never snapshot or
revert a real VM in automated tests.

## Checked locally

- **58 top-level Go tests passed** with `VMBRIDGE_MAVEN=1` on Go 1.27.5. The
  junction subtest passed; the symbolic-link subtest skipped because this
  Windows session cannot create one. No race build was run.
- **14 Vitest cases in 4 files passed.** `tsc --noEmit`, Vite production build
  and `go vet .` passed. The full `./build.ps1 -IncludeMavenFixtures` completed.
- **GitHub Actions passed.** The [Windows build run 51803752466](https://github.com/JayChin0129/VMBridge/actions/runs/51803752466)
  passed on commit `8ea15df`, including the clean-checkout `build.ps1` step.
  The default workflow skips the opt-in Maven fixture, so that green run is not
  evidence for `TestMavenRun`; that test passed in the local Maven-enabled run.
- **The production UI was opened and inspected.** The Environment check modal
  rendered real Doctor results through the narrowed Wails `PublicAPI` binding,
  including the saved Ubuntu guest's SSH/SFTP/Python/pip/venv states described
  below. Simulated Wails bindings are not used as evidence here.

### Real guest check

One owner-authorized manual check used the existing saved, host-key-pinned SSH
profile against an already running guest. The encrypted workspace was copied to
a temporary local directory; no original workspace record or credential was
changed. The guest was:

- Ubuntu 22.04.5 LTS, Linux 6.8.0-136-generic x86_64;
- Python 3.10.12 and pip 22.0.2; `venv`/`ensurepip` was not available.

The check opened the shipping example in a temporary workspace, created a new
remote `VMBridge-*` folder through the normal reviewed-binding API, and ran the
default Python setup (`main.py`, `python3`, `output/`, no venv):

1. SSH login and SFTP upload succeeded. The File changes plan contained only
   the two example files.
2. The first run was approved (`check_environment`, `run_python`) and exited 1
   with `AssertionError`, as intended by the boundary bug. No result was listed.
3. `main.py` was changed only in the temporary local copy through
   `ReviewLocal`/`ApplyLocal`, with a retained backup. No guest source was
   hand-edited.
4. The second run was approved (`sync`, `check_environment`, `run_python`);
   it exited 0, reported the successful three checks, and listed exactly
   `output/shipping.csv` as the changed artifact.
5. The CSV was previewed and pulled through `ArtifactFile`; the isolated local
   copy had the expected CSV contents. The owned remote `VMBridge-*` folder was
   then removed through that SSH session.

Doctor read-only output on the same guest showed SSH/SFTP available, Python
3.10.12 and pip 22.0.2, and sha256sum 8.32/awk present. It marked `venv`, Java
and Maven as not detected. No snapshot, service forwarding, metrics, PTY,
package install, Maven build, external model request or system-service change
was performed.

## Not yet verified

- A second Ubuntu/Debian/RHEL guest or a different SSH server, and a
  fresh-clone build on a non-CI developer machine with no prebuilt `ui/dist`.
- Creating a virtual environment, installing packages from `requirements.txt`
  or a Python package, and running Linux Maven/custom scripts on a real guest.
  The observed Ubuntu guest lacked the `venv`/`ensurepip` module; Doctor reports
  that limitation, and the example deliberately declares no dependencies.
- A real external model provider, real cloud strict review, and model-assisted
  diagnosis beyond local HTTP fixtures. The model path remains optional and is
  off by default.
- Windows Maven/Wrapper packaging (deferred), installed IDE launch, Explorer
  drop gestures, a signed executable, and macOS/Linux hosts.
- Lab capabilities removed from the default UI (metrics, service forwarding,
  snapshots/restore, general chat/agent loops) are not part of the supported
  preview and are not validated for release.

See [THREAT-MODEL.md](THREAT-MODEL.md) for the trust assumptions and
[RELEASING.md](RELEASING.md) for the manual release procedure.
