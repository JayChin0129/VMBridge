import { describe, it, expect } from "vitest";
import { classify, prompt } from "./Bridge";
describe("project review", () => {
  it("blocks conflicts and preserves changes made in Linux", () => {
    const list = classify(
      (["new", "push", "conflict", "absent", "pull"] as const).map(
        (Status) => ({ Status, Name: Status, Bytes: 44 }),
      ),
    );
    expect(list.blocked).toBe(true);
    expect(list.push.map((x) => x.Status)).toEqual(["new", "push"]);
    expect(list.pull.map((x) => x.Status)).toEqual(["pull"]);
  });
  it("keeps the exit status and diagnostic tail in the editable prompt", () => {
    const s = prompt(
      {
        Command: "python3 main.py",
        Code: 1,
        Output: "first line" + "x".repeat(7500) + "Test failed",
        Millis: 10,
        Truncated: true,
        Date: "",
      },
      true,
    );
    expect(s).toContain("exit 1");
    expect(s).toContain("Test failed");
    expect(s).not.toContain("first line");
    expect(s.length).toBeLessThan(2500);
  });
});
