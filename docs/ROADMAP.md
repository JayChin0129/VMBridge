# Roadmap · VMBridge 0.6.0

[English](#english) · [中文摘要](#中文摘要)

## English

This roadmap describes the focused 0.6.0 preview on `refocus/v0.6-core`. It is
directional, not a delivery schedule or a promise that an item ships in 0.6.0.
The public `main` branch remains 0.5.0. Verification claims live only in
[docs/VALIDATION.md](VALIDATION.md).

### Completed foundation, retained in the focused scope

These pieces are implemented in the branch and covered in part by local tests
and loopback fixtures. They are not a claim of broad real-guest validation;
the first live check and its limits are recorded in [VALIDATION.md](VALIDATION.md).

- Local project folders, small UTF-8 text review, backups, and reviewed edits.
- Three-way comparison for reviewed sync, conflict blocking, no deletion
  propagation, and a separate diff-and-pull flow for tracked guest text.
- Host-key verification, per-account VM and project identity, pinned Windows
  file handles, canonical-path checks, and exclusive writes.
- Structured run setups and a shared execution engine: Python is the primary
  workflow; Maven and custom script setups remain secondary. A run has a
  visible plan, approvals at risk boundaries, bounded logs, exit status, and
  result rules.
- Previewing changed files and retrieving them into a separate results folder.
  DPAPI workspace storage, Windows Credential Manager for long-lived secrets,
  and offline-by-default behavior for model requests.

### Focused preview: implemented on the branch, verification continuing

- The default UI is now built around opening a local folder or the shipping
  sample, connecting an existing Linux VM, and running Environment check
  (Doctor).
- General AI chat and agent modes, history and memory, metrics, service
  forwarding, snapshots, and thread management are removed from the default
  interface. Terminal and direct command execution are no longer exposed by
  the supported renderer binding.
- Optional single-shot text diagnosis (`AssistOnce`) is implemented:
  user-supplied text in, text out, with no automatic tools, chat loop, history,
  or memory.
- Public documentation describes the focused scope. One owner-authorized
  Ubuntu 22.04.5 check is recorded in [VALIDATION.md](VALIDATION.md); broader
  verification and a real demonstration remain work in progress.

### Next, in order

1. **Broaden real Linux verification.** A first owner-authorized Ubuntu 22.04.5
   check passed SSH/SFTP, the shipping failure → reviewed fix → passing rerun,
   Environment check and CSV pull. Expand coverage to venv creation/pip
   installation, Linux Maven, other SSH servers and guest distributions, using
   a trusted, disposable guest and an ordinary account. Record only observed
   results in [docs/VALIDATION.md](VALIDATION.md). Do not automate snapshots or
   restores on a real VM.
2. **Demo and Environment check follow-up.** Environment check has been checked
   against one real guest, and redacted screenshots of the running app and
   Environment check are now in `docs/assets/` and referenced by the README.
   Capture a real end-to-end video/GIF from the running product and continue
   checking its guidance against actual failures. Design mockups labeled as
   simulated data are not release evidence.
3. **Timeboxed MCP/CLI controlled entry (exploratory).** After the real-guest
   validation, test whether a small controlled entry point would help users
   and maintain the same trust model. It must reuse typed steps, bounded
   context, explicit approval, and the shared engine; raw shell passthrough is
   not acceptable. This is a timeboxed investigation, not a 0.6.0 feature
   commitment, and it must not introduce automatic tool execution.
4. **Signing and distribution.** Prepare a signed Windows binary, reproducible
   release artifacts from the verified commit, checksums, upgrade notes, and a
   release checklist. Publication remains a manual decision; do not add
   automatic publication, tag creation, or release workflows without explicit
   maintainer approval.

### Not planned for this focused line

- A cross-platform host application. The supported development host is Windows
  x64 for now.
- New language runtimes beyond Python as the primary workflow and the retained
  Maven/custom secondary run setups.
- A general-purpose AI chat or coding agent, an agent loop, automatic tool
  execution, model-managed shell access, or remembered conversation state.
- VM creation, provisioning, snapshots/restores, port forwarding, metrics
  dashboards, or a cloud control plane.
- Telemetry, a listening local web backend, a guest daemon, or automatic
  publication from a development assistant.

## 中文摘要

本路线图描述 `refocus/v0.6-core` 上的聚焦版 0.6.0 预览，不是工期承诺。公开的 `main` 仍是 0.5.0；验证结论只写在 [docs/VALIDATION.md](VALIDATION.md)。

- **已完成并保留的基础**：本地工作区、审查式编辑与备份、三方比较同步、冲突阻止、不传播删除、客户机文本差异审查；主机指纹、账号/虚拟机/项目绑定、Windows 文件句柄固定和路径检查；Python 优先的结构化运行配置、按风险审批、有界日志、退出码、结果预览与单独取回；DPAPI 工作区、凭据管理器和默认离线模型策略。以上仅代表分支实现与部分本地/回环测试，不代表所有真实 Linux 组合已验证；首个实机检查及其边界见 [VALIDATION.md](VALIDATION.md)。
- **已在分支实现、验证继续**：默认界面已收束为打开本地文件夹或示例、连接已有 Linux 虚拟机、环境自检（Doctor）；默认的通用 AI 聊天/Agent、历史和记忆、指标、服务转发、快照与线程已移除；受支持的渲染绑定不再暴露终端和直接执行；可选的单次文本诊断 `AssistOnce` 已加入；文档已同步。一次经所有者授权的 Ubuntu 22.04.5 检查已通过 SSH/SFTP、示例失败→审查修复→重跑通过、Doctor 和 CSV 取回，详见 [VALIDATION.md](VALIDATION.md)。
- **下一步顺序**：扩大真实 Linux 验证（venv/pip 安装、Linux Maven、其他客户机与 SSH 服务端）；真实运行界面和环境自检的遮盖截图已放入 `docs/assets/` 并接入 README，仍需录制真实端到端视频/GIF 并验证更多环境自检失败场景；随后时间盒评估复用同一审批与执行引擎的受控 MCP/CLI 入口（不是已承诺的 0.6.0 功能）；最后处理签名、可复现分发与校验。发布始终是人工决定。
- **明确不做**：跨平台宿主、更多语言运行时、通用 Agent 或自动工具执行、虚拟机生命周期管理、快照恢复、指标、端口转发、遥测、后台常驻客户机程序或自动发布。
