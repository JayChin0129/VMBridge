import { stepLabel } from "./runLabels";
import { useEffect, useState } from "react";
import { api, type State } from "./state";
import { ShieldCheck } from "lucide-react";

type Props = {
  id: string;
  en: boolean;
  busy: boolean;
  run: (fn: () => Promise<any>) => Promise<void>;
};
export function Metrics({ id, en }: { id: string; en: boolean }) {
  const [m, set] = useState<Record<string, number>>(),
    [visible, toggle] = useState(false);
  useEffect(() => {
    let dead = false,
      timer = 0;
    async function tick() {
      try {
        const x = await api().Metrics(id);
        if (!dead) set(x);
      } catch {
        if (!dead) set(undefined);
      } finally {
        if (!dead)
          timer = window.setTimeout(
            tick,
            document.hidden || !document.hasFocus() ? 60000 : 12000,
          );
      }
    }
    if (id) tick();
    return () => {
      dead = true;
      clearTimeout(timer);
    };
  }, [id]);
  const fmt = (k: string, s = "%") =>
    m && m[k] >= 0 ? Math.round(m[k]) + s : "—";
  return (
    <div className="metrics">
      <button onClick={() => toggle(!visible)}>
        CPU {fmt("CPU")}　RAM {fmt("RAM")}　Disk {fmt("Disk")}
      </button>
      {visible && (
        <div className="metricPopover">
          <strong>{en ? "Guest status" : "虚拟机状态"}</strong>
          <p>
            RAM　{fmt("UsedMB", "")} / {fmt("TotalMB", " MB")}
          </p>
          <p>
            {en ? "Load" : "负载"}　{m && m.Load >= 0 ? m.Load.toFixed(2) : "—"}
          </p>
          <p>
            {en ? "Uptime" : "运行时间"}　{fmt("Uptime", " s")}
          </p>
          <p>SSH　{fmt("LatencyMS", " ms")}</p>
        </div>
      )}
    </div>
  );
}
export function Services({ id, en, busy, run }: Props) {
  const t = (zh: string, eng: string) => (en ? eng : zh);
  const [local, set] = useState(3306),
    [remote, dest] = useState(13306),
    [result, save] = useState<any>(),
    [direct, setDirect] = useState("");
  async function inspect() {
    save(await api().ServiceStatus(id, local));
  }
  useEffect(() => {
    let dead = false;
    const refresh = () =>
      api()
        .ServiceStatus(id, 0)
        .then((x) => {
          if (!dead)
            save((prev: any) => ({
              ...prev,
              Forwarding: x.Forwarding,
              ForwardPort: x.ForwardPort,
              RemotePort: x.RemotePort,
            }));
        })
        .catch(() => {});
    refresh();
    const tick = setInterval(refresh, 3000);
    return () => {
      dead = true;
      clearInterval(tick);
    };
  }, [id]);
  return (
    <div className="bottom">
      <div className="row wrap">
        <select
          value={local}
          onChange={(e) => {
            set(+e.target.value);
            save(null);
            setDirect("");
          }}
        >
          {[
            [3306, "MySQL"],
            [5432, "PostgreSQL"],
            [6379, "Redis"],
            [8080, "Web"],
            [0, "TCP"],
          ].map(([p, n]) => (
            <option key={n} value={p}>
              {n}
            </option>
          ))}
        </select>
        Windows{" "}
        <input
          type="number"
          value={local || ""}
          onChange={(e) => {
            set(+e.target.value);
            save(null);
            setDirect("");
          }}
        />
        <button
          className="outline"
          disabled={busy || !local}
          onClick={() => run(inspect)}
        >
          {t("检测", "Check")}
        </button>
        {result?.LocalPort === local && (
          <span>
            {result.Listening ? result.Address : t("未监听", "Not listening")}
          </span>
        )}
        <button
          disabled={busy || !id || !result?.Listening}
          onClick={() =>
            run(async () => {
              setDirect(
                (await api().CheckDirect(id, local))
                  ? t("TCP 可达", "TCP reachable")
                  : t("无法验证", "Unknown"),
              );
            })
          }
        >
          {t("虚拟机直连测试", "Test guest access")}
        </button>
        {direct}
      </div>
      <div className="row wrap">
        Linux 127.0.0.1{" "}
        <input
          type="number"
          value={remote || ""}
          onChange={(e) => dest(+e.target.value)}
        />
        {result?.Forwarding ? (
          <>
            <b />
            {result.ForwardPort} → {result.RemotePort}
            <button
              className="danger"
              onClick={() =>
                run(async () => {
                  await api().StopForward(id);
                  await inspect();
                })
              }
            >
              {t("关闭转发", "Stop tunnel")}
            </button>
          </>
        ) : (
          <button
            disabled={busy || !id || !result?.Eligible || !remote}
            onClick={() => {
              if (
                window.confirm(
                  t(
                    "向虚拟机其他本机用户开放此端口。仅在可信虚拟机确认。",
                    "Other guest users can access this service. Trust this guest?",
                  ) +
                    "\nWindows 127.0.0.1:" +
                    local +
                    " → Linux 127.0.0.1:" +
                    remote,
                )
              )
                run(async () => {
                  await api().StartForward(id, local, remote, true);
                  await inspect();
                });
            }}
          >
            {t("建立临时转发", "Start temporary tunnel")}
          </button>
        )}
      </div>
      <small>
        {t(
          "仅检查指定端口，TCP 可达不代表认证或应用健康。",
          "Selected port only. TCP reachability does not verify authentication or health.",
        )}
      </small>
    </div>
  );
}
export function Results({
  id,
  pid,
  en,
  busy,
  run,
  items,
}: { pid: string; items: State["view"]["Artifacts"] } & Props) {
  const [preview, show] = useState<{ Image: string; Text: string }>();
  const t = (z: string, e: string) => (en ? e : z);
  return (
    <div className="bottom">
      {!items?.length && t("本次没有可取回的结果", "No changed results")}
      {items?.map((x) => (
        <div className="row wrap" key={x.Name}>
          <code>{x.Remote}</code>
          <small>{x.Bytes} B</small>
          <i />
          <button
            disabled={busy}
            onClick={() =>
              run(async () =>
                show(await api().ArtifactFile(id, pid, x.Name, false, false)),
              )
            }
          >
            {t("预览", "Preview")}
          </button>
          <button
            disabled={busy}
            onClick={() => {
              if (
                window.confirm(
                  t(
                    "取回至新的 VMBridge-results 子目录？",
                    "Pull to a new VMBridge-results subfolder?",
                  ) +
                    "\n" +
                    x.Name,
                )
              )
                run(async () =>
                  show(await api().ArtifactFile(id, pid, x.Name, true, true)),
                );
            }}
          >
            {t("取回", "Pull")}
          </button>
          {x.Local && (
            <button
              onClick={() =>
                run(() => api().External(id, pid, x.Local, "explorer", true))
              }
            >
              {t("定位", "Show")}
            </button>
          )}
        </div>
      ))}
      {preview?.Image ? (
        <img alt="preview" src={preview.Image} />
      ) : (
        preview && <pre>{preview.Text}</pre>
      )}
    </div>
  );
}
export function Approval({
  target,
  v,
  en,
  mode,
  decide,
}: {
  target: string;
  v: State["view"];
  en: boolean;
  mode: string;
  decide: (s: string) => void;
}) {
  const p = v.Pending;
  if (!p) return null;
  const t = (z: string, e: string) => (en ? e : z);
  const notes: Record<string, string> = {
    windows_build: t(
      "在 Windows 执行项目和第三方代码。可能下载依赖并访问其他目录，无本地沙箱。",
      "Runs project and third-party code on Windows. Downloads and access outside your folder are possible. No sandbox.",
    ),
    build: t(
      "Maven 可下载依赖、运行插件和项目代码。",
      "Maven can download dependencies and execute plugins and project code.",
    ),
    dependencies: t(
      "安装依赖可能联网并执行第三方代码。",
      "Installation can download and run third-party code.",
    ),
    model_request: t(
      "以下为过滤后的实际请求体。请核查文件、历史和日志。脱敏可能漏检。",
      "Review the filtered request, history and logs. Redaction can miss secrets.",
    ),
    pull_results: t(
      "本次运行结束时自动取回下列目录中新增或变化的受支持文件，写入新目录。",
      "Automatically pull changed supported files in these directories into a new folder after this run.",
    ),
    sync: t(
      "把以下更改上传到当前虚拟机。",
      "Upload these changes to the current guest.",
    ),
    upload_jar: t("上传这个构建产物。", "Upload this build artifact."),
    check_environment: t(
      "检查解释器或 JDK。若列有依赖检查，也将使用项目解释器运行检查。",
      "Inspect the interpreter or JDK. A listed dependency check will also run with the project interpreter.",
    ),
    venv: t("创建项目虚拟环境。", "Create a project environment."),
  };
  const ai = [
    "execute_command",
    "read_file",
    "list_directory",
    "write_file",
    "get_system_info",
    "get_environment_memory",
  ].includes(p.Name);
  return (
    <div className="overlay top">
      <div className="modal wide">
        <div className="row">
          <ShieldCheck />
          <h2>
            {t("需要授权", "Approval needed")} · {stepLabel(p.Name, en)}
          </h2>
        </div>
        <small>{target}</small>
        <p>
          {notes[p.Name] ||
            (ai
              ? t(
                  "工具结果可能发送到当前模型。",
                  "Tool output may be shared with this model.",
                )
              : t(
                  "即将在当前虚拟机执行。请核实目标和代码。",
                  "Review the target and code before running on this guest.",
                ))}
        </p>
        <pre>{p.Command}</pre>
        {v.Live && !ai && p.Name !== "model_request" && (
          <details>
            <summary>{t("查看上一步输出", "Previous output")}</summary>
            <pre>{v.Live}</pre>
          </details>
        )}
        <div className="row wrap">
          <button onClick={() => decide("deny")}>{t("拒绝", "Deny")}</button>
          <i />
          {ai && mode === "agent" && (
            <button onClick={() => decide("grant")}>
              {t("本任务相同操作", "Repeat identical")}
            </button>
          )}
          {p.CanSnapshot && (
            <button onClick={() => decide("snapshot")}>
              {t(
                "先快照再运行（实验性，不能代替备份）",
                "Snapshot first (experimental, not a backup)",
              )}
            </button>
          )}
          <button className="primary" onClick={() => decide("once")}>
            {t("允许一次", "Allow once")}
          </button>
        </div>
      </div>
    </div>
  );
}
