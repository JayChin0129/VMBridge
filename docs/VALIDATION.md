# Validation · 验证范围

## Local checks for 0.5.0

The Windows build was tested from a clean source archive. The suite passed 15 Go tests and 5 Vitest tests, plus TypeScript compilation and Go vet. The executable launched in an isolated Windows profile. These are local results. See the [Windows workflow](https://github.com/JayChin0129/VMBridge/actions/workflows/windows.yml) for CI status.

| Area | How it was checked |
| --- | --- |
| Discovery | Workstation 17.6 reported a running guest with an IP and a reachable SSH port. The SSH negotiation was stopped at host verification before login. |
| SSH and AI tools | Loopback SSH and HTTP fixtures exercised host key rejection, temporary credential reuse, streamed calls, output bounds, approvals, cancellation and budget continuation. |
| Project Bridge | A temporary Windows folder and an in-memory SFTP server exercised binding, incremental upload, diff review, pull, local backup, conflict detection and persistence. |
| Python example | A real Python interpreter ran the shipping tests in a temporary folder. One failed at the threshold. After the test fixture corrected the comparison, all three passed. No live model was involved. |
| UI | A headless Edge check with simulated desktop bindings covered review, diff, run and prompt drafting. |

## Reproduce

Run `./build.ps1` on Windows with Python 3 on PATH. With the UI already built, run `go test -v -count=1 -run TestBridgeRoundTrip .` to inspect the example integration test. The test server accepts only the fixed Python example command. The optional environment flag `VMBRIDGE_LIVE=1` enables live VMware discovery and a pre-authentication host key check.

## Still to verify · 仍待实机验证

Real guest login and PTY, VMware snapshot creation and restore, actual provider-driven repair, Explorer drop gestures, GNU sha256sum on Linux and OpenSSH replacement behavior require separate end-to-end testing. Use a disposable guest.

Windows 本地已从干净源码构建并启动。15 项 Go 测试、5 项前端测试、类型检查和 go vet 通过。项目闭环采用本机 SSH/SFTP 测试服务和真实 Python 解释器。运费示例由测试夹具修正，并非外部模型自动修复。真实客户机登录、交互终端、模型联调、资源管理器拖放、Linux 快速校验、OpenSSH 替换文件和快照恢复仍需在可丢弃的虚拟机上验证。
