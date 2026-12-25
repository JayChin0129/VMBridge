const HINTS: [string, string, string][] = [
  [
    "missing distribution:",
    "缺少已安装的软件包，请检查包名或先安装它。",
    "A package is missing. Check the name or install it first.",
  ],
  [
    "no matching distribution found",
    "当前源中找不到匹配的版本，请检查包名或版本约束。",
    "No matching version found. Check the package name or version pin.",
  ],
  [
    "version mismatch:",
    "依赖版本不匹配，请调整版本约束。",
    "Dependency version mismatch. Adjust the version constraints.",
  ],
  [
    "no module named pip",
    "当前环境缺少 pip，请先安装或修复 pip。",
    "pip is not installed in this environment. Install or repair pip.",
  ],
  [
    "externally-managed-environment",
    "当前环境由系统管理，请改用虚拟环境安装。",
    "This environment is externally managed. Use a virtual environment.",
  ],
  [
    "resolutionimpossible",
    "依赖无法同时满足，请放宽或统一版本约束。",
    "Dependencies cannot be resolved together. Relax or align the versions.",
  ],
  [
    "non-resolvable parent pom",
    "无法解析父级 POM，请检查仓库与父版本。",
    "Parent POM cannot be resolved. Check the repository and parent version.",
  ],
  [
    "could not resolve dependencies",
    "依赖解析失败，请检查仓库连接与版本是否可用。",
    "Dependency resolution failed. Check repository access and versions.",
  ],
  [
    "in offline mode",
    "请检查 Maven 本地缓存和构建的离线设置。",
    "Check the local Maven cache and offline build settings.",
  ],
  [
    "release version not supported",
    "请确认构建所用 JDK 支持项目指定的 Java 版本。",
    "Check that the build JDK supports the requested Java release.",
  ],
  [
    "compilation failure",
    "编译失败，请检查构建输出中的错误。",
    "Compilation failed. Check the build output for errors.",
  ],
];

export function dependencyHint(log: string, en: boolean): string {
  const tail = (log || "").slice(-32768).toLowerCase();
  for (const [key, zh, eng] of HINTS) {
    if (tail.includes(key)) return en ? eng : zh;
  }
  return "";
}
