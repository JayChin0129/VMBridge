export type Privacy = {
  Mode: string;
  Strict: boolean;
  NoHistory: boolean;
  History: boolean;
  Memory: boolean;
};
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
  Title?: string;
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
    Privacy: Privacy;
    IDE?: Record<string, string>;
    Last: string;
    Local: VM;
    VMs: Record<string, VM>;
    Model: Model;
  };
  view: {
    Found: Found[] | null;
    Outbound?: {
      URL: string;
      Payload: string;
      Bytes: number;
      Blocked: string[];
    };
    Live: string;
    RunProject: string;
    RunSteps: string[] | null;
    PortStatus: string;
    Artifacts?: {
      Name: string;
      Bytes: number;
      Remote: string;
      Local: string;
    }[];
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
export type DoctorState = "ok" | "info" | "warn" | "fail";
export type DoctorCheck = {
  ID: string;
  State: DoctorState;
  Detail: string;
};
export type DoctorReport = {
  Connected: boolean;
  Checks: DoctorCheck[];
};
declare global {
  interface Window {
    go: { main: { PublicAPI: Record<string, (...a: any[]) => Promise<any>> } };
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
export const api = () => window.go.main.PublicAPI;
// One-shot diagnosis never reuses history or remembered guest facts. Keep
// legacy fields false even when loading an older workspace from disk.
export const privacyForSave = (p: Privacy): Privacy => ({
  ...p,
  History: false,
  Memory: false,
  NoHistory: false,
});
const doctorNames: Record<string, [string, string]> = {
  platform: ["Windows 环境", "Windows environment"],
  windows: ["Windows 环境", "Windows environment"],
  os: ["操作系统", "Operating system"],
  arch: ["系统架构", "System architecture"],
  webview2: ["WebView2 运行时", "WebView2 runtime"],
  app: ["VMBridge 程序", "VMBridge application"],
  example: ["离线示例", "Offline example"],
  examples: ["离线示例", "Offline example"],
  sample: ["离线示例", "Offline example"],
  shipping_demo: ["运费示例", "Shipping example"],
  workspace: ["项目文件夹", "Project folder"],
  folder: ["项目文件夹", "Project folder"],
  worktree: ["项目目录", "Project folder"],
  folder_access: ["项目目录权限", "Project folder access"],
  vmware: ["VMware Workstation", "VMware Workstation"],
  vmrun: ["虚拟机发现工具 vmrun", "VM discovery (vmrun)"],
  vm: ["虚拟机连接", "VM connection"],
  virtual_machine: ["虚拟机连接", "VM connection"],
  ssh: ["SSH 服务", "SSH service"],
  sftp: ["SFTP 文件服务", "SFTP service"],
  python: ["Python", "Python"],
  python3: ["Python 3", "Python 3"],
  pip: ["pip 依赖工具", "pip package installer"],
  venv: ["Python 虚拟环境", "Python virtual environment"],
  java: ["Java 运行时", "Java runtime"],
  javac: ["Java 编译器", "Java compiler"],
  maven: ["Maven", "Maven"],
  mvn: ["Maven", "Maven"],
  sha256sum: ["SHA-256 校验工具", "SHA-256 checksum tool"],
  awk: ["文本处理工具 awk", "Text processing tool awk"],
  node: ["Node.js", "Node.js"],
  git: ["Git", "Git"],
  shell: ["客户机 Shell", "Guest shell"],
  bash: ["Bash", "Bash"],
  sh: ["POSIX Shell", "POSIX shell"],
  ssh_key: ["SSH 凭据", "SSH credentials"],
  credentials: ["SSH 凭据", "SSH credentials"],
  connection: ["虚拟机连接", "VM connection"],
  network: ["网络与会话", "Network and session"],
  port: ["SSH 端口", "SSH port"],
  sandbox: ["虚拟机隔离", "VM isolation"],
};
export function doctorName(id: string, en: boolean) {
  const key = id.trim().toLowerCase().replace(/[\s-]+/g, "_");
  const known = doctorNames[key] ?? doctorNames[key.replace(/^check_/, "")];
  return known ? known[en ? 1 : 0] : id.replace(/[_-]+/g, " ");
}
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
    "模型已响应，可用于单次诊断；测试未执行命令。",
    "Model responded and is available for single-shot diagnosis; no commands were executed.",
  ],
  chatOK: [
    "模型已响应，可用于单次诊断。",
    "Model responded and is available for single-shot diagnosis.",
  ],
  aiOffline: ["模型已离线，请先选择模型模式", "Choose an AI mode first."],
  rootChanged: [
    "目录身份已变化，请重新选择",
    "Folder identity changed. Reopen the workspace.",
  ],
  overlap: ["请使用互不嵌套的项目目录", "Select a non-overlapping workspace."],
  badRules: [
    "请填写结果目录（以 / 结尾）或 *.csv 等规则，批量取回只支持目录",
    "Use output/ or *.csv. Batch pull requires directories.",
  ],
  pythonEntry: [
    "请选择有效入口、解释器，安装依赖必须使用 venv",
    "Select a synced entry and interpreter. Installs require a venv.",
  ],
  envRefs: [
    "最多 8 个大写变量名，以空格分隔。请勿填写值。",
    "Use up to eight uppercase names separated by spaces. Omit values.",
  ],
  noRequirements: ["找不到依赖声明", "No dependency file found."],
  jarChoice: [
    "请指定 target 下可执行 JAR",
    "Choose a runnable JAR under target.",
  ],
  safetyStop: ["检测到异常循环，已停止", "Abnormal loop stopped."],
  ideMissing: [
    "找不到 IDE，请选择程序路径",
    "IDE unavailable. Choose its executable.",
  ],
  localListenerOnly: [
    "服务仅监听本机回环地址，可在可信虚拟机上使用临时转发。",
    "This service only listens on loopback. Consider a temporary tunnel to a trusted guest.",
  ],
  loopbackOnly: ["仅允许回环地址", "Loopback required"],
  portConflict: ["端口已占用", "Port conflict"],
  forwardDenied: [
    "转发被拒绝，请检查 SSH 策略",
    "Forwarding denied. Check SSH policy.",
  ],
  forwardUnverified: [
    "无法确认仅回环监听，已停止",
    "Could not verify loopback-only bind.",
  ],
  forwardClosed: ["所需转发未开启", "Required tunnel is closed."],
  notListening: ["请检查 Windows 本机监听", "Check Windows listener."],
  directUnknown: [
    "无法验证直连，请检查路由或防火墙",
    "Could not verify access. Check routing or firewall.",
  ],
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
