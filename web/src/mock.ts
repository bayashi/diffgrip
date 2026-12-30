import type { Api, BaseScope, Comment, Diff, DiffFile, FilePart, Hunk, Line, Repo, RepoStatus, Scope, Settings, TreeFile } from "./api";

/** Builds a hunk from lines that start with "+", "-" or " ". */
function hunk(start: number, body: string, newStart = start): Hunk {
  let o = start;
  let n = newStart;
  const lines = body.split("\n").map((raw): Line => {
    const text = raw.slice(1);
    if (raw[0] === "+") return { kind: "add", new: n++, text };
    if (raw[0] === "-") return { kind: "del", old: o++, text };
    return { kind: "ctx", old: o++, new: n++, text };
  });
  return { header: `@@ -${start},${o - start} +${newStart},${n - newStart} @@`, lines };
}

function file(path: string, status: DiffFile["status"], hunks: Hunk[] = [], more: Partial<DiffFile> = {}): DiffFile {
  const count = (kind: Line["kind"]) => hunks.reduce((sum, h) => sum + h.lines.filter((l) => l.kind === kind).length, 0);
  return { path, status, hunks, additions: count("add"), deletions: count("del"), hash: path, viewed: false, ...more };
}

const uncommitted = (): DiffFile[] => [
  file("README.md", "modified", [hunk(1, " # Shop API\n \n-Run `make`.\n+Run `make dev` to start the server.")]),
  file("assets/logo.png", "modified", [], { binary: true }),
  file("data/fixtures.json", "added", [], { tooLarge: true, additions: 48210 }),
  file("scripts/deploy.sh", "modified", [], { note: "Mode changed from 100644 to 100755" }),
  file("src/cart/total.ts", "modified", [
    hunk(8, " export function total(items: Item[]): number {\n-  let sum = 0;\n-  for (const i of items) sum += i.price;\n-  return sum;\n+  return items.reduce((sum, i) => sum + i.price * i.quantity, 0);\n }"),
    hunk(40, " \n+// This line is long enough to scroll sideways: " + "discount, tax, shipping, ".repeat(9) + "and rounding.\n export const currency = \"USD\";", 38),
  ]),
  file("src/cart/coupon.ts", "added", [
    hunk(1, "+export interface Coupon {\n+  code: string;\n+  percent: number;\n+}\n+\n+export const apply = (price: number, c: Coupon) =>\n+  price - (price * c.percent) / 100;"),
  ]),
  file("src/legacy/tax.js", "deleted", [hunk(1, "-module.exports = function tax(n) {\n-  return n * 0.08;\n-};")]),
  file("src/server/router.ts", "renamed", [hunk(3, " const routes = new Map();\n-routes.set(\"/cart\", cart);\n+routes.set(\"/v2/cart\", cart);")], { oldPath: "src/router.ts" }),
];
const committed = (): DiffFile[] => [
  file("src/server/health.go", "added", [hunk(1, "+package server\n+\n+func Health() string {\n+\treturn \"ok\"\n+}")]),
];
const unchanged = ["data/50000-lines.ts", "package.json", "src/cart/index.ts", "src/server/log.ts", "test/cart.test.ts"];

interface Data extends Record<BaseScope, DiffFile[]> {
  commits: Record<string, DiffFile[]>;
  status: RepoStatus;
  comments: Comment[];
}
let next = 1;
const comment = (c: Pick<Comment, "path" | "side" | "startLine" | "code" | "body"> & Partial<Comment>): Comment => ({
  id: `mock${next++}`,
  status: "open",
  endLine: c.startLine + c.code.length - 1,
  createdAt: new Date().toISOString(),
  line: 0,
  ...c,
});

// Repositories get their data when something first asks for it, so the session
// with 2048 of them starts as names only.
const samples: Record<string, () => { branch: string; files: DiffFile[]; comments?: Comment[]; error?: string }> = {
  dotfiles: () => ({ branch: "main", files: [] }),
  "a-repository-with-a-very-long-name-that-does-not-fit-in-the-left-pane": () => ({
    branch: "feature/also-a-long-branch-name-from-an-ai-agent",
    files: uncommitted().slice(0, 1),
  }),
  "shop-api": () => ({
    branch: "feature/coupons",
    files: uncommitted(),
    comments: [
      comment({ path: "src/cart/total.ts", side: "new", startLine: 9, code: ["  return items.reduce((sum, i) => sum + i.price * i.quantity, 0);"], body: "Round the result to cents.", scope: "uncommitted", branch: "feature/coupons" }),
      comment({ path: "src/cart/coupon.ts", side: "new", startLine: 3, code: ["  percent: number;"], body: "Reject values above 100.", status: "resolved" }),
      comment({ path: "README.md", side: "new", startLine: 9, code: ["Old text that is gone"], body: "This code has changed since the comment.", scope: "commit", commit: "c80b19f", branch: "feature/coupons" }),
    ],
  }),
  "shop-infra": () => ({ branch: "", files: [], error: "folder not found" }),
};
const loaded = new Map<string, Data>();
/** IDs are "<session>:<repository>", so sessions share nothing. */
const nameOf = (id: string) => id.slice(id.indexOf(":") + 1);
function data(id: string): Data {
  let d = loaded.get(id);
  if (!d) {
    const s = samples[nameOf(id)]?.() ?? { branch: "main", files: uncommitted().slice(4, 6) };
    const status: RepoStatus = { branch: s.branch, changes: { modified: 0, added: 0, deleted: 0, renamed: 0 } };
    for (const f of s.files) status.changes[f.status]++;
    if (s.error) status.error = s.error;
    d = { status, uncommitted: s.files, branch: committed(), commits: {}, comments: s.comments ?? [] };
    loaded.set(id, d);
  }
  return d;
}

const COMMITS: Record<string, () => DiffFile[]> = {
  "9f3c2ab": committed,
  "41d07e5": () => uncommitted().slice(4, 7),
  "c80b19f": () => uncommitted().filter((f) => ["README.md", "src/server/router.ts"].includes(f.path)),
};
function filesOf(id: string, scope: Scope): DiffFile[] {
  const d = data(id);
  if (scope === "uncommitted" || scope === "branch") return d[scope];
  return (d.commits[scope] ??= COMMITS[scope.slice(7)]!());
}

interface Session {
  id: string;
  name: string;
  repos: string[];
}
const sessions: Session[] = ([
  { name: "Shop", repos: ["shop-api", "shop-web", "shop-infra"] },
  { name: "Personal", repos: ["dotfiles", "a-repository-with-a-very-long-name-that-does-not-fit-in-the-left-pane"] },
  { name: "2048 repositories", repos: Array.from({ length: 2048 }, (_, i) => `repo-${String(i + 1).padStart(4, "0")}`) },
  { name: "Empty", repos: [] },
  ...["Billing", "Search", "Mobile apps", "Data pipeline", "Internal tools", "Documentation", "Experiments", "Design system", "Infrastructure"].map(
    (name) => ({ name, repos: [`${name.toLowerCase().replaceAll(" ", "-")}-main`] }),
  ),
] as Omit<Session, "id">[]).map((p) => ({ id: p.name.replace(/\W+/g, "_"), ...p }));
let settings: Settings = { sidebarWidth: 350, branchSort: "recent", session: "", theme: "system", fontSize: 14, ignoreSpace: false, diffView: "unified", stickyHeader: true, markUnseen: true, showSpaces: false, allFiles: false, editBinary: false, tabAction: "left", commitRows: 5, fetchOnReload: false };
/** By repository ID. */
const views = new Map<string, Pick<Repo, "allFiles" | "ignored" | "scope"> & { folders: Record<string, boolean> }>();
const viewOf = (id: string) => views.get(id) ?? { allFiles: settings.allFiles, ignored: false, scope: "uncommitted" as BaseScope, folders: {} };

const copy = <T>(v: T): T => JSON.parse(JSON.stringify(v)) as T;
const group = (id: string): Session => {
  const p = sessions.find((x) => x.id === id);
  if (!p) throw new Error("session not found");
  return p;
};
const free = (name: string) => {
  if (!name) throw new Error("enter a session name");
  if (sessions.some((p) => p.name === name)) throw new Error("a session with this name already exists");
};

function whole(f: DiffFile): DiffFile {
  const lines: Line[] = [];
  const fill = (to: number) => {
    let o = lines.findLast((l) => l.old)?.old ?? 0;
    let n = lines.findLast((l) => l.new)?.new ?? 0;
    while (++o <= to) lines.push({ kind: "ctx", old: o, new: ++n, text: `// unchanged line ${o}` });
  };
  for (const h of f.hunks) {
    fill(h.lines.find((l) => l.old)!.old! - 1);
    lines.push(...h.lines);
  }
  fill(lines.findLast((l) => l.old)!.old! + 50);
  return { ...f, hunks: [{ header: "", lines }] };
}

function rowsOf(path: string, f: DiffFile | undefined, start: number, count: number): FilePart {
  if (f?.hunks.length) {
    const { lines } = (f.oldPath || f.status === "modified" ? whole(f) : f).hunks[0]!;
    return { status: f.status, note: f.note, version: "1", total: lines.length, start, lines: lines.slice(start, start + count) };
  }
  const total = f?.binary ? 0 : f?.tooLarge ? f.additions : path.includes("50000") ? 50_000 : 30;
  const lines = Array.from({ length: Math.max(0, Math.min(count, total - start)) }, (_, i): Line => {
    const n = start + i + 1;
    const text = n % 10 === 1 ? `/* Part ${n}` : n % 10 === 3 ? "*/" : n % 10 === 2 ? "   a comment over three lines" : `export const value${n} = "${n}";`;
    return f?.status === "added" ? { kind: "add", new: n, text } : { kind: "ctx", old: n, new: n, text };
  });
  return { status: f?.status, binary: f?.binary, note: f?.note, version: "1", total, start, lines };
}

function place(c: Comment, files: DiffFile[]): number {
  const f = files.find((f) => f.path === c.path && f.hunks.length);
  const lines = f ? (f.status === "modified" || f.status === "renamed" ? whole(f) : f).hunks.flatMap((h) => h.lines) : [];
  return lines.find((l) => l[c.side] === c.startLine && l.text === c.code[0])?.[c.side] ?? 0;
}

const asText = (list: Comment[]) => list.map((c) => `${c.path}:L${c.startLine}\n> ${c.code.join("\n> ")}\n${[c.body, ...(c.replies ?? []).map((r) => `Added later: ${r.body}`)].join("\n\n")}\n`).join("\n");

export const mock: Api = {
  sessions: async () => sessions.map(({ id, name }) => ({ id, name })),
  repos: async (session) => group(session).repos.map((name): Repo => ({ id: `${session}:${name}`, name, path: `/home/me/repos/${name}`, ...copy(viewOf(`${session}:${name}`)) })),
  status: async (id) => copy(data(id).status),
  createSession: async () => {
    const name = `s${Math.floor(Math.random() * 2 ** 32).toString(16).padStart(8, "0")}`;
    sessions.push({ id: name, name, repos: [] });
    return { id: name };
  },
  renameSession: async (session, name) => {
    free(name);
    group(session).name = name;
  },
  moveSession: async (session, before) => {
    const p = group(session);
    sessions.splice(sessions.indexOf(p), 1);
    sessions.splice(before ? sessions.indexOf(group(before)) : sessions.length, 0, p);
  },
  removeSession: async (session) => void sessions.splice(sessions.indexOf(group(session)), 1),
  addRepo: async (session, path) => {
    const name = path.slice(path.lastIndexOf("/") + 1);
    const { repos } = group(session);
    if (!repos.includes(name)) repos.push(name);
    return { id: `${session}:${name}` };
  },
  removeRepo: async (id) => {
    const list = group(id.slice(0, id.indexOf(":"))).repos;
    list.splice(list.indexOf(nameOf(id)), 1);
  },
  moveRepo: async (id, before) => {
    const list = group(id.slice(0, id.indexOf(":"))).repos;
    list.splice(list.indexOf(nameOf(id)), 1);
    list.splice(before ? list.indexOf(nameOf(before)) : list.length, 0, nameOf(id));
  },
  setView: async (id, { folder, ...change }) => {
    const v = { ...viewOf(id), ...change };
    if (folder?.open === null) delete v.folders[folder.path];
    else if (folder) v.folders[folder.path] = folder.open;
    views.set(id, v);
  },
  folders: async (path) => {
    const at = path || "/home/me/repos";
    const names = at === "/home/me/repos" ? ["notes", "blog", "game", "tools"] : [];
    return {
      path: at,
      parent: at.slice(0, at.lastIndexOf("/")),
      isRepo: false,
      folders: names.map((name) => ({ name, path: `${at}/${name}`, isRepo: name !== "notes" })),
    };
  },
  pickFolder: async () => {
    const name = ["blog", "game", "tools"].find((n) => !sessions.some((p) => p.repos.includes(n)));
    return { path: name ? `/home/me/repos/${name}` : "" };
  },
  locate: async (name) => ({ paths: [`/home/me/repos/${name}`] }),
  version: async () => "v0.1.0",
  settings: async () => copy(settings),
  setSettings: async (s) => void Object.assign(settings, s),
  editor: async () => ({ command: "code", args: ["-g", "{path}:{line}"], problem: "" }),
  setEditor: async () => {},
  openInEditor: async () => {
    throw new Error("The demo cannot open an editor.");
  },
  ignoredFolder: async (_id, path) => (path === "node_modules" ? ["node_modules/vue/", "node_modules/vite/", "node_modules/.package-lock.json"] : [`${path}/index.js`, `${path}/package.json`]),
  files: async (id, scope, all, ignored) => {
    if (data(id).status.error) throw new Error(data(id).status.error);
    const changed = filesOf(id, scope).map((f): TreeFile => ({ path: f.path, status: f.status, viewed: f.viewed }));
    return [...changed, ...(all ? unchanged.map((path) => ({ path })) : []), ...(ignored ? [".env", "node_modules/"].map((path) => ({ path, ignored: true })) : [])];
  },
  branches: async (id) => [...new Set([data(id).status.branch, "develop", "fix/tax-rounding", "main", "origin/main", "origin/develop"])],
  fetch: async () => {},
  merged: async () => false,
  branchState: async (id, pair = {}) => {
    const { branch, error } = data(id).status;
    if (error) throw new Error(error);
    const from = pair.from ?? branch;
    const ago = (hours: number) => new Date(Date.now() - hours * 3600_000).toISOString();
    const commits = [
      { id: "9f3c2ab", subject: "Add a health check endpoint", author: "Claude", date: ago(0.4), changes: { modified: 0, added: 1, deleted: 0, renamed: 0 } },
      { id: "41d07e5", subject: "Validate coupon codes before applying them", author: "Claude", date: ago(3), changes: { modified: 1, added: 1, deleted: 1, renamed: 0 } },
      { id: "c80b19f", subject: "Start the coupon feature", author: "Alex Kim", date: ago(50), changes: { modified: 1, added: 0, deleted: 0, renamed: 1 } },
    ].slice(from.endsWith("main") ? 2 : 0);
    return { into: pair.into ?? "origin/main", from, current: branch, gitHub: "https://github.com/bayashi/diffgrip", count: commits.length, commits };
  },
  diff: async (id, scope): Promise<Diff> => {
    const { comments, status } = data(id);
    const files = filesOf(id, scope);
    if (status.error) throw new Error(status.error);
    return copy({
      files,
      comments: comments.map((c) => ({ ...c, line: place(c, files) })),
      ignoreSpace: false,
      state: "",
    });
  },
  diffState: async () => "",
  diffFile: async (id, scope, { path }) => copy(filesOf(id, scope).find((f) => f.path === path)!),
  wholeFile: async (id, scope, { path }) => copy(whole(filesOf(id, scope).find((f) => f.path === path)!)),
  rawText: async (_id, _scope, path) => `# ${path}\n\nA **rendered** Markdown file.\n`,
  rawUrl: () => "/favicon.svg",
  sizes: async () => ({ old: 12_595, new: 15_462 }),
  imageUrl: () => "/favicon.svg",
  lines: async (id, scope, path, _old, start, count, _pair, line) => {
    await new Promise((done) => setTimeout(done, 30)); // about what Git takes
    const f = filesOf(id, scope).find((f) => f.path === path);
    if (line) start = Math.max(0, rowsOf(path, f, 0, 60_000).lines.findLastIndex((l) => (f?.status === "deleted" ? l.old : l.new)! <= line));
    return copy(rowsOf(path, f, start, count));
  },
  commentText: async (id, only) => ({ text: asText(data(id).comments.filter((c) => c.id === only)) }),
  sessionComments: async (session) => {
    const resolved = group(session).repos.flatMap((name) => loaded.get(`${session}:${name}`)?.comments ?? []).filter((c) => c.status === "resolved").length;
    const open = group(session).repos.map((name) => `${session}:${name}`).map((id) => [id, (loaded.has(id) || samples[nameOf(id)] ? data(id).comments : []).filter((c) => c.status === "open")] as const).filter(([, c]) => c.length);
    return { resolved, counts: Object.fromEntries(open.map(([id, c]) => [id, c.length])), text: open.map(([id, c]) => `# Repository: /home/me/repos/${nameOf(id)}\n\n${asText(c)}`).join("\n") };
  },
  setViewed: async (id, scope, path, hash) => {
    filesOf(id, scope).find((f) => f.path === path)!.viewed = !!hash;
  },
  listen: () => {},
  addComment: async (id, c, scope, pair = {}) => {
    const [kind, commit = ""] = scope.split(":") as [Comment["scope"], string?];
    const branch = (scope !== "uncommitted" && pair.from) || data(id).status.branch;
    const added = comment({ ...c, scope: kind, branch, commit });
    data(id).comments.push(added);
    return copy(added);
  },
  updateComment: async (id, cid, change) => void Object.assign(data(id).comments.find((c) => c.id === cid)!, change),
  reply: async (id, cid, { id: rid, body }) => {
    const c = data(id).comments.find((x) => x.id === cid)!;
    const old = c.replies ?? [];
    if (body === undefined) c.replies = old.filter((r) => r.id !== rid);
    else if (rid) c.replies = old.map((r) => (r.id === rid ? { ...r, body } : r));
    else Object.assign(c, { status: "open", resolvedBy: undefined, replies: [...old, { id: `r${Date.now()}`, body, createdAt: new Date().toISOString() }] });
  },
  deleteComment: async (id, cid) => {
    data(id).comments = data(id).comments.filter((c) => c.id !== cid);
  },
};
