import { BridgePanel, ProjectHome, type Tab } from "./Bridge";
import React, { useState, useEffect, useRef } from "react";
import { createRoot } from "react-dom/client";
import {
  Folder,
  Trash2,
  FolderPlus,
  Upload,
  MessageSquare,
  Settings2,
  Plus,
  PanelLeft,
  RefreshCw,
  ArrowUp,
  Square,
  Terminal,
  History,
  Database,
  ShieldCheck,
  Sun,
  Moon,
  Languages,
  ChevronDown,
  Cpu,
  Boxes,
  Rocket,
  Stethoscope,
  Monitor,
  Unplug,
  X,
  Check,
  ScrollText,
  ChevronRight,
  SlidersHorizontal,
  LoaderCircle,
} from "lucide-react";
import {
  api,
  merge,
  presets,
  messages,
  stale,
  type Profile,
  type State,
  type Task,
  type Model,
} from "./state";
const Console = React.lazy(() => import("./Terminal"));
import "./style.css";
import "./bridge.css";

function Mark() {
  return (
    <svg viewBox="0 0 48 48" width="1em" height="1em" fill="none" aria-hidden>
      <rect x="1" y="1" width="46" height="46" rx="14" fill="#137e70" />
      <path
        d="m9 15 9 19 6-12 6 12 9-19"
        stroke="#fff"
        strokeWidth="4"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
      <path d="m19 14 5-3 5 3-5 3z" fill="#a8f6d8" />
    </svg>
  );
}
const blank: Profile = {
  ID: "",
  Name: "",
  Host: "",
  User: "",
  Port: 22,
  Key: "",
  Pin: "",
};
function App() {
  const [tab, setTab] = useState<Tab>("check");
  function bridge(page: Tab) {
    msg("");
    setTab(page);
    open("bridge");
  }
  const [limits, setLimits] = useState({
    Rounds: 16,
    Calls: 24,
    KB: 420,
    Tokens: 64000,
  });
  const [s, set] = useState<State>(),
    [en, lang] = useState(localStorage.lang === "en"),
    [dark, theme] = useState(localStorage.theme === "dark"),
    [side, toggle] = useState(true),
    [panel, open] = useState(""),
    [drawer, show] = useState(""),
    [p, profile] = useState(blank),
    [pass, pw] = useState(""),
    [fp, pin] = useState(""),
    [m, model] = useState<Model>({ URL: "", Name: "", Timeout: 90 }),
    [key, setKey] = useState(""),
    [mem, memory] = useState(""),
    [err, msg] = useState(""),
    [input, edit] = useState(""),
    [mode, select] = useState("assist"),
    [goal, asked] = useState(""),
    [empty, hide] = useState(true),
    [task, history] = useState<Task>(),
    [confirmation, confirm] = useState("");
  const [project, setProject] = useState(""),
    [thread, setThread] = useState(""),
    [name, setName] = useState(""),
    [preview, setPreview] = useState<{
      ProjectID: string;
      Kind: string;
      Test: string;
      Run: string;
      Token: string;
      Local: string;
      Remote: string;
      Files: string[];
      Bytes: number;
      Skipped: number;
    } | null>(null);
  const [removal, remove] = useState<{
    vm: string;
    pid: string;
    tid: string;
    label: string;
  } | null>(null);
  const [dropped, drop] = useState("");
  const first = useRef(true),
    box = useRef<HTMLTextAreaElement>(null),
    scroll = useRef<HTMLDivElement>(null);
  const t = (zh: string, eng: string) => (en ? eng : zh);
  const tr = (x: string) => messages[x]?.[+en] || x;
  async function sync(): Promise<State> {
    const next = JSON.parse(await api().State());
    set(next);
    return next;
  }
  function close() {
    drop("");
    remove(null);
    setPreview(null);
    open("");
    pw("");
    setKey("");
    pin("");
    confirm("");
    msg("");
  }
  function setup(v = blank) {
    close();
    profile(v);
    open("vm");
  }
  async function run(fn: () => Promise<any>) {
    msg("");
    try {
      await fn();
    } catch (e) {
      msg(String(e));
    } finally {
      await sync();
    }
  }
  async function connect(v: Profile, password = "", approved = "") {
    if (s?.view.Active && s.view.Active !== v.ID) edit("");
    asked("");
    setProject("");
    setThread("");
    hide(true);
    show("");
    try {
      const f = await api().Connect(v, password, approved);
      if (f) {
        profile(v);
        pin(f);
        open("vm");
      } else close();
    } catch (e) {
      profile(v);
      open("vm");
      pin("");
      throw e;
    }
  }
  async function scan(auto: boolean) {
    await api().Scan();
    const st = await sync();
    const v = merge(st).find((x) => x.ID === st.data.Last);
    if (
      auto &&
      v &&
      v.Host &&
      (v.ID.startsWith("manual-") || st.view.Found?.some((x) => x.ID === v.ID))
    )
      await connect(v);
  }
  useEffect(() => {
    let live = true,
      timer: number;
    async function tick() {
      if (!live) return;
      try {
        if (window.go?.main?.App) {
          if (first.current) {
            first.current = false;
            void run(() => scan(true));
          } else await sync();
        }
      } finally {
        if (live) timer = window.setTimeout(tick, 350);
      }
    }
    tick();
    return () => {
      live = false;
      clearTimeout(timer);
    };
  }, []);
  const retried = useRef(false);
  useEffect(() => {
    if (s?.view.Active) retried.current = false;
    if (s?.view.Status !== "lost" || s?.view.Busy || panel || retried.current)
      return;
    const timeout = setTimeout(() => {
      retried.current = true;
      hide(true);
      edit("");
      void run(() => scan(true));
    }, 3000);
    return () => clearTimeout(timeout);
  }, [s?.view.Status, s?.view.Active, s?.view.Busy, panel]);
  useEffect(() => {
    document.documentElement.classList.toggle("dark", dark);
    localStorage.theme = dark ? "dark" : "light";
    localStorage.lang = en ? "en" : "zh";
  }, [dark, en]);
  useEffect(() => {
    if (scroll.current) scroll.current.scrollTop = scroll.current.scrollHeight;
  }, [
    s?.view.Answer,
    s?.view.Pending?.ID,
    s?.view.Logs?.length,
    thread,
    s?.view.Busy,
  ]);
  useEffect(() => {
    setThread("");
    setProject("");
    asked("");
    hide(true);
    edit("");
  }, [s?.view.Active]);
  useEffect(() => {
    if (!s || !window.runtime?.OnFileDrop) return;
    window.runtime.OnFileDrop((x, y, paths) => {
      if (panel || s.view.Busy) return;
      if (!s.view.Active) {
        msg("offline");
        return;
      }
      if (paths.length !== 1) {
        msg("folderOnly");
        return;
      }
      const el = document.elementFromPoint(x, y);
      const pid =
        el?.closest<HTMLElement>("[data-pid]")?.dataset.pid ?? project;
      const dir = paths[0];
      if (pid) {
        const bound = s.data.VMs[s.view.Active]?.Projects?.find(
          (p) => p.ID === pid,
        );
        if (bound?.Local && bound.Local.toLowerCase() === dir.toLowerCase()) {
          if (pid !== project) start(pid);
          bridge("check");
          return;
        }
        pick(pid, dir);
        return;
      }
      run(async () => {
        const folder = await api().FolderName(dir);
        drop(dir);
        setName(folder);
        open("project");
      });
    }, true);
    return () => window.runtime.OnFileDropOff();
  }, [!!s, s?.view.Active, s?.view.Busy, project, panel]);
  if (!s)
    return (
      <div className="splash">
        <Mark /> VMBridge
      </div>
    );
  const { data: d, view: v } = s,
    id = v.Active,
    current = d.VMs[id],
    items = merge(s),
    records = (current || d.Local)?.History || [],
    tasks = records.filter((x) => !x.Detached),
    pending = v.Pending,
    busy = v.Busy,
    logs = v.Logs || [];
  const projects = current?.Projects || [],
    selected = projects.find((p) => p.ID === project);
  const keyOf = (x: Task) => x.Thread || x.ID;
  const conversation = tasks
    .filter((x) => keyOf(x) === thread && (x.Project || "") === project)
    .reverse();
  const groups = new Map<string, Task[]>();
  for (const x of tasks) {
    const k = keyOf(x);
    if (!groups.has(k)) groups.set(k, []);
    groups.get(k)!.push(x);
  }
  function start(pid = "", tid = "") {
    setProject(pid);
    setThread(tid);
    asked("");
    hide(!tid);
    msg("");
    edit("");
    show("");
    if (!id && tid) select("chat");
    box.current?.focus();
  }
  function askDelete(pid: string, tid: string, label: string) {
    msg("");
    remove({ vm: id, pid, tid, label });
    open("delete");
  }
  function chats(pid: string) {
    return [...groups.entries()]
      .filter(([, xs]) => (xs[0].Project || "") === pid)
      .map(([tid, xs]) => (
        <div className="threadRow row" key={tid}>
          <button
            className={"thread " + (tid === thread ? "active" : "")}
            key={tid}
            disabled={busy}
            onClick={() => start(pid, tid)}
            title={xs[xs.length - 1].Goal}
          >
            <MessageSquare />
            <span>{xs[xs.length - 1].Goal}</span>
            <i />
            {xs.length > 1 && <small>{xs.length}</small>}
          </button>
          <button
            className="trash"
            disabled={busy}
            title={t("删除对话", "Delete conversation")}
            onClick={() => askDelete(pid, tid, xs[xs.length - 1].Goal)}
          >
            <Trash2 />
          </button>
        </div>
      ));
  }
  function pick(pid: string, dir = "") {
    run(async () => {
      const p = dir
        ? await api().DropProject(id, pid, dir)
        : await api().PickProject(id, pid);
      if (p) {
        setPreview({ ...p, ProjectID: pid });
        open("upload");
      }
    });
  }
  function demo() {
    run(async () => {
      const dir: string = await api().Example(id);
      const pid = await api().CreateProject(id, "Shipping · " + dir.slice(-5));
      start(pid);
      const p = await api().DropProject(id, pid, dir);
      setPreview({ ...p, ProjectID: pid });
      open("upload");
    });
  }
  const policies = [
    [
      "ask",
      t("请求批准", "Always ask"),
      t("每次调用工具前都询问。", "Review every tool call."),
    ],
    [
      "assist",
      t("帮我批准", "Assist"),
      t(
        "自动执行固定只读检查，其余操作询问。",
        "Run fixed read-only checks. Ask for other actions.",
      ),
    ],
    [
      "full",
      t("完全访问权限", "Full access"),
      t(
        "首次授权后，本任务可直接执行命令、读写文件和联网。",
        "Once approved, allow commands, file and network access for this task.",
      ),
    ],
    [
      "agent",
      "Agent",
      t(
        "可对本任务中的相同操作重复授权。",
        "Allow repeated identical actions.",
      ),
    ],
    ["chat", "Chat", t("只问答，不执行工具。", "Chat without tools.")],
  ];
  function settings() {
    close();
    model(d.Model);
    open("settings");
  }
  const error = err && (
    <div
      className={
        ["toolOK", "uploaded"].includes(err) ? "notice success" : "notice"
      }
    >
      {tr(err)}
      <button onClick={() => msg("")}>
        <X />
      </button>
    </div>
  );
  function send(resume?: Task) {
    if ((!resume && !input.trim()) || busy) return;
    if (!id && mode !== "chat") {
      setup(items[0]);
      return;
    }
    const q = resume?.Goal || input.trim();
    asked(q);
    edit("");
    hide(false);
    show("");
    run(async () => {
      try {
        if (resume) await api().Resume(id, mode, thread, project, resume.ID);
        else await api().Chat(id, q, mode, thread, project);
      } finally {
        const latest = await sync();
        const x = (latest.data.VMs[id] || latest.data.Local)?.History?.[0];
        if (!thread && x && x.ID !== tasks[0]?.ID) setThread(keyOf(x));
        asked("");
      }
    });
  }
  const shortcuts = [
    [
      Cpu,
      t("检查系统", "System check"),
      t(
        "检查系统负载、内存和磁盘余量，指出异常。",
        "Inspect load, memory and disk usage. Flag anomalies.",
      ),
    ],
    [
      Boxes,
      t("配置环境", "Set up tools"),
      t(
        "请先检查已有工具，再帮我配置开发环境。我需要 ",
        "Check installed tools first, then help me set up ",
      ),
    ],
    [
      Rocket,
      t("部署项目", "Deploy project"),
      t(
        "请先给出部署方案。项目路径是 ",
        "Plan deployment first. My project path is ",
      ),
    ],
    [
      Stethoscope,
      t("排查故障", "Troubleshoot"),
      t(
        "帮我定位问题，先做只读检查。现象是 ",
        "Start with read-only diagnosis. My issue is ",
      ),
    ],
  ] as const;
  function decide(c: string) {
    run(() => api().Decide(pending!.ID, c));
  }
  function choose(x: Task) {
    close();
    history(x);
    open("history");
  }
  function field(
    label: string,
    value: string,
    update: (n: string) => void,
    type = "text",
    hint = "",
  ) {
    return (
      <label>
        {label}
        <input
          type={type}
          autoComplete="off"
          value={value}
          placeholder={hint}
          onChange={(e) => update(e.target.value)}
        />
      </label>
    );
  }
  const diagnostic = v.Status || v.Diagnostic;
  return (
    <main>
      {side && (
        <aside>
          <div className="brand">
            <Mark />
            VMBridge
          </div>
          <button className="new" disabled={busy} onClick={() => start()}>
            <Plus />
            {t("新建对话", "New chat")}
          </button>
          <div className="row section">
            {t("我的虚拟机", "Virtual machines")}
            <i />
            <button
              disabled={busy}
              title={t("刷新并重连", "Scan and reconnect")}
              onClick={() => run(() => scan(!id))}
            >
              <RefreshCw />
            </button>
            <button
              disabled={busy}
              title={t("手动添加", "Add manually")}
              onClick={() => setup()}
            >
              <Plus />
            </button>
          </div>
          <div className="machines">
            {items.map((f) => (
              <div
                className={"row machine " + (id === f.ID ? "active" : "")}
                key={f.ID}
              >
                <button
                  disabled={busy}
                  onClick={() =>
                    f.User && f.Host ? run(() => connect(f)) : setup(f)
                  }
                >
                  <Monitor />
                  <span>{f.Name}</span>
                  {id === f.ID && <b />}
                </button>
                <button
                  title={t("连接设置", "Edit connection")}
                  disabled={busy}
                  onClick={() => setup(f)}
                >
                  <SlidersHorizontal />
                </button>
              </div>
            ))}
          </div>
          {!items.length && (
            <button disabled={busy} onClick={() => setup()}>
              <Plus />
              {t("手动连接", "Add connection")}
            </button>
          )}
          <div className="section">{t("工作区", "Workspace")}</div>
          <button
            disabled={!id || busy}
            onClick={() => {
              memory(JSON.stringify(current.Memory || {}, null, 2));
              open("memory");
            }}
          >
            <Database />
            {t("环境记忆", "VM memory")}
            {id && stale(current.Memory?.updated || "") && (
              <small>{t("待刷新", "Stale")}</small>
            )}
          </button>
          <button disabled={!id || busy} onClick={() => open("snap")}>
            <ShieldCheck />
            {t("安全检查点", "Checkpoints")}
          </button>
          <div className="section row">
            <Folder />
            {t("项目", "Projects")}
            <i />
            <button
              disabled={busy}
              title={t("新建项目", "Create project")}
              onClick={() => {
                if (!id) return setup(items[0]);
                setName("");
                open("project");
              }}
            >
              <FolderPlus />
            </button>
          </div>
          {id && (
            <button
              className="dropzone"
              data-pid=""
              disabled={busy}
              onClick={() => {
                setName("");
                open("project");
              }}
            >
              <FolderPlus />
              {t("拖入文件夹新建项目", "Drop folder to create")}
            </button>
          )}
          <div className="past">
            {projects.map((p) => (
              <div className="folder" data-pid={p.ID} key={p.ID}>
                <div className={"row " + (project === p.ID ? "active" : "")}>
                  <button
                    disabled={busy}
                    onClick={() => start(p.ID)}
                    title={p.Name}
                  >
                    <Folder />
                    <span>{p.Name}</span>
                  </button>
                  <button
                    disabled={busy}
                    onClick={() => pick(p.ID)}
                    title={
                      p.Local
                        ? t("重新绑定到新目录", "Rebind to a fresh directory")
                        : t("绑定文件夹", "Bind folder")
                    }
                  >
                    <Upload />
                  </button>
                  <button
                    disabled={busy}
                    onClick={() => start(p.ID)}
                    title={t("项目内新建对话", "New project chat")}
                  >
                    <Plus />
                  </button>
                  <button
                    className="trash"
                    title={t("删除项目", "Delete project")}
                    disabled={busy}
                    onClick={() => askDelete(p.ID, "", p.Name)}
                  >
                    <Trash2 />
                  </button>
                </div>
                {chats(p.ID)}
              </div>
            ))}
            {!id && !projects.length && (
              <button
                disabled={busy}
                onClick={() => {
                  if (!id) return setup(items[0]);
                  setName("");
                  open("project");
                }}
              >
                <Plus />
                {id
                  ? t("新建项目", "Create project")
                  : t("连接后创建项目", "Connect to create")}
              </button>
            )}
            <div className="section row">
              <History />
              {t("其他对话", "Other chats")}
            </div>
            {chats("")}
            {!tasks.length && <p>{t("暂无对话", "No chats yet")}</p>}
          </div>
          <div className="foot row">
            <button title="中文 / English" onClick={() => lang(!en)}>
              <Languages />
              {en ? "中文" : "EN"}
            </button>
            <i />
            <button
              title={t("切换主题", "Switch theme")}
              onClick={() => theme(!dark)}
            >
              {dark ? <Sun /> : <Moon />}
            </button>
          </div>
        </aside>
      )}
      <article className="droparea">
        <header className="row">
          <button title={t("侧栏", "Sidebar")} onClick={() => toggle(!side)}>
            <PanelLeft />
          </button>
          <button disabled={busy} onClick={() => setup(current || items[0])}>
            {current?.Name || t("选择虚拟机", "Select VM")}
            <ChevronDown />
          </button>
          <small className={id ? "online" : ""}>
            {id ? (
              <>
                <b />
                {current.User}@{current.Host}
              </>
            ) : (
              t("未连接", "Offline")
            )}
          </small>
          {id && (
            <button
              disabled={busy}
              title={t("断开连接", "Disconnect")}
              onClick={() =>
                run(async () => {
                  await api().Disconnect();
                  edit("");
                  show("");
                  hide(true);
                })
              }
            >
              <Unplug />
            </button>
          )}
          <i />
          <button disabled={busy} onClick={settings}>
            <span>{d.Model.Name}</span>
            <Settings2 />
          </button>
        </header>
        {selected && (
          <div className="row projectbar">
            <Folder />
            <strong>{selected.Name}</strong>
            <i />
            <button disabled={busy} onClick={() => pick(project)}>
              <Upload />
              {selected.Local
                ? t("重新绑定", "Rebind")
                : t("绑定文件夹", "Bind folder")}
            </button>
            {selected.Local && (
              <>
                {selected.Last && (
                  <button disabled={busy} onClick={() => bridge("result")}>
                    {t("上次结果", "Last result")}
                  </button>
                )}
                <button
                  disabled={busy}
                  className="outline"
                  onClick={() => bridge("run")}
                >
                  {t("运行", "Run")}
                </button>
                <button
                  disabled={busy}
                  className="primary"
                  onClick={() => bridge("check")}
                >
                  <RefreshCw />
                  {t("同步与测试", "Sync & test")}
                </button>
              </>
            )}
          </div>
        )}
        {!panel && error}
        <div className="canvas" ref={scroll}>
          {empty && selected ? (
            <ProjectHome
              p={selected}
              en={en}
              busy={busy}
              open={bridge}
              bind={() => pick(project)}
            />
          ) : empty ? (
            <section className="welcome">
              <div className="hero">
                <Mark />
              </div>
              <h1>
                {id
                  ? t("今天想在虚拟机上做什么？", "What shall we work on?")
                  : t("从一台虚拟机开始", "Start with your VM")}
              </h1>
              <p>
                {id
                  ? t("已连接至 ", "Connected to ") +
                    current.Name +
                    " · " +
                    (current.Memory?.os || "Linux")
                  : "Your VM. Your AI. Zero friction."}
              </p>
              {!id && (
                <div className="discover">
                  <div className="row">
                    <Monitor />
                    <div className="grow">
                      <strong>
                        {busy
                          ? t("正在检查连接…", "Checking connection…")
                          : items[0]?.Name || "VMware Workstation"}
                      </strong>
                      <p>
                        {tr(diagnostic || v.Found?.[0]?.Issue || "") ||
                          [
                            items[0]?.Host,
                            v.Found?.[0]?.Reachable ? "SSH :22 ✓" : "",
                          ]
                            .filter(Boolean)
                            .join(" · ")}
                      </p>
                    </div>
                    <button
                      disabled={busy}
                      className="primary"
                      onClick={() => setup(items[0])}
                    >
                      {t("配置连接", "Connect")}
                      <ChevronRight />
                    </button>
                  </div>
                </div>
              )}
              {id && (
                <div className="demo row">
                  <div className="projectIcon">
                    <Boxes />
                  </div>
                  <div className="grow">
                    <strong>
                      {t(
                        "用一个失败的测试试试 VMBridge",
                        "Start with a failing test",
                      )}
                    </strong>
                    <p>
                      {t(
                        "创建本地 Python 运费示例，预览后上传。只需 Python 3。",
                        "Create a local shipping example and review before upload. Python 3 only.",
                      )}
                    </p>
                  </div>
                  <button disabled={busy} className="primary" onClick={demo}>
                    {t("创建示例", "Try example")}
                    <ArrowUp />
                  </button>
                </div>
              )}
              <div className="shortcuts">
                {shortcuts.map(([Icon, title, q]) => (
                  <button
                    key={title}
                    onClick={() => {
                      edit(q);
                      box.current?.focus();
                    }}
                  >
                    <Icon />
                    {title}
                  </button>
                ))}
              </div>
            </section>
          ) : (
            <section className="chat">
              {conversation.map((x) => (
                <div className="turn" key={x.ID}>
                  <div className="bubble">{x.Goal}</div>
                  <div className="row author">
                    <Mark />
                    VMBridge
                    <i />
                    <button disabled={busy} onClick={() => choose(x)}>
                      {t("任务记录", "Details")} ·{" "}
                      {new Date(x.Date).toLocaleString()}
                    </button>
                  </div>
                  {x.ID === tasks[0]?.ID &&
                    !goal &&
                    logs.map((line, j) => (
                      <details key={j}>
                        <summary>{line.split("\n")[0]}</summary>
                        <pre>{line}</pre>
                      </details>
                    ))}
                  <div className="answer">{tr(x.Summary)}</div>
                  {x.Tokens > 0 && (
                    <small>{x.Tokens.toLocaleString()} tokens</small>
                  )}
                  {(x.Limited || x.Summary === "budget") &&
                    conversation.at(-1) === x &&
                    !busy && (
                      <div className="row">
                        <button className="primary" onClick={() => send(x)}>
                          {t("继续执行", "Continue")}
                        </button>
                        <small>
                          {t(
                            "带上原目标与近期结果，重新计算预算和授权。",
                            "Reuse goal and recent results with fresh limits and approvals.",
                          )}
                        </small>
                      </div>
                    )}
                </div>
              ))}
              {goal && (
                <>
                  <div className="bubble">{goal}</div>
                  <div className="row author">
                    <Mark />
                    VMBridge {busy && <LoaderCircle className="spin" />}
                    <i />
                    <small>
                      {t("轮次", "Rounds")} {v.Round}/{d.Limits.Rounds} ·{" "}
                      {t("工具", "Tools")} {v.Calls}/{d.Limits.Calls} ·{" "}
                      {Math.ceil(v.Bytes / 1000)}/{d.Limits.KB} KB
                    </small>
                  </div>
                  {logs.map((line, j) => (
                    <details key={j}>
                      <summary>{line.split("\n")[0]}</summary>
                      <pre>{line}</pre>
                    </details>
                  ))}
                  <div className="answer">{v.Answer}</div>
                </>
              )}
              {pending && (
                <div className="approval">
                  <strong>
                    {t("需要授权", "Approval needed")} · {current?.User}@
                    {current?.Host}
                  </strong>
                  <p>
                    {pending.Name} ·{" "}
                    {t(
                      "输出将发送给当前模型",
                      "Output goes to the selected provider",
                    )}
                  </p>
                  <pre>{pending.Command}</pre>
                  {mode === "full" && (
                    <p>
                      {t(
                        "完全访问会允许本次任务后续命令、文件读写和联网操作，无需再次确认，可能删除数据或泄露文件。仅在信任此任务时授权。",
                        "Full access allows further commands, file changes and network access without review. Data could be lost or disclosed.",
                      )}
                    </p>
                  )}
                  {pending.CanSnapshot && (
                    <p>
                      {t(
                        "实验性快照会占用磁盘空间，不是完整备份。请确认空间充足。",
                        "Experimental snapshots use disk space and are not backups. Verify free space.",
                      )}
                    </p>
                  )}
                  <div className="row wrap">
                    <button onClick={() => decide("deny")}>
                      {t("拒绝", "Deny")}
                    </button>
                    {mode === "full" && (
                      <button className="danger" onClick={() => decide("full")}>
                        {t("授权本任务完全访问", "Grant for this task")}
                      </button>
                    )}
                    {mode === "agent" && (
                      <button onClick={() => decide("grant")}>
                        {t(
                          "本任务允许相同操作",
                          "Allow identical action this task",
                        )}
                      </button>
                    )}
                    {pending.CanSnapshot && (
                      <button
                        className="outline"
                        onClick={() => decide("snapshot")}
                      >
                        <ShieldCheck />
                        {t("先快照再执行", "Snapshot & run")}
                      </button>
                    )}
                    <button className="primary" onClick={() => decide("once")}>
                      {t("允许一次", "Allow once")}
                    </button>
                  </div>
                </div>
              )}
            </section>
          )}
        </div>
        {goal && (
          <div className="meter">
            {v.Tokens
              ? t("已用 ", "Used ") +
                v.Tokens.toLocaleString() +
                " tokens · " +
                t("剩余 ", "Left ") +
                Math.max(0, d.Limits.Tokens - v.Tokens).toLocaleString()
              : t("等待模型报告 Token 用量", "Awaiting token usage")}{" "}
            / {d.Limits.Tokens.toLocaleString()}
          </div>
        )}
        <div className="composer">
          <textarea
            ref={box}
            value={input}
            onChange={(e) => edit(e.target.value)}
            placeholder={t(
              "描述任务，或询问这台虚拟机的环境…",
              "Describe a task or ask about this VM…",
            )}
            onKeyDown={(e) => {
              if (
                e.key === "Enter" &&
                !e.shiftKey &&
                !e.nativeEvent.isComposing
              ) {
                e.preventDefault();
                send();
              }
            }}
          />
          <div className="row">
            <button
              disabled={busy}
              className={mode === "full" ? "risk" : ""}
              onClick={() => {
                msg("");
                open("permissions");
              }}
            >
              <ShieldCheck />
              {policies.find((p) => p[0] === mode)?.[1]}
              <ChevronDown />
            </button>
            <button
              disabled={busy}
              onClick={() => {
                msg("");
                setLimits(d.Limits);
                open("limits");
              }}
            >
              <SlidersHorizontal />
              {t("预算", "Budget")} · {d.Limits.Tokens.toLocaleString()}
            </button>
            <i />
            {busy ? (
              <button className="primary" onClick={() => api().Stop()}>
                <Square />
                {t("停止", "Stop")}
              </button>
            ) : (
              <button
                className="primary send"
                title={t("发送", "Send")}
                disabled={!input.trim()}
                onClick={() => send()}
              >
                <ArrowUp />
              </button>
            )}
          </div>
        </div>
        <div className="privacy">
          {mode === "chat"
            ? t("问题与近期对话", "Prompt and recent turns")
            : t(
                "问题、近期对话、相关档案与工具结果",
                "Prompt, recent turns, facts and tool output",
              )}{" "}
          {selected ? t("及项目名与路径 ", " + project name and path ") : ""}→{" "}
          {d.Model.URL}
        </div>
        <footer className="row">
          {[
            ["term", Terminal, t("SSH 终端", "SSH terminal")],
            ["log", ScrollText, t("执行输出", "Tool output")],
          ].map(([k, Icon, title]: any) => (
            <button
              key={k}
              className={drawer === k ? "active" : ""}
              onClick={() => show(drawer === k ? "" : k)}
            >
              <Icon />
              {title}
            </button>
          ))}
          <i />
          {drawer && (
            <button onClick={() => show("")}>
              <ChevronDown />
            </button>
          )}
        </footer>
        <div hidden={drawer !== "term"}>
          {id ? (
            <React.Suspense fallback={null}>
              <Console key={id} id={id} />
            </React.Suspense>
          ) : (
            <p>{tr("offline")}</p>
          )}
        </div>
        {drawer === "log" && (
          <pre className="output">
            {logs.join("\n\n") || t("暂无输出", "No output yet")}
          </pre>
        )}
      </article>
      {panel && (
        <div
          className="overlay"
          onKeyDown={(e) => {
            if (e.key === "Escape" && !busy) close();
          }}
        >
          <div className={panel === "bridge" ? "modal wide" : "modal"}>
            <div className="row">
              <h2>
                {
                  {
                    bridge:
                      tab === "check"
                        ? t("同步与测试", "Sync & test")
                        : t("项目运行", "Project run"),
                    delete: removal?.tid
                      ? t("删除对话？", "Delete conversation?")
                      : t("删除项目？", "Delete project?"),
                    permissions: t(
                      "如何批准虚拟机操作？",
                      "How should actions be approved?",
                    ),
                    limits: t("每次任务预算", "Per-task limits"),
                    project: t("新建项目", "Create project"),
                    upload: t("确认上传", "Review upload"),
                    vm: t("连接虚拟机", "Connect VM"),
                    settings: t("模型设置", "Model settings"),
                    memory: t("环境记忆", "VM memory"),
                    snap: t(
                      "安全检查点 · 实验性",
                      "Checkpoints · Experimental",
                    ),
                    history: t("任务记录", "Task details"),
                  }[panel]
                }
              </h2>
              <i />
              <button disabled={busy} onClick={close}>
                <X />
              </button>
            </div>
            {panel === "bridge" && selected && (
              <BridgePanel
                p={selected}
                id={id}
                host={current.User + "@" + current.Host}
                initial={tab}
                en={en}
                busy={busy}
                progress={v.Progress}
                run={run}
                ask={(text) => {
                  close();
                  if (mode === "chat" || mode === "full") select("assist");
                  edit(text);
                  box.current?.focus();
                }}
              />
            )}
            {panel === "delete" && removal && (
              <>
                <pre>{removal.label}</pre>
                <p>
                  {removal.tid
                    ? t(
                        "将永久删除这段对话及其任务记录。",
                        "Permanently delete this conversation and its task history.",
                      )
                    : t(
                        "将永久删除此项目及其全部对话和任务记录。",
                        "Permanently delete this project and all its conversations and tasks.",
                      )}
                </p>
                <p>
                  {t(
                    "Windows 和虚拟机上的文件不会删除。已有快照仍可从安全检查点访问。",
                    "Local and remote files stay intact. Snapshots remain in Checkpoints.",
                  )}
                </p>
                <div className="row">
                  <i />
                  <button onClick={close}>{t("取消", "Cancel")}</button>
                  <button
                    className="danger"
                    disabled={busy || id !== removal.vm}
                    onClick={() =>
                      run(async () => {
                        await api().DeleteLocal(
                          removal.vm,
                          removal.pid,
                          removal.tid,
                        );
                        if (
                          removal.tid
                            ? thread === removal.tid
                            : project === removal.pid
                        )
                          start(removal.tid ? project : "");
                        close();
                      })
                    }
                  >
                    {t("确认删除", "Delete permanently")}
                  </button>
                </div>
              </>
            )}
            {panel === "project" && (
              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  run(async () => {
                    const pid = await api().CreateProject(id, name);
                    close();
                    start(pid);
                    if (dropped) pick(pid, dropped);
                  });
                }}
              >
                {dropped && <p>{dropped}</p>}
                {field(t("项目名称", "Project name"), name, setName)}
                <p>
                  {t(
                    "项目归属当前虚拟机，可包含多个对话。创建后可以上传 Windows 文件夹。",
                    "Projects belong to this VM and can contain multiple chats. Upload a Windows folder after creation.",
                  )}
                </p>
                <button disabled={!name.trim() || busy} className="primary">
                  {t("创建项目", "Create project")}
                </button>
              </form>
            )}
            {panel === "upload" && preview && (
              <>
                <h3>
                  {projects.find((x) => x.ID === preview.ProjectID)?.Name}
                </h3>
                <p>{preview.Local}</p>
                <div className="row">
                  <strong>{preview.Kind}</strong>
                  <code>{preview.Test || preview.Run}</code>
                </div>
                <strong>
                  → {current?.User}@{current?.Host} · ~/{preview.Remote}
                </strong>
                <p>
                  {preview.Files.length} {t("个文件", "files")} ·{" "}
                  {(preview.Bytes / 1048576).toFixed(2)} MiB ·{" "}
                  {t("跳过", "Skipped")} {preview.Skipped}
                </p>
                <p>
                  {t(
                    "绑定将创建新目录并保留旧版本。以后点「同步与测试」增量更新。遵循根目录忽略规则，跳过点文件等。请检查敏感文件，中断可能留下部分文件。",
                    "Binding creates a fresh directory. Sync & test updates it incrementally. Root ignore rules apply. Check for secrets. Interruptions may leave partial files.",
                  )}
                </p>
                <pre>{preview.Files.join("\n")}</pre>
                <p>{v.Progress}</p>
                <button
                  className="primary"
                  disabled={busy || !id || !preview.Token}
                  onClick={() =>
                    run(async () => {
                      setPreview({ ...preview, Token: "" });
                      await api().Upload(preview.Token);
                      close();
                      start(preview.ProjectID);
                      msg("uploaded");
                    })
                  }
                >
                  <Upload />
                  {t("确认绑定并上传", "Bind & upload")}
                </button>
              </>
            )}
            {panel === "vm" && (
              <>
                <p>
                  {tr(v.Found?.find((f) => f.ID === p.ID)?.Issue || "") ||
                    t(
                      "首次连接将采集系统、主目录和常用工具版本。",
                      "First connection records OS, home and tool versions.",
                    )}
                </p>
                {fp ? (
                  <div className="approval">
                    <strong>
                      {p.Pin
                        ? t("警告，主机密钥已变化", "Warning! Host key changed")
                        : t(
                            "首次连接，请独立核对指纹",
                            "First connection. Verify independently",
                          )}
                    </strong>
                    <pre>
                      {p.User}@{p.Host}:{p.Port}
                      {"\n"}
                      {p.Pin && p.Pin + " →\n"}
                      {fp}
                    </pre>
                    <p>
                      {t(
                        "请在虚拟机控制台核对主机公钥指纹。无法确认请取消。",
                        "Check the host key in the guest console. Cancel if uncertain.",
                      )}
                    </p>
                  </div>
                ) : (
                  <>
                    {field(t("别名", "Alias"), p.Name, (x) =>
                      profile({ ...p, Name: x }),
                    )}
                    <div className="grid">
                      {field(t("主机地址", "Host"), p.Host, (x) =>
                        profile({ ...p, Host: x }),
                      )}
                      {field(
                        t("端口", "Port"),
                        String(p.Port),
                        (x) => profile({ ...p, Port: +x }),
                        "number",
                      )}
                    </div>
                    {field(t("用户名", "User"), p.User, (x) =>
                      profile({ ...p, User: x }),
                    )}
                    {field(
                      t(
                        "本机 SSH 私钥路径（可选）",
                        "Local SSH private key path (optional)",
                      ),
                      p.Key,
                      (x) => profile({ ...p, Key: x }),
                    )}
                  </>
                )}
                {field(
                  p.Key ? t("密钥口令", "Passphrase") : t("密码", "Password"),
                  pass,
                  pw,
                  "password",
                  p.Pin
                    ? t("留空复用已保存的凭据", "Blank uses saved credential")
                    : "",
                )}
                <p>
                  {t(
                    "密码或口令保存在 Windows 凭据管理器。",
                    "Passwords and passphrases use Windows Credential Manager.",
                  )}
                </p>
                <button
                  className="primary"
                  disabled={busy}
                  onClick={() => run(() => connect(p, pass, fp))}
                >
                  {fp
                    ? t("已核对，信任并连接", "Verified, trust and connect")
                    : t("连接并保存", "Connect & save")}
                </button>
              </>
            )}
            {panel === "permissions" && (
              <>
                {policies.map(([key, title, desc]) => (
                  <button
                    key={key}
                    className={"policy " + (key === "full" ? "risk" : "")}
                    onClick={() => {
                      select(key);
                      close();
                    }}
                  >
                    <div>
                      <strong>{title}</strong>
                      <p>{desc}</p>
                    </div>
                    <i />
                    {mode === key && <Check />}
                  </button>
                ))}
                <p>
                  {t(
                    "仅限当前 SSH 用户在客户机上的权限。Windows 文件上传和快照恢复始终单独确认。",
                    "Only the guest SSH account is in scope. Upload and restore always require confirmation.",
                  )}
                </p>
              </>
            )}
            {panel === "limits" && (
              <>
                {(["Rounds", "Calls", "Tokens", "KB"] as const).map((k, i) => (
                  <React.Fragment key={k}>
                    {field(
                      [
                        t("模型轮数 2–60", "Rounds 2–60"),
                        t("工具调用 1–100", "Tool calls 1–100"),
                        "Tokens 1,000–500,000",
                        t("累计消息 KB 64–4000", "Cumulative KB 64–4000"),
                      ][i],
                      String(limits[k]),
                      (x) => setLimits({ ...limits, [k]: +x }),
                      "number",
                    )}
                  </React.Fragment>
                ))}
                <p>
                  {t(
                    "Token 按模型返回值累计，可能超出预算或未报告，不是计费硬上限。单次请求最多 48 KB。",
                    "Usage depends on model reporting and may overshoot. Not a billing cap. Request limit 48 KB.",
                  )}
                </p>
                <div className="row">
                  <button
                    onClick={() =>
                      setLimits({
                        Rounds: 16,
                        Calls: 24,
                        Tokens: 64000,
                        KB: 420,
                      })
                    }
                  >
                    {t("恢复默认", "Defaults")}
                  </button>
                  <i />
                  <button
                    className="primary"
                    onClick={() =>
                      run(async () => {
                        await api().SaveLimits(limits);
                        close();
                      })
                    }
                  >
                    {t("保存", "Save")}
                  </button>
                </div>
              </>
            )}
            {panel === "settings" && (
              <>
                <div className="row wrap">
                  {Object.entries(presets).map(([label, [URL, Name]]) => (
                    <button
                      className="outline"
                      key={label}
                      onClick={() => {
                        setKey("");
                        model({ ...m, URL, Name });
                      }}
                    >
                      {label}
                    </button>
                  ))}
                </div>
                {field("API Base URL", m.URL, (x) => {
                  model({ ...m, URL: x });
                  setKey("");
                })}
                {field("Model", m.Name, (x) => model({ ...m, Name: x }))}
                {field(
                  "API Key",
                  key,
                  setKey,
                  "password",
                  t("留空复用该地址的密钥", "Blank reuses key for this URL"),
                )}
                {field(
                  t("超时秒数（5–600）", "Timeout in seconds (5–600)"),
                  String(m.Timeout),
                  (x) => model({ ...m, Timeout: +x }),
                  "number",
                )}
                <p>
                  {t(
                    "可自定义兼容地址。测试仅发送模拟问题，不执行工具。密钥存入 Windows 凭据管理器。",
                    "Customize any compatible endpoint. Test sends a sample prompt without execution. Keys use Windows Credential Manager.",
                  )}
                </p>
                <div className="row wrap">
                  <button
                    disabled={busy}
                    onClick={() =>
                      run(async () => {
                        await api().SaveModel(m, "", true);
                        setKey("");
                        msg(t("已保存并移除密钥", "Saved and cleared key"));
                      })
                    }
                  >
                    {t("保存并清除密钥", "Save & clear key")}
                  </button>
                  <i />
                  <button
                    disabled={busy}
                    onClick={() =>
                      run(async () => {
                        await api().SaveModel(m, key, false);
                        setKey("");
                        msg(await api().TestModel());
                      })
                    }
                  >
                    {t("保存并测试", "Save & test")}
                  </button>
                  <button
                    disabled={busy}
                    className="primary"
                    onClick={() =>
                      run(async () => {
                        await api().SaveModel(m, key, false);
                        close();
                      })
                    }
                  >
                    <Check />
                    {t("保存", "Save")}
                  </button>
                </div>
              </>
            )}
            {panel === "memory" && (
              <>
                <p>
                  {current?.Name} ·{" "}
                  {t(
                    "JSON 字符串键值。用项目或服务名作为键，勿填入秘密。超过 7 天标记过期。",
                    "JSON string values. Use service names as keys. Avoid secrets. Stale after 7 days.",
                  )}
                </p>
                <textarea
                  className="editor"
                  value={mem}
                  onChange={(e) => memory(e.target.value)}
                />
                <div className="row">
                  <button
                    disabled={busy}
                    onClick={() => {
                      if (confirmation === "delete")
                        run(async () => {
                          await api().EditMemory(id, {});
                          close();
                        });
                      else confirm("delete");
                    }}
                  >
                    {confirmation === "delete"
                      ? t("确认删除", "Confirm deletion")
                      : t("删除", "Delete")}
                  </button>
                  <i />
                  <button
                    disabled={busy}
                    onClick={() =>
                      run(async () => {
                        await api().Refresh();
                        memory(
                          JSON.stringify(
                            (await sync()).data.VMs[id].Memory,
                            null,
                            2,
                          ),
                        );
                      })
                    }
                  >
                    <RefreshCw />
                    {t("刷新", "Refresh")}
                  </button>
                  <button
                    disabled={busy}
                    className="primary"
                    onClick={() =>
                      run(async () => {
                        const obj = JSON.parse(mem);
                        if (
                          !obj ||
                          Array.isArray(obj) ||
                          typeof obj !== "object" ||
                          Object.values(obj).some((x) => typeof x !== "string")
                        )
                          throw "invalid";
                        await api().EditMemory(id, obj);
                        close();
                      })
                    }
                  >
                    {t("保存", "Save")}
                  </button>
                </div>
              </>
            )}
            {panel === "snap" && (
              <>
                <p>
                  {t(
                    "在任务审批时创建快照。快照不是备份，恢复会丢失此后变更并断开连接。",
                    "Create snapshots at approval. Reverting loses later changes and disconnects SSH. Snapshots are not backups.",
                  )}
                </p>
                {records
                  .filter((x) => x.Snapshot)
                  .map((x) => (
                    <button key={x.ID} onClick={() => choose(x)}>
                      <ShieldCheck />
                      {x.Goal || x.Snapshot}
                    </button>
                  ))}
                {!records.some((x) => x.Snapshot) && (
                  <p>{t("尚无检查点", "No checkpoints yet")}</p>
                )}
              </>
            )}
            {panel === "history" && task && (
              <>
                <h3>{task.Goal || task.Snapshot}</h3>
                <p>
                  {task.Date} · {task.Tokens || "—"} tokens
                </p>
                <pre>{task.Actions?.join("\n")}</pre>
                <div className="answer">{tr(task.Summary)}</div>
                <button
                  className="outline"
                  disabled={task.Detached || !id || busy}
                  onClick={() => {
                    edit(
                      t(
                        "参考以下上次任务摘要，先验证现状。\n",
                        "Verify the current state before using this summary.\n",
                      ) +
                        task.Goal +
                        "\n" +
                        task.Summary +
                        "\n",
                    );
                    close();
                    box.current?.focus();
                  }}
                >
                  {t("将摘要放入输入框", "Insert summary into prompt")}
                </button>
                {task.Snapshot && (
                  <div className="approval">
                    <p>
                      {t(
                        "恢复将丢失快照后的更改并断开连接。输入完整名称确认。",
                        "Reverting discards later changes and disconnects. Type the full name to confirm.",
                      )}
                    </p>
                    {field(task.Snapshot, confirmation, confirm)}
                    <button
                      className="danger"
                      disabled={busy || confirmation !== task.Snapshot}
                      onClick={() =>
                        run(async () => {
                          await api().Restore(id, task.ID, confirmation);
                          close();
                          hide(true);
                          await scan(true);
                        })
                      }
                    >
                      {t("确认恢复", "Confirm revert")}
                    </button>
                  </div>
                )}
              </>
            )}
            {busy && (
              <button onClick={() => api().Stop()}>
                <Square />
                {t("停止", "Stop")}
              </button>
            )}
            {error}
          </div>
        </div>
      )}
    </main>
  );
}
createRoot(document.getElementById("root")!).render(<App />);
