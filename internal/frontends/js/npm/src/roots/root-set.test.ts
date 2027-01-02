import { rmSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { fixture } from "../../__test-helpers__/fixtures.ts";
import { analyzeRoot, writeProject, type Analyzed } from "../../__test-helpers__/projects.ts";

/** Every root of one analysis as `ref kind source`, in the order the set is returned. */
function rootLines(analyzed: Analyzed): string[] {
  return analyzed.roots.flatMap((rooted, index) => {
    const refs = new Map(
      (analyzed.inventories[index]?.symbols ?? []).map((symbol) => [symbol.id, symbol.ref]),
    );
    return rooted.liveUnderReachability.map((root) =>
      [refs.get(root.id) ?? root.id, root.kind, root.source].join(" ").trimEnd(),
    );
  });
}

const NO_CONFIGURED = { entryFiles: [], testFiles: [], publishedAPI: false };

describe("the roots a manifest names", () => {
  const ENTRY_POINTS = analyzeRoot(fixture("projects", "entry-points"), { roots: NO_CONFIGURED });

  it("roots the file each of main, module, types and bin names, with what it exports", () => {
    expect(rootLines(ENTRY_POINTS)).toEqual([
      'js://@example/entry-points/src/command.ts# manifest-binary bin["entry-points"]',
      'js://@example/entry-points/src/command.ts#runCommand manifest-binary bin["entry-points"]',
      "js://@example/entry-points/src/main.ts# manifest-entry main",
      "js://@example/entry-points/src/main.ts#runMain manifest-entry main",
      "js://@example/entry-points/src/main.ts#mainCount manifest-entry main",
      "js://@example/entry-points/src/module.ts# manifest-entry module",
      "js://@example/entry-points/src/module.ts#moduleEntry manifest-entry module",
      "js://@example/entry-points/src/types.ts# manifest-entry types",
      "js://@example/entry-points/src/types.ts#Entry manifest-entry types",
    ]);
  });

  it("reads an emitted target back to the source the project emits it from", () => {
    const lines = rootLines(ENTRY_POINTS);

    expect(lines, "main names ./dist/main.js").toContain(
      "js://@example/entry-points/src/main.ts# manifest-entry main",
    );
    expect(lines, "types names ./dist/types.d.ts").toContain(
      "js://@example/entry-points/src/types.ts# manifest-entry types",
    );
  });

  it("roots no declaration a file holds without exporting it, and no file nothing names", () => {
    const lines = rootLines(ENTRY_POINTS).join("\n");

    expect(lines).not.toContain("#unexported");
    expect(lines).not.toContain("unreached.ts");
  });
});

describe("the published API of a library target", () => {
  const PUBLISHED = analyzeRoot(fixture("projects", "published-exports"), {
    roots: { ...NO_CONFIGURED, publishedAPI: true },
  });
  const published = rootLines(PUBLISHED)
    .filter((line) => line.endsWith(" published-api"))
    .map((line) => line.slice(0, -" published-api".length));

  it("is what exports reaches, re-exports and subpath patterns included", () => {
    expect(published).toEqual([
      "js://@example/published-exports/src/features/one.ts#featureOne",
      "js://@example/published-exports/src/helper.ts#helper",
      "js://@example/published-exports/src/index.ts#Published",
      "js://@example/published-exports/src/index.ts#Published.open",
      "js://@example/published-exports/src/index.ts#value",
      "js://@example/published-exports/src/index.ts#built",
      "js://@example/published-exports/src/index.ts#Reexported:alias",
      "js://@example/published-exports/src/reexported.ts#Reexported",
      "js://@example/published-exports/src/reexported.ts#Reexported.open",
      "js://@example/published-exports/src/reexported.ts#Reexported.guarded",
      "js://@example/published-exports/src/starred.ts#starred",
      "js://@example/published-exports/src/starred.ts#alsoStarred",
    ]);
  });

  it("leaves out what main names beside exports, private members and undeclared classes", () => {
    const text = published.join("\n");

    expect(text, "a manifest declaring exports publishes nothing main alone names").not.toContain(
      "legacy",
    );
    expect(text).not.toContain("Published.closed");
    expect(text).not.toContain("Reexported.hidden");
    expect(text, "a class the file does not export is not published").not.toContain("Unexported");
  });

  it("reaches the members of an unexported type a published declaration's type names", () => {
    const root = writeProject({
      "package.json": `${JSON.stringify({
        name: "@example/exposed",
        private: true,
        type: "module",
        exports: { ".": "./src/index.ts" },
      })}\n`,
      "src/index.ts": [
        "export namespace JSX {",
        "  interface Shared {",
        "    title?: string;",
        "  }",
        "  interface Anchor {",
        "    href?: string;",
        "  }",
        "  export interface Elements extends Shared {",
        "    a: Anchor;",
        "  }",
        "}",
        "interface Options {",
        "  retries: number;",
        "}",
        "interface Hidden {",
        "  never: number;",
        "}",
        "export function connect(options: Options): number {",
        "  const hidden: Hidden = { never: options.retries };",
        "  return hidden.never;",
        "}",
        "",
      ].join("\n"),
    });
    try {
      expect(
        rootLines(analyzeRoot(root, { roots: { ...NO_CONFIGURED, publishedAPI: true } }))
          .filter((line) => line.endsWith(" published-api"))
          .map((line) => line.slice("js://@example/exposed/src/index.ts#".length)),
      ).toEqual([
        "JSX published-api",
        "JSX.Shared published-api",
        "JSX.Shared.title published-api",
        "JSX.Anchor published-api",
        "JSX.Anchor.href published-api",
        "JSX.Elements published-api",
        "JSX.Elements.a published-api",
        "Options published-api",
        "Options.retries published-api",
        "connect published-api",
      ]);
    } finally {
      rmSync(root, { recursive: true, force: true });
    }
  });

  it("does not reach a type only a member a consumer cannot name writes", () => {
    const root = writeProject({
      "package.json": `${JSON.stringify({
        name: "@example/exposed",
        private: true,
        type: "module",
        exports: { ".": "./src/index.ts" },
      })}\n`,
      "src/index.ts": [
        "interface Hidden {",
        "  secret: number;",
        "}",
        "export class Client {",
        "  private state: Hidden = { secret: 1 };",
        "  read(): number {",
        "    return this.state.secret;",
        "  }",
        "}",
        "",
      ].join("\n"),
    });
    try {
      expect(
        rootLines(analyzeRoot(root, { roots: { ...NO_CONFIGURED, publishedAPI: true } }))
          .filter((line) => line.endsWith(" published-api"))
          .map((line) => line.slice("js://@example/exposed/src/index.ts#".length)),
      ).toEqual(["Client published-api", "Client.read published-api"]);
    } finally {
      rmSync(root, { recursive: true, force: true });
    }
  });

  it("is not rooted for an application target", () => {
    const application = analyzeRoot(fixture("projects", "published-exports"), {
      roots: NO_CONFIGURED,
    });

    expect(rootLines(application).filter((line) => line.endsWith(" published-api"))).toEqual([]);
  });
});
