import { createHighlighterCore, type GrammarState, type LanguageRegistration, type ThemedToken } from "shiki/core";
import { createJavaScriptRegexEngine } from "shiki/engine/javascript";
import type { Hunk, Line } from "./api";

type LangModule = Promise<{ default: LanguageRegistration[] }>;

const langs: Record<string, () => LangModule> = {
  c: () => import("@shikijs/langs/c"),
  cpp: () => import("@shikijs/langs/cpp"),
  csharp: () => import("@shikijs/langs/csharp"),
  css: () => import("@shikijs/langs/css"),
  dart: () => import("@shikijs/langs/dart"),
  docker: () => import("@shikijs/langs/docker"),
  go: () => import("@shikijs/langs/go"),
  html: () => import("@shikijs/langs/html"),
  java: () => import("@shikijs/langs/java"),
  json: () => import("@shikijs/langs/json"),
  kotlin: () => import("@shikijs/langs/kotlin"),
  lua: () => import("@shikijs/langs/lua"),
  make: () => import("@shikijs/langs/make"),
  markdown: () => import("@shikijs/langs/markdown"),
  perl: () => import("@shikijs/langs/perl"),
  php: () => import("@shikijs/langs/php"),
  python: () => import("@shikijs/langs/python"),
  ruby: () => import("@shikijs/langs/ruby"),
  rust: () => import("@shikijs/langs/rust"),
  scss: () => import("@shikijs/langs/scss"),
  shellscript: () => import("@shikijs/langs/shellscript"),
  sql: () => import("@shikijs/langs/sql"),
  svelte: () => import("@shikijs/langs/svelte"),
  swift: () => import("@shikijs/langs/swift"),
  terraform: () => import("@shikijs/langs/terraform"),
  toml: () => import("@shikijs/langs/toml"),
  tsx: () => import("@shikijs/langs/tsx"),
  typescript: () => import("@shikijs/langs/typescript"),
  vue: () => import("@shikijs/langs/vue"),
  xml: () => import("@shikijs/langs/xml"),
  yaml: () => import("@shikijs/langs/yaml"),
};

const byExtension: Record<string, string> = {
  h: "c", cc: "cpp", cxx: "cpp", hpp: "cpp", cs: "csharp", dockerfile: "docker", htm: "html",
  jsonc: "json", kt: "kotlin", kts: "kotlin", makefile: "make", mk: "make", md: "markdown",
  mdc: "markdown", pl: "perl", pm: "perl", t: "perl", py: "python", rb: "ruby", rs: "rust",
  sh: "shellscript", bash: "shellscript", zsh: "shellscript", tf: "terraform", ts: "typescript",
  mts: "typescript", cts: "typescript", js: "tsx", jsx: "tsx", mjs: "tsx", cjs: "tsx",
  svg: "xml", yml: "yaml",
};

function langFor(path: string): string | undefined {
  const name = path.slice(path.lastIndexOf("/") + 1).toLowerCase();
  const ext = name.slice(name.lastIndexOf(".") + 1);
  const lang = byExtension[ext] ?? ext;
  return Object.hasOwn(langs, lang) ? lang : undefined;
}

const core = createHighlighterCore({
  themes: [import("@shikijs/themes/github-light"), import("@shikijs/themes/github-dark")],
  langs: [],
  engine: createJavaScriptRegexEngine({ forgiving: true }),
});

/** What the colors after some lines depend on, such as an open comment. */
export interface Colors { old?: GrammarState; new?: GrammarState }

export const highlight = async (path: string, hunk: Hunk) => (await highlightLines(path, hunk.lines))?.tokens;

export async function highlightLines(path: string, lines: Line[], before: Colors = {}): Promise<{ tokens: ThemedToken[][]; after: Colors } | undefined> {
  const lang = langFor(path);
  if (!lang) return undefined;
  const h = await core;
  await h.loadLanguage(langs[lang]!());
  // Tokenize each side by itself, so removed lines cannot break added ones.
  const tokens = (skip: string, grammarState?: GrammarState) => {
    const side = lines.filter((l) => l.kind !== skip);
    if (!side.length) return { tokens: [], grammarState };
    return h.codeToTokens(
      side.map((l) => l.text.replace(/\r$/, "")).join("\n"),
      { lang, themes: { light: "github-light", dark: "github-dark" }, defaultColor: false, tokenizeMaxLineLength: 2000, grammarState },
    );
  };
  const newer = tokens("del", before.new);
  const same = before.old === before.new && lines.every((l) => l.kind === "ctx");
  const older = same ? newer : tokens("add", before.old);
  const oldSide = older.tokens;
  const newSide = newer.tokens;
  let o = 0;
  let n = 0;
  const all = lines.map((l) => {
    if (l.kind === "del") return oldSide[o++] ?? [];
    if (l.kind === "ctx") o++;
    return newSide[n++] ?? [];
  });
  return { tokens: all, after: { old: older.grammarState, new: newer.grammarState } };
}
