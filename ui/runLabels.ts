interface StepText {
  label: [string, string];
  help: [string, string];
}

const STEPS: Record<string, StepText> = {
  require_forward: {
    label: ["检查转发端口", "Check forwarded ports"],
    help: [
      "确认指定转发已在当前虚拟机启用",
      "Checks for the required forward on this guest",
    ],
  },
  sync: {
    label: ["同步文件", "Sync files"],
    help: [
      "检测到变化时单独发起审批",
      "Changes are detected and approved separately",
    ],
  },
  check_environment: {
    label: ["检查环境", "Check environment"],
    help: [
      "确认解释器或 Java 版本，并审查列出的依赖检查",
      "Review runtime and any listed dependency checks",
    ],
  },
  venv: {
    label: ["准备虚拟环境", "Prepare virtualenv"],
    help: [
      "创建或复用项目虚拟环境",
      "Creates or reuses the project virtual environment",
    ],
  },
  dependencies: {
    label: ["安装依赖", "Install dependencies"],
    help: [
      "pip 可能联网并运行第三方代码",
      "pip can reach the network and run third-party code",
    ],
  },
  check_dependencies: {
    label: ["检查依赖声明", "Check dependency declarations"],
    help: [
      "只检查简单声明，不做完整解析",
      "Only simple declarations are checked, not full resolution",
    ],
  },
  run_python: {
    label: ["运行 Python", "Run Python"],
    help: [
      "在项目中执行 Python 脚本",
      "Runs a Python script inside the project",
    ],
  },
  run_custom: {
    label: ["运行项目脚本", "Run project script"],
    help: [
      "审批后在虚拟机中执行指定脚本",
      "Run the chosen script on the guest after approval",
    ],
  },
  build: {
    label: ["构建项目", "Build project"],
    help: ["在 Linux 上执行 Maven 构建", "Runs a Maven build on Linux"],
  },
  windows_build: {
    label: ["Windows 构建", "Windows build"],
    help: [
      "可能联网且没有进程沙箱",
      "May reach the network and has no process sandbox",
    ],
  },
  upload_jar: {
    label: ["上传 JAR", "Upload JAR"],
    help: [
      "把构建产出的 JAR 传到目标位置",
      "Sends the built JAR to the target location",
    ],
  },
  run_jar: {
    label: ["运行 JAR", "Run JAR"],
    help: ["启动已构建的 JAR 程序", "Starts the built JAR program"],
  },
  check_port: {
    label: ["检查端口监听", "Check port"],
    help: [
      "仅确认监听状态，无法确认健康",
      "A listening port does not prove application health",
    ],
  },
  collect_artifacts: {
    label: ["收集产物", "Collect artifacts"],
    help: [
      "收集新增或变化的受支持结果",
      "Collects new or changed supported results",
    ],
  },
  pull_results: {
    label: ["取回结果", "Pull results"],
    help: [
      "批准本次自动取回的结果",
      "Approves the results pulled automatically this time",
    ],
  },
  model_request: {
    label: ["模型请求", "Model request"],
    help: [
      "向模型发送提示并读取回复",
      "Sends a prompt to the model and reads the reply",
    ],
  },
  execute_command: {
    label: ["执行命令", "Execute command"],
    help: [
      "执行一条命令，可能改动系统状态",
      "Runs one command that may change system state",
    ],
  },
  read_file: {
    label: ["读取文件", "Read file"],
    help: ["读取指定文件内容", "Reads the content of a given file"],
  },
  write_file: {
    label: ["写入文件", "Write file"],
    help: [
      "写入文件，会覆盖原有内容",
      "Writes a file and may overwrite existing content",
    ],
  },
  list_directory: {
    label: ["列出目录", "List directory"],
    help: [
      "列出目录内容用于确认路径",
      "Lists directory entries to confirm paths",
    ],
  },
  get_system_info: {
    label: ["系统信息", "System info"],
    help: ["读取系统的基础信息", "Reads basic system information"],
  },
  get_environment_memory: {
    label: ["环境记忆", "Environment memory"],
    help: ["读取已记录的环境记忆内容", "Reads the stored environment memory"],
  },
};

export function stepLabel(key: string, en: boolean): string {
  const step = Object.hasOwn(STEPS, key) ? STEPS[key] : undefined;
  return step ? step.label[en ? 1 : 0] : key;
}

export function stepHelp(key: string, en: boolean): string {
  const step = Object.hasOwn(STEPS, key) ? STEPS[key] : undefined;
  return step ? step.help[en ? 1 : 0] : "";
}
