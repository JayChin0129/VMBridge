import { useState } from "react";
import { ShieldCheck } from "lucide-react";
import { stepLabel } from "./runLabels";
import { api, type State } from "./state";

type Props = {
  id: string;
  en: boolean;
  busy: boolean;
  run: (fn: () => Promise<any>) => Promise<void>;
};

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
  pending,
  live,
  en,
  decide,
}: {
  target: string;
  pending: State["view"]["Pending"];
  live: string;
  en: boolean;
  decide: (s: string) => void;
}) {
  if (!pending) return null;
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
      "以下为过滤后的单次诊断请求。请核查文本；脱敏可能漏检。",
      "This is the filtered single-shot diagnosis request. Review it; redaction can miss secrets.",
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
  return (
    <div className="overlay top">
      <div className="modal wide">
        <div className="row">
          <ShieldCheck />
          <h2>
            {t("需要授权", "Approval needed")} · {stepLabel(pending.Name, en)}
          </h2>
        </div>
        <small>{target}</small>
        <p>
          {notes[pending.Name] ||
            t(
              "即将在当前虚拟机执行。请核实目标和代码。",
              "Review the target and code before running on this guest.",
            )}
        </p>
        <pre>{pending.Command}</pre>
        {live && pending.Name !== "model_request" && (
          <details>
            <summary>{t("查看上一步输出", "Previous output")}</summary>
            <pre>{live}</pre>
          </details>
        )}
        <div className="row wrap">
          <button onClick={() => decide("deny")}>{t("拒绝", "Deny")}</button>
          <i />
          <button className="primary" onClick={() => decide("once")}>
            {t("允许一次", "Allow once")}
          </button>
        </div>
      </div>
    </div>
  );
}
