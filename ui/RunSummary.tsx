import { stepLabel } from "./runLabels";

const KNOWN_PHASES: readonly string[] = [
  "sync",
  "check_environment",
  "venv",
  "dependencies",
  "check_dependencies",
  "run_python",
  "run_custom",
  "build",
  "windows_build",
  "upload_jar",
  "run_jar",
  "require_forward",
  "check_port",
  "collect_artifacts",
];

const KNOWN_SET = new Set<string>(KNOWN_PHASES);

const MAX_TRAIL = 6;

export function RunSummary({
  steps,
  en,
  busy,
  phase,
}: {
  steps: readonly string[];
  en: boolean;
  busy: boolean;
  phase: string;
}) {
  const trail: string[] = [];
  for (const id of steps) {
    if (!KNOWN_SET.has(id)) continue;
    const last = trail[trail.length - 1];
    if (last === id) continue;
    trail.push(id);
  }

  const recent = trail.slice(-MAX_TRAIL);
  if (recent.length === 0) return null;

  return (
    <div className="runTrail">
      {recent.map((id, index) => (
        <span
          key={`${id}-${index}`}
          aria-current={busy && phase === id ? "step" : undefined}
        >
          {stepLabel(id, en)}
        </span>
      ))}
    </div>
  );
}
