import { BridgePanel, type Tab } from "./Bridge";
import {
  WorkPanel,
  ProjectView,
  draftProfile,
  type RunProfile,
} from "./Workspace";
import { Metrics, Approval, Results, Services } from "./Tools";
import { RunSummary } from "./RunSummary";
import { stepLabel } from "./runLabels";
import { diagnose } from "./diagnosis";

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
  Stethoscope,
  Monitor,
  Unplug,
  X,
  Check,
  ScrollText,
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
import "./workspace.css";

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
  const [privacy, policy] = useState<State["data"]["Privacy"]>({
    Mode: "offline",
    Strict: false,
    NoHistory: false,
    History: false,
    Memory: false,
  });
  const [remoteParent, setParent] = useState("");
  const [draft, propose] = useState<RunProfile>();
  const [focusRoot, focus] = useState("");
  const [rename, title] = useState({ thread: "", name: "", pid: "" });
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
  const liveLog = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (liveLog.current)
      liveLog.current.scrollTop = liveLog.current.scrollHeight;
  }, [s?.view.Live, drawer]);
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
    propose(undefined);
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
            // A fresh, local-only workspace should not wait for guest discovery.
            const initial = await sync();
            if (initial.data.Last) void run(() => scan(true));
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
    setProject(
      (s?.data.VMs[s.view.Active] || s?.data.Local)?.Projects?.find(
        (p) => p.Root && p.Root === focusRoot,
      )?.ID || "",
    );
    asked("");
    hide(true);
    edit("");
  }, [s?.view.Active]);
  useEffect(() => {
    if (!s || !window.runtime?.OnFileDrop) return;
    window.runtime.OnFileDrop((x, y, paths) => {
      if (panel || s.view.Busy) return;
      if (paths.length !== 1) {
        msg("folderOnly");
        return;
      }
      const dir = paths[0];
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
    runOwner = v.RunProject,
    current = d.VMs[id],
    items = merge(s),
    records = (current || d.Local)?.History || [],
    tasks = records.filter((x) => !x.Detached),
    pending = v.Pending,
    busy = v.Busy,
    logs = v.Logs || [];
  const projects = (current || d.Local)?.Projects || [],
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
    focus(projects.find((x) => x.ID === pid)?.Root || "");
    setThread(tid);
    asked("");
    hide(!tid);
    msg("");
    edit("");
    show("");
    if (!id) select("chat");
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
            <span>
              {xs.find((x) => x.Title)?.Title || xs[xs.length - 1].Goal}
            </span>
            <i />
            {xs.length > 1 && <small>{xs.length}</small>}
          </button>
          <button
            disabled={busy}
            className="trash"
            onClick={() => {
              title({
                pid,
                thread: tid,
                name:
                  xs.find((x) => x.Title)?.Title ||
                  xs.at(-1)!.Goal.slice(0, 40),
              });
              open("rename");
            }}
          >
            ✎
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
        setParent("");
        setPreview({ ...p, ProjectID: pid });
        open("upload");
      }
    });
  }
  function openFolder(dir = "", name = "") {
    run(async () => {
      const pid = await api().OpenWorkspace(id, dir, name);
      if (pid) {
        close();
        start(pid);
        const data = await sync();
        focus(
          (data.data.VMs[id] || data.data.Local).Projects?.find(
            (p) => p.ID === pid,
          )?.Root || "",
        );
      }
    });
  }
  function ask(text: string) {
    close();
    select("chat");
    edit(text);
    box.current?.focus();
  }
  function startRun(rid: string, draft?: RunProfile) {
    if (!selected) return;
    const pid = selected.ID;
    close();
    show("live");
    run(async () => {
      const r = draft
        ? await api().RunDraft(id, pid, draft)
        : await api().RunSaved(id, pid, rid);
      if (
        draft &&
        r?.Code === 0 &&
        window.confirm(
          t(
            "运行成功。保存为默认运行方案？",
            "Run succeeded. Save as default profile?",
          ),
        )
      )
        await api().SaveVerified(id, pid);
      if (r?.Code !== 0) show("issues");
    });
  }
  function page(n: string) {
    if (n === "url") return run(() => api().OpenService(id, project));
    if (n === "files" || n === "profiles") {
      msg("");
      open(n);
    } else bridge(n as Tab);
  }
  const policies = [
    [
      "ask",
      t("请求批准", "Always ask"),
      t("每次调用工具前都询问。", "Review every tool call."),
    ],
    [
      "assist",
      t("智能批准", "Assist"),
      t(
        "自动执行固定只读检查，其余操作询问。",
        "Run fixed read-only checks. Ask for other actions.",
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
    [
      "chat",
      t("仅问答", "Chat"),
      t("只问答，不执行工具。", "Chat without tools."),
    ],
  ];
  function settings() {
    close();
    model(d.Model);
    policy(d.Privacy);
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
  function send() {
    if (!input.trim() || busy) return;
    if (d.Privacy.Mode === "offline") {
      settings();
      return;
    }

    const q = input.trim();
    asked(q);
    edit("");
    hide(false);
    show("");
    run(async () => {
      try {
        await api().Chat(id, q, id ? mode : "chat", thread, project);
      } finally {
        const latest = await sync();
        const x = (latest.data.VMs[id] || latest.data.Local)?.History?.[0];
        if (!thread && x && x.ID !== tasks[0]?.ID) setThread(keyOf(x));
        if (!latest.data.Privacy.NoHistory) asked("");
      }
    });
  }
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
            VMBridge <small className="version">0.6.0</small>
          </div>
          <button
            className="new"
            disabled={busy}
            onClick={() => start(project)}
          >
            <Plus />
            {t("新建对话", "New chat")}
          </button>
          <div className="section row">
            <Folder />
            {t("项目", "Projects")}
            <i />
            <button
              disabled={busy}
              title={t("新建项目", "Create project")}
              onClick={() => {
                setName("");
                open("project");
              }}
            >
              <FolderPlus />
            </button>
          </div>
          <button
            className="dropzone"
            disabled={busy}
            data-pid=""
            onClick={() => openFolder()}
          >
            <FolderPlus />
            {t("打开或拖入文件夹", "Open or drop folder")}
          </button>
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
            <div className="section row">
              <History />
              {t("其他对话", "Other chats")}
            </div>
            {chats("")}
            {!tasks.length && <p>{t("暂无对话", "No chats yet")}</p>}
          </div>
          <div className="row section">
            {t("我的虚拟机", "Virtual machines")}
            <i />
            <button
              disabled={busy}
              title={t("发现虚拟机并重连", "Discover and reconnect")}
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
          <button disabled={busy} onClick={settings}>
            <Settings2 />
            {t("隐私与设置", "Privacy & settings")}
          </button>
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
          {id && <Metrics key={id} id={id} en={en} />}
          <i />
          <button disabled={busy} onClick={settings}>
            <span>
              {d.Privacy.Mode === "offline"
                ? t("AI 离线", "AI offline")
                : d.Model.Name}
            </span>
            <Settings2 />
          </button>
        </header>
        {selected && (
          <div className="row projectbar wrap">
            <Folder />
            <strong>{selected.Name}</strong>
            <small>
              {selected.Profiles?.find((x) => x.ID === selected.Default)?.Name}
            </small>
            <i />
            <button
              disabled={busy || !selected.Root}
              onClick={() => page("files")}
            >
              {t("文件", "Files")}
            </button>
            <button
              disabled={busy || !selected.Root}
              onClick={() => page("profiles")}
            >
              {t("运行方案", "Profiles")}
            </button>
            {id && (
              <button
                disabled={busy}
                onClick={() =>
                  selected.Remote && selected.Root
                    ? bridge("check")
                    : pick(project)
                }
              >
                <RefreshCw />
                {t("同步", "Sync")}
              </button>
            )}
            <button
              className="primary"
              disabled={busy}
              onClick={() =>
                !id
                  ? setup(items[0])
                  : !selected.Remote || !selected.Root
                    ? pick(project)
                    : selected.Default
                      ? startRun(selected.Default)
                      : page("profiles")
              }
            >
              ▷ {t("运行", "Run")}
            </button>
          </div>
        )}
        {busy && v.Progress && (
          <div className="progressLine">
            <LoaderCircle className="spin" />
            {stepLabel(v.Progress, en)}
          </div>
        )}
        {!panel && error}
        <div className="canvas" ref={scroll}>
          {empty && selected ? (
            <ProjectView
              p={selected}
              id={id}
              en={en}
              busy={busy}
              open={page}
              ask={ask}
              connect={() => setup(items[0])}
              bind={() => pick(project)}
            />
          ) : empty ? (
            <section className="welcome start">
              <div className="row">
                <FolderPlus />
                <strong>{t("打开本地项目", "Open a local project")}</strong>
              </div>
              <p>
                {t(
                  "选择或拖入 Windows 文件夹。可以稍后连接虚拟机。",
                  "Choose or drop a Windows folder. Connect a VM when ready.",
                )}
              </p>
              <div className="row wrap">
                <button
                  className="primary"
                  disabled={busy}
                  onClick={() => openFolder()}
                >
                  <Folder />
                  {t("选择文件夹", "Choose folder")}
                </button>
                {!id && (
                  <button
                    className="outline"
                    onClick={() => setup(items[0])}
                    disabled={busy}
                  >
                    <Monitor />
                    {t("连接虚拟机", "Connect VM")}
                  </button>
                )}
                <button
                  disabled={busy}
                  onClick={() => {
                    select("chat");
                    d.Privacy.Mode === "offline"
                      ? settings()
                      : box.current?.focus();
                  }}
                >
                  {t("开始对话", "Chat")}
                </button>
              </div>
              {!id && <p>{tr(diagnostic || v.Found?.[0]?.Issue || "")}</p>}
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
                  {selected && draftProfile(x.Summary) && (
                    <button
                      disabled={busy}
                      onClick={() => {
                        propose(draftProfile(x.Summary));
                        open("profiles");
                      }}
                    >
                      {t("审查 AI 方案", "Review AI draft")}
                    </button>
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
                      {t("轮次", "Rounds")} {v.Round} · {t("工具", "Tools")}{" "}
                      {v.Calls} · {v.Bytes} B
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
              {goal && !busy && selected && draftProfile(v.Answer) && (
                <button
                  onClick={() => {
                    propose(draftProfile(v.Answer));
                    open("profiles");
                  }}
                >
                  {t("审查 AI 方案", "Review AI draft")}
                </button>
              )}
            </section>
          )}
        </div>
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
              onClick={() => {
                msg("");
                open("permissions");
              }}
            >
              <ShieldCheck />
              {policies.find((p) => p[0] === mode)?.[1]}
              <ChevronDown />
            </button>
            <button onClick={() => open("outbound")}>
              <ShieldCheck />
              {selected
                ? t("当前项目", "Project")
                : t("受限上下文", "Limited context")}{" "}
              ·{" "}
              {d.Privacy.Mode === "offline"
                ? t("AI 离线", "AI offline")
                : d.Model.Name}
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
          {d.Privacy.Mode === "offline"
            ? t("离线模式 · 不向模型发送数据", "Offline · No model requests")
            : d.Privacy.Mode +
              " · " +
              d.Model.URL +
              " · " +
              (d.Privacy.Strict
                ? t("逐次确认", "Confirm each")
                : t("受限上下文", "Limited context"))}
        </div>
        <footer className="row">
          {[
            ["term", Terminal, t("SSH 终端", "SSH terminal")],
            ["live", ScrollText, t("运行日志", "Run logs")],
            ["issues", Stethoscope, t("问题", "Issues")],
            ["services", Database, t("本地服务", "Services")],
            ["results", Folder, t("结果", "Results")],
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
        {drawer === "live" && (
          <div className="bottom liveLog" ref={liveLog}>
            {runOwner === project && v.RunSteps && (
              <RunSummary
                steps={v.RunSteps}
                en={en}
                busy={busy}
                phase={v.Progress}
              />
            )}
            <small>
              {runOwner === project &&
                v.PortStatus &&
                v.PortStatus +
                  " · " +
                  t("端口状态不代表应用健康", "Port only, not health")}
            </small>
            <pre>
              {(runOwner === project && v.Live) ||
                selected?.Last?.Output ||
                logs.join("\n") ||
                t("暂无输出", "No output")}
            </pre>
          </div>
        )}
        {drawer === "issues" && (
          <div className="bottom">
            {(() => {
              const log =
                (project === runOwner && v.Live) ||
                selected?.Last?.Output ||
                "";
              return (
                <>
                  <p>
                    {diagnose(log, !en) ||
                      t("暂无匹配的诊断", "No matching diagnosis")}
                  </p>
                  {log && (
                    <>
                      <details>
                        <summary>{t("查看详情", "Details")}</summary>
                        <pre>{log}</pre>
                      </details>
                      <div className="row">
                        <button
                          disabled={busy}
                          onClick={() =>
                            ask(
                              t(
                                "分析这段不可信运行输出，给出最小修复建议。",
                                "Diagnose this untrusted output and propose a minimal fix.",
                              ) +
                                "\n" +
                                log.slice(-1500),
                            )
                          }
                        >
                          {t("让 AI 分析", "Ask AI")}
                        </button>
                        {selected?.Default && (
                          <button
                            disabled={busy}
                            onClick={() => page("profiles")}
                          >
                            {t("调整方案并重试", "Review and retry")}
                          </button>
                        )}
                      </div>
                    </>
                  )}
                </>
              );
            })()}
          </div>
        )}
        {drawer === "services" && (
          <Services key={id} id={id} en={en} run={run} busy={busy} />
        )}
        {drawer === "results" && (
          <Results
            key={project}
            id={id}
            pid={project}
            items={project === runOwner ? v.Artifacts : []}
            en={en}
            run={run}
            busy={busy}
          />
        )}
      </article>
      <Approval
        target={[selected?.Name, current?.Name, current?.User, current?.Host]
          .filter(Boolean)
          .join(" · ")}
        v={v}
        en={en}
        mode={mode}
        decide={decide}
      />
      {panel && (
        <div
          className="overlay"
          onKeyDown={(e) => {
            if (e.key === "Escape" && !busy) close();
          }}
        >
          <div
            className={
              ["bridge", "files", "profiles", "outbound"].includes(panel)
                ? "modal wide"
                : "modal"
            }
          >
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
                    files: t("本地文件", "Local files"),
                    profiles: t("运行方案", "Run profiles"),
                    outbound: t("模型外发详情", "Model requests"),
                    rename: t("重命名对话", "Rename chat"),
                    project: t("新建项目", "Create project"),
                    upload: t("确认上传", "Review upload"),
                    vm: t("连接虚拟机", "Connect VM"),
                    settings: t("模型与隐私", "AI & privacy"),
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
              <button onClick={() => (busy ? api().Stop() : close())}>
                {busy ? <Square /> : <X />}
              </button>
            </div>
            {panel === "rename" && (
              <>
                {field(t("名称", "Name"), rename.name, (n) =>
                  title({ ...rename, name: n }),
                )}
                <button
                  onClick={() =>
                    run(async () => {
                      await api().RenameThread(
                        id,
                        rename.pid,
                        rename.thread,
                        rename.name,
                      );
                      close();
                    })
                  }
                >
                  {t("保存", "Save")}
                </button>
              </>
            )}
            {panel === "outbound" && (
              <>
                <p>
                  {d.Privacy.Mode} · {d.Model.URL}
                </p>
                <p>
                  {t(
                    "不自动发送 Windows 文件。可能包含输入、项目名、远程目录、已启用的记忆和历史、工具参数及截断结果。以下为最近构造的请求体，不含认证头。自动过滤可能漏检。",
                    "No automatic Windows file sharing. Request may include prompt, project name, guest path, enabled history and facts, tool arguments and excerpts. Last prepared body below excludes auth headers. Filtering can miss secrets.",
                  )}
                </p>
                {v.Outbound ? (
                  <>
                    <small>
                      {v.Outbound.Bytes} B ·{" "}
                      {v.Outbound.Blocked?.join(", ") ||
                        t("未匹配过滤规则", "No filter match")}
                    </small>
                    <pre>
                      {JSON.stringify(JSON.parse(v.Outbound.Payload), null, 2)}
                    </pre>
                  </>
                ) : (
                  <p>{t("暂无请求", "No request")}</p>
                )}
              </>
            )}
            {selected && (panel === "files" || panel === "profiles") && (
              <WorkPanel
                key={project}
                id={id}
                p={selected}
                en={en}
                run={run}
                profiles={panel === "profiles"}
                ask={ask}
                startRun={startRun}
                busy={busy}
                proposal={draft}
              />
            )}
            {panel === "bridge" && selected && (
              <BridgePanel
                p={selected}
                id={id}
                host={current.User + "@" + current.Host}
                initial={tab}
                en={en}
                busy={busy}
                progress={stepLabel(v.Progress, en)}
                run={run}
                ask={(text) => {
                  close();
                  select("assist");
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
                        "将移除此工作区在各虚拟机的关联记录、运行方案和对话。",
                        "Remove this workspace, profiles and conversations across linked guests.",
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
                  openFolder(dropped, name);
                }}
              >
                {dropped && <p>{dropped}</p>}
                {field(t("项目名称", "Project name"), name, setName)}
                <p>
                  {t(
                    "选择本地文件夹。连接和上传将在稍后单独确认。",
                    "Choose a Windows folder. Connection and upload are separate.",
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
                  → {current?.User}@{current?.Host} · ~/
                  {remoteParent && remoteParent + "/"}
                  {preview.Remote}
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
                {field(
                  t(
                    "远程父目录（主目录下已有的相对路径，可留空）",
                    "Existing parent relative to guest home (optional)",
                  ),
                  remoteParent,
                  setParent,
                )}
                <pre>{preview.Files.join("\n")}</pre>
                <p>{stepLabel(v.Progress, en)}</p>
                <button
                  disabled={busy || !preview.Token}
                  className="outline"
                  onClick={() =>
                    run(async () => {
                      await api().BindFolder(
                        preview.Token,
                        remoteParent,
                        false,
                      );
                      close();
                      start(preview.ProjectID);
                    })
                  }
                >
                  {t(
                    "仅创建远程目录，不上传源码",
                    "Create directory only, no source upload",
                  )}
                </button>
                <button
                  className="primary"
                  disabled={busy || !id || !preview.Token}
                  onClick={() =>
                    run(async () => {
                      setPreview({ ...preview, Token: "" });
                      await api().BindFolder(preview.Token, remoteParent, true);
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
                    className="policy"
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
            {panel === "settings" && (
              <>
                <div className="row wrap">
                  {[
                    ["offline", t("离线", "Offline")],
                    ["local", t("本地 AI", "Local AI")],
                    ["cloud", t("云端 AI", "Cloud AI")],
                  ].map(([k, n]) => (
                    <button
                      key={k}
                      className={privacy.Mode === k ? "active" : "outline"}
                      onClick={() => {
                        policy({ ...privacy, Mode: k });
                        setKey("");
                        if (
                          k === "local" &&
                          !/^https?:\/\/(localhost|127\.0\.0\.1)/.test(m.URL)
                        )
                          model({
                            ...m,
                            URL: presets.Ollama[0],
                            Name: presets.Ollama[1],
                          });
                      }}
                    >
                      {n}
                    </button>
                  ))}
                </div>
                <p>
                  {t(
                    "离线只关闭模型请求。依赖安装、构建和脚本仍可能联网。",
                    "Offline disables AI requests. Builds, scripts and package managers can still use the network.",
                  )}
                </p>
                <div className="checks">
                  {(["Strict", "History", "Memory", "NoHistory"] as const).map(
                    (k, i) => (
                      <label key={k}>
                        <input
                          type="checkbox"
                          checked={privacy[k]}
                          onChange={(e) =>
                            policy({ ...privacy, [k]: e.target.checked })
                          }
                        />
                        {
                          [
                            t("逐次外发确认", "Review every request"),
                            t("复用同模型对话", "Reuse same-model history"),
                            t("使用环境记忆", "Use VM memory"),
                            t("不保存新历史", "No new history"),
                          ][i]
                        }
                      </label>
                    ),
                  )}
                </div>
                <div className="row wrap">
                  {[false, true].map((all) => (
                    <button
                      key={String(all)}
                      disabled={busy || (!all && !project)}
                      onClick={() => {
                        if (
                          window.confirm(
                            t(
                              "永久清除此范围的对话和运行记录？",
                              "Clear chat and run history in this scope?",
                            ),
                          )
                        )
                          run(async () => {
                            await api().ClearHistory(id, project, all);
                            start(project);
                            close();
                          });
                      }}
                    >
                      {all
                        ? t("清除全部历史", "Clear all history")
                        : t("清除本项目历史", "Clear project history")}
                    </button>
                  ))}
                </div>
                {privacy.Mode !== "offline" && (
                  <>
                    <div className="row wrap">
                      {Object.entries(presets).map(([label, [URL, Name]]) => (
                        <button
                          className="outline"
                          key={label}
                          onClick={() => {
                            setKey("");
                            model({ ...m, URL, Name });
                            policy({
                              ...privacy,
                              Mode: URL.startsWith("http:") ? "local" : "cloud",
                            });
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
                      t(
                        "留空复用该地址的密钥",
                        "Blank reuses key for this URL",
                      ),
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
                            await api().SaveAI(m, privacy, "", true);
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
                            await api().SaveAI(m, privacy, key, false);
                            setKey("");
                            msg(await api().TestModel());
                          })
                        }
                      >
                        {t("保存并测试", "Save & test")}
                      </button>
                    </div>
                  </>
                )}
                <div className="row">
                  <i />
                  <button
                    className="primary"
                    disabled={busy}
                    onClick={() =>
                      run(async () => {
                        if (privacy.Mode !== "offline")
                          await api().SaveAI(m, privacy, key, false);
                        else await api().SavePrivacy(privacy);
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
