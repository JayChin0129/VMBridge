# 隐私说明 · Privacy controls

## 哪些数据会离开 Windows

| 操作 | 数据与去向 |
| --- | --- |
| 打开项目 | 路径和文件身份保存在本机。扫描和差异在本机处理 |
| 同步 | 确认的文件通过已验证 SSH/SFTP 发送到目标客户机 |
| 离线模式 | 阻止产品内模型请求，包括测试。SSH、终端、构建、脚本和依赖下载仍可能联网 |
| 本地 AI | 仅回环 IP 或 localhost。localhost 固定拨到 127.0.0.1，不使用代理或 HTTP 重定向。模型程序自身可能联网 |
| 云端 AI | 自选兼容服务。外部地址要求 HTTPS。应用不跨地址自动切换模型 |
| 临时转发 | 选定 Windows 服务的流量通过 SSH 送至客户机回环端口，同机其他用户可能访问 |
| 虚拟机状态 | 通过独立 SSH 通道读取系统数据，状态留在内存，不调用 AI |

## 在发送前审查

默认模型离线，历史复用和环境记忆默认关闭。开启模型后，系统指令、当前输入、项目名、类型及匹配绑定的远程目录可进入请求。工具模式还会包含工具定义、调用参数和有长度限制的结果。启用历史复用后，最多选取同项目、同对话、同身份和同模型地址及名称的最近五轮。启用记忆会选择相关条目，并允许按键查找。

应用不自动附加 Windows 源码。文件面板可把选区放入草稿，最多 3000 个字符，并标记文件名和行号。提交前请核对。故障诊断也只起草输出片段。云端工具结果再次外发需确认，包含压缩后的结果。打开「逐次外发确认」可在每次请求前核对实际 JSON，包括兼容重试。

输入框旁的盾牌显示当前策略和最近构造的过滤后请求体。字节数为 JSON 正文大小，不包含请求头、TLS 或模型计费。正文已构造不代表服务商已收到。可查看识别出的敏感类别。后端按模式过滤私钥、常见访问令牌、密码字段、带凭据的 URL 和认证头。编码、分段、无标签或未知格式可能漏检，也会误报。不要输入真实凭据。模型服务商的处理方式由其自身政策决定。

运行方案中的客户机变量引用只保存名称。变量值由客户机预先配置，方案不会将其拼入执行命令。脚本和构建插件可能读取所在环境并把数据写入日志。只在可信项目中配置。

## 本地存储与升级

- `%APPDATA%\VMBridge\workspace.json` 保存项目路径、主机信息、模型地址、基线、方案、环境记忆、检查点关联及允许保存的历史。SSH 密码和模型密钥另存 Windows 凭据管理器。私钥保留在用户指定位置。
- 旧 JSON 可读取。首次成功保存时，应用使用当前 Windows 用户的 DPAPI 保护 JSON，再校验临时文件并替换。旧版程序不能直接读取新格式。升级前请在受保护的位置备份旧文件。解密失败不会自动重置原件，请用原 Windows 用户和机器恢复有效备份。
- 「不保存新历史」影响之后的对话与运行摘要，当前画面仍可显示结果。已保存的项目、运行参数、同步基线、依赖状态、环境记忆、快照标识和旧历史保留。可清除当前项目在所选环境的历史，或清除全部历史。环境记忆在独立面板清空。
- 删除项目不删除 Windows 和客户机文件、取回结果、备份、凭据或真实快照。自行检查两端残留。DPAPI 无法隔离已获得同一 Windows 登录权限的程序。

## English

AI is offline by default. Local mode dials loopback without proxies or redirects. Cloud tool outputs require review, including compressed evidence. Strict mode shows each filtered JSON body before submission. History and VM fact reuse are opt-in. The displayed size counts body bytes, excluding headers. Pattern filtering can miss secrets. Review every excerpt. Keep a protected backup before the first DPAPI save. Existing plaintext workspaces migrate on successful write. No-history mode suppresses new chat and run history while retaining configuration, sync and restore data. Package downloads and scripts have their own network behavior.
