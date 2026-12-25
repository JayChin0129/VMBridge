# How VMBridge compares

[English](#how-vmbridge-compares) · [中文摘要](#中文摘要)

## Position in one sentence

VMBridge is a **controlled execution and acceptance layer** between a project on
a Windows machine and an existing Linux virtual machine. It is not an IDE, a VM
manager, or a general-purpose coding agent.

The focused 0.6.0 preview is for someone who already edits in Windows tools,
already has a trusted Linux guest, and wants an explicit, reviewable path for
moving selected files there, running them, and getting results back.

## At a glance

| Nearby category | Representative open-source projects | What those projects optimize | Where VMBridge differs |
| --- | --- | --- | --- |
| Remote IDE or native Linux environment | [VS Code Remote Development](https://github.com/microsoft/vscode-remote-release), [WSL](https://github.com/microsoft/WSL) | Editing, debugging, terminals, and extensions against a remote or Linux environment | VMBridge is not an editor. It leaves the project and your editor on Windows, works against an existing VM, and makes transfer, execution, and acceptance separate reviewable steps. |
| Reproducible development environments | [DevPod](https://github.com/loft-sh/devpod), [Coder](https://github.com/coder/coder) | Repeatable environment definitions, provisioning backends, team or cloud workflows | VMBridge does not define or build developer environments and has no control plane. It assumes a guest is already available with SSH and SFTP. |
| Virtual-machine lifecycle | [Vagrant](https://github.com/hashicorp/vagrant), [Multipass](https://github.com/canonical/multipass) | Creating, provisioning, configuring, and resetting VMs | VMBridge does not create, provision, snapshot, or reset VMs. It connects to a running guest as a user would. |
| File synchronization and forwarding | [Mutagen](https://github.com/mutagen-io/mutagen) | High-throughput, continuous synchronization and forwarding for remote development | VMBridge is not a real-time mirror. Its transfer is baseline-aware and review-oriented, tied to a later run setup, log, exit status, and result retrieval. |
| AI coding agents | [OpenCode](https://github.com/anomalyco/opencode), [OpenHands](https://github.com/OpenHands/OpenHands), [Cline](https://github.com/cline/cline) | Agentic code changes, multi-step tool use, and broad integration with development workflows | VMBridge is not an autonomous coding agent. Its only optional model path in the focused preview is single-shot text diagnosis of user-supplied text; it has no automatic tool execution. |

This is a workflow comparison, not a ranking. The projects overlap with one
another, can be used together with VMBridge, and change over time.

### About star counts and adoption data

GitHub star counts, release numbers, and feature lists are approximate
snapshots that move quickly and measure attention rather than quality. This
page therefore does not repeat star numbers. Verify current state on each
project's repository and release notes before making a decision.

## The difference that remains

Several tools do one part of this workflow better than VMBridge. The reason to
use VMBridge is the connection between parts:

1. **The working copy stays local.** Keep the editor you already use and the
   project on a dedicated fixed-disk folder. Connect only to a guest you already
   run; no guest daemon or local web backend is required.
2. **Transfers have a history and a stop condition.** Review the first upload,
   compare later changes with a common baseline, stop on conflicts, do not
   propagate deletions, and keep a backup before an approved replacement.
3. **Execution is a reviewed structured plan.** A run setup names the
   interpreter, entry point, environment, result rules, and optional guarded
   inputs. The engine executes typed steps and keeps a bounded log and exit
   status; it does not turn model text into commands.
4. **Results come back separately.** Changed files in the declared result rules
   are listed and can be previewed before retrieval into a separate folder.
   Guest-side edits to tracked source use the separate diff-and-pull flow.
5. **AI stays off the control path.** AI is off by default. When enabled, the
   optional single-shot diagnosis returns text only and does not call tools. The
   workflow that matters does not need it.

“Acceptance” here means a person reviewing the exit status, bounded log, and
changed artifacts. It is not a guarantee that the program is correct.

## When another tool is the better choice

- Choose an editor-integrated remote workflow when you want full remote
  editing, debugging, extensions, and terminals instead of a separate bridge.
- Choose WSL when a local Linux environment on Windows fits the job and you do
  not need a separate VM boundary.
- Choose DevPod or Coder when the environment itself must be reproducible or
  centrally managed.
- Choose Vagrant or Multipass when creating and configuring the VM is the task.
- Choose Mutagen when continuous, high-throughput synchronization is the main
  requirement.
- Choose OpenCode, OpenHands, Cline, or a similar agent when you want broad
  AI-driven editing and autonomous tool use. VMBridge deliberately does not
  compete on that capability.

## What VMBridge does not do

- It is not a code editor, IDE, or debugger.
- It does not install Linux, create VMs, provision dependencies beyond an
  approved run-setup step, manage cloud infrastructure, or orchestrate teams.
- It does not continuously mirror every file or propagate deletions.
- It does not offer a general-purpose AI chat, agent loop, memory store,
  conversation history, or automatic tool execution in the focused preview.
- It does not run VM metrics dashboards, service forwarding, or snapshot and
  restore workflows in the default preview.
- It does not claim to isolate untrusted builds or provide distributed
  rollback. Use a trusted disposable guest and review project code separately.

## 中文摘要

VMBridge 的定位是 **Windows 项目与已有 Linux 虚拟机之间的受控执行与验收层**，不是 IDE、虚拟机管理器，也不是通用编程 Agent。

- **VS Code Remote Development、WSL**：强在编辑、调试和完整 Linux 开发环境。VMBridge 不替代编辑器，也不把整个工作区搬到远端；它保留 Windows 本地项目和现有编辑器，显式审查传输、运行与验收。
- **DevPod、Coder**：强在可复现环境、预配和团队/云端管理。VMBridge 不创建环境、不配置容器、没有控制平面，只连接已有 SSH/SFTP 客户机。
- **Vagrant、Multipass**：强在创建、配置和重置虚拟机。VMBridge 不管理虚拟机生命周期。
- **Mutagen**：强在持续、高速同步和转发。VMBridge 不追求实时镜像，重点是共同基线、冲突拦截、备份，以及随运行和结果验收一起发生的审查。
- **OpenCode、OpenHands、Cline**：强在 AI 驱动的代码修改和自主工具使用。VMBridge 聚焦版只有可选的单次文本诊断，不自动执行工具，也不提供 Agent 循环。

各项目的 star 数、功能和发布状态会快速变化，只能视为约数，不能当作质量评分。VMBridge 不做的还包括：IDE/调试器、虚拟机创建与环境预配、持续镜像、团队编排、通用 AI 聊天或记忆、指标面板、服务转发、快照恢复和不可信代码的强隔离。不同工具的单项能力通常更强；VMBridge 的价值在于把这些边界连成一个可审查的闭环。
