import { expect, test } from "vitest";

import { count } from "./count.ts";

test("one and many", () => {
  expect(count(0, "file")).toBe("0 files");
  expect(count(1, "file")).toBe("1 file");
  expect(count(2, "box", "boxes")).toBe("2 boxes");
});

test("fewer than none", () => {
  expect(() => count(-1, "file")).toThrow("there cannot be fewer than none");
});
