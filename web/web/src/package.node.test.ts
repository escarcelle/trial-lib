import { readFileSync } from "node:fs";
import { mkdir, mkdtemp, rm, symlink, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { build } from "esbuild";
import { rolldown } from "rolldown";
import { afterAll, beforeAll, describe, expect, it } from "vitest";

const ROOT = join(import.meta.dirname, "..");
const pkg = JSON.parse(readFileSync(join(ROOT, "package.json"), "utf8")) as {
  name: string;
  exports: Record<string, string>;
  dependencies?: Record<string, string>;
};

const bundlers: Record<string, (entry: string) => Promise<string>> = {
  async esbuild(entry) {
    const out = await build({
      entryPoints: [entry],
      bundle: true,
      logLevel: "silent",
      write: false,
      format: "esm",
    });
    return out.outputFiles.map((f) => f.text).join("");
  },
  async rolldown(entry) {
    const b = await rolldown({ input: entry, logLevel: "silent" });
    const { output } = await b.generate({ format: "esm" });
    await b.close();
    return output.map((c) => ("code" in c ? c.code : "")).join("");
  },
};

let dir = "";
beforeAll(async () => {
  dir = await mkdtemp(join(tmpdir(), "web-package-"));
  await mkdir(join(dir, "node_modules", "@escarcelle"), { recursive: true });
  await symlink(ROOT, join(dir, "node_modules", "@escarcelle", "web"), "dir");
});
afterAll(async () => {
  await rm(dir, { recursive: true, force: true });
});

it("needs no other package at run time", () => {
  expect(pkg.name).toBe("@escarcelle/web");
  expect(pkg.dependencies).toBeUndefined();
});

// An app lists the worker script as an entry of its bundle, which holds nothing but its effect.
describe.each(Object.entries(bundlers))("an import for its effect alone, under %s", (_, bundle) => {
  it.each(Object.keys(pkg.exports))("of %s", async (path) => {
    const entry = join(dir, "entry.js");
    await writeFile(entry, `import "${pkg.name}${path.slice(1)}";\n`);
    const code = (await bundle(entry)).replaceAll(/\/\/.*$/gm, "").trim();
    if (path === "./httpwire/lists/worker") {
      expect(code).toMatch(/\.onconnect\s*=/);
    } else {
      expect(code).toBe("");
    }
  });
});

// Somebody who reads an error takes nothing of the live events along.
it("one half brings nothing of the other into a bundle", async () => {
  const entry = join(dir, "one.js");
  await writeFile(
    entry,
    `import { decodeEnvelope } from "${pkg.name}/httpwire";\nconsole.log(decodeEnvelope);\n`,
  );
  const esbuild = bundlers["esbuild"];
  expect(await esbuild?.(entry)).not.toMatch(/Last-Event-ID|SharedWorker/);
});
