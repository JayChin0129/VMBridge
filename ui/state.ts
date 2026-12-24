export type Profile = {
  ID: string;
  Name: string;
  Host: string;
  Port: number;
  User: string;
  Key: string;
  Pin: string;
};
export type Model = { Name: string; URL: string; Timeout: number };
export type Found = {
  ID: string;
  Name: string;
  Host: string;
  Path: string;
  Issue: string;
  Reachable: boolean;
};
export type Task = {
  Limited?: boolean;
  Detached?: boolean;
  Thread?: string;
  Project?: string;
  ID: string;
  Date: string;
  Goal: string;
  Summary: string;
  Actions: string[] | null;
  Tokens: number;
  Snapshot: string;
};
export type VM = Profile & {
  Memory: Record<string, string> | null;
  History: Task[] | null;
  Projects?: import("./Bridge").Project[];
};
export type State = {
  data: {
    Limits: { Rounds: number; Calls: number; KB: number; Tokens: number };
    Last: string;
    Local: VM;
    VMs: Record<string, VM>;
    Model: Model;
  };
  view: {
    Found: Found[] | null;
    Active: string;
    Round: number;
    Calls: number;
    Bytes: number;
    Progress: string;
    Busy: boolean;
    Answer: string;
    Logs: string[] | null;
    Tokens: number;
    Diagnostic: string;
    Status: string;
    Pending: {
      ID: string;
      Name: string;
      Command: string;
      CanSnapshot: boolean;
    } | null;
  };
};
declare global {
  interface Window {
    go: { main: { App: Record<string, (...a: any[]) => Promise<any>> } };
    runtime: {
      OnFileDrop: (
        cb: (x: number, y: number, paths: string[]) => void,
        targets: boolean,
      ) => void;
      OnFileDropOff: () => void;
      EventsOn: (
        name: string,
        cb: (id: string, b: string) => void,
      ) => () => void;
    };
  }
}
export const api = () => window.go.main.App;
export const presets: Record<string, string[]> = {
  OpenAI: ["https://api.openai.com/v1", "gpt-4.1-mini"],
  DeepSeek: ["https://api.deepseek.com/v1", "deepseek-chat"],
  Ollama: ["http://localhost:11434/v1", "qwen3:8b"],
  "LM Studio": ["http://localhost:1234/v1", "local-model"],
};
export function merge(s: State) {
  const all = new Map<string, Profile>();
  for (const f of s.view.Found || [])
    all.set(f.ID, {
      User: "",
      Key: "",
      Pin: "",
      Port: 22,
      ...f,
      ...(s.data.VMs[f.ID] as VM | undefined),
      Host: f.Host,
    });
  for (const v of Object.values(s.data.VMs))
    if (!all.has(v.ID)) all.set(v.ID, v);
  return [...all.values()];
}
export function stale(date: string) {
  return (
    !date ||
    !Number.isFinite(Date.parse(date)) ||
    Date.now() - Date.parse(date) > 604800000
  );
}
export const messages: Record<string, string[]> = {
  folderOnly: [
    "请一次拖入一个本地文件夹。",
    "Drop one local folder at a time.",
  ],
  duplicate: ["该项目已存在", "Project already exists"],
  sftp: ["无法打开 SFTP，请检查客户机服务", "SFTP unavailable"],
  emptyUpload: ["没有可上传的文件", "No eligible files"],
  tooLarge: ["最多 10000 个文件、512 MiB", "Limit 10,000 files and 512 MiB"],
  bindAgain: [
    "项目与当前账号或指纹不匹配，请重新绑定文件夹。",
    "Rebind the folder to the active host and user.",
  ],
  unsafePath: [
    "发现链接、特殊文件或超大文件，已停止。",
    "Link, special file or oversized file detected.",
  ],
  conflict: ["文件存在冲突，请重新比较。", "Conflicting edits. Rescan first."],
  diffSize: [
    "仅支持预览和取回 96 KiB、3000 行以内的 UTF-8 文本。",
    "Review and pull support UTF-8 text up to 96 KiB and 3000 lines.",
  ],
  badCommand: [
    "请输入单行命令，不要包含凭据。",
    "Use a single line command without secrets.",
  ],
  ignoreFailed: ["无法安全读取忽略规则。", "Cannot safely load ignore rules."],
  fileChanged: ["文件已更改，请重新选择", "File changed. Select again."],
  noVMware: [
    "未找到 vmrun，请安装 VMware Workstation 或手动连接。",
    "vmrun missing. Install VMware Workstation or connect manually.",
  ],
  noRunning: [
    "没有发现运行中的虚拟机，请先开机。",
    "Start a VM in Workstation to discover it.",
  ],
  noTools: [
    "请检查客户机内的 open-vm-tools 服务。",
    "Check open-vm-tools in the guest.",
  ],
  noIP: [
    "没有获取到 IP，请检查 VMware Tools 和虚拟机网络。",
    "No IP. Check VMware Tools and guest networking.",
  ],
  listFailed: [
    "无法列出虚拟机，请检查 VMware 权限。",
    "Cannot list VMs. Check VMware permissions.",
  ],
  port22: [
    "默认端口 22 不可达，可尝试自定义端口。",
    "Port 22 unavailable. Try a custom port.",
  ],
  port: [
    "端口不可达，请检查地址、SSH 服务和防火墙。",
    "Check the address, SSH service and firewall.",
  ],
  auth: [
    "认证失败，请核对用户名和凭据。",
    "Authentication failed. Verify user and credentials.",
  ],
  handshake: [
    "SSH 握手失败，请核对服务类型和端口。",
    "SSH handshake failed. Verify service and port.",
  ],
  privateKey: [
    "私钥或口令无效，请填写本机私钥文件路径。",
    "Check local private key path and passphrase.",
  ],
  reenter: [
    "指纹已变更，请重新输入凭据。",
    "Host key changed. Re-enter credentials.",
  ],
  lost: [
    "连接已断开。请刷新发现列表后重连。",
    "Connection lost. Rescan and reconnect.",
  ],
  offline: ["请先连接目标虚拟机。", "Connect the target VM first."],
  probeFailed: [
    "环境采集失败，请检查 Shell 后重试。",
    "Profile scan failed. Check the shell and retry.",
  ],
  disk: [
    "VMX 所在盘可用空间不足 5 GiB 或无法检测。",
    "Cannot verify 5 GiB free on VMX volume.",
  ],
  snapshotFailed: [
    "快照操作未确认成功，请在 VMware 核对。",
    "Snapshot operation uncertain. Check VMware.",
  ],
  denied: [
    "已拒绝或审批超时，任务结束。",
    "Denied or approval expired. Task ended.",
  ],
  stopped: [
    "已停止。请核对远端进程是否仍在运行。",
    "Stopped. Verify remote processes separately.",
  ],
  network: [
    "请求失败，请检查模型地址、网络和超时。",
    "Check model URL, network and timeout.",
  ],
  uploaded: [
    "上传完成，已切换到新版本。",
    "Upload complete. New version selected.",
  ],
  toolOK: [
    "连接成功，支持工具调用。测试未执行命令。",
    "Connected. Tool calls supported. No commands executed.",
  ],
  chatOK: [
    "模型已响应，未确认工具能力。",
    "Model responded. Tool support unconfirmed.",
  ],
  roundLimit: ["已达模型轮数上限", "Model round limit reached"],
  callLimit: ["已达工具调用次数上限", "Tool call limit reached"],
  tokenLimit: ["已达 Token 预算", "Token budget reached"],
  contextLimit: ["已达累计上下文预算", "Cumulative context budget reached"],
  requestLimit: [
    "单次请求超过 48 KB，请缩短输入",
    "Request exceeds 48 KB. Shorten your prompt.",
  ],
  replyLimit: ["单次回复超过 24 KB", "Response exceeds 24 KB"],
  batchLimit: ["单轮工具超过 6 个", "More than six tools in one round"],
  argumentLimit: [
    "工具参数过长，请分段处理",
    "Tool arguments too long. Split the operation.",
  ],
  budget: [
    "达到本次任务的执行或上下文上限。",
    "Execution or context limit reached.",
  ],
  repeat: ["检测到重复调用，已停止。", "Repeated call stopped."],
  invalidTool: [
    "模型工具参数不合法，已阻止。",
    "Invalid tool request blocked.",
  ],
  https: ["外部模型须使用 HTTPS。", "Remote models require HTTPS."],
  invalid: ["请核对必填字段和取值。", "Check required fields and values."],
  modelFormat: [
    "无法识别模型响应，请检查兼容性。",
    "Unexpected model response. Check compatibility.",
  ],
  incomplete: [
    "响应被截断，未执行工具。",
    "Incomplete response. No tool executed.",
  ],
  busy: ["请等待当前操作结束。", "Wait for the current operation."],
};
