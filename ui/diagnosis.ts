import { dependencyHint } from "./depHints";

/**
 * Local error diagnosis for build/run logs.
 *
 * `diagnose` inspects a raw log string and returns a concise, bilingual
 * (English / Chinese) hint with a suggested next step for a handful of
 * well-known local environment failures. It never echoes log content back.
 * Unknown or empty logs produce an empty string.
 *
 * Pure function: no IO, no dependencies, no side effects.
 */

interface Rule {
  id: string;
  patterns: RegExp[];
  en: string;
  zh: string;
  nextEn: string;
  nextZh: string;
}

/** Ordered: the first matching rule wins. */
const RULES: Rule[] = [
  {
    id: "python-venv",
    patterns: [
      /\bNo module named ['"]?venv\b/i,
      /\bensurepip\b.*\bnot\b/i,
      /\bCould not find platform independent libraries\b/i,
      /\bvenv:?\s*(error|not found|no such file)\b/i,
      /\bpython3?-venv:\s*(command )?not found\b/i,
      /\bactivate:\s*(No such file or directory|command not found)\b/i,
      /\bENOENT\b.*\b(venv|activate)\b/i,
    ],
    en: "Python virtual environment (venv) is missing or unusable.",
    zh: "Python 虚拟环境（venv）缺失或不可用。",
    nextEn:
      "Install the venv package (e.g. apt install python3-venv), then recreate it: python3 -m venv .venv.",
    nextZh:
      "请安装 venv 组件（如 apt install python3-venv），再重建：python3 -m venv .venv。",
  },
  {
    id: "python-module",
    patterns: [
      /Missing distribution:|Version mismatch:/i,
      /\bModuleNotFoundError\b/i,
      /\bImportError:?\s+No module named\b/i,
      /\bNo module named ['"]?[\w.]/i,
      /\bcannot import name\b/i,
    ],
    en: "Python module not found in the active interpreter.",
    zh: "当前 Python 解释器中找不到所需模块。",
    nextEn:
      "Review the requirements and approve installation in the project venv.",
    nextZh: "请核对依赖声明，在运行配置中审批项目虚拟环境的安装。",
  },
  {
    id: "python-interpreter",
    patterns: [
      /\bpython(3(\.\d+)?)?(\.exe)?:\s*(command )?not found\b/i,
      /\b'python(3(\.\d+)?)?' is not recognized\b/i,
      /\bNo Python at\b/i,
      /\bPython was not found\b/i,
      /\bno such file or directory.*\bpython3?(\.\d+)?\b/i,
      /\b(pyenv|asdf|conda):\s*(command )?not found\b/i,
    ],
    en: "No usable Python interpreter found.",
    zh: "未找到可用的 Python 解释器。",
    nextEn:
      "Install Python 3 and make sure it is on PATH, then re-check `python3 --version`.",
    nextZh:
      "请安装 Python 3 并确认其在 PATH 中，然后执行 `python3 --version` 检查。",
  },
  {
    id: "java-maven",
    patterns: [
      /\bmvn(\.cmd)?:\s*(command )?not found\b/i,
      /\b'mvn' is not recognized\b/i,
      /\bMaven\b.{0,40}\b(not found|is not recognized)\b/i,
      /\bNoGoalsSpecifiedException\b/i,
      /\bCould not find or load main class org\.codehaus\.plexus\.classworlds\b/i,
    ],
    en: "Maven is not installed or not on PATH.",
    zh: "Maven 未安装或不在 PATH 中。",
    nextEn: "Install Maven (or use ./mvnw) and verify with `mvn -v`.",
    nextZh: "请安装 Maven（或使用 ./mvnw），并用 `mvn -v` 验证。",
  },
  {
    id: "java-jdk",
    patterns: [
      /\bJAVA_HOME\b.{0,60}\b(not set|not defined|is not set|invalid|not found)\b/i,
      /\bNo Java runtime present\b/i,
      /\bUnable to locate a Java Runtime\b/i,
      /\b(UnsupportedClassVersionError|class file has wrong version)\b/i,
      /\binvalid (target|source) release\b/i,
      /\bjava(\.exe)?:\s*(command )?not found\b/i,
      /\b'java' is not recognized\b/i,
    ],
    en: "JDK missing, or the wrong Java version is used.",
    zh: "缺少 JDK，或使用了错误的 Java 版本。",
    nextEn: "Install a matching JDK, set JAVA_HOME, and check `java -version`.",
    nextZh: "请安装匹配的 JDK，设置 JAVA_HOME，并执行 `java -version` 检查。",
  },
  {
    id: "java-jar",
    patterns: [
      /\bno main manifest attribute\b/i,
      /\bError: Unable to access jarfile\b/i,
      /\bInvalid or corrupt jarfile\b/i,
      /\bCould not find or load main class\b/i,
      /\bjarfile .* (not found|does not exist)\b/i,
    ],
    en: "The JAR is missing, corrupt, or has no runnable main class.",
    zh: "JAR 缺失、损坏，或缺少可运行的主类。",
    nextEn:
      "Rebuild the JAR (mvn package) and confirm the path and manifest Main-Class.",
    nextZh:
      "请重新打包（mvn package），并确认路径与 manifest 中的 Main-Class。",
  },
  {
    id: "port-busy",
    patterns: [
      /\bEADDRINUSE\b/i,
      /\bAddress already in use\b/i,
      /\bport\b.{0,30}\b(already in use|is already allocated|is in use)\b/i,
      /\bBindException\b.{0,40}\b(port|in use)\b/i,
      /\bWeb server failed to start\b.{0,40}\bport\b/i,
      /\bOSError:\s*\[Errno 98\]/i,
      /\bOSError:\s*\[Errno 48\]/i,
    ],
    en: "The port is already in use by another process.",
    zh: "端口已被其他进程占用。",
    nextEn:
      "Verify which application owns the listener or choose another port.",
    nextZh: "请核实监听进程归属，或改用其他端口。",
  },
  {
    id: "db-connection",
    patterns: [
      /\bOperationalError\b.{0,60}\b(connect|connection)\b/i,
      /\b(Can't|Cannot|could not) connect to (the )?(database|server|host)\b/i,
      /\bConnection refused\b.{0,60}\b(5432|3306|1521|27017|database|db)\b/i,
      /\b(psycopg2|pymysql|MySQLdb|sqlalchemy)\b.{0,60}\b(error|refused|denied)\b/i,
      /\b(Communications link failure|Access denied for user|Unknown database)\b/i,
      /\bFATAL:\s+(password authentication failed|database .* does not exist)\b/i,
      /\bHikariPool\b.{0,60}\b(failed|exception)\b/i,
      /\bJDBC\b.{0,60}\b(connection|SQLException)\b/i,
      /\bSQLSTATE\b/i,
    ],
    en: "Database connection failed (server down, wrong URL, or bad credentials).",
    zh: "数据库连接失败（服务未启动、地址错误或凭据不正确）。",
    nextEn:
      "Start the database, then verify host, port, database name and credentials.",
    nextZh: "请先启动数据库，再核对主机、端口、库名与账号密码。",
  },
  {
    id: "path",
    patterns: [
      /\bNo such file or directory\b/i,
      /\b(FileNotFoundError|ENOENT)\b/i,
      /\bcannot find the path specified\b/i,
      /\bThe system cannot find the (path|file) specified\b/i,
      /\b(path|directory|file) .{0,60}\b(does not exist|not found)\b/i,
      /\bnot a directory\b/i,
    ],
    en: "A required file or directory path does not exist.",
    zh: "所需的文件或目录路径不存在。",
    nextEn:
      "Check the path (relative vs. absolute), create the directory, and re-run.",
    nextZh: "请检查路径（相对或绝对），创建缺失目录后重试。",
  },
  {
    id: "permission",
    patterns: [
      /\bEACCES\b/i,
      /\bEPERM\b/i,
      /\bPermission denied\b/i,
      /\bAccess is denied\b/i,
      /\bOperation not permitted\b/i,
      /\b(permission|access) (was )?denied\b/i,
    ],
    en: "Permission denied on a file, directory, or command.",
    zh: "对文件、目录或命令的权限不足。",
    nextEn:
      "Fix ownership/mode (`chmod +x`, `chown`) or run with the right user.",
    nextZh: "请修正属主/权限（`chmod +x`、`chown`），或以对应用户运行。",
  },
  {
    id: "disk-full",
    patterns: [
      /\bENOSPC\b/i,
      /\bNo space left on device\b/i,
      /\bnot enough (disk )?space\b/i,
      /\bThere is not enough space on the disk\b/i,
      /\bDisk quota exceeded\b/i,
      /\bEDQUOT\b/i,
    ],
    en: "The disk is full or the quota is exhausted.",
    zh: "磁盘空间已满或配额已用尽。",
    nextEn:
      "Free space (clean caches/build output) and check usage with `df -h`.",
    nextZh: "请清理缓存/构建产物释放空间，并用 `df -h` 查看占用。",
  },
  {
    id: "maven-build",
    patterns: [/BUILD FAILURE|Maven build failed|Failed to execute goal/i],
    en: "Maven build failed.",
    zh: "Maven 构建失败。",
    nextEn: "Check the first failed plugin, dependencies and JDK.",
    nextZh: "检查首个失败的插件、依赖和 JDK。",
  },
  {
    id: "network",
    patterns: [/connection refused|ECONNREFUSED/i],
    en: "Connection refused.",
    zh: "连接被拒绝。",
    nextEn: "Verify the service listener and tunnel.",
    nextZh: "核对服务监听地址、端口和转发状态。",
  },
];

/** Maximum number of log characters scanned (keeps matching cheap on huge logs). */
const MAX_SCAN = 200_000;

/**
 * Detect a known local environment failure in `log`.
 *
 * @param log Raw log text (may be empty, huge, or full of noise).
 * @param zh  When true, return the Chinese hint; otherwise English.
 * @returns A concise hint string, or '' when nothing matches.
 */
export function diagnose(log: string, zh: boolean): string {
  if (typeof log !== "string" || log.length === 0) return "";

  if (log.slice(-2048).includes("Missing guest variable:"))
    return zh
      ? "客户机中缺少必需的环境变量。请在 SSH 非交互环境中配置后重试，勿粘贴变量值。"
      : "A required variable is missing. Check the non-interactive SSH environment. Keep values private.";
  const specific = dependencyHint(log, !zh);
  if (specific) return specific;
  const text = log.slice(-MAX_SCAN);

  for (const rule of RULES) {
    for (const pattern of rule.patterns) {
      if (pattern.test(text)) {
        return zh
          ? `${rule.zh} 下一步：${rule.nextZh}`
          : `${rule.en} Next: ${rule.nextEn}`;
      }
    }
  }

  return "";
}
