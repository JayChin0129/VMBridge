# 隐私说明 · Privacy controls

VMBridge 0.6 默认让产品内的 AI 请求保持离线。受支持的 AI 入口只有一次性的「文本诊断」：不带工具，不注入历史对话、环境记忆或虚拟机环境事实，不自动附加本地源码，也不写入聊天历史。是否启用模型由你决定。

## 哪些数据会离开 Windows

| 操作 | 数据与去向 |
| --- | --- |
| 打开或编辑项目 | 路径和文件身份留在本机；扫描、差异和备份在本机处理 |
| 同步或取回 | 你确认的文件经已核验的 SSH/SFTP 发往目标客户机；取回结果写入本机工作区 |
| 离线模式 | 阻止产品发起的模型请求。SSH、构建、脚本、依赖安装、外部程序和本机模型程序仍可能联网 |
| 本地单次诊断 | 只向回环 IP 或 localhost 发送本次摘要；localhost 固定拨到 127.0.0.1，不使用代理或重定向。模型程序自身可能联网 |
| 云端单次诊断 | 只把本次摘要发送给你配置的兼容服务。外部地址要求 HTTPS；应用不会自行切换到另一模型地址或服务 |

## 发送前会看到什么

单次诊断使用你放进本次摘要的文本。可放入的内容包括命令、截断日志和手动选中的文本片段；请求正文还包含固定的诊断系统指令、模型名和流式协议字段。应用不会自动附上本地源码、先前的对话或历史、环境记忆或虚拟机环境事实。发送前请核对摘要：日志、命令和项目文件可能含凭据或敏感数据，不要粘贴真实密钥。

开启「逐次外发确认」后，每次提交前会显示过滤后的实际请求 JSON 正文，确认后才 POST；兼容重试也会再次展示。界面可显示最近构造的正文和字节数；字节数只计 JSON 正文，不含请求头、TLS 或模型服务商计费。正文已构造或显示不代表服务商已收到。

过滤器会按模式替换私钥、常见访问令牌、密码字段、带凭据的 URL 和认证头等模式。编码、分段、无标签或未知格式可能漏检，也会误报。它是尽力而为的措施，不是强脱敏，开启逐次确认也不代表摘要绝对安全。模型服务商如何处理请求由其自身政策决定。

运行配置中的客户机变量引用只保存变量名，不保存或拼入变量值。脚本、构建插件和子进程仍可能读取所在环境并把数据写入日志；只在可信项目中配置，并在放入摘要前检查输出。

## 本地存储与升级

- `%APPDATA%\VMBridge\workspace.json` 保存项目路径、主机信息、模型地址、同步基线、运行配置和隐私设置等工作区数据。SSH 密码和模型密钥另存 Windows 凭据管理器；私钥保留在你指定的位置。旧版本写入的历史、记忆、线程或检查点字段可能仍随工作区保存；受支持的 0.6 界面不显示它们，单次诊断不读取它们，升级也不会自动删除这些旧记录。
- 旧 JSON 可读取。首次成功保存时，应用先用当前 Windows 用户的 DPAPI 保护 JSON，再校验临时文件并替换。旧版程序不能直接读取新格式，升级前请在受保护的位置备份旧文件。解密失败不会自动重置原件；请用原 Windows 用户和机器恢复有效备份。
- 删除项目只删除工作区记录，不删除 Windows 和客户机文件、取回结果、备份或凭据；请自行检查两端残留。DPAPI 和凭据管理器无法隔离已获得同一 Windows 登录权限的程序或管理员。

## English

AI is offline by default. The only supported AI path is a one-shot text diagnosis using the request text you supply; the request also contains a fixed diagnosis system message, the model name and streaming fields. It has no tools, attaches no chat history, memory, VM facts or local source automatically, and adds no chat history. Commands, truncated logs and selected excerpts can be included, so review the request before sending. Strict mode displays each filtered JSON request body before POST, including compatible retries. Local-only mode uses loopback without proxies or redirects. Filtering is heuristic and can miss secrets; it is not a guarantee. Workspace storage is DPAPI-protected on successful save and holds run setups, sync baselines, host/model settings and privacy settings; back up the old file before upgrading because older apps cannot read the new format. Legacy history, memory, thread or checkpoint fields may remain in the workspace; the supported UI does not show them, diagnosis does not read them, and upgrading does not automatically erase them. Deleting a project leaves files on both sides, results, backups and credentials in place. Package managers, builds, external programs and model processes may have their own network access.
