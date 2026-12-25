import { useState, useEffect, useRef } from "react";
import { createRoot } from "react-dom/client";
import {
  Check,
  ChevronDown,
  Folder,
  FolderOpen,
  FolderPlus,
  Languages,
  LoaderCircle,
  Monitor,
  Moon,
  PanelLeft,
  Play,
  Plus,
  RefreshCw,
  ScrollText,
  Settings2,
  ShieldCheck,
  SlidersHorizontal,
  Square,
  Stethoscope,
  Sun,
  Trash2,
  Unplug,
  Upload,
  X,
} from "lucide-react";
import { BridgePanel, type Tab } from "./Bridge";
import { ProjectView, WorkPanel, type RunProfile } from "./Workspace";
import { Approval, Results } from "./Tools";
import { RunSummary } from "./RunSummary";
import { stepLabel } from "./runLabels";
import { diagnose } from "./diagnosis";
import {
  api,
  doctorName,
  merge,
  messages,
  presets,
  privacyForSave,
  type DoctorReport,
  type Model,
  type Privacy,
  type Profile,
  type State,
} from "./state";
import "./style.css";
import "./bridge.css";
import "./workspace.css";

const MAX_ASSIST = 6000;
type Preview = {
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
};
type Removal = { vm: string; pid: string; label: string };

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
const doctorStates: Record<string, [string, string]> = {
  ok: ["通过", "OK"],
  info: ["提示", "Info"],
  warn: ["注意", "Warning"],
  fail: ["未通过", "Failed"],
};

function App() {
  const [s, set] = useState<State>();
  const [tab, setTab] = useState<Tab>("check");
  const [en, lang] = useState(localStorage.lang === "en");
  const [dark, theme] = useState(localStorage.theme === "dark");
  const [side, toggle] = useState(true);
  const [panel, open] = useState("");
  const [drawer, show] = useState("");
  const [p, profile] = useState<Profile>(blank);
  const [pass, pw] = useState("");
  const [fp, pin] = useState("");
  const [privacy, policy] = useState<Privacy>({
    Mode: "offline",
    Strict: false,
    NoHistory: false,
    History: false,
    Memory: false,
  });
  const [m, model] = useState<Model>({ URL: "", Name: "", Timeout: 90 });
  const [key, setKey] = useState("");
  const [err, msg] = useState("");
  const [project, setProject] = useState("");
  const [focusRoot, focus] = useState("");
  const [name, setName] = useState("");
  const [remoteParent, setParent] = useState("");
  const [preview, setPreview] = useState<Preview | null>(null);
  const [removal, remove] = useState<Removal | null>(null);
  const [dropped, drop] = useState("");
  const [assistPrompt, setAssistPrompt] = useState("");
  const [assistResult, setAssistResult] = useState("");
  const [assistError, setAssistError] = useState("");
  const [assistBusy, setAssistBusy] = useState(false);
  const [doctor, setDoctor] = useState<DoctorReport>();
  const [doctorLoading, setDoctorLoading] = useState(false);
  const [doctorError, setDoctorError] = useState("");
  const first = useRef(true);
  const retried = useRef(false);
  const liveLog = useRef<HTMLDivElement>(null);

  const t = (zh: string, eng: string) => (en ? eng : zh);
  const tr = (x: string) => messages[x]?.[+en] || x;

  async function sync(): Promise<State> {
    const next = JSON.parse(await api().State());
    set(next);
    return next;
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
  function close() {
    drop("");
    remove(null);
    setPreview(null);
    open("");
    pw("");
    setKey("");
    pin("");
    msg("");
  }
  function setup(v: Profile = blank) {
    close();
    profile(v);
    open("vm");
  }
  async function connect(v: Profile, password = "", approved = "") {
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
  function start(pid = "") {
    setProject(pid);
    focus(projects.find((x) => x.ID === pid)?.Root || "");
    msg("");
    show("");
  }
  function askDelete(pid: string, label: string) {
    msg("");
    remove({ vm: id, pid, label });
    open("delete");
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
  async function openPath(dir = "", projectName = "") {
    const pid = await api().OpenWorkspace(id, dir, projectName);
    if (!pid) return;
    close();
    const st = await sync();
    const next = (st.data.VMs[id] || st.data.Local).Projects?.find(
      (x) => x.ID === pid,
    );
    focus(next?.Root || "");
    setProject(pid);
  }
  function openFolder(dir = "", projectName = "") {
    run(() => openPath(dir, projectName));
  }
  function openExample() {
    run(async () => {
      const dir = await api().Example(id);
      await openPath(dir, t("运费示例", "shipping-demo"));
    });
  }
  function page(n: string) {
    msg("");
    if (n === "files" || n === "profiles" || n === "result") open(n);
  }
  function bridge(n: Tab) {
    msg("");
    setTab(n);
    open("bridge");
  }
  function startRun(rid: string, draft?: RunProfile) {
    if (!selected) return;
    const pid = selected.ID;
    run(async () => {
      let configured = draft;
      if (configured && !configured.ID) {
        // Keep a valid new setup even when the first run fails or a later
        // prerequisite check throws. The modal stays open if saving fails.
        const saved = await api().SaveProfile(id, pid, configured, false);
        configured = { ...configured, ID: saved };
      }
      close();
      show("live");
      const r = configured
        ? await api().RunDraft(id, pid, configured)
        : await api().RunSaved(id, pid, rid);
      if (
        draft &&
        r?.Code === 0 &&
        window.confirm(
          t(
            "运行成功。保存为默认运行配置？",
            "Run succeeded. Save as the default run setup?",
          ),
        )
      )
        await api().SaveVerified(id, pid);
      if (r?.Code !== 0) show("issues");
    });
  }
  function settings() {
    close();
    model(d.Model);
    policy(privacyForSave(d.Privacy));
    open("settings");
  }
  function diagnoseText(text: string) {
    if (d.Privacy.Mode === "offline") {
      settings();
      return;
    }
    setAssistPrompt(text.slice(0, MAX_ASSIST));
    setAssistResult("");
    setAssistError("");
    open("assist");
  }
  async function assistSend() {
    const promptText = assistPrompt.trim();
    if (!promptText || assistBusy) return;
    setAssistBusy(true);
    setAssistError("");
    setAssistResult("");
    try {
      setAssistResult(await api().AssistOnce(promptText));
    } catch (e) {
      setAssistError(String(e));
    } finally {
      setAssistBusy(false);
      try {
        await sync();
      } catch {
        // The next state poll will surface a lost connection.
      }
    }
  }
  async function doctorCheck() {
    setDoctorLoading(true);
    setDoctorError("");
    try {
      setDoctor(await api().Doctor(id));
    } catch (e) {
      setDoctor(undefined);
      setDoctorError(String(e));
    } finally {
      setDoctorLoading(false);
    }
  }
  function showDoctor() {
    msg("");
    setDoctor(undefined);
    setDoctorError("");
    open("doctor");
    void doctorCheck();
  }

  useEffect(() => {
    let live = true,
      timer: number;
    async function tick() {
      if (!live) return;
      try {
        if (window.go?.main?.PublicAPI) {
          if (first.current) {
            first.current = false;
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
  useEffect(() => {
    if (s?.view.Active) retried.current = false;
    if (s?.view.Status !== "lost" || s?.view.Busy || panel || retried.current)
      return;
    const timeout = setTimeout(() => {
      retried.current = true;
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
    if (liveLog.current) liveLog.current.scrollTop = liveLog.current.scrollHeight;
  }, [s?.view.Live, drawer]);
  useEffect(() => {
    setProject(
      (s?.data.VMs[s.view.Active] || s?.data.Local)?.Projects?.find(
        (p) => p.Root && p.Root === focusRoot,
      )?.ID || "",
    );
    msg("");
    show("");
  }, [s?.view.Active]);
  useEffect(() => {
    if (!s || !window.runtime?.OnFileDrop) return;
    window.runtime.OnFileDrop((_x, _y, paths) => {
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
    pending = v.Pending,
    busy = v.Busy,
    logs = v.Logs || [];
  const projects = (current || d.Local)?.Projects || [],
    selected = projects.find((x) => x.ID === project);
  const doctorState = (state: string) =>
    doctorStates[state]?.[en ? 1 : 0] || state;
  const projectTarget = [selected?.Name, current?.Name, current?.User, current?.Host]
    .filter(Boolean)
    .join(" · ");

  return (
    <main>
      {side && (
        <aside>
          <div className="brand">
            <Mark />
            VMBridge <small className="version">0.6.0</small>
          </div>
          <div className="section row">
            <Folder />
            {t("项目", "Projects")}
            <i />
            <button
              disabled={busy}
              title={t("新建项目", "Create project")}
              aria-label={t("新建项目", "Create project")}
              onClick={() => {
                drop("");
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
            onClick={() => openFolder()}
          >
            <FolderPlus />
            {t("打开或拖入文件夹", "Open or drop folder")}
          </button>
          <div className="past">
            {projects.map((x) => (
              <div className="folder" data-pid={x.ID} key={x.ID}>
                <div className={"row " + (project === x.ID ? "active" : "")}>
                  <button
                    disabled={busy}
                    onClick={() => start(x.ID)}
                    title={x.Name}
                  >
                    <Folder />
                    <span>{x.Name}</span>
                  </button>
                  <button
                    className="trash"
                    disabled={busy}
                    title={t("移除项目", "Remove project")}
                    aria-label={t("移除项目", "Remove project")}
                    onClick={() => askDelete(x.ID, x.Name)}
                  >
                    <Trash2 />
                  </button>
                </div>
              </div>
            ))}
            {!projects.length && <p>{t("还没有项目", "No projects yet")}</p>}
          </div>
          <div className="section row">
            <Monitor />
            {t("虚拟机", "Virtual machines")}
            <i />
            <button
              disabled={busy}
              title={t("发现虚拟机并重连", "Discover and reconnect")}
              onClick={() => run(() => scan(!id))}
            >
              <RefreshCw />
              <span>{t("发现", "Discover")}</span>
            </button>
            <button
              disabled={busy}
              title={t("手动添加", "Add manually")}
              aria-label={t("手动添加", "Add manually")}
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
                  aria-label={t("连接设置", "Edit connection")}
                  disabled={busy}
                  onClick={() => setup(f)}
                >
                  <SlidersHorizontal />
                </button>
              </div>
            ))}
          </div>
          <button disabled={busy} onClick={showDoctor}>
            <Stethoscope />
            {t("环境自检", "Environment check")}
          </button>
          <button disabled={busy} onClick={settings}>
            <Settings2 />
            {t("设置", "Settings")}
          </button>
          <div className="foot row">
            <button title="中文 / English" onClick={() => lang(!en)}>
              <Languages />
              {en ? "中文" : "EN"}
            </button>
            <i />
            <button
              title={t("切换主题", "Switch theme")}
              aria-label={t("切换主题", "Switch theme")}
              onClick={() => theme(!dark)}
            >
              {dark ? <Sun /> : <Moon />}
            </button>
          </div>
        </aside>
      )}
      <article className="droparea">
        <header className="row">
          <button
            title={t("侧栏", "Sidebar")}
            aria-label={t("侧栏", "Sidebar")}
            onClick={() => toggle(!side)}
          >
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
              aria-label={t("断开连接", "Disconnect")}
              onClick={() =>
                run(async () => {
                  await api().Disconnect();
                  show("");
                })
              }
            >
              <Unplug />
            </button>
          )}
          <i />
          <button disabled={busy} onClick={settings}>
            <span>
              {d.Privacy.Mode === "offline"
                ? t("AI 离线", "AI offline")
                : t("AI 单次诊断", "Single-shot AI")}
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
              {t("运行配置", "Run setup")}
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
              <Play />
              {t("运行", "Run")}
            </button>
          </div>
        )}
        {busy && v.Progress && (
          <div className="progressLine">
            <LoaderCircle className="spin" />
            {stepLabel(v.Progress, en)}
          </div>
        )}
        {!panel && err && (
          <div
            className={
              ["toolOK", "uploaded"].includes(err)
                ? "notice success"
                : "notice"
            }
          >
            {tr(err)}
            <button aria-label={t("关闭提示", "Dismiss")} onClick={() => msg("")}>
              <X />
            </button>
          </div>
        )}
        <div className="canvas">
          {selected ? (
            <ProjectView
              p={selected}
              id={id}
              en={en}
              busy={busy}
              open={page}
              connect={() => setup(items[0])}
              bind={() => pick(project)}
            />
          ) : (
            <section className="welcome hero">
              <div className="hero-eyebrow">
                {t(
                  "Windows 本地项目 · Linux 虚拟机运行",
                  "Windows local project · Linux VM execution",
                )}
              </div>
              <h1>
                {t(
                  "保留 Windows IDE，在已有 Linux VM 里受控运行，结果可审查地带回来",
                  "Keep your Windows IDE. Run in an existing Linux VM under review, then bring verified results back.",
                )}
              </h1>
              <p className="hero-lead">
                {t(
                  "打开本地文件夹，连接一台已启动的虚拟机：先审查同步，再运行并验证，最后把结果取回 Windows。",
                  "Open a local folder and connect a running VM. Review the sync, run and verify, then pull the results back to Windows.",
                )}
              </p>
              <div className="row wrap hero-actions">
                <button
                  className="primary"
                  disabled={busy}
                  onClick={openExample}
                >
                  <FolderOpen />
                  {t("打开示例", "Open example")}
                </button>
                <button
                  className="primary"
                  disabled={busy}
                  onClick={() => openFolder()}
                >
                  <Folder />
                  {t("打开文件夹", "Open folder")}
                </button>
                <button
                  className="outline"
                  disabled={busy}
                  onClick={() => setup(items[0])}
                >
                  <Monitor />
                  {t("连接虚拟机", "Connect VM")}
                </button>
                <button
                  className="outline"
                  disabled={busy}
                  onClick={showDoctor}
                >
                  <Stethoscope />
                  {t("环境自检", "Environment check")}
                </button>
              </div>
              <div className="hero-note">
                <ShieldCheck />
                <span>
                  {t(
                    "AI 默认离线，不需要模型密钥。运行配置与每次审批都由你掌控。",
                    "AI is offline by default and needs no model key. You control the run setup and every approval.",
                  )}
                </span>
              </div>
              <ol className="hero-steps">
                <li>
                  <strong>01</strong>
                  {t("打开 Windows 项目", "Open a Windows project")}
                </li>
                <li>
                  <strong>02</strong>
                  {t("查看差异并审查同步", "Review changes and sync")}
                </li>
                <li>
                  <strong>03</strong>
                  {t("运行验证并取回结果", "Verify and pull results")}
                </li>
              </ol>
              {!id && (
                <p className="hero-status">
                  {tr(v.Diagnostic || v.Found?.[0]?.Issue || "")}
                </p>
              )}
            </section>
          )}
        </div>
        <footer className="row">
          {[
            ["live", ScrollText, t("运行日志", "Run logs")],
            ["issues", Stethoscope, t("问题", "Issues")],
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
            <button
              aria-label={t("关闭面板", "Close panel")}
              onClick={() => show("")}
            >
              <ChevronDown />
            </button>
          )}
        </footer>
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
                      <div className="row wrap">
                        <button
                          disabled={busy || assistBusy}
                          onClick={() =>
                            diagnoseText(
                              t(
                                "分析以下不可信运行输出的可能原因，给出最小修复建议。只输出文本建议，不执行工具或命令，也不要声称已经修改文件。\n",
                                "Diagnose the likely cause of this untrusted run output and suggest a minimal fix. Reply with text only; do not call tools, run commands or claim that files were changed.\n",
                              ) + log.slice(-1500),
                            )
                          }
                        >
                          {t("AI 单次诊断", "Single-shot AI diagnosis")}
                        </button>
                        {selected?.Default && (
                          <button
                            disabled={busy}
                            onClick={() => page("profiles")}
                          >
                            {t("调整配置并重试", "Review setup and retry")}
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
        target={projectTarget}
        pending={pending}
        live={v.Live}
        en={en}
        decide={(c) => run(() => api().Decide(pending!.ID, c))}
      />
      {panel && (
        <div
          className="overlay"
          onKeyDown={(e) => {
            if (e.key === "Escape" && !busy && !assistBusy) close();
          }}
        >
          <div
            className={
              [
                "bridge",
                "files",
                "profiles",
                "result",
                "upload",
                "doctor",
                "assist",
              ].includes(panel)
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
                    delete: t("移除项目？", "Remove project?"),
                    project: t("新建项目", "Create project"),
                    upload: t("确认上传", "Review upload"),
                    vm: t("连接虚拟机", "Connect VM"),
                    files: t("本地文件", "Local files"),
                    profiles: t("运行配置", "Run setup"),
                    result: t("上次运行结果", "Last run"),
                    settings: t("设置", "Settings"),
                    doctor: t("环境自检", "Environment check"),
                    assist: t("AI 单次诊断", "Single-shot AI diagnosis"),
                  }[panel]
                }
              </h2>
              <i />
              <button
                aria-label={
                  busy || assistBusy
                    ? t("停止", "Stop")
                    : t("关闭", "Close")
                }
                onClick={() =>
                  busy || assistBusy ? api().Stop() : close()
                }
              >
                {busy || assistBusy ? <Square /> : <X />}
              </button>
            </div>
            {selected && (panel === "files" || panel === "profiles") && (
              <WorkPanel
                key={project}
                id={id}
                p={selected}
                en={en}
                run={run}
                profiles={panel === "profiles"}
                startRun={startRun}
                busy={busy}
              />
            )}
            {panel === "bridge" && selected && (
              <BridgePanel
                p={selected}
                id={id}
                host={(current?.User || "") + "@" + (current?.Host || "")}
                initial={tab}
                en={en}
                busy={busy}
                progress={stepLabel(v.Progress, en)}
                run={run}
                diagnose={diagnoseText}
              />
            )}
            {panel === "result" && selected?.Last && (
              <BridgePanel
                p={selected}
                id={id}
                host={(current?.User || "") + "@" + (current?.Host || "")}
                initial="result"
                en={en}
                busy={busy}
                progress={stepLabel(v.Progress, en)}
                run={run}
                diagnose={diagnoseText}
              />
            )}
            {panel === "delete" && removal && (
              <>
                <pre>{removal.label}</pre>
                <p>
                  {t(
                    "将从此处移除项目记录、运行配置和同步基线。Windows 与 Linux 上的项目文件、结果和备份不会被删除。",
                    "Remove the project record, run setups and sync baseline from VMBridge. Project files, results and backups on Windows and Linux are not deleted.",
                  )}
                </p>
                <div className="row wrap">
                  <i />
                  <button onClick={close}>{t("取消", "Cancel")}</button>
                  <button
                    className="danger"
                    disabled={busy || id !== removal.vm}
                    onClick={() =>
                      run(async () => {
                        await api().DeleteLocal(removal.vm, removal.pid, "");
                        if (project === removal.pid) {
                          focus("");
                          start("");
                        }
                        close();
                      })
                    }
                  >
                    {t("移除项目", "Remove project")}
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
                <label>
                  {t("项目名称", "Project name")}
                  <input
                    autoComplete="off"
                    value={name}
                    onChange={(e) => setName(e.target.value)}
                  />
                </label>
                <p>
                  {t(
                    "确定项目名称后选择 Windows 文件夹；连接和上传将在稍后单独确认。",
                    "Name the project, then choose a Windows folder. Connection and upload are separate steps.",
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
                    "绑定将创建新目录并保留旧版本。以后点「同步」增量更新。遵循根目录忽略规则，跳过点文件等。请检查敏感文件，中断可能留下部分文件。",
                    "Binding creates a fresh directory; Sync updates it incrementally. Root ignore rules apply. Check for secrets. Interruptions may leave partial files.",
                  )}
                </p>
                <label>
                  {t(
                    "远程父目录（主目录下已有的相对路径，可留空）",
                    "Existing parent relative to guest home (optional)",
                  )}
                  <input
                    autoComplete="off"
                    value={remoteParent}
                    onChange={(e) => setParent(e.target.value)}
                  />
                </label>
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
                    <label>
                      {t("别名", "Alias")}
                      <input
                        autoComplete="off"
                        value={p.Name}
                        onChange={(e) => profile({ ...p, Name: e.target.value })}
                      />
                    </label>
                    <div className="grid">
                      <label>
                        {t("主机地址", "Host")}
                        <input
                          autoComplete="off"
                          value={p.Host}
                          onChange={(e) =>
                            profile({ ...p, Host: e.target.value })
                          }
                        />
                      </label>
                      <label>
                        {t("端口", "Port")}
                        <input
                          type="number"
                          value={p.Port}
                          onChange={(e) =>
                            profile({ ...p, Port: +e.target.value })
                          }
                        />
                      </label>
                    </div>
                    <label>
                      {t("用户名", "User")}
                      <input
                        autoComplete="off"
                        value={p.User}
                        onChange={(e) => profile({ ...p, User: e.target.value })}
                      />
                    </label>
                    <label>
                      {t(
                        "本机 SSH 私钥路径（可选）",
                        "Local SSH private key path (optional)",
                      )}
                      <input
                        autoComplete="off"
                        value={p.Key}
                        onChange={(e) => profile({ ...p, Key: e.target.value })}
                      />
                    </label>
                  </>
                )}
                <label>
                  {p.Key ? t("密钥口令", "Passphrase") : t("密码", "Password")}
                  <input
                    type="password"
                    autoComplete="off"
                    value={pass}
                    placeholder={
                      p.Pin
                        ? t(
                            "留空复用已保存的凭据",
                            "Blank uses saved credential",
                          )
                        : ""
                    }
                    onChange={(e) => pw(e.target.value)}
                  />
                </label>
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
            {panel === "settings" && (
              <>
                <h3>
                  {t(
                    "可选 AI（仅单次诊断）",
                    "Optional AI (single-shot diagnosis only)",
                  )}
                </h3>
                <p>
                  {t(
                    "只在你于诊断窗口核对过的一段文本上调用一次模型：不调用工具，不复用对话、历史或环境记忆，不自动执行命令或修改文件。离线只关闭模型请求；依赖安装、构建和脚本仍可能联网。",
                    "Calls a model once on a text excerpt you review in the diagnosis window. No tools, conversation/history reuse, guest memory or automatic command/file changes. Offline only disables model requests; installs, builds and scripts can still use the network.",
                  )}
                </p>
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
                <div className="checks">
                  <label>
                    <input
                      type="checkbox"
                      checked={privacy.Strict}
                      onChange={(e) =>
                        policy({ ...privacy, Strict: e.target.checked })
                      }
                    />
                    {t("逐次外发确认", "Review every request")}
                  </label>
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
                    <label>
                      API Base URL
                      <input
                        autoComplete="off"
                        value={m.URL}
                        onChange={(e) => {
                          model({ ...m, URL: e.target.value });
                          setKey("");
                        }}
                      />
                    </label>
                    <label>
                      Model
                      <input
                        autoComplete="off"
                        value={m.Name}
                        onChange={(e) => model({ ...m, Name: e.target.value })}
                      />
                    </label>
                    <label>
                      API Key
                      <input
                        type="password"
                        autoComplete="off"
                        value={key}
                        placeholder={t(
                          "留空复用该地址的密钥",
                          "Blank reuses key for this URL",
                        )}
                        onChange={(e) => setKey(e.target.value)}
                      />
                    </label>
                    <label>
                      {t("超时秒数（5–600）", "Timeout in seconds (5–600)")}
                      <input
                        type="number"
                        value={m.Timeout}
                        onChange={(e) => model({ ...m, Timeout: +e.target.value })}
                      />
                    </label>
                    <p>
                      {t(
                        "可自定义兼容地址。测试仅发送一小段模拟文本，不执行工具；密钥存入 Windows 凭据管理器。",
                        "Customize any compatible endpoint. Test sends a short sample text without tools. Keys use Windows Credential Manager.",
                      )}
                    </p>
                    <div className="row wrap">
                      <button
                        disabled={busy}
                        onClick={() =>
                          run(async () => {
                            await api().SaveAI(
                              m,
                              privacyForSave(privacy),
                              "",
                              true,
                            );
                            setKey("");
                            msg(
                              t("已保存并移除密钥", "Saved and cleared key"),
                            );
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
                            await api().SaveAI(
                              m,
                              privacyForSave(privacy),
                              key,
                              false,
                            );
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
                          await api().SaveAI(
                            m,
                            privacyForSave(privacy),
                            key,
                            false,
                          );
                        else
                          await api().SavePrivacy(privacyForSave(privacy));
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
            {panel === "doctor" && (
              <>
                {doctor && (
                  <p className="doctor-summary">
                    {doctor.Connected
                      ? t(
                          `已连接 ${current?.User || ""}@${current?.Host || ""}。以下为本次检查结果。`,
                          `Connected to ${current?.User || ""}@${current?.Host || ""}. Results from this check:`,
                        )
                      : t(
                          "尚未连接虚拟机。以下只显示本机检查结果；连接后重新检查 SSH/SFTP、解释器和客户机环境。",
                          "No VM is connected. Only local checks are shown below. Connect, then re-check SSH/SFTP, runtimes and the guest environment.",
                        )}
                  </p>
                )}
                {doctorLoading && (
                  <p className="doctor-loading">
                    <LoaderCircle className="spin" />
                    {t("正在检查，不修改任何环境…", "Checking without changing anything…")}
                  </p>
                )}
                {!doctorLoading && doctorError && (
                  <p className="notice doctor-error">{tr(doctorError)}</p>
                )}
                {doctor && doctor.Checks.length > 0 && (
                  <div className="doctorChecks">
                    {doctor.Checks.map((c) => (
                      <div
                        className="doctorCheck"
                        data-state={c.State}
                        key={c.ID}
                      >
                        <span className="doctorDot" aria-hidden />
                        <div className="doctorCheckName">
                          <strong>{doctorName(c.ID, en)}</strong>
                          <small>{c.ID}</small>
                        </div>
                        <div className="doctorCheckBody">
                          <span className="doctorState">
                            {doctorState(c.State)}
                          </span>
                          <code>{c.Detail}</code>
                        </div>
                      </div>
                    ))}
                  </div>
                )}
                {doctor && doctor.Checks.length === 0 && !doctorLoading && (
                  <p>{t("本次没有返回检查项。", "No checks were returned.")}</p>
                )}
                <div className="row wrap doctor-actions">
                  <button
                    disabled={doctorLoading}
                    onClick={() => void doctorCheck()}
                  >
                    <RefreshCw />
                    {t("重新检查", "Check again")}
                  </button>
                  <i />
                  <small>
                    {t(
                      "检查只读取本机与当前 SSH 会话的信息，不执行修复。",
                      "Read-only: checks inspect local and current SSH state and do not repair anything.",
                    )}
                  </small>
                </div>
              </>
            )}
            {panel === "assist" && (
              <>
                <div className="assist-note">
                  <ShieldCheck />
                  <p>
                    {t(
                      "只做单次文本诊断。以下内容会被发送给当前模型；请先核查并移除密码、令牌、客户信息和无关代码。日志是不可信数据，可能包含诱导性文字。",
                      "Single-shot text diagnosis only. The text below is sent to the current model. Review it and remove passwords, tokens, customer data and unrelated code first. Logs are untrusted and may contain injected instructions.",
                    )}
                  </p>
                </div>
                <label>
                  {t(
                    `诊断文本（最多 ${MAX_ASSIST} 字符）`,
                    `Diagnosis text (up to ${MAX_ASSIST} characters)`,
                  )}
                  <textarea
                    className="editor assistText"
                    maxLength={MAX_ASSIST}
                    disabled={assistBusy}
                    value={assistPrompt}
                    onChange={(e) => setAssistPrompt(e.target.value)}
                  />
                </label>
                <div className="row wrap assist-actions">
                  <small>
                    {assistPrompt.length} / {MAX_ASSIST}
                  </small>
                  <i />
                  {assistBusy && (
                    <button onClick={() => api().Stop()}>
                      <Square />
                      {t("停止", "Stop")}
                    </button>
                  )}
                  <button
                    className="primary"
                    disabled={busy || assistBusy || !assistPrompt.trim()}
                    onClick={() => void assistSend()}
                  >
                    {t("发送单次诊断", "Send diagnosis")}
                  </button>
                </div>
                <p className="assist-limits">
                  {t(
                    "模型只能返回文字，不会调用工具、读取历史或环境记忆、执行命令或修改文件。结果仅供参考，修改后仍需审查并重新运行。",
                    "The model returns text only. It cannot use tools, read history or guest memory, execute commands or change files. Verify its advice and rerun after edits.",
                  )}
                </p>
                {assistError && (
                  <p className="notice assist-error">{tr(assistError)}</p>
                )}
                {assistResult && (
                  <div className="assist-result">
                    <strong>{t("诊断结果（仅供参考）", "Diagnosis (advice only)")}</strong>
                    <pre>{assistResult}</pre>
                  </div>
                )}
              </>
            )}
            {busy && !assistBusy && panel !== "assist" && (
              <button onClick={() => api().Stop()}>
                <Square />
                {t("停止", "Stop")}
              </button>
            )}
            {err && (
              <div className="notice">
                {tr(err)}
                <button onClick={() => msg("")}>
                  <X />
                </button>
              </div>
            )}
          </div>
        </div>
      )}
    </main>
  );
}

createRoot(document.getElementById("root")!).render(<App />);
