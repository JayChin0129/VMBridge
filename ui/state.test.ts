import { it, expect } from "vitest";
import { doctorName, merge, privacyForSave, stale, type State } from "./state";
it("prefers discovered IP and saved identity", () => {
  const v = merge({
    view: { Found: [{ ID: "A", Name: "vm", Host: "new" }] },
    data: {
      VMs: {
        A: {
          ID: "A",
          Host: "old",
          User: "dev",
          Pin: "pin",
          Port: 2222,
          Name: "alias",
        },
      },
    },
  } as unknown as State);
  expect(v).toHaveLength(1);
  expect(v[0]).toMatchObject({
    Host: "new",
    Port: 2222,
    User: "dev",
    Name: "alias",
    Pin: "pin",
  });
});
it("flags missing or old facts", () => {
  expect(stale("")).toBe(true);
  expect(stale("2000-01-01")).toBe(true);
  expect(stale(new Date().toISOString())).toBe(false);
});
it("keeps one-shot diagnosis independent from old history and memory", () => {
  const old = {
    Mode: "cloud",
    Strict: true,
    History: true,
    Memory: true,
    NoHistory: true,
  };
  expect(privacyForSave(old)).toEqual({
    Mode: "cloud",
    Strict: true,
    History: false,
    Memory: false,
    NoHistory: false,
  });
  expect(old.History).toBe(true);
  expect(doctorName("python3", false)).toBe("Python 3");
  expect(doctorName("some_new_check", true)).toBe("some new check");
});
