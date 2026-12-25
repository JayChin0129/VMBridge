# VMBridge 0.6.0 · 快速入门

## 从本地文件夹开始

在 Windows 固定磁盘上选一个专用项目文件夹，避免选择用户主目录、系统目录、云盘链接或多个项目的共同父目录。「打开或拖入文件夹」只登记工作区。点击项目名切换，点击项目旁的加号新建对话。移除工作区会移除关联主机的项目记录、方案和对话，两端文件保留。

「文件」里可以按相对路径过滤文件，用斜杠输入新文件路径。只支持小型 UTF-8 文本编辑。用「审查修改」检查差异，确认后写入。删除会保留同目录备份。可从下拉菜单启动外部 IDE，未找到时选择对应的 Code.exe、idea64.exe 或 pycharm64.exe。外部程序能访问工作区外的内容。

## 连接与绑定

1. 启动可信 Linux 客户机并启用 SSH 与 SFTP。首次使用请点击「我的虚拟机」旁的刷新按钮。自动发现使用本机 VMware Workstation 和客户机的 VMware Tools 或 open-vm-tools。也可以手动连接。
2. 输入普通用户的登录信息。在客户机控制台独立确认对应主机密钥，例如 Ed25519 可运行 `ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub`。指纹变化时先查明原因。
3. 核对顶部主机和项目名。点「同步」预览初次绑定，默认在客户机主目录新建独立目录。可指定一个已存在、相对主目录的父目录，例如 `apps`。Windows 本地构建可只创建远程目录。旧项目缺少本地目录身份时，请重新选择目录。重绑保留旧远程文件。
4. 后续「同步」按文件哈希比较。待同步列表只与本地基线比较，最终状态以远程比较为准。两端同时变化时先手动合并。删除不传播。远端修改需先比较和取回，再运行本地方案。

## Python 数据分析

假设项目中有 `main.py`、`analysis.py` 和 `requirements.txt`。让程序自己创建 `output/` 并写出 `sales.csv`。同步不会复制空目录或 Windows 虚拟环境。

- 在「运行方案」选 Python，明确选择 `main.py`。填入 `python3` 或绝对解释器路径。默认使用客户机项目下的 `.venv`。要直接使用已有解释器，请关闭创建虚拟环境和依赖安装。
- 检查第三方依赖来源。勾选安装后仍需批准。简单 requirements 检查依赖 Python 3.8 以上和 pip 自带的 packaging。复杂引用、私有源和特殊环境请单独验证。
- 将结果规则填为 `output/` 或 `reports/, *.csv`。目录递归匹配，星号规则匹配根目录。试运行后查看输出。退出码为零后可保存方案，下次直接点「运行」。若缺少包，核对依赖声明、解释器和虚拟环境后编辑方案重试。
- 「结果」展示规则范围内内容哈希新增或变化的文件。可预览安全文本、PNG 和 JPEG。手动取回单独确认，自动取回限明确目录且每次运行前确认。文件写入工作区的 `VMBridge-results/随机编号/`。该目录不会再次同步。要取回远端对已有源码的修改，请走「同步」中的差异审查。

## 运行时参数与日志

在「客户机环境变量」中只填程序需要的已导出变量名，例如 `DB_USER DB_PASSWORD`，最多 8 个大写名称。请在可信客户机的非交互 SSH 环境中预先配置。执行时检查这些变量是否非空，缺失即停止。VMBridge 不负责传送变量值。程序应自行从环境中读取，避免打印敏感值。Windows 构建不会从这里取得变量。

「查看执行计划」可逐步展开核对命令。运行日志顶部只显示调度器进入过的阶段，阶段出现不代表成功。检查退出码、结果文件和实际服务响应。依赖诊断在本地执行，可按需把最后一小段日志放进 AI 输入框，发送前核对内容。

## Maven 与自定义脚本

- Windows 构建需 PATH 中的 javac 和 mvn.cmd，或项目根目录的 mvnw.cmd。核对 Windows 执行风险，构建、上传和运行分别审批。不要在不信任的仓库中运行 Wrapper。选择 Linux 构建时使用客户机 JDK 和 Maven，在同步后执行 `mvn -B package`。
- JAR 需包含 Main-Class。产物不唯一时填写 `module/target/app.jar`。已有 JAR 模式使用当前客户机目录的构建产物。多次上传会保留不同名称的远端 JAR，按需自行清理。
- 自定义方案支持已同步的脚本和固定 Linux 解释器。参数用空格分隔，禁止凭据和 Shell 表达式。复杂命令用独立审查的直接执行入口。
- 可选填服务端口。端口监听只能说明有监听者。使用虚拟机 IP 打开服务还需要应用监听可达网卡。前台任务有超时，停止会向本次 SSH 通道发送终止信号，需核对客户机残留进程。

## 服务与模型

在「本地服务」选择一个 Windows 端口，例如本机开发服务的 8080。检查监听后，可显式测试从客户机直连，或批准建立到客户机回环端口的临时转发。其他客户机用户也可能使用它。运行方案可以要求某个转发端口已存在。结束后关闭转发。

「隐私与设置」中可以保持离线、选择本地模型或配置云端接口。「请 AI 起草」生成可编辑问题，发送后需要模型返回匹配字段的纯 JSON。点击「审查 AI 方案」查看表单，检查后试运行。AI 不能设置安装、自动取回、Windows 构建或既有授权。真实外发范围见[隐私说明](PRIVACY.md)。

## English checklist

Open a dedicated Windows folder, connect a trusted guest and independently verify the host key. Review the initial upload. For Windows Maven packaging, choose directory creation only. In Profiles, select the entry and interpreter or executable JAR. Use names only for variables already exported on the guest. Preview the steps, test the draft and save it after success. Run again after editing. Review outputs under Results. Use the separate sync diff for tracked source fixes. Check [validation](VALIDATION.md) before relying on a live guest.
