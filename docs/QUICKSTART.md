# VMBridge 0.6.0 preview · Quick start

[中文](#中文) · [English](#english)

> 0.6.0 is an unreleased focused preview. The public `main` branch is still 0.5.0.
> Build or launch instructions are in [README.md](../README.md); `build/VMBridge.exe`
> is generated output, not a file in a fresh clone. Verification status is in
> [VALIDATION.md](VALIDATION.md).

## 中文

### 1. 打开示例或本地文件夹

在欢迎页点击「打开示例」，会在本机 `Documents/VMBridge/examples` 下准备一份
可离线打开、单独编辑的运费分析副本，不影响仓库中的
[示例源码](../examples/shipping)。也可以在开始前选择固定磁盘上的一个专用
项目文件夹：点击「打开文件夹」，或把一个文件夹拖入窗口。不要选择用户主目录、
系统目录或整个云盘。打开操作本身不会连接虚拟机。示例的 `main.py` 可直接运行
三项 unittest，修复前故意有一项边界测试失败，退出码为 1；成功修复并重跑后会
写出 `output/shipping.csv`，可在「结果」里预览和取回。

「文件」页可以预览和编辑小型 UTF-8 文本。点「审查修改」查看差异，再确认写入；
替换或删除原文件时会在同目录留下 `.vmbridge-*.bak` 备份。外部编辑器能访问
工作区以外的内容，只对可信项目使用。

### 2. 连接 Linux 虚拟机并独立核对指纹

1. 启动一台可信、可丢弃的 Linux 客户机，开启 SSH 和 SFTP，并准备一个普通用户
   账号。客户机不需要安装 VMBridge、AI 程序或守护进程。
2. 在欢迎页点「连接虚拟机」，选择发现的 VMware Workstation 虚拟机，或填写
   手动连接的主机地址、端口、用户名，以及可选的私钥路径和凭据。点「连接并保存」。
3. 首次连接时，界面会显示主机公钥指纹。**请在虚拟机控制台独立核对这个指纹**，
   例如在客户机执行 `ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub`；确认一致
   后才点「已核对，信任并连接」。指纹变化时必须先查明原因，不要直接信任。

保存的密码或口令使用 Windows 凭据管理器。没有核对指纹前，不要接受连接。

### 3. 审查首次上传、后续同步和冲突

选中项目后点「预览上传」（或「同步」）。首次绑定前会列出将上传的合规文件、
大小和跳过数量；核对敏感文件和根目录忽略规则后，点「确认绑定并上传」。如果
只想为 Windows 侧构建创建远端目录，可选「仅创建远程目录，不上传源码」。

之后点「同步」会重新比较 Windows、Linux 和共同基线：

- 点文件行可查看差异。「本地修改」或「本地新增」是待上传项；确认清单后点
  「仅同步」上传，或让随后的运行配置步骤处理同步。
- 「虚拟机修改」只在该文件的差异审查后取回。点「取回修复」，再确认「确认替换
  Windows 文件」；原文件会先备份为同目录的 `.vmbridge-*.bak`。
- 「两端冲突」或「虚拟机缺失」会阻止正常写入。请手动合并或恢复后点「重新比较」，
  VMBridge 不会强制覆盖。
- 「本地缺失或忽略」不会删除客户机上仍存在的文件。测试前请确认没有残留的旧文件。

### 4. Python 运行配置：查看计划、运行并验证

Python 是主流程。点「运行配置」→「新建」，按需要填写名称，选择「Python」，
确认解释器（例如 `python3` 或 `/usr/bin/python3`）、入口文件和结果规则（例如
`output/`、`reports/, *.csv`）。打开示例后，新配置默认填入 `main.py`、`python3`
和 `output/`，且因没有依赖声明而不启用 `.venv`。其他项目有需要时可勾选 `.venv`；
勾选「审批后安装依赖」后，pip 安装仍会在运行时单独请求批准。「设为默认」可让
选定的配置成为项目的默认运行配置。

通常保持「高级选项」折叠即可。需要时再展开，填写运行参数或「客户机环境变量
（仅名称）」：只填客户机已导出的变量名，绝不填变量值或凭据。运行参数也不应
包含密码或令牌。

点「查看执行计划」展开将要执行的步骤，然后点「运行并验证」。**首次运行可能连续
出现多个审批窗口**，例如环境检查、创建 `.venv`、安装依赖（若已勾选）、上传
需要的改动、实际运行，以及（若启用的）自动取回。逐个核对目标和命令后点
「允许一次」，或点「拒绝」停止。保存配置不会预先授予以后的运行任何审批。
运行成功后，界面可能询问是否把它保存为默认运行配置。

用示例走一遍完整闭环：保持默认配置，点「运行并验证」。第一次运行的三项
unittest 中有一项边界测试失败，退出码为 1，这是示例故意设置的；失败的新配置
会自动保存。到「文件」打开 `main.py`，修正免运费边界，点「审查修改」并确认
写入。回到「运行配置」选中该配置，再点「运行并验证」；如果它已是默认配置，
也可以直接点项目顶部的「运行」。重跑时会再次请求同步和运行所需的审批。成功
后退出码为 0，并生成 `output/shipping.csv`，可在底部「结果」中预览并取回。

### 5. 查看日志、退出码、预览并取回结果

底部的「运行日志」显示进入过的步骤和有界日志尾部；步骤出现不代表成功，请同时
查看退出码和完整可得的输出。「问题」会给出本地确定性诊断提示，不会自动修改
项目或发送 AI 请求。

运行结束后，底部「结果」列出符合结果规则且相比运行前新增或变化的受支持文件。
点「预览」查看安全文本或 PNG/JPEG；点「取回」并确认后，文件写入工作区中新的
`VMBridge-results/` 子目录。该目录不会被再次同步。要取回客户机对已跟踪源码的
修改，请使用上一节的「比较与取回」，不要用「结果」替代差异审查。
示例修复成功并重跑后，`output/shipping.csv` 应出现在这里，供预览和取回。

### 6. 环境自检（只读）

欢迎页或侧栏的「环境自检」不会安装、修复或启动任何东西。尚未连接虚拟机时，
它只显示本机检查；连接 Linux 客户机后再点「重新检查」，可查看当前 SSH/SFTP
连接及识别到的 Python、Java、Maven 等环境信息。它只是只读能力探测，不是安全
扫描，也不保证某个工作负载一定能运行。

### 7. 可选的 AI 单次诊断（默认离线）

核心同步与运行流程不需要 AI，默认模式是「AI 离线」。要使用可选诊断，打开
「设置」→「可选 AI（仅单次诊断）」，选择「本地 AI」或「云端 AI」，配置兼容
端点、模型名称和密钥并保存。本地模式只访问回环地址，云端外部地址要求 HTTPS。
可勾选「逐次外发确认」，让每次实际请求在 POST 前再次等待批准。

在「问题」中点击「AI 单次诊断」，或从某次运行结果进入诊断窗口。**发送前核对
并编辑文本框**；默认草稿可能带有日志尾部。不要放入密码、令牌、客户数据或无关
源码。最多可输入 6000 字符。点「发送单次诊断」后，模型只返回文字建议：

- 不调用工具，不读取工作区、虚拟机或环境，不自动附加历史、对话、记忆或源码。
- 不执行命令，不修改文件，不写入聊天历史或持久记忆。
- 返回结果仅供参考；采纳建议后仍需审查修改并重新运行。

规则式脱敏可能漏检，所以必须自己核查输入。离线模式只阻止 VMBridge 自己发起的
模型请求；依赖安装、构建、脚本、外部编辑器或本机模型程序仍可能访问网络。
更多细节见 [PRIVACY.md](PRIVACY.md) 和 [SECURITY.md](../SECURITY.md)。

### 8. Maven 与自定义脚本

「运行配置」中的语言列表仍保留「Java · Maven」和「自定义脚本」，它们是次级
路径，不属于首屏的首次使用主线。Maven 可用于 Linux 侧构建或已有 JAR，自定义
脚本可选固定的 Linux 解释器。**Windows Maven 与 Windows Wrapper 打包暂缓**，
不要把它当成本预览的主要流程。第三方依赖、构建插件和脚本同样可能下载或执行
代码，必须先核对来源并在出现时逐个审批。

### 9. 验证状态与安全限制

0.6.0 是尚未发布的聚焦版预览；公开的 `main` 仍为 0.5.0。2026-12-25 的一次
Ubuntu 22.04.5 实机检查已通过真实 SSH/SFTP、示例失败→修复→通过和 CSV 取回。
这只是一个客户机环境；GitHub 托管环境的全新克隆构建已通过。创建虚拟环境、安装
依赖、Linux Maven、外部模型和更多客户机组合仍待验证。准确范围与限制只以
[VALIDATION.md](VALIDATION.md) 为准。

- 使用固定磁盘上的专用项目文件夹、可信且可丢弃的 Linux 客户机，以及普通用户
  账号。VMBridge 不是运行不可信仓库的沙箱。
- 构建、脚本、依赖安装、外部编辑器和客户机进程可能以你的账号权限执行代码并
  访问网络；关闭 AI 不会阻止它们联网。
- 主机指纹、冲突检查、忽略规则和脱敏都有边界或启发式限制。批准只对当次操作
  生效，备份与取回不是分布式回滚或完整备份。本预览未签名。

信任前提见 [THREAT-MODEL.md](THREAT-MODEL.md) 与 [SECURITY.md](../SECURITY.md)；
数据流见 [PRIVACY.md](PRIVACY.md)；后续工作见 [ROADMAP.md](ROADMAP.md)。

## English

### 1. Open the example or a local folder

On the welcome screen, choose **Open example**. This prepares a separate,
offline-usable copy of the shipping analysis under
`Documents/VMBridge/examples`; it does not change the
[example source](../examples/shipping) in the repository. You can instead choose
a dedicated project folder on a fixed drive with **Open folder**, or drop one
folder into the window. Do not select your home directory, a system directory,
or a whole cloud drive. Opening a folder does not connect a VM. The example's
`main.py` runs three unittest checks; one boundary check intentionally fails
with exit status 1 until fixed. After a successful rerun it writes
`output/shipping.csv`, ready to preview and pull from **Results**.

The **Files** view previews and edits small UTF-8 text files. Choose **Review
changes** to inspect the diff before confirming a write. Replacing or deleting
an original leaves a sibling `.vmbridge-*.bak` backup. External editors can
access content outside the workspace; use them only with trusted projects.

### 2. Connect to a Linux VM and verify its fingerprint independently

1. Start a trusted, disposable Linux guest with SSH and SFTP enabled and an
   ordinary user account. The guest needs no VMBridge, AI program, or daemon.
2. On the welcome screen choose **Connect VM** and select a discovered VMware
   Workstation guest, or enter a manual host, port, user, and optional private
   key path and credential. Choose **Connect & save**.
3. On the first connection, the app shows the host public-key fingerprint.
   **Verify it independently at the guest console**, for example with
   `ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub`. Only after it matches,
   choose **Verified, trust and connect**. Investigate any fingerprint change
   before trusting it again.

Saved passwords and passphrases use Windows Credential Manager. Do not accept
a connection before checking its fingerprint.

### 3. Review the first upload, later syncs, and conflicts

With the project selected, choose **Review upload** (or **Sync**). Before the
first binding, review the eligible files, size, and skipped count; check for
sensitive files and root ignore rules, then choose **Bind & upload**. If a
Windows-side build only needs the remote directory, choose **Create directory
only, no source upload**.

Later, **Sync** compares Windows, Linux, and the common baseline again:

- Click a file row to inspect its diff. **Local edit** and **Local add** items
  are pending uploads; after reviewing the list, choose **Sync only**, or let a
  later run-setup step handle the sync.
- Pull **Guest edit** only after reviewing that file's diff. Choose **Pull
  change**, then **Confirm replacement**. The old Windows file is first saved
  as a sibling `.vmbridge-*.bak`.
- **Conflict** or **Missing on guest** blocks normal writes. Merge or restore
  manually, then choose **Rescan**; VMBridge does not force an overwrite.
- **Absent / ignored** does not delete files still present on the guest. Check
  that stale guest files are not being used by your test.

### 4. Python run setup: preview the plan, then run and verify

Python is the primary workflow. Open **Run setup** → **New**, enter a name if
needed, choose **Python**, and confirm the interpreter (for example `python3` or
`/usr/bin/python3`), entry script, and result rules (for example `output/` or
`reports/, *.csv`). After **Open example**, a new setup is pre-filled with
`main.py`, `python3`, and `output/`, with `.venv` off because the example
declares no dependencies. Other projects can enable `.venv` when needed.
**Approve pip install** enables dependency installation, but pip still asks
for a separate approval at run time. **Set default** makes the selected setup
the project's default run setup.

Leave **Advanced options** collapsed for a first run. Expand it only when
needed to enter arguments or **Guest environment (names only)**: list variable
names already exported on the guest, never their values or credentials.
Arguments must not contain passwords or tokens either.

Choose **Preview plan** to expand the steps, then **Run & verify**. **The first
run can present several approval dialogs in sequence** — for example an
environment check, creating `.venv`, installing dependencies if enabled,
uploading required changes, the actual run, and automatic result pull if
enabled. Review each target and command and choose **Allow once**, or **Deny**
to stop. Saving a setup never pre-approves later runs. After a successful run,
the app may ask whether to save the setup as the default.

For a complete walkthrough, keep the example's defaults and choose **Run &
verify**. The first run deliberately fails one of the three unittest checks and
exits with status 1; the failed new setup is saved automatically. In **Files**,
open `main.py`, correct the free-shipping boundary, choose **Review changes**,
and confirm the write. Return to **Run setup**, select that setup, and choose
**Run & verify** again; or choose the project's **Run** button if the setup is
already the default. The rerun asks for the required sync and execution
approvals. On success it exits with status 0 and writes `output/shipping.csv`,
which can be previewed and pulled from **Results**.

### 5. Read logs and exit status, then preview and pull results

The bottom **Run logs** panel shows the steps entered and a bounded log tail.
A step appearing is not proof of success; check the exit status and all
available output too. **Issues** offers local deterministic diagnostic hints
and does not change the project or send an AI request.

After the run, **Results** lists supported files matching the result rules
that were added or changed since before the run. **Preview** shows safe text
or PNG/JPEG. **Pull** asks for confirmation, then writes the file under a new
`VMBridge-results/` subfolder in the workspace. That folder is not synced
again. To pull a guest-side edit to a tracked source file, use **Compare &
pull** in the previous section instead of Results.
After the corrected example run succeeds, `output/shipping.csv` should appear
here for preview and retrieval.

### 6. Environment check (read-only)

**Environment check** on the welcome page or sidebar installs, repairs, and
starts nothing. Without a connected VM, it shows only local checks. After
connecting a Linux guest, choose **Check again** to inspect the current
SSH/SFTP connection and recognized Python, Java, Maven, and related
environment details. It is a read-only capability probe, not a security scan,
and does not guarantee that a particular workload will run.

### 7. Optional single-shot AI diagnosis (offline by default)

The core sync and run workflow needs no AI; the default mode is **AI offline**.
To use optional diagnosis, open **Settings** → **Optional AI (single-shot
diagnosis only)**, choose **Local AI** or **Cloud AI**, and configure a
compatible endpoint, model name, and key. Local mode uses loopback only;
external cloud endpoints require HTTPS. **Review every request** adds an
approval before each actual POST.

From **Issues** choose **Single-shot AI diagnosis**, or enter it from a run
result. **Review and edit the text before sending**; the initial draft may
include a log tail. Do not include passwords, tokens, customer data, or
unrelated source. The field allows up to 6,000 characters. **Send diagnosis**
returns advisory text only:

- It cannot call tools or read the workspace, VM, environment, automatically
  attached history, conversation, memory, or source files.
- It does not run commands, change files, or write chat history or persistent
  memory.
- The answer is advice only. After making edits based on it, review the diff
  and run again.

Pattern-based redaction can miss secrets, so check the input yourself.
Offline mode blocks only model requests made by VMBridge; dependency
installation, builds, scripts, external editors, and local model processes can
still use the network. See [PRIVACY.md](PRIVACY.md) and
[SECURITY.md](../SECURITY.md) for details.

### 8. Maven and custom scripts

**Run setup** still offers **Java · Maven** and **Custom script**, as secondary
paths outside the primary first-run flow. Maven can use a Linux-side build or
an existing JAR; custom scripts use a fixed Linux interpreter. **Windows Maven
and Windows Wrapper packaging are deferred** and are not a primary preview
workflow. Third-party dependencies, build plugins, and scripts can still
download or execute code; review their sources and each approval when it
appears.

### 9. Verification status and safety limits

0.6.0 is an unreleased focused preview; public `main` is still 0.5.0. One
owner-authorized check on Ubuntu 22.04.5 on 2026-12-25 passed real SSH/SFTP,
the example's failure → reviewed fix → passing rerun, and CSV pull. It is
one guest environment only; a GitHub-hosted clean-clone build has passed.
Creating a venv, installing dependencies, Linux Maven, external models and a
wider guest matrix still need verification. The exact scope and limits are maintained only in
[VALIDATION.md](VALIDATION.md).

- Use a dedicated project folder on a fixed drive, a trusted disposable Linux
  guest, and an ordinary user account. VMBridge is not a sandbox for untrusted
  repositories.
- Builds, scripts, dependency installers, external editors, and guest
  processes can execute code with your account's privileges and use the
  network. Turning AI off does not stop them.
- Host fingerprints, conflict checks, ignore rules, and redaction have
  boundaries or heuristic limits. Approval applies only to that operation;
  backups and retrieval are not distributed rollback or a complete backup.
  This preview is unsigned.

See [THREAT-MODEL.md](THREAT-MODEL.md) and [SECURITY.md](../SECURITY.md) for
trust assumptions, [PRIVACY.md](PRIVACY.md) for data flows, and
[ROADMAP.md](ROADMAP.md) for what comes next.
