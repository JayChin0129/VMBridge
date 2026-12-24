import { getEncoding } from "js-tiktoken";
import { it, expect } from "vitest";
it("measures cl100k_base for the same ASCII stdout fixture as TestContext", () => {
  const enc = getEncoding("cl100k_base");
  const raw = "diagnostic line\n".repeat(8192);
  const before = enc.encode(raw).length;
  const after = enc.encode(raw.slice(0, 8192)).length;
  console.log({ before, after });
  expect(after).toBeLessThan(before);
});
