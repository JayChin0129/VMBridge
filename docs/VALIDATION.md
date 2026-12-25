# Validation · 0.6.0 preview

## Reproduce on Windows x64

Use PowerShell 7, Go 1.27.5, Node 24, npm, Python 3 and WebView2. From a fresh clone use Go on PATH. This checkout also has a private build-tool copy at .tools/go/bin. Close the application before replacing the executable.

```powershell
Push-Location ui
npm.cmd test
npm.cmd run build
Pop-Location
go test -count=1 .
go vet .
./build.ps1
```

For Maven integration, use a JDK with javac, mvn.cmd and a populated local Maven cache. In the test shell, set `$env:VMBRIDGE_MAVEN='1'` and run `go test -v -count=1 .`. The generated project sets Maven offline with empty settings. The fixture uses resources 3.3.1, compiler 3.13.0, surefire 3.5.2 and jar 3.4.2. It does not install missing dependencies. Without the flag, TestMavenRun skips. TestGuestVariableCheckWithGitShell looks for bin/sh.exe in the Git for Windows installation and skips when unavailable. It runs only the test's temporary script with synthetic environment values.

TestBridgeRoundTrip runs the deliberately failing example only in an isolated folder. A fixture fixes the threshold before rerunning. Never run broad Python test discovery against the repository. The optional VMBRIDGE_LIVE=1 check is limited to local vmrun discovery and host-key negotiation before login. Never automate snapshots or restore on a real VM.

## Checked locally

47 top-level Go tests passed with offline Maven enabled, including the reparse test with its junction subtest. The symbolic-link subtest skipped because Windows denied creation. All 13 Vitest cases passed. TypeScript, Vite and go vet passed. These results are local and do not establish CI or live guest status.

| Scenario | Evidence and boundary |
| --- | --- |
| SalesAnalysis | A temporary Windows workspace, actual Python 3.10.4, two CSV runs, one changed source on repeat, explicit pull, approval denial, separate approved automatic retrieval, verified draft save and no model request. Guest interpreter probes are fixtures. A log imitating a build marker could not add a build to the displayed steps |
| Maven | Windows JDK 8 and Maven 3.9.14 packaged a temporary project from cache. Source-free binding, JAR manifest, SFTP upload, actual Java process, loopback TCP check, SSH channel termination and rerun were exercised. The fixture maps TERM to the process it started. Separate parser tests covered nested properties, cycles, Spring Boot dependencies and malformed XML |
| Service bridge | A real temporary Windows TCP listener with a loopback SSH fixture. Tested bytes both ways, port conflicts, owner and source checks, simulated unsafe binding, cancellation, disconnect and manual close. Linux procfs output was simulated |
| Security | Windows path/device cases, directory replacement, junction swap, hard links, stale edits, backups, blocked sensitive tails, DPAPI migration and bad ciphertext. Local HTTP fixtures checked AI offline, redirect refusal, strict review, body bytes, compressed evidence, provider and guest context isolation |
| Guest variable references | Git for Windows sh ran a synthetic custom script with two exported names. A missing name stopped the script before execution. No real guest secrets were used |
| UI | Headless Edge with simulated Wails bindings exercised empty and small layouts, workspace files, run profiles, expanded plans, structured log progress, dark settings and the approval overlay. No provider credentials or real project data were involved |
| Windows launch | The production executable created a hidden Wails window titled VMBridge and an msedgewebview2 child under isolated application data. A window close request exited with code 0. Interactive UI testing used the separate simulated bindings above |

## Not yet verified

Live Linux login, PTY, real venv/pip and Linux Maven installation or build, real sshd forwarding and remote signals, OpenSSH rename and GNU checksums, Explorer drop gestures, installed IDE launch, external provider repair and VMware snapshots need separate verification. The Windows race build was unavailable with the installed 32-bit GCC. Do not treat a listening port as application health or a snapshot as a full backup.

实际 Windows 工具链已验证。SSH/SFTP 服务端、模型接口和 Linux 系统响应使用回环夹具。未连接真实客户机，未运行真实依赖安装，未修改系统服务，未创建或恢复快照。
