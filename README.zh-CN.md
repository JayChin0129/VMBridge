# VMBridge · 0.6.0 预览版

**保留 Windows 上的编辑器，把审查后的文件送进已有 Linux 虚拟机，按保存的运行配置执行，再带回结果。** · [English](README.md)

VMBridge 是 Windows 与 Linux 客户机之间的受控执行与验收层，不是 IDE、虚拟机管理器或通用 Agent。主线是 Python；Maven 和自定义脚本保留为次级路径。AI 可选，仅用于单次文本诊断：没有聊天循环，不充当 Agent，也不自动执行工具。核心流程无需 AI。

![正在运行的 VMBridge 已连接 Ubuntu 虚拟机，打开运费示例；私有主机标识与本地路径已遮盖](docs/assets/core-workflow.png)

*截图来自正在运行的 0.6.0 预览；个人主机标识和本地路径已遮盖。*

[为什么选 VMBridge](docs/COMPARISON.md) · [路线图](docs/ROADMAP.md) · [验证记录](docs/VALIDATION.md) · [参与贡献](CONTRIBUTING.md) · [安全边界](SECURITY.md)

> **发布状态：** 0.6.0 是未签名的聚焦版预览，已于 2026-12-25 作为 GitHub prerelease 发布。请从 [GitHub Releases](https://github.com/JayChin0129/VMBridge/releases/tag/v0.6.0) 下载压缩包；准确验证范围与限制以 [docs/VALIDATION.md](docs/VALIDATION.md) 为准。

## 为什么选 VMBridge

- **保留编辑器，也保留现有虚拟机。** 在 Windows 固定磁盘上的专用项目文件夹里编辑，再用 SSH 和 SFTP 连接已启动的 Linux 客户机。VMBridge 不创建虚拟机，不安装客户机守护进程，也不运行本地 Web 后端。
- **文件越过边界前先审查。** 首次上传会列出符合条件的文件；之后按共同基线比较两端，有冲突就阻止传输，不传播删除，确认覆盖本地文件时保留备份。已跟踪的客户机文本修改只有在查看差异后才能取回。
- **先看运行计划，再验收变化。** 主线是 Python：检查解释器和虚拟环境，经确认后才安装依赖；执行前可查看步骤，运行后有有上限的日志和退出码。符合结果规则的变化文件可预览并取回到独立的 `VMBridge-results/` 目录。Maven 和自定义脚本保留为次级运行配置。

## 快速开始

从 [GitHub Releases](https://github.com/JayChin0129/VMBridge/releases/tag/v0.6.0) 下载未签名的 Windows x64 压缩包，用随附的 SHA-256 文件校验后解压并运行 `VMBridge.exe`；系统需要 WebView2。也可以从当前代码自行构建：安装 PowerShell 7、Go 1.27.5、Node 24、npm 和 Python 3，然后运行：

```powershell
pwsh ./build.ps1
```

构建会在 `build/VMBridge.exe` 生成程序；它不在全新克隆中。重新构建前先关闭正在运行的 VMBridge。测试命令见 [CONTRIBUTING.md](CONTRIBUTING.md)。

1. 启动构建出的程序，打开固定磁盘上的专用项目文件夹，或点「打开示例」。随仓库附带的 [shipping 示例](examples/shipping) 会被复制为独立的可编辑副本；它的 `main.py` 可直接运行三项 unittest，但一开始故意有一项免运费边界测试失败。连接前可以查看本地文件并审查修改。
2. 启动已安装 SSH 和 SFTP 的可信 Linux 客户机。通过 VMware Workstation 发现结果或手动 SSH 地址连接，独立核对主机指纹，再查看并确认首次上传。环境自检（Doctor）只读报告本机和连接前提，不修改环境。
3. 打开「运行配置」，查看自动生成的 Python 执行计划，再点「运行并验证」；首次运行可能多次要求审批。示例的新配置默认填入 `main.py`、`python3` 和结果规则 `output/`，因没有声明依赖而不启用 `.venv`。第一次运行会故意让三项 unittest 中的一项边界测试失败，退出码为 1；失败的新配置会自动保存。到「文件」修正 `main.py` 中的免运费边界，审查并确认本地修改，然后重跑已保存的配置。成功后程序写出 `output/shipping.csv`，可在底部「结果」中预览并取回到独立的 `VMBridge-results/` 子目录。

环境自检是只读的起点：它检查当前 SSH/SFTP 连接和主流程需要的工具。下图来自同一个正在运行的预览，连接的是验证记录中的 Ubuntu 客户机。

![VMBridge 环境自检显示 SSH、SFTP、Python、pip 可用，venv、Java、Maven 未检测到](docs/assets/environment-check.png)

## 核心流程

**本地项目 → 审查同步 → 结构化运行配置 → 日志与退出码 → 审查并取回结果。**

| 阶段 | 可审查的内容 |
| --- | --- |
| 本地工作区 | 项目文件夹、符合条件的文件、本地文本编辑、差异和备份 |
| 客户机执行 | 主机指纹、绑定的虚拟机与项目、首次上传、后续同步变化、Python 运行配置的步骤 |
| 验收 | 有上限的日志尾部、退出码、结果规则、变化文件列表，以及单独取回 |

Maven 和自定义脚本的运行配置仍保留，但不在首屏主流程中；Windows Maven/Wrapper 打包暂缓。默认界面还移除了通用聊天与 Agent、历史和记忆、虚拟机指标、服务转发、快照和线程管理。终端与直接执行命令不再暴露给受支持的渲染绑定；旧引擎代码留在受支持接口之外。详见 [CHANGELOG.md](CHANGELOG.md) 和 [docs/ROADMAP.md](docs/ROADMAP.md)。

## 可选的单次诊断

AI 默认关闭。聚焦版中唯一的模型功能是 **单次文本诊断**（`AssistOnce`）：只分析你明确提供的文本，并且只返回文字，不调用工具、不执行命令、不修改文件、不启动 Agent 循环，也不保留聊天历史或记忆。发送前请阅读输入内容；基于规则的脱敏可能漏检，不要发送凭据。详见 [docs/PRIVACY.md](docs/PRIVACY.md)。

## 与相邻项目的区别

| 相邻类型 | 代表项目 | VMBridge 的位置 |
| --- | --- | --- |
| 远程 IDE 或原生 Linux 环境 | VS Code Remote Development、WSL | VMBridge 不是编辑器；它让 Windows 项目留在本地，并把传输、执行和验收显式化。 |
| 可复现环境 | DevPod、Coder | VMBridge 不构建环境、不配置容器，只连接已有虚拟机。 |
| 虚拟机生命周期 | Vagrant、Multipass | VMBridge 不创建、不配置，也不重置虚拟机。 |
| 快速同步 | Mutagen | VMBridge 主打与执行、验收绑定的审查式基线同步，不追求最快的持续镜像。 |
| AI 编程 Agent | OpenCode、OpenHands、Cline | VMBridge 不是自主编程 Agent；可选模型只能做单次文本诊断，不能自动调用工具。 |

定位与非目标详见 [docs/COMPARISON.md](docs/COMPARISON.md)。其他项目的 star 数和功能会随时间变化，不能当作质量评分。

## 验证与边界

验证状态以 [docs/VALIDATION.md](docs/VALIDATION.md) 为准。一次经所有者授权的 Ubuntu 22.04.5 实机检查已通过真实 SSH/SFTP 上传、示例的故意失败、审查后的本地修复、重跑成功和 CSV 取回；GitHub 托管环境的全新克隆构建也已通过。创建虚拟环境、安装依赖、Linux Maven、外部模型和更多客户机组合仍未验证。不要把回环夹具的结果当成真实客户机结果。

- 使用固定磁盘上的专用项目文件夹、可信且可丢弃的 Linux 客户机，以及客户机普通用户账号。它不是运行不可信仓库的沙箱。
- 构建、脚本、依赖安装和外部编辑器都可能以 Windows 或客户机账号的权限执行代码并访问网络。AI 离线不等于这些进程离线。
- 关键词脱敏、文件排除和冲突检查都有启发式限制，不能替代对文件和输出的审查。备份与结果取回不是分布式回滚系统。
- 本预览未签名。VMBridge 不是备份产品。

信任前提与控制边界详见[威胁模型](docs/THREAT-MODEL.md)和 [SECURITY.md](SECURITY.md)。

## 参与贡献

改动代码或文档前请阅读 [CONTRIBUTING.md](CONTRIBUTING.md)。可复现的问题和具体工作流建议请使用 issue 模板；安全或隐私问题请按 [SECURITY.md](SECURITY.md) 私下报告，不要发到公开 issue。欢迎用中文或英文提问和贡献。

[MIT 许可证](LICENSE) · [第三方声明随构建生成](scripts/notices.ps1) · [更新日志](CHANGELOG.md)
