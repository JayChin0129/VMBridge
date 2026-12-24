<p align="center"><img src="docs/banner.svg" width="100%" alt="VMBridge · Windows ↔ Linux VM"></p>

<p align="center">
  <a href="https://github.com/JayChin0129/VMBridge/actions/workflows/windows.yml"><img src="https://github.com/JayChin0129/VMBridge/actions/workflows/windows.yml/badge.svg" alt="Windows build"></a>
  <a href="https://github.com/JayChin0129/VMBridge/releases/tag/v0.5.0"><img src="https://img.shields.io/badge/preview-v0.5.0-14786e" alt="Preview 0.5.0"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-35546b" alt="MIT license"></a>
</p>

<p align="center">
  <a href="https://github.com/JayChin0129/VMBridge/releases/tag/v0.5.0"><b>下载 Windows 版 · Download for Windows</b></a>
  &nbsp; · &nbsp; <a href="README.zh-CN.md">中文指南</a>
  &nbsp; · &nbsp; <a href="docs/QUICKSTART.md">English guide</a>
  &nbsp; · &nbsp; <a href="SECURITY.md">Security</a>
</p>

## VMBridge · 在 Windows 写代码，在 Linux 测试，把修复带回来

把一个 Windows 项目文件夹拖进 VMBridge，绑定到已有的 Linux 虚拟机。改完代码后，点 **同步与测试**，只上传变动的文件。测试失败时可以把错误交给 AI 排查，修好后逐行核对差异，再把选中的文件取回 Windows。

Keep your editor on Windows and run your tests in the Linux VM you already use. VMBridge compares both copies, uploads changed files and shows the command’s exit code. If you fix a bug in the VM, review the diff and bring the file back to Windows.

**同步、测试和取回代码都不需要 API Key。** AI is optional. Nothing AI-specific needs to be installed in the guest.

## 一个边界条件，三条测试 · Try the shipping example

订单满 50 元免运费。49.99 元和 50.01 元的测试都通过了，为什么恰好 50 元时还在收运费？

Shipping is free on orders of $50 or more. Two tests pass, but the one at exactly $50 fails. The [bundled Python example](examples/shipping) lets you try the whole workflow without touching your own code.

1. **连接 · Connect** — 打开 VMBridge，连接带有 SSH、SFTP 和 Python 3 的 Linux 虚拟机。Verify the host fingerprint in the guest console.
2. **复现 · Reproduce** — 点「创建示例」，检查文件并上传。Choose **Try example → Sync & test** and run `python3 -m unittest discover`.
3. **修复 · Fix** — 请 AI 排查，或在虚拟机里手动改这一行。Ask AI to diagnose the failure or edit the guest copy of `main.py` yourself.

```diff
-    if subtotal_cents > 5000:
+    if subtotal_cents >= 5000:
```

4. **带回 · Bring it back** — 重跑测试，查看差异，确认取回。Run the tests again, then **Compare & pull**. VMBridge backs up the Windows original before replacing it.

## 日常开发 · Everyday development

| 功能 | 中文 | English |
| --- | --- | --- |
| **Project Bridge** | 比较两端与上次同步版本，双端冲突时停止覆盖。 | A shared baseline distinguishes local edits from guest fixes and flags conflicts. |
| **VM Memory** | 每台虚拟机单独保存工具版本、服务笔记和项目对话。 | Keep tool versions, service notes and conversations scoped to each VM. |
| **AI Workspace** | 审阅错误摘要后再发送，按任务选择审批方式和预算。 | Review the diagnostic prompt, choose tool permissions and set a task budget. |
| **Checkpoints** | 实验性 VMware 快照可关联任务，恢复需要单独确认。 | Experimental VMware snapshots are linked to tasks. Reverting requires confirmation. |

**项目识别 · Project detection** &nbsp; Python · Node.js · Go · Maven · Gradle · Rust · Make

**模型接入 · Optional AI** &nbsp; OpenAI · DeepSeek · Ollama · LM Studio · OpenAI-compatible endpoints

## 开始使用 · Get started

- **Windows 10/11 x64 + WebView2** — [下载便携包 / Get the portable ZIP](https://github.com/JayChin0129/VMBridge/releases/tag/v0.5.0)，解压后运行 `VMBridge.exe`。This preview is unsigned.
- **VMware Workstation** — 自动发现 IP 需要 VMware Tools 或 open-vm-tools。Manual SSH connections also work.
- **源码构建 · Build** — Windows PowerShell 7, Go 1.27.5, Node.js 24, npm. Install Python 3 for the integration example.

```powershell
git clone https://github.com/JayChin0129/VMBridge.git
cd VMBridge
./build.ps1
```

> [!IMPORTANT]
> 只运行可信项目。同步按需触发，不自动删除文件。取回仅适用于已跟踪的文本文件，快照不能替代备份。
>
> Run trusted projects only. Sync is manual. Deletions never propagate. Pull supports tracked text files. Keep independent backups.

## 参与项目 · Contribute

欢迎在 [Issues](https://github.com/JayChin0129/VMBridge/issues) 分享使用场景或复现步骤。请移除密钥、内网地址和私人项目内容。

Found a workflow that breaks? Include your Windows version, guest distribution and a minimal example. Please remove credentials, private addresses and source code you cannot share.

[验证范围 · Test coverage](docs/VALIDATION.md) · [架构 · Architecture](docs/ARCHITECTURE.md) · [更新记录 · Changelog](CHANGELOG.md) · [MIT](LICENSE)
