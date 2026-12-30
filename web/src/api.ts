import type { Theme } from "./theme";

export type BaseScope = "uncommitted" | "branch";
/** What to show. A commit is given by its full hash. */
export type Scope = BaseScope | `commit:${string}`;
export type Side = "old" | "new";

export interface Session {
  id: string;
  name: string;
}

export interface Repo {
  /** Names the repository in one session: "<session>:<repository>". */
  id: string;
  name: string;
  path: string;
  allFiles: boolean;
  ignored: boolean;
  scope: BaseScope;
  /** Folders that the person opened (true) or closed (false) in the tree. */
  folders?: Record<string, boolean>;
}

export type Changes = Record<DiffFile["status"], number>;

export interface RepoStatus {
  branch: string;
  /** Number of files with uncommitted changes. */
  changes: Changes;
  error?: string;
}

export interface Line {
  kind: "add" | "del" | "ctx";
  old?: number;
  new?: number;
  text: string;
}

export interface Hunk {
  header: string;
  lines: Line[];
}

export interface DiffFile {
  path: string;
  oldPath?: string;
  status: "added" | "deleted" | "modified" | "renamed";
  binary?: boolean;
  tooLarge?: boolean;
  /** The diff is large, so the lines are left out. diffFile reads them. This is how many rows they need. */
  later?: number;
  note?: string;
  additions: number;
  deletions: number;
  hash: string;
  hunks: Hunk[];
  viewed: boolean;
}

export interface Comment {
  id: string;
  status: "open" | "resolved";
  resolvedBy?: "ai";
  path: string;
  side: Side;
  startLine: number;
  endLine: number;
  code: string[];
  body: string;
  /** The oldest first. */
  replies?: Reply[];
  createdAt: string;
  /** Missing in old comments. */
  scope?: "uncommitted" | "branch" | "commit";
  branch?: string;
  commit?: string;
  /** Where the code starts in the file, or 0 when it is gone. The diff may not show this line. */
  line: number;
}

export interface Reply {
  id: string;
  body: string;
  createdAt: string;
}
/** Without an ID this is a new reply, and without a body it removes one. */
export type ReplyChange = { id?: string; body: string } | { id: string; body?: undefined };

export interface Diff {
  files: DiffFile[];
  comments: Comment[];
  ignoreSpace: boolean;
  /** Differs from diffState when the diff may have changed since. */
  state: string;
}

/** A missing name means the default. */
export interface Pair {
  into?: string;
  from?: string;
}

export interface Commit {
  id: string;
  subject: string;
  author: string;
  date: string;
  /** All zero for a merge. */
  changes: Changes;
}

export interface BranchState {
  /** "" when the repository has no default branch. */
  into: string;
  from: string;
  /** What is checked out. */
  current: string;
  /** The page that compares the two on GitHub. Missing when one of them was not pushed there. */
  gitHub?: string;
  count: number;
  /** Newest first. Long lists are cut. */
  commits: Commit[];
}

export interface NewComment {
  path: string;
  side: Side;
  startLine: number;
  code: string[];
  /** The lines around the code, the nearest first. They tell equal lines apart. */
  before?: string[];
  after?: string[];
  body: string;
}

export type BranchSort = "recent" | "name";

export interface Settings {
  sidebarWidth: number;
  branchSort: BranchSort;
  /** ID of the last open session, which may be gone. The address of the page wins over it. */
  session: string;
  theme: Theme;
  /** Pixels of the body text. */
  fontSize: number;
  ignoreSpace: boolean;
  diffView: "unified" | "split";
  stickyHeader: boolean;
  markUnseen: boolean;
  showSpaces: boolean;
  fetchOnReload: boolean;
  /** Where the session tabs have the button to remove a session. "menu" is no button. */
  tabAction: "left" | "right" | "menu";
  /** How many commits the list shows without scrolling, 1 to 100. */
  commitRows: number;
  /** What the tree shows in repositories where the person did not choose. */
  allFiles: boolean;
  /** Binary files have Open in Editor too. */
  editBinary: boolean;
}

/** {path}, {file}, {line} and {repo} in the arguments are replaced. */
export interface EditorCommand {
  command: string;
  args: string[];
}

export interface Editor extends EditorCommand {
  /** Why the command cannot run. */
  problem: string;
}

export interface TreeFile {
  path: string;
  /** Missing when the file has no changes. */
  status?: DiffFile["status"];
  viewed?: boolean;
  /** The path of a folder ends with "/". */
  ignored?: boolean;
}

/** Bytes. A side is missing when the file is not there. */
export interface FileSizes {
  old?: number;
  new?: number;
}

export interface FilePart {
  /** Missing when the file has no changes. */
  status?: DiffFile["status"];
  binary?: boolean;
  tooLarge?: boolean;
  note?: string;
  /** Git ignores this file. It is from the working directory, whatever the scope is. */
  ignored?: boolean;
  /** Rows of different versions do not fit together. */
  version: string;
  /** Number of rows in the whole file, with removed lines. */
  total: number;
  /** The first of these rows, counted from 0. */
  start: number;
  lines: Line[];
}

export interface Folder {
  name: string;
  path: string;
  isRepo: boolean;
}

export interface Listing {
  path: string;
  parent: string;
  isRepo: boolean;
  folders: Folder[];
}

export class ApiError extends Error {
  constructor(message: string, readonly status: number) {
    super(message);
  }
}

/** Milliseconds between tries, for a lost connection or a quick restart. */
const RETRY_WAITS = [300, 700];

export class ServerDown extends Error {}

async function unanswered(): Promise<Error> {
  try {
    const res = await fetch("/api/settings");
    if (res.ok) return new Error("The connection was interrupted. Try again.");
    if (res.headers.get("Content-Type")?.includes("json")) return new Error(`The server answered with an error (${res.status}).`);
  } catch {
    return new ServerDown("Start diffgrip in your terminal, then reload this page.");
  }
  // Only Vite answers: "make dev" runs the page and the API separately.
  return new ServerDown("The page is running, but the API is not. Look for a build error in the terminal that runs make dev or make run.");
}

async function call<T>(method: string, path: string, body?: unknown): Promise<T> {
  const init: RequestInit = { method };
  if (method !== "GET") {
    init.headers = { "Content-Type": "application/json" };
    init.body = JSON.stringify(body ?? {});
  }
  // Only a read without an answer is tried again. An error from the server would
  // be the same the next time, and a write may have been done.
  const waits = method === "GET" ? [...RETRY_WAITS] : [];
  let res: Response;
  let data;
  for (;;) {
    try {
      res = await fetch(`/api${path}`, init);
      data = await res.json();
      break;
    } catch {
      const wait = waits.shift();
      if (wait === undefined) throw await unanswered();
      await new Promise((done) => setTimeout(done, wait));
    }
  }
  if (!res.ok) throw new ApiError(data.error ?? `Request failed (${res.status})`, res.status);
  return data as T;
}

const query = (q: Record<string, string | undefined>) =>
  new URLSearchParams(Object.entries(q).filter((e): e is [string, string] => !!e[1])).toString();

const server = {
  sessions: () => call<Session[]>("GET", "/sessions"),
  repos: (session: string) => call<Repo[]>("GET", `/sessions/${session}/repos`),
  status: (repo: string) => call<RepoStatus>("GET", `/repos/${repo}/status`),
  createSession: () => call<{ id: string }>("POST", "/sessions"),
  renameSession: (session: string, name: string) => call<unknown>("PATCH", `/sessions/${session}`, { name }),
  /** An empty before means the end. */
  moveSession: (session: string, before: string) => call<unknown>("POST", `/sessions/${session}/move`, { before }),
  removeSession: (session: string) => call<unknown>("DELETE", `/sessions/${session}`),
  addRepo: (session: string, path: string) => call<{ id: string }>("POST", "/repos", { path, session }),
  removeRepo: (repo: string) => call<unknown>("DELETE", `/repos/${repo}`),
  /** An empty before means the end. */
  moveRepo: (repo: string, before: string) => call<unknown>("POST", `/repos/${repo}/move`, { before }),
  /** A folder with open null follows its contents again. */
  setView: (repo: string, change: { allFiles?: boolean; ignored?: boolean; scope?: BaseScope; folder?: { path: string; open: boolean | null } }) =>
    call<unknown>("PATCH", `/repos/${repo}/view`, change),
  folders: (path: string) => call<Listing>("GET", `/folders?path=${encodeURIComponent(path)}`),
  /** The path is "" after Cancel. */
  pickFolder: () => call<{ path: string }>("POST", "/pick-folder"),
  locate: (name: string, fingerprint: string) => call<{ paths: string[] }>("POST", "/locate", { name, fingerprint }),
  version: () => call<string>("GET", "/version"),
  settings: () => call<Settings>("GET", "/settings"),
  setSettings: (s: Partial<Settings>) => call<unknown>("PUT", "/settings", s),
  editor: () => call<Editor>("GET", "/editor"),
  /** An empty command turns this off. */
  setEditor: (command: string, args: string[]) => call<unknown>("PUT", "/editor", { command, args }),
  openInEditor: (repo: string, path: string, line: number) => call<unknown>("POST", `/repos/${repo}/open`, { path, line }),
  files: (repo: string, scope: Scope, all: boolean, ignored: boolean, pair: Pair = {}) =>
    call<TreeFile[]>("GET", `/repos/${repo}/files?${query({ scope, all: all ? "1" : "", ignored: ignored ? "1" : "", ...pair })}`),
  /** Those of folders end with "/". */
  ignoredFolder: (repo: string, path: string) => call<string[]>("GET", `/repos/${repo}/ignored-folder?${query({ path })}`),
  diff: (repo: string, scope: Scope, pair: Pair = {}) => call<Diff>("GET", `/repos/${repo}/diff?${query({ scope, ...pair })}`),
  diffState: (repo: string, scope: Scope, pair: Pair = {}) => call<string>("GET", `/repos/${repo}/diff-state?${query({ scope, ...pair })}`),
  diffFile: (repo: string, scope: Scope, f: Pick<DiffFile, "path" | "oldPath">, pair: Pair = {}) =>
    call<DiffFile>("GET", `/repos/${repo}/diff-file?${query({ scope, path: f.path, oldPath: f.oldPath, ...pair })}`),
  wholeFile: (repo: string, scope: Scope, f: Pick<DiffFile, "path" | "oldPath">, pair: Pair = {}) =>
    call<DiffFile>("GET", `/repos/${repo}/whole-file?${query({ scope, path: f.path, oldPath: f.oldPath, ...pair })}`),
  /** A renamed file needs its old path too. */
  lines: (repo: string, scope: Scope, path: string, oldPath: string | undefined, start: number, count: number, pair: Pair = {}, line?: number) =>
    call<FilePart>("GET", `/repos/${repo}/lines?${query({ scope, path, oldPath, start: String(start), count: String(count), line: line ? String(line) : undefined, ...pair })}`),
  rawText: async (repo: string, scope: Scope, path: string, pair: Pair = {}) => {
    const res = await fetch(`/api/repos/${repo}/raw?${query({ scope, path, ...pair })}`).catch(async () => {
      throw await unanswered();
    });
    if (!res.ok) throw new ApiError((await res.json().catch(() => ({}))).error ?? `Request failed (${res.status})`, res.status);
    return res.text();
  },
  sizes: (repo: string, scope: Scope, f: Pick<DiffFile, "path" | "oldPath">, pair: Pair = {}) =>
    call<FileSizes>("GET", `/repos/${repo}/sizes?${query({ scope, path: f.path, oldPath: f.oldPath, ...pair })}`),
  /** One side of an image that changed. The hash makes the browser read it again after an edit. */
  imageUrl: (repo: string, scope: Scope, f: DiffFile, side: Side, pair: Pair = {}) =>
    `/api/repos/${repo}/raw?${query({ scope, path: side === "old" ? (f.oldPath ?? f.path) : f.path, side, hash: f.hash, ...pair })}`,
  /** Where the browser gets an image. A new version makes it read the image again. */
  rawUrl: (repo: string, scope: Scope, path: string, pair: Pair = {}, version?: string) => `/api/repos/${repo}/raw?${query({ scope, path, version, ...pair })}`,
  branchState: (repo: string, pair: Pair = {}) => call<BranchState>("GET", `/repos/${repo}/branch-state?${query({ ...pair })}`),
  /** Runs "git fetch". The server refuses unless fetchOnReload is on. */
  fetch: (repo: string) => call<unknown>("POST", `/repos/${repo}/fetch`),
  /** false when it is not sure. */
  merged: (repo: string, pair: Pair = {}) => call<boolean>("GET", `/repos/${repo}/merged?${query({ ...pair })}`),
  branches: (repo: string) => call<string[]>("GET", `/repos/${repo}/branches`),
  commentText: (repo: string, comment: string) => call<{ text: string }>("GET", `/repos/${repo}/comments-text?comment=${comment}`),
  sessionComments: (session: string) => call<{ counts: Record<string, number>; resolved: number; text: string }>("GET", `/sessions/${session}/comments-text`),
  setViewed: (repo: string, scope: Scope, path: string, hash: string) =>
    call<unknown>("PUT", `/repos/${repo}/viewed`, { scope, path, hash }),
  addComment: (repo: string, c: NewComment, scope: Scope, pair: Pair = {}) =>
    call<Comment>("POST", `/repos/${repo}/comments?${query({ scope, ...pair })}`, c),
  updateComment: (repo: string, id: string, change: { body?: string; status?: string }) =>
    call<unknown>("PATCH", `/repos/${repo}/comments/${id}`, change),
  /** changed gets a repository ID, or "sessions" when one was added. back is called when the server answers again. */
  listen(changed: (what: string) => void, back: () => void, signal: AbortSignal) {
    let lost = false;
    let source: EventSource | undefined;
    let retry = 0;
    // Only a visible page listens: browsers allow few connections, and a page
    // reloads anyway when the person returns to it.
    const update = () => {
      clearTimeout(retry);
      source?.close();
      source = undefined;
      if (signal.aborted || document.hidden) return;
      source = new EventSource("/api/events");
      source.onmessage = (e) => changed(e.data);
      source.onopen = () => {
        if (lost) back();
        lost = false;
      };
      source.onerror = () => {
        lost = true;
        if (source?.readyState === EventSource.CLOSED) retry = window.setTimeout(update, 3000);
      };
    };
    document.addEventListener("visibilitychange", update, { signal });
    signal.addEventListener("abort", update);
    update();
  },
  reply: (repo: string, comment: string, { id, body }: ReplyChange) => {
    const path = `/repos/${repo}/comments/${comment}/replies`;
    return body === undefined ? call<unknown>("DELETE", `${path}/${id}`) : id ? call<unknown>("PUT", `${path}/${id}`, { body }) : call<unknown>("POST", path, { body });
  },
  deleteComment: (repo: string, id: string) => call<unknown>("DELETE", `/repos/${repo}/comments/${id}`),
};

export type Api = typeof server;

export const api: Api = import.meta.env.MODE === "mock" ? (await import("./mock")).mock : server;
