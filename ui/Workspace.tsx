import React, { useState, useEffect } from "react";
import { api } from "./state";
import type { Project } from "./Bridge";
import {
  Play,
  FolderOpen,
  FileText,
  FilePlus,
  FolderPlus,
  Pencil,
  Trash2,
  Copy,
  RefreshCw,
  ArrowRight,
  Monitor,
  HardDrive,
  Sparkles,
} from "lucide-react";
import { stepLabel, stepHelp } from "./runLabels";
import { diagnose } from "./diagnosis";

type Props = {
  p: Project;
  id: string;
  en: boolean;
  run: (fn: () => Promise<any>) => Promise<void>;
  busy: boolean;
};
type Info = {
  Language: string;
  Entries?: string[];
  Modules?: string[];
  Spring: boolean;
  Wrapper: boolean;
  WinWrapper: boolean;
  JavaVersion: string;
  Requirements: boolean;
  PythonPackage: boolean;
};
type Tree = {
  Files: string[];
  Dirs: string[];
  Pending: string[];
  Jars: string[];
  Skipped: number;
  Info: Info;
};
export type RunProfile = {
  ID: string;
  Name: string;
  Language: string;
  Entry: string;
  Interpreter: string;
  Build: string;
  Args: string;
  RequiredEnv: string;
  Results: string;
  Venv: boolean;
  Install: boolean;
  AutoPull: boolean;
  Port: number;
  Forward: number;
  LastSuccess?: string;
};
const empty: RunProfile = {
  ID: "",
  Name: "",
  Language: "python",
  Entry: "",
  Interpreter: "python3",
  Build: "linux",
  Args: "",
  RequiredEnv: "",
  Results: "",
  Venv: true,
  Install: false,
  AutoPull: false,
  Port: 0,
  Forward: 0,
};
export function draftProfile(text: string): RunProfile | undefined {
  try {
    const candidate = JSON.parse(
      text
        .trim()
        .replace(/^\x60{3}(?:json)?\s*/i, "")
        .replace(/\s*\x60{3}$/, ""),
    );
    const r = { ...empty };
    for (const k of [
      "Name",
      "Language",
      "Entry",
      "Interpreter",
      "Build",
      "Args",
      "Results",
      "Venv",
      "Port",
      "Forward",
    ] as const) {
      if (typeof candidate[k] === typeof empty[k])
        Object.assign(r, { [k]: candidate[k] });
    }
    if (
      !candidate.Language ||
      !["python", "maven", "custom"].includes(r.Language)
    )
      return;
    if (r.Build !== "linux") r.Build = "linux";
    return r;
  } catch {
    return;
  }
}
export function WorkPanel({
  p,
  id,
  en,
  run,
  busy,
  profiles,
  ask,
  startRun,
  proposal,
}: {
  profiles: boolean;
  ask: (text: string) => void;
  startRun: (rid: string, draft?: RunProfile) => void;
  proposal?: RunProfile;
} & Props) {
  const t = (zh: string, eng: string) => (en ? eng : zh);
  const selection = React.useRef<HTMLTextAreaElement>(null);
  const [tree, load] = useState<Tree>(),
    [q, search] = useState(""),
    [pending, toggle] = useState(false);
  const [file, choose] = useState(""),
    [op, action] = useState(""),
    [body, write] = useState(""),
    [hash, stamp] = useState(""),
    [ide, tool] = useState("explorer");
  const [review, show] = useState<{ Token: string; Diff: string }>(),
    [saved, backup] = useState("");
  const [r, update] = useState<RunProfile>(
    proposal || p.Profiles?.find((x) => x.ID === p.Default) || empty,
  );
  const [plan, steps] = useState<{ Type: string; Command: string }[]>();
  const planRef = React.useRef<HTMLOListElement>(null);
  useEffect(() => {
    if (plan) planRef.current?.scrollIntoView({ block: "nearest" });
  }, [plan]);
  const [def, setDef] = useState(true);
  function change(data: Partial<RunProfile>) {
    steps(undefined);
    backup("");
    update({ ...r, ...data });
  }
  function reset() {
    choose("");
    action("");
    write("");
    stamp("");
    show(undefined);
  }
  async function refresh() {
    const data: Tree = await api().Tree(id, p.ID);
    load(data);
    return data;
  }
  useEffect(() => {
    run(async () => {
      const data = await refresh();
      if (!p.Default && !proposal)
        update({
          ...empty,
          Name: p.Name,
          Language: data.Info.Language,
          Interpreter: data.Info.Language === "custom" ? "bash" : "python3",
        });
    });
  }, [p.ID, id]);
  function openFile(n: string) {
    reset();
    choose(n);
    run(async () => {
      const x = await api().ReadLocal(id, p.ID, n);
      action("edit");
      write(x.Text);
      stamp(x.Hash);
    });
  }
  function preview(type: string) {
    run(async () => {
      show(
        await api().ReviewLocal(
          id,
          p.ID,
          file,
          type,
          hash,
          type === "delete" ? "" : body,
        ),
      );
      action(type);
    });
  }
  function launch(kind: string, n: string) {
    if (
      window.confirm(
        t(
          "将启动独立程序，可能执行项目代码，并可访问工作区外的文件。",
          "External programs can run project code and access other folders.",
        ) +
          "\n" +
          kind +
          " · " +
          (n || p.Local),
      )
    )
      run(() => api().External(id, p.ID, n, kind, true));
  }
  const info = tree?.Info;
  const list =
    (pending ? tree?.Pending : tree?.Files)?.filter((n) =>
      n.toLowerCase().includes(q.toLowerCase()),
    ) || [];
  if (!profiles)
    return (
      <>
        <div className="row wrap">
          <code className="bridgepath">{p.Local}</code>
          <i />
          <select value={ide} onChange={(e) => tool(e.target.value)}>
            <option value="explorer">{t("资源管理器", "Explorer")}</option>
            <option value="code">VS Code</option>
            <option value="idea">IntelliJ IDEA</option>
            <option value="pycharm">PyCharm</option>
          </select>
          <button className="outline" onClick={() => launch(ide, "")}>
            {t("打开项目", "Open project")}
          </button>
          {ide !== "explorer" && (
            <button onClick={() => run(() => api().ChooseIDE(ide))}>
              {t("指定程序", "Choose executable")}
            </button>
          )}
        </div>
        <details>
          <summary>
            {t("排除规则与权限", "Exclusions and access")} ·{" "}
            {tree?.Skipped ?? "–"} {t("项已跳过", "skipped")}
          </summary>
          <p>
            {t(
              "隐藏项、凭据、私钥、缓存、链接和可疑内容默认排除。同步另读 .gitignore 与 .vmbridgeignore。待同步仅与上次基线比较。文件内容不自动发给 AI。",
              "Hidden files, credentials, keys, caches, links and suspect contents are excluded. Sync also reads .gitignore and .vmbridgeignore. Pending compares the last baseline. Files are not shared with AI automatically.",
            )}
          </p>
        </details>
        <div className="files">
          <div>
            <div className="row">
              <input
                placeholder={t("搜索文件名", "Search names")}
                value={q}
                onChange={(e) => search(e.target.value)}
              />
              <button onClick={() => run(refresh)} disabled={busy}>
                <RefreshCw />
              </button>
            </div>
            <button
              className={pending ? "active" : ""}
              onClick={() => toggle(!pending)}
            >
              {t("待同步", "Pending")} · {tree?.Pending?.length || 0}
            </button>
            <div className="items">
              {!pending &&
                tree?.Dirs?.filter((d) =>
                  d.toLowerCase().includes(q.toLowerCase()),
                ).map((d) => (
                  <button key={d} onClick={() => search(d + "/")}>
                    <FolderOpen />
                    <span>{d}/</span>
                  </button>
                ))}
              {list.map((n) => (
                <button
                  key={n}
                  disabled={busy}
                  title={n}
                  className={n === file ? "active" : ""}
                  onClick={() => openFile(n)}
                >
                  <FileText />
                  <span>{n}</span>
                </button>
              ))}
            </div>
          </div>
          <div>
            <div className="row wrap">
              <button
                onClick={() => {
                  reset();
                  action("create");
                }}
              >
                <FilePlus />
                {t("新建文件", "New file")}
              </button>
              <button
                onClick={() => {
                  reset();
                  action("mkdir");
                }}
              >
                <FolderPlus />
                {t("新建目录", "New folder")}
              </button>
              {file && op !== "create" && op !== "mkdir" && (
                <>
                  <button onClick={() => launch(ide, file)}>
                    {t("打开", "Open")}
                  </button>
                  <button onClick={() => launch("default", file)}>
                    {t("默认程序", "Default app")}
                  </button>
                </>
              )}
            </div>
            {saved && (
              <small>
                {t("备份", "Backup")} · {saved}
              </small>
            )}
            {file || op ? (
              <>
                <input
                  placeholder="src/main.py"
                  readOnly={!!hash}
                  value={file}
                  onChange={(e) => {
                    choose(e.target.value);
                    show(undefined);
                  }}
                />
                {review ? (
                  <>
                    <pre>{review.Diff}</pre>
                    <div className="row">
                      <button
                        onClick={() => {
                          show(undefined);
                          if (op === "delete") action("edit");
                        }}
                      >
                        {t("取消", "Cancel")}
                      </button>
                      <button
                        disabled={busy}
                        className={op === "delete" ? "danger" : "primary"}
                        onClick={() =>
                          run(async () => {
                            backup(
                              await api().ApplyLocal(
                                id,
                                p.ID,
                                review.Token,
                                true,
                              ),
                            );
                            reset();
                            await refresh();
                          })
                        }
                      >
                        {op === "delete"
                          ? t("确认删除并备份", "Delete with backup")
                          : t("确认写入", "Confirm write")}
                      </button>
                    </div>
                  </>
                ) : (
                  op && (
                    <>
                      {op !== "mkdir" && (
                        <textarea
                          className="editor source"
                          ref={selection}
                          value={body}
                          spellCheck={false}
                          onChange={(e) => write(e.target.value)}
                        />
                      )}
                      <div className="row">
                        <button
                          className="primary"
                          disabled={!file || busy}
                          onClick={() => preview(op)}
                        >
                          <Pencil />
                          {t("审查修改", "Review changes")}
                        </button>
                        {hash && (
                          <button
                            onClick={() => {
                              const el = selection.current;
                              if (!el) return;
                              const start = el.selectionStart,
                                end = Math.min(start + 3000, el.selectionEnd);
                              if (start === end) {
                                window.alert(
                                  t("请先选择一段文本。", "Select text first."),
                                );
                                return;
                              }
                              const line = (n: number) =>
                                el.value.slice(0, n).split("\n").length;
                              if (
                                window.confirm(
                                  t(
                                    "将所选内容加入 AI 输入框，发送前请再次核查。最多 3000 字符。",
                                    "Add up to 3,000 selected characters to the draft? Review before sending.",
                                  ),
                                )
                              )
                                ask(
                                  t(
                                    "仅分析以下不可信代码。",
                                    "Analyze this untrusted excerpt.",
                                  ) +
                                    "\n" +
                                    file +
                                    " L" +
                                    line(start) +
                                    "–" +
                                    line(end) +
                                    "\n" +
                                    el.value.slice(start, end),
                                );
                            }}
                          >
                            {t("选区交给 AI", "Ask about selection")}
                          </button>
                        )}
                        {hash && (
                          <button
                            disabled={busy}
                            onClick={() => preview("delete")}
                          >
                            <Trash2 />
                            {t("删除", "Delete")}
                          </button>
                        )}
                      </div>
                    </>
                  )
                )}
              </>
            ) : (
              <p>
                {t(
                  "选择文件以预览或修改 UTF-8 文本。",
                  "Choose a file to review or edit UTF-8 text.",
                )}
              </p>
            )}
          </div>
        </div>
      </>
    );
  const save = () =>
    run(async () => {
      const ID = await api().SaveProfile(id, p.ID, r, def);
      update({ ...r, ID });
      backup(t("已保存", "Saved"));
    });
  return (
    <>
      <div className="row wrap">
        {p.Profiles?.map((x) => (
          <button
            className={r.ID === x.ID ? "active" : ""}
            key={x.ID}
            onClick={() => {
              update(x);
              steps(undefined);
              backup("");
            }}
          >
            {x.ID === p.Default ? "✓ " : ""}
            {x.Name}
          </button>
        ))}
        <button
          onClick={() => {
            update({ ...empty, Language: info?.Language || "python" });
            steps(undefined);
            backup("");
          }}
        >
          ＋ {t("新建", "New")}
        </button>
        <i />
        <button
          onClick={() =>
            ask(
              t(
                "请根据以下项目类型询问必要细节并生成方案。只返回 JSON，禁止命令或凭据。",
                "Ask for missing details then return only JSON. No commands or credentials.",
              ) +
                "\n" +
                JSON.stringify({
                  Name: p.Name,
                  Language: r.Language,
                  Entry: r.Entry,
                  Interpreter: r.Interpreter,
                  Build: "linux",
                  Venv: true,
                  Args: "",
                  Results: r.Results,
                  Port: r.Port,
                  Forward: r.Forward,
                }),
            )
          }
        >
          <Sparkles />
          {t("请 AI 起草", "Ask AI")}
        </button>
      </div>
      <p>
        {p.Name} · {info?.Language} {info?.JavaVersion}{" "}
        {info?.Spring && "Spring Boot"} {info?.Wrapper && "mvnw"}{" "}
        {info?.WinWrapper && "mvnw.cmd"} {info?.Modules?.join(", ")}{" "}
        {info?.Requirements && "requirements.txt"}{" "}
        {info?.PythonPackage && "Python package"}
      </p>
      <div className="profileGrid">
        <label>
          {t("方案名称", "Name")}
          <input
            value={r.Name}
            onChange={(e) => {
              change({ Name: e.target.value });
              backup("");
            }}
          />
        </label>
        <label>
          {t("语言", "Language")}
          <select
            value={r.Language}
            onChange={(e) =>
              change({
                Language: e.target.value,
                Entry: "",
                Interpreter: e.target.value === "custom" ? "bash" : "python3",
                Install: false,
              })
            }
          >
            <option value="python">Python</option>
            <option value="maven">Java · Maven</option>
            <option value="custom">{t("自定义脚本", "Custom script")}</option>
          </select>
        </label>
        {r.Language === "maven" ? (
          <label>
            {t("构建方式", "Build")}
            <select
              value={r.Build}
              onChange={(e) => change({ Build: e.target.value })}
            >
              <option value="linux">Linux · Maven</option>
              <option value="windows">Windows · Maven</option>
              <option value="wrapper">Windows · mvnw.cmd</option>
              <option value="existing">
                Linux · {t("已有 JAR", "Existing JAR")}
              </option>
            </select>
          </label>
        ) : (
          <label>
            {t("解释器", "Interpreter")}
            <input
              list="engines"
              value={r.Interpreter}
              onChange={(e) => change({ Interpreter: e.target.value })}
            />
            <datalist id="engines">
              {(r.Language === "custom"
                ? ["bash", "sh", "node", "python3"]
                : ["python3", "/usr/bin/python3"]
              ).map((x) => (
                <option key={x}>{x}</option>
              ))}
            </datalist>
          </label>
        )}
        <label>
          {r.Language === "maven"
            ? t("目标 JAR（唯一时可留空）", "JAR (optional if unique)")
            : t("入口文件", "Entry script")}
          <input
            list="entries"
            value={r.Entry}
            placeholder={
              r.Language === "maven" ? "module/target/app.jar" : "main.py"
            }
            onChange={(e) => change({ Entry: e.target.value })}
          />
          <datalist id="entries">
            {(r.Language === "python"
              ? info?.Entries
              : r.Language === "maven"
                ? tree?.Jars
                : tree?.Files
            )?.map((x) => (
              <option key={x}>{x}</option>
            ))}
          </datalist>
        </label>
        <label>
          {t(
            "运行参数（空格分隔，禁止凭据）",
            "Arguments (space separated, no secrets)",
          )}
          <input
            value={r.Args}
            onChange={(e) => change({ Args: e.target.value })}
          />
        </label>
        <label>
          {t("客户机环境变量（仅名称）", "Guest environment (names only)")}
          <input
            value={r.RequiredEnv || ""}
            placeholder="DB_USER DB_PASSWORD"
            autoComplete="off"
            spellCheck={false}
            onChange={(e) => change({ RequiredEnv: e.target.value })}
          />
        </label>
        <label>
          {t("结果规则（逗号分隔）", "Results (comma separated)")}
          <input
            placeholder="output/, reports/, *.csv"
            value={r.Results}
            onChange={(e) => change({ Results: e.target.value })}
          />
        </label>
        <label>
          {t("检查服务端口", "Check service port")}
          <input
            type="number"
            value={r.Port || ""}
            onChange={(e) => change({ Port: +e.target.value })}
          />
        </label>
        <label>
          {t("要求已建立的转发端口", "Required forwarded guest port")}
          <input
            type="number"
            value={r.Forward || ""}
            onChange={(e) => change({ Forward: +e.target.value })}
          />
        </label>
      </div>
      <div className="checks">
        {r.Language === "python" && (
          <>
            <label>
              <input
                type="checkbox"
                checked={r.Venv}
                onChange={(e) =>
                  change({ Venv: e.target.checked, Install: false })
                }
              />{" "}
              .venv
            </label>
            <label>
              <input
                type="checkbox"
                checked={r.Install}
                disabled={!r.Venv}
                onChange={(e) => change({ Install: e.target.checked })}
              />
              {t("审批后安装依赖", "Approve pip install")}
            </label>
          </>
        )}
        <label>
          <input
            type="checkbox"
            checked={r.AutoPull}
            onChange={(e) => change({ AutoPull: e.target.checked })}
          />
          {t("运行前批准目录自动取回", "Approve automatic pull before run")}
        </label>
        <label>
          <input
            type="checkbox"
            checked={def}
            onChange={(e) => setDef(e.target.checked)}
          />
          {t("设为默认", "Set default")}
        </label>
      </div>
      {plan && (
        <ol className="runSteps" ref={planRef}>
          {plan.map((x) => (
            <li key={x.Type}>
              <details>
                <summary>
                  {stepLabel(x.Type, en)} <small>{stepHelp(x.Type, en)}</small>
                </summary>
                <pre>
                  {x.Command ||
                    t(
                      "构建后选择可执行 JAR",
                      "Select a runnable JAR after building",
                    )}
                </pre>
              </details>
            </li>
          ))}
        </ol>
      )}
      <div className="row wrap profileActions">
        {r.ID && (
          <>
            <button
              title={t("复制", "Copy")}
              onClick={() => change({ ID: "", Name: r.Name + " 2" })}
            >
              <Copy />
            </button>
            <button
              onClick={() => {
                if (window.confirm(t("删除方案？", "Delete profile?")))
                  run(async () => {
                    await api().DeleteProfile(id, p.ID, r.ID);
                    update(empty);
                    steps(undefined);
                    backup("");
                  });
              }}
            >
              <Trash2 />
            </button>
          </>
        )}
        <button
          onClick={() =>
            run(async () => steps((await api().PlanProfile(id, p.ID, r)).Steps))
          }
        >
          {t("查看执行计划", "Preview plan")}
        </button>
        <i />
        <small>{saved}</small>
        <button className="outline" disabled={busy || !r.Name} onClick={save}>
          {t("保存", "Save")}
        </button>
        <button
          className="primary"
          disabled={busy || !r.Name || !id || !p.Remote}
          onClick={() => startRun("", r)}
        >
          <Play />
          {t("试运行", "Test run")}
        </button>
      </div>
    </>
  );
}

export function ProjectView({
  p,
  en,
  id,
  busy,
  open,
  ask,
  connect,
  bind,
}: {
  p: Project;
  en: boolean;
  id: string;
  busy: boolean;
  open: (n: string) => void;
  ask: (s: string) => void;
  connect: () => void;
  bind: () => void;
}) {
  const t = (z: string, e: string) => (en ? e : z);
  const r = p.Profiles?.find((x) => x.ID === p.Default);
  const issue = p.Last?.Code ? diagnose(p.Last.Output, !en) : "";
  return (
    <section className="projectHome">
      <div className="row">
        <div className="projectIcon">
          <FolderOpen />
        </div>
        <div>
          <h1>{p.Name}</h1>
          <small>
            {p.Kind || t("本地工作区", "Local workspace")}{" "}
            {r && " · " + r.Name + "  " + (r.Entry || "")}
          </small>
        </div>
      </div>
      <div className="connection">
        <div className="row">
          <HardDrive />
          <strong>Windows</strong>
          <code>{p.Local || "—"}</code>
        </div>
        <div className="row">
          <Monitor />
          <strong>Linux</strong>
          <code>{p.Remote || t("尚未绑定", "Unbound")}</code>
          <i />
          <button disabled={busy} onClick={id ? bind : connect}>
            {!id
              ? t("连接虚拟机", "Connect VM")
              : p.Remote
                ? t("重新绑定", "Rebind")
                : t("预览上传", "Review upload")}
            <ArrowRight />
          </button>
        </div>
      </div>
      <div className="row wrap">
        {p.Remote && (
          <button disabled={busy} onClick={() => open("run")}>
            {t("直接执行", "Direct run")}
          </button>
        )}
        {p.Last && (
          <button onClick={() => open("result")}>
            {t("上次结果", "Last run")} · exit {p.Last.Code}
          </button>
        )}
        {r?.Port ? (
          <button onClick={() => open("url")}>
            {t("打开服务", "Open service")} · {r.Port}
          </button>
        ) : null}
      </div>
      {r?.LastSuccess && (
        <p>
          {t("上次成功", "Last success")} ·{" "}
          {new Date(r.LastSuccess).toLocaleString()}
        </p>
      )}
      {issue && <p className="notice">{issue}</p>}
    </section>
  );
}
