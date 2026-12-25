import { stepLabel, stepHelp } from "./runLabels";
import { dependencyHint } from "./depHints";
import { it, expect } from "vitest";
import { draftProfile } from "./Workspace";
import { diagnose } from "./diagnosis";
it("only pre-fills typed profile fields from AI drafts", () => {
  const p = draftProfile(
    JSON.stringify({
      Language: "maven",
      Name: "test",
      Build: "wrapper",
      AutoPull: true,
      Install: true,
      Port: "bad",
      Entry: "target/app.jar",
      ID: "victim",
      Command: "unknown",
      RequiredEnv: "UNREQUESTED",
    }),
  );
  expect(p).toMatchObject({
    Build: "linux",
    RequiredEnv: "",
    ID: "",
    AutoPull: false,
    Install: false,
    Port: 0,
  });
  expect(p).not.toHaveProperty("Command");
  expect(draftProfile("run something")).toBeUndefined();
  expect(draftProfile('{"Language":"arbitrary"}')).toBeUndefined();
});
it("differentiates interpreters and environments without echoing inputs", () => {
  expect(diagnose("python3: command not found", true)).toContain("解释器");
  expect(
    diagnose("ModuleNotFoundError: No module named 'venv'", false),
  ).toContain("virtual environment");
  expect(
    diagnose("ModuleNotFoundError: No module named 'example'", true),
  ).not.toContain("example");
});
it("supplies local recovery guidance", () => {
  for (const x of [
    "Address already in use",
    "No space left on device",
    "Permission denied",
    "BUILD FAILURE",
    "UnsupportedClassVersionError",
    "Error: Unable to access jarfile",
    "ECONNREFUSED",
    "Communications link failure",
    "FileNotFoundError",
  ]) {
    expect(diagnose(x, true)).toMatch(/[一-龥]/);
    expect(diagnose(x, false)).not.toBe("");
  }
  expect(diagnose("no failure", false)).toBe("");
});
it("labels and helps known run steps in both languages", () => {
  for (const k of [
    "sync",
    "windows_build",
    "run_python",
    "model_request",
    "check_port",
    "pull_results",
  ]) {
    const zh = stepLabel(k, false);
    const en = stepLabel(k, true);
    expect(zh).not.toBe(k);
    expect(en).not.toBe(k);
    expect(zh).not.toBe("");
    expect(en).not.toBe("");
    expect(stepHelp(k, false)).not.toBe("");
    expect(stepHelp(k, true)).not.toBe("");
  }
});
it("falls back to the raw key for unknown steps and stays language-specific", () => {
  expect(stepLabel("no_such_step", false)).toBe("no_such_step");
  expect(stepLabel("no_such_step", true)).toBe("no_such_step");
  expect(stepHelp("no_such_step", false)).toBe("");
  expect(stepHelp("no_such_step", true)).toBe("");
  expect(stepLabel("sync", false)).not.toBe(stepLabel("sync", true));
  expect(stepHelp("sync", false)).not.toBe(stepHelp("sync", true));
});
it("hints dependency failures without echoing log contents", () => {
  for (const x of [
    "Missing distribution: foo-sentinel-123",
    "ERROR: No matching distribution found for foo-sentinel-123",
    "[ERROR] Non-resolvable parent POM for foo-sentinel-123",
    "ResolutionImpossible: foo-sentinel-123",
  ]) {
    for (const en of [true, false]) {
      const h = dependencyHint(x, en);
      expect(h).not.toBe("");
      expect(h).not.toContain("foo-sentinel-123");
    }
    expect(dependencyHint(x, true)).not.toBe(dependencyHint(x, false));
  }
  expect(dependencyHint("", true)).toBe("");
  expect(dependencyHint("", false)).toBe("");
  expect(dependencyHint("all good here", true)).toBe("");
});

it("handles inherited property names as unknown steps", () => {
  for (const k of ["constructor", "__proto__", "toString"]) {
    expect(stepLabel(k, true)).toBe(k);
    expect(stepHelp(k, false)).toBe("");
  }
});
it("uses bounded local dependency hints in the issues drawer", () => {
  const cause = "Non-resolvable parent POM for example";
  expect(diagnose("BUILD FAILURE\n" + cause, true)).toContain("父级 POM");
  expect(diagnose("x".repeat(300000) + cause, false)).toContain("Parent POM");
  expect(dependencyHint(cause + "x".repeat(33000), true)).toBe("");
  expect(diagnose("offline mode", false)).toBe("");
});
