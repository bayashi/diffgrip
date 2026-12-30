<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, shallowRef, watch } from "vue";
import { api, ApiError, type BaseScope, type BranchState, type Comment, type Diff, type DiffFile, type NewComment, type Pair, type ReplyChange, type Repo, type Scope, type Session, type Settings, ServerDown } from "./api";
import BranchBar from "./BranchBar.vue";
import CommitList from "./CommitList.vue";
import CopyButton from "./CopyButton.vue";
import CommentThread from "./CommentThread.vue";
import { hasFiles, readDrop, type Dropped } from "./drop";
import { loadEditor, saveEditor } from "./editor";
import ErrorDialog from "./ErrorDialog.vue";
import DraftForm from "./DraftForm.vue";
import { draftKey, draftScopes, draftsIn, dropDrafts, edits, replyKey, setEdit } from "./drafts";
import { errorText } from "./errors";
import LazyFiles from "./LazyFiles.vue";
import { useLazyFiles } from "./lazy";
import FileDiff from "./FileDiff.vue";
import FileView from "./FileView.vue";
import FolderPicker from "./FolderPicker.vue";
import { linesText, parseLines, type LineRange } from "./lines";
import type { FilePlace, ListPlace, SessionPlace, ViewerPlace } from "./places";
import GearIcon from "./GearIcon.vue";
import SessionTabs from "./SessionTabs.vue";
import SettingsDialog from "./SettingsDialog.vue";
import { applySize } from "./text";
import { applyTheme } from "./theme";
import RepoList from "./RepoList.vue";
import { marking, SeenText, spacing } from "./seen";

const sessions = ref<Session[]>();
const session = ref(""); // its ID
const nameOf = (id: string) => sessions.value?.find((s) => s.id === id)?.name ?? "";
const repos = ref<Repo[]>([]);
const reposRead = ref(false); // when this is false, an empty list means nothing yet
const repoId = ref("");
const scope = ref<Scope>("uncommitted");
const diff = shallowRef<Diff>(); // it can have very many lines
const viewing = ref(""); // the path of the file that is open by itself, over the diff
const branchState = ref<BranchState>(); // does not depend on the scope
const mergedPair = ref(""); // the last two branches that were found to be merged
const pairName = (b?: BranchState) => (b?.into ? [repoId.value, b.into, b.from].join("\n") : "none");
const commitsOpen = ref(true);
const pairs = ref<Record<string, Pair>>({}); // repository → branches chosen to compare, in this session
const pairsOf = new Map<string, Record<string, Pair>>(); // the same for all sessions
const tick = ref(0);
const error = ref("");
const scopeOf = (id: string): BaseScope => repos.value.find((r) => r.id === id)?.scope ?? "uncommitted";
const commit = computed(() => (scope.value.startsWith("commit:") ? scope.value.slice(7) : ""));
const listed = computed(() => branchState.value?.commits.find((c) => c.id === commit.value));
const noBranches = ref({ message: "", uncommitted: false });
const uncommittedIn = ref(""); // the repository that had uncommitted changes when its branch had none
const loading = ref(false);
const showResolved = ref(false);
const lastRepo = new Map<string, string>(); // session → repository to return to
const shortId = (id: string) => id.slice(id.indexOf(":") + 1);

const repo = computed(() => repos.value.find((r) => r.id === repoId.value));
const comments = computed(() => (diff.value?.comments ?? []).filter((c) => showResolved.value || c.status === "open" || [c.id, replyKey(c.id), ...(c.replies ?? []).map((r) => r.id)].some((id) => edits[id] !== undefined)));
const resolvedCount = computed(() => (diff.value?.comments ?? []).filter((c) => c.status === "resolved").length);
const paths = computed(() => new Set(diff.value?.files.map((f) => f.path)));
const commentsFor = (path: string) => comments.value.filter((c) => c.path === path);
const orphans = computed(() => comments.value.filter((c) => !paths.value.has(c.path)));
const foreign = (c: Comment) => {
  const b = branchState.value;
  return !!b && !!c.branch && c.branch !== (scope.value === "uncommitted" ? b.current : b.from);
};
const outside = computed(() => orphans.value.filter((c) => !foreign(c)));
const otherBranches = computed(() => orphans.value.filter(foreign));
const adrift = computed(() => (diff.value ? draftsIn(repoId.value, scope.value).filter((d) => !paths.value.has(d.draft.path)) : []));
const waiting = computed(() => draftScopes(repoId.value).filter((s) => s !== scope.value));
const scopeName = (s: Scope) => (s === "uncommitted" ? "Uncommitted" : s === "branch" ? "Branch" : s.slice(7, 14));
const viewedCount = computed(() => diff.value?.files.filter((f) => f.viewed).length ?? 0);

const down = ref(false);
function fail(e: unknown) {
  error.value = errorText(e);
  down.value = e instanceof ServerDown;
}
const problem = ref("");
let problemTimer = 0;
function warn(s: string) {
  problem.value = s;
  clearTimeout(problemTimer);
  problemTimer = window.setTimeout(() => (problem.value = ""), 8000);
}

function remember() {
  const pair = pairs.value[repoId.value] ?? {};
  const parts = repoId.value ? [session.value, shortId(repoId.value), scope.value, pair.into ?? "", pair.from ?? "", viewing.value, viewing.value && chosen.value ? linesText(chosen.value) : ""] : [session.value];
  while (!parts.at(-1) && parts.length > 1) parts.pop();
  history.replaceState(null, "", session.value ? `#${parts.map(encodeURIComponent).join("/")}` : location.pathname);
}

const lazy = useLazyFiles(() => diff.value, (f) => api.diffFile(repoId.value, scope.value, f, pairs.value[repoId.value]));
let diffRequest = 0;
const hasUncommitted = async (id: string) => Object.values((await api.status(id).catch(() => undefined))?.changes ?? {}).some((n) => n > 0);
async function loadDiff() {
  const id = ++diffRequest;
  if (!repoId.value) {
    diff.value = undefined;
    loading.value = false;
    return;
  }
  loading.value = true;
  try {
    const pair = pairs.value[repoId.value];
    const state = api.branchState(repoId.value, pair).catch(() => undefined);
    void state.then(async (b) => {
      if (id !== diffRequest) return;
      branchState.value = b;
      if (!b?.into) return;
      const name = pairName(b);
      const yes = await api.merged(repoId.value, { into: b.into, from: b.from }).catch(() => false);
      if (id !== diffRequest) return;
      if (yes) mergedPair.value = name;
      else if (mergedPair.value === name) mergedPair.value = "";
    });
    const d = await api.diff(repoId.value, scope.value, pair);
    if (id !== diffRequest) return; // a newer request replaced this one
    if (d.ignoreSpace !== diff.value?.ignoreSpace) lazy.reset(); // the lines differ, but not the hashes
    diff.value = d;
    lazy.refresh();
    error.value = "";
    if (scope.value === "branch" && !d.files.length) {
      const of = repoId.value;
      void hasUncommitted(of).then((yes) => id === diffRequest && (uncommittedIn.value = yes ? of : ""));
    }
  } catch (e) {
    if (id !== diffRequest) return;
    if (e instanceof ApiError && e.status === 409) {
      const uncommitted = await hasUncommitted(repoId.value);
      if (id !== diffRequest) return;
      noBranches.value = { message: e.message, uncommitted };
    }
    diff.value = undefined;
    fail(e);
  } finally {
    if (id === diffRequest) loading.value = false;
  }
}

/** The diff that is known to be old. A newly loaded one is another object. */
const stale = shallowRef<Diff>();
const outdated = computed(() => !!diff.value && stale.value === diff.value);
/** Milliseconds between two checks. After a slow one, it waits this many times as long as that took. */
const CHECK_EVERY = 3000, CHECK_REST = 10;
let checkTimer = 0;
async function checkDiff() {
  const start = performance.now();
  const d = diff.value;
  if (d && !outdated.value && !document.hidden && !loading.value && !commit.value) {
    // A problem shows when the person reloads.
    const now = await api.diffState(repoId.value, scope.value, pairs.value[repoId.value]).catch(() => d.state);
    if (now !== d.state) stale.value = d;
  }
  if (!listeners.signal.aborted) checkTimer = window.setTimeout(checkDiff, Math.max(CHECK_EVERY, (performance.now() - start) * CHECK_REST));
}

const chosen = ref<LineRange>();
const viewer = ref<InstanceType<typeof FileView>>();
function view(path: string, lines?: LineRange) {
  viewing.value = path;
  chosen.value = lines;
  remember();
}
function chooseLines(lines?: LineRange) {
  chosen.value = lines;
  remember();
}
function show(id: string, s: Scope) {
  if (viewing.value) view("");
  if (id === repoId.value && s === scope.value) return;
  if (id !== repoId.value) {
    branchState.value = undefined;
    commitsOpen.value = true;
  }
  repoId.value = id;
  scope.value = s;
  diff.value = undefined;
  lazy.reset();
  error.value = "";
  if (id) lastRepo.set(session.value, id);
  remember();
  return loadDiff();
}

// The diff and the file in the address of the page, until their repository is open.
let linkedScope: Scope | undefined;
let linkedPair: Pair | undefined;
let linked = "";
let linkedLines: LineRange | undefined;
async function openSession(id: string, last = lastRepo.get(id)) {
  unseen.value = unseen.value.filter((s) => s !== id);
  if (id !== session.value) {
    if (session.value) {
      leave();
      linkedScope = linkedPair = undefined;
      linked = "";
    }
    session.value = id;
    pairs.value = pairsOf.get(id) ?? {};
    pairsOf.set(id, pairs.value);
    repos.value = [];
    reposRead.value = false;
    repoId.value = "";
    viewing.value = "";
    diff.value = undefined;
    error.value = "";
    diffRequest++;
    loading.value = false;
    const was = left.get(id);
    if (was?.repoId) comeBack(was);
  }
  remember();
  if (!id) return;
  if (id !== settings.value.session) void changeSettings({ session: id });
  try {
    const list = await api.repos(id);
    if (id !== session.value) return;
    repos.value = list;
    reposRead.value = true;
    tick.value++;
  } catch (e) {
    if (id === session.value) fail(e);
    return;
  }
  if (repo.value) return;
  const next = repos.value.find((r) => r.id === last || shortId(r.id) === last);
  if (next && linkedPair) pairs.value[next.id] = linkedPair;
  const path = next ? linked : "";
  const to = (next ?? repos.value[0])?.id ?? "";
  const shown = show(to, (next && linkedScope) || scopeOf(to));
  linkedScope = linkedPair = undefined;
  linked = "";
  if (path) view(path, linkedLines);
  linkedLines = undefined;
  await shown;
}

const left = new Map<string, SessionPlace>(); // sessions that the person went away from
// For the components of the session that comes back. They read it only when they are made.
const kept: { files?: Map<string, FilePlace>; list?: ListPlace; viewer?: ViewerPlace } = {};
const list = ref<InstanceType<typeof RepoList>>();
const scrollers = () => [document.documentElement, tools.value!.closest(".side")!, pane.value!];
function leave() {
  if (!nameOf(session.value)) return void left.delete(session.value); // removed
  left.set(session.value, {
    repos: repos.value,
    repoId: repoId.value,
    scope: scope.value,
    diff: diff.value,
    branchState: branchState.value,
    commitsOpen: commitsOpen.value,
    viewing: viewing.value,
    chosen: chosen.value,
    lazy: lazy.save(),
    files: new Map([...fileViews].map(([path, v]) => [path, v.place()])),
    list: list.value?.place(),
    viewer: viewer.value?.place(),
    scroll: scrollers().map((e) => e.scrollTop),
  });
}
/** Shows the session as it was. What changed meanwhile comes with the usual reload. */
function comeBack(was: SessionPlace) {
  repos.value = was.repos;
  reposRead.value = true;
  repoId.value = was.repoId;
  scope.value = was.scope;
  diff.value = was.diff;
  branchState.value = was.branchState;
  commitsOpen.value = was.commitsOpen;
  viewing.value = was.viewing;
  chosen.value = was.chosen;
  lazy.restore(was.lazy);
  Object.assign(kept, { files: was.files, list: was.list, viewer: was.viewer });
  const id = session.value;
  void nextTick(() => {
    Object.assign(kept, { files: undefined, list: undefined, viewer: undefined });
    if (id === session.value) scrollers().forEach((e, i) => (e.scrollTop = was.scroll[i]!));
  });
  void loadDiff();
}

const unseen = ref<string[]>([]);
async function reloadSessions(want = session.value) {
  try {
    const before = sessions.value;
    sessions.value = await api.sessions();
    if (before) unseen.value = sessions.value.map((s) => s.id).filter((id) => unseen.value.includes(id) || !before.some((s) => s.id === id));
  } catch (e) {
    fail(e);
    return;
  }
  await openSession(nameOf(want) ? want : (sessions.value[0]?.id ?? ""));
}
const refresh = () => Promise.all([reloadSessions(), loadDiff()]);
const fetching = ref(false);
/** For the button only: a reload that nobody asked for must not use the network. */
async function reload() {
  const id = repoId.value;
  void refresh(); // what is here already shows at once
  if (!settings.value.fetchOnReload || !id || fetching.value) return;
  fetching.value = true;
  const ok = await attempt(() => api.fetch(id));
  fetching.value = false;
  if (ok && id === repoId.value) await loadDiff();
}

const complain = (e: unknown) => warn(e instanceof ServerDown ? `diffgrip is not running. ${errorText(e)}` : errorText(e));
async function attempt(fn: () => Promise<unknown>): Promise<boolean> {
  try {
    await fn();
    return true;
  } catch (e) {
    complain(e);
    return false;
  }
}
const edit = (path: string, line: number) => attempt(() => api.openInEditor(repoId.value, path, line));
async function act(fn: () => Promise<unknown>): Promise<boolean> {
  const ok = await attempt(fn);
  if (ok) {
    tick.value++;
    await loadDiff();
  }
  return ok;
}
const submit = (c: NewComment) => act(() => api.addComment(repoId.value, c, scope.value, pairs.value[repoId.value]));
const reply = (id: string, change: ReplyChange) => act(() => api.reply(repoId.value, id, change));
const update = (id: string, change: { body?: string; status?: string }) => act(() => api.updateComment(repoId.value, id, change));
const remove = async (id: string) => {
  const replies = diff.value?.comments.find((c) => c.id === id)?.replies ?? [];
  if (await act(() => api.deleteComment(repoId.value, id))) for (const key of [id, replyKey(id), ...replies.map((r) => r.id)]) setEdit(key);
};
const setViewed = (f: DiffFile, on: boolean) => act(() => api.setViewed(repoId.value, scope.value, f.path, on ? f.hash : ""));

const createSession = () => attempt(async () => reloadSessions((await api.createSession()).id));
const renameSession = async (id: string, to: string) => (await attempt(() => api.renameSession(id, to))) && reloadSessions();
const moveSession = async (id: string, before: string) => {
  const rest = sessions.value!.filter((s) => s.id !== id);
  rest.splice(before ? rest.findIndex((s) => s.id === before) : rest.length, 0, sessions.value!.find((s) => s.id === id)!);
  sessions.value = rest;
  if (!(await attempt(() => api.moveSession(id, before)))) await reloadSessions();
};
const removeSession = async (id: string) => {
  if (!(await attempt(() => api.removeSession(id)))) return;
  dropDrafts(id);
  pairsOf.delete(id);
  lastRepo.delete(id);
  await reloadSessions();
  left.delete(id);
};
const setTree = async (id: string, change: { allFiles?: boolean; ignored?: boolean }) => {
  const r = repos.value.find((x) => x.id === id)!;
  const { allFiles, ignored } = r;
  Object.assign(r, change);
  if (await attempt(() => api.setView(id, change))) await openSession(session.value);
  else Object.assign(r, { allFiles, ignored }); // the open menu shows what is saved
};
function foldFolder(id: string, path: string, open: boolean | null) {
  const r = repos.value.find((x) => x.id === id)!;
  const { [path]: _, ...rest } = r.folders ?? {};
  r.folders = open === null ? rest : { ...rest, [path]: open };
  void attempt(() => api.setView(id, { folder: { path, open } }));
}
const moveRepo = async (id: string, before: string) => {
  const list = [...repos.value];
  const [moved] = list.splice(list.findIndex((r) => r.id === id), 1);
  list.splice(before ? list.findIndex((r) => r.id === before) : list.length, 0, moved!);
  repos.value = list;
  reposRead.value = true;
  if (!(await attempt(() => api.moveRepo(id, before)))) await openSession(session.value);
};
const removeRepo = async (id: string) => (await attempt(() => api.removeRepo(id))) && openSession(session.value);

const commentText = async (comment: string) => (await api.commentText(repoId.value, comment)).text;
// Open comments of the whole session, not only of the repository on the page.
const openCounts = ref<Record<string, number>>({}); // by repository ID
const resolvedInSession = ref(0);
const openCount = computed(() => Object.values(openCounts.value).reduce((n, c) => n + c, 0));
async function countOpen() {
  const name = session.value;
  const found = name ? await api.sessionComments(name).catch(() => undefined) : undefined;
  if (name !== session.value) return;
  openCounts.value = found?.counts ?? {};
  resolvedInSession.value = found?.resolved ?? 0;
}
watch(session, () => {
  openCounts.value = {};
  resolvedInSession.value = 0;
});
watch([session, tick], countOpen);

const picker = ref<{ session: string; choices: string[]; note: string }>();
const choosing = ref(false);
const looking = ref(false);
const fresh = ref<string[]>([]);
let freshTimer = 0;
function lightUp(ids: string[]) {
  fresh.value = ids;
  clearTimeout(freshTimer);
  freshTimer = window.setTimeout(() => (fresh.value = []), 2500);
}
let picked: string[] = []; // lights up when the picker no longer covers the list
async function addPicked(id: string) {
  picked.push(id);
  await reloadSessions();
}
function closePicker() {
  picker.value = undefined;
  if (picked.length) lightUp(picked);
  picked = [];
}
const failures = ref<{ what: string; why: string }[]>([]);
async function choose() {
  if (choosing.value) return;
  const to = session.value;
  choosing.value = true;
  try {
    const { path } = await api.pickFolder();
    if (!path) return;
    let id = "";
    try {
      ({ id } = await api.addRepo(to, path));
    } catch (e) {
      failures.value = [{ what: path, why: errorText(e) }];
      return;
    }
    await reloadSessions(to);
    lightUp([id]);
  } catch (e) {
    if (e instanceof ApiError && e.status === 409) warn("The folder window is already open");
    else picker.value = { session: to, choices: [], note: e instanceof ApiError && e.status === 501 ? "" : `The folder window did not open: ${errorText(e)}` };
  } finally {
    choosing.value = false;
  }
}

const target = ref<string>();
const tabAt = (e: DragEvent) => (e.target as Element).closest?.<HTMLElement>("[data-session]")?.dataset.session;

function dragover(e: DragEvent) {
  if (!hasFiles(e)) return;
  e.preventDefault(); // otherwise the browser would open the folder
  target.value = picker.value ? undefined : (tabAt(e) ?? session.value);
  e.dataTransfer!.dropEffect = target.value ? "copy" : "none";
}
function dragleave(e: DragEvent) {
  if (!e.relatedTarget) target.value = undefined;
}
async function drop(e: DragEvent) {
  if (!hasFiles(e)) return;
  e.preventDefault();
  const to = target.value;
  target.value = undefined;
  if (!to) return;
  const folders = await readDrop(e);
  if (!folders.length) {
    warn("Drop a repository folder, not a file.");
    return;
  }
  await addDropped(folders, to);
}
async function addDropped(folders: Dropped[], to: string) {
  const choices: string[] = [];
  const lost: string[] = [];
  const failed: string[] = [];
  const added: string[] = [];
  looking.value = true;
  for (const f of folders) {
    if (!f.fingerprint) {
      failed.push(`${f.name} is not a Git repository.`);
      continue;
    }
    try {
      const { paths: found } = await api.locate(f.name, f.fingerprint);
      if (found.length === 1) {
        added.push((await api.addRepo(to, found[0]!)).id);
      } else if (found.length) choices.push(...found);
      else lost.push(f.name);
    } catch (e) {
      failed.push(`Could not add ${f.name}: ${errorText(e)}`);
    }
  }
  looking.value = false;
  if (added.length) {
    await reloadSessions(to);
    lightUp(added);
  }
  if (failed.length) warn(failed.join("\n"));
  if (choices.length || lost.length) {
    const note = lost.length ? `Could not find where ${lost.join(", ")} is. Choose it here.` : "More than one folder matches. Choose the right one.";
    await openSession(to); // the picker marks what this session already has
    picker.value = { session: to, choices, note };
  }
}

const fileViews = new Map<string, InstanceType<typeof FileDiff>>();
function keep(path: string, view: unknown) {
  if (view) fileViews.set(path, view as InstanceType<typeof FileDiff>);
  else fileViews.delete(path);
}
function viewFile(id: string, path: string) {
  if (id !== repoId.value) void show(id, scopeOf(id));
  view(path);
}
async function openFile(id: string, path: string) {
  if (viewing.value) view("");
  if (id !== repoId.value) await show(id, scopeOf(id));
  else if (!paths.value.has(path)) await loadDiff(); // the tree can be newer
  await lazy.see(path);
  await nextTick();
  fileViews.get(path)?.reveal();
}

const settings = ref<Settings>({ sidebarWidth: 350, branchSort: "recent", session: "", theme: "system", fontSize: 14, ignoreSpace: false, diffView: "unified", stickyHeader: true, markUnseen: true, showSpaces: false, allFiles: false, editBinary: false, tabAction: "left", commitRows: 5, fetchOnReload: false });
const pane = ref<HTMLElement>();
const paneWidth = ref(0);
const roomy = computed(() => paneWidth.value >= 800);
const tools = ref<HTMLElement>();
const toolsHeight = ref(0); // the buttons wrap in a narrow sidebar
const paneResizes = new ResizeObserver(() => {
  paneWidth.value = pane.value?.clientWidth ?? 0;
  toolsHeight.value = tools.value?.offsetHeight ?? 0;
});
onMounted(() => {
  paneResizes.observe(pane.value!);
  paneResizes.observe(tools.value!);
});
onBeforeUnmount(() => paneResizes.disconnect());
const settingsOpen = ref(false);
watch(() => nameOf(session.value), (name) => (document.title = name || "diffgrip"));
watch(() => settings.value.theme, applyTheme);
watch(() => settings.value.fontSize, applySize);
watch(() => settings.value.markUnseen, (on) => (marking.value = on));
watch(() => settings.value.showSpaces, (on) => (spacing.value = on));
const changeSettings = async (change: Partial<Settings>) => {
  settings.value = { ...settings.value, ...change };
  const ok = await attempt(() => api.setSettings(change));
  if (ok && change.ignoreSpace !== undefined) void loadDiff();
  if (ok && change.allFiles !== undefined) void openSession(session.value);
  return ok;
};
function chooseScope(s: BaseScope) {
  const id = repoId.value;
  const path = viewing.value;
  if (path && s === scope.value) return;
  void show(id, s);
  if (path) view(path);
  if (repo.value && repo.value.scope !== s) {
    repo.value.scope = s;
    void attempt(() => api.setView(id, { scope: s }));
  }
}
/** What is checked out stays the default, so it is not kept. */
async function compare(pair: Pair) {
  const id = repoId.value;
  pairs.value[id] = { into: pair.into || undefined, from: pair.from === branchState.value?.current ? undefined : pair.from };
  tick.value++;
  if (scope.value === "branch") {
    remember();
    await loadDiff();
  } else chooseScope("branch");
}
function toggleCommits() {
  commitsOpen.value = !!viewing.value || !commitsOpen.value;
  if (!viewing.value) return;
  view("");
  document.querySelector("main")!.scrollTop = 0;
}
const clampWidth = (n: number) => Math.round(Math.min(800, Math.max(200, n)));
function resize(e: PointerEvent) {
  const bar = e.currentTarget as HTMLElement;
  bar.setPointerCapture(e.pointerId);
  const move = (m: PointerEvent) => (settings.value.sidebarWidth = clampWidth(m.clientX));
  bar.addEventListener("pointermove", move);
  bar.addEventListener("lostpointercapture", () => {
    bar.removeEventListener("pointermove", move);
    void changeSettings({ sidebarWidth: settings.value.sidebarWidth });
  }, { once: true });
}
const nudge = (by: number) => changeSettings({ sidebarWidth: clampWidth(settings.value.sidebarWidth + by) });

const listeners = new AbortController();
onMounted(async () => {
  const on = { signal: listeners.signal };
  window.addEventListener("dragover", dragover, on);
  window.addEventListener("dragleave", dragleave, on);
  window.addEventListener("drop", drop, on);
  api.listen((id) => {
    if (id === "sessions") return void reloadSessions();
    if (id !== repoId.value) return void countOpen();
    tick.value++; // counts too
    void loadDiff();
  }, refresh, listeners.signal);
  checkTimer = window.setTimeout(checkDiff, CHECK_EVERY);
  void attempt(loadEditor);
  if (await attempt(async () => (settings.value = await api.settings()))) {
    applyTheme(settings.value.theme);
    applySize(settings.value.fontSize);
  }
  let parts: string[] = [];
  try {
    parts = location.hash.slice(1).split("/").map(decodeURIComponent);
  } catch {
    // a broken link opens the first session
  }
  const [name = "", id = "", s, into, from, path = "", lines = ""] = parts;
  linked = path;
  linkedLines = parseLines(lines);
  if (id && (into || from)) linkedPair = { into: into || undefined, from: from || undefined };
  if (s === "branch" || s === "uncommitted" || s?.startsWith("commit:")) linkedScope = s as Scope;
  if (id) lastRepo.set(name, id);
  await reloadSessions(name || settings.value.session);
  window.addEventListener("focus", refresh, on); // not before, because browsers also send this when the page opens
});
window.addEventListener("hashchange", (e) => {
  const cut = (url: string) => new URL(url).hash.split("/").slice(0, 6).join("/");
  const lines = parseLines(location.hash.split("/")[6] ?? "");
  if (lines && viewer.value && cut(e.newURL) === cut(e.oldURL)) void viewer.value.jump(lines);
  else location.reload();
}, { signal: listeners.signal });
onBeforeUnmount(() => {
  listeners.abort();
  clearTimeout(checkTimer);
});
</script>

<template>
  <div class="layout" :style="{ '--side': `${settings.sidebarWidth}px` }">
    <button class="reload" :class="{ outdated, loading }" aria-label="Reload" :title="fetching ? 'Fetching…' : outdated ? 'Reload to see new changes' : 'Reload'" :disabled="fetching" @click="reload">
      <svg viewBox="0 0 24 24" width="16.2" height="16.2" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
        <path d="M19.76 13.94A8 8 0 1 1 17.66 6.34L20 8.7" /><path d="M20 3.7v5h-5" />
      </svg>
    </button>
    <button class="gear" aria-label="Settings" title="Settings" @click="settingsOpen = true">
      <GearIcon />
    </button>
    <SessionTabs
      :sessions="sessions ?? []" :unseen="unseen" :current="session" :target="target" :open-count="openCount" :resolved-count="resolvedInSession" :action="settings.tabAction"
      @select="openSession" @create="createSession" @rename="renameSession" @move="moveSession" @remove="removeSession"
    />

    <nav class="side" :class="{ sticky: settings.stickyHeader }" :style="{ '--tools': `${toolsHeight}px` }" aria-label="Repositories">
      <div ref="tools" class="tools">
        <button v-if="session" class="add-repo" :disabled="choosing || looking" @click="choose">{{ choosing ? "Choosing a folder…" : looking ? "Looking for the folder…" : "+Repo" }}</button>
        <CopyButton v-if="session" class="primary" :disabled="!openCount" icon :label="`Comments (${openCount})`" title="Copy the open comments of all repositories in this session" :text="async () => (await api.sessionComments(session)).text" />
      </div>
      <RepoList
        v-if="session" ref="list" :key="session" :was="kept.list" :repos="repos" :current="repoId"
        :scope="scope" :scope-of="scopeOf" :pairs="pairs" :fresh="fresh" :tick="tick" :comments="openCounts"
        @select="show($event, $event === repoId ? scope : scopeOf($event))" @open="openFile" @view="viewFile" @tree="setTree" @fold="foldFolder" @move="moveRepo" @remove="removeRepo"
      />
      <p v-if="session && reposRead && !repos.length" class="drop-here">Drop Repo Here</p>
    </nav>

    <div
      class="resizer" role="separator" aria-orientation="vertical" aria-label="Sidebar width" tabindex="0"
      :aria-valuenow="settings.sidebarWidth" aria-valuemin="200" aria-valuemax="800"
      @pointerdown.prevent="resize" @dblclick="changeSettings({ sidebarWidth: 350 })"
      @keydown.left="nudge(-20)" @keydown.right="nudge(20)"
    />

    <header v-if="repo" class="head">
      <strong class="head-name" :title="repo.path">{{ repo.name }}</strong>
      <div class="scopes" role="group" aria-label="Diff scope">
        <button :aria-pressed="scope === 'uncommitted'" title="Changes that are not committed yet" @click="chooseScope('uncommitted')">Uncommitted</button>
        <button :aria-pressed="scope === 'branch' || !!listed" title="Changes committed on this branch" @click="chooseScope('branch')">Branch</button>
        <button v-if="commit" aria-pressed="true" class="hash">{{ commit.slice(0, 7) }}</button>
      </div>
      <BranchBar v-if="branchState" :key="repoId" :repo="repoId" :state="branchState" :merged="mergedPair === pairName(branchState)" :sort="settings.branchSort" :open="commitsOpen && !viewing" @toggle="toggleCommits" @compare="compare" @sort="changeSettings({ branchSort: $event })" />
      <span class="space" />
      <span v-if="diff?.files.length" class="progress" :style="{ '--seen': `${(viewedCount / diff.files.length) * 100}%` }" title="Files you marked as Viewed">Viewed <b>{{ viewedCount }}</b> of {{ diff.files.length }} {{ diff.files.length === 1 ? "file" : "files" }}</span>
      <label v-if="resolvedCount && !viewing"><input v-model="showResolved" type="checkbox" /> Show {{ resolvedCount }} resolved</label>
    </header>
    <FileView
      v-if="viewing && diff" ref="viewer" :key="`${repoId}:${scope}:${viewing}`" :repo="repoId" :scope="scope" :at="scope === 'branch' ? branchState?.from : scope === 'uncommitted' ? '' : scopeName(scope)" :pair="pairs[repoId]"
      :path="viewing" :old-path="diff.files.find((f) => f.path === viewing)?.oldPath" :stamp="diff" :chosen="chosen" :edit-binary="settings.editBinary" :was="kept.viewer" @close="view('')" @open="view" @choose="chooseLines" @edit="edit(viewing, $event)"
    />
    <main ref="pane" :class="{ sticky: settings.stickyHeader }" :inert="!!viewing && !!diff">
      <div v-if="sessions && !sessions.length" class="empty">
        <h2>No sessions yet</h2>
        <p>A session is a group of repositories. Open the ⋮ menu above and choose +Session to start.</p>
      </div>
      <div v-else-if="session && reposRead && !repos.length && !error" class="empty">
        <h2>No repositories in {{ nameOf(session) }}</h2>
        <p>Drop a repository folder on this page, or choose +Repo on the left.</p>
      </div>
      <template v-if="repo">
        <CommitList v-if="branchState?.count && commitsOpen" :key="repoId" :state="branchState" :rows="settings.commitRows" :commit="commit" @commit="show(repoId, `commit:${$event}`)" />
        <p v-if="!diff && loading" class="empty">Loading…</p>
        <p v-if="diff && !diff.files.length" class="empty">
          {{ scope === "uncommitted" ? "No uncommitted changes." : "No changes here." }}
          <button v-if="scope === 'uncommitted' && branchState?.count" class="switch" @click="chooseScope('branch')">Show branch changes</button>
          <button v-else-if="scope === 'branch' && uncommittedIn === repoId" class="switch" @click="chooseScope('uncommitted')">Show uncommitted changes</button>
        </p>
        <p v-if="waiting.length" class="waiting">
          You have unsaved comments in
          <button v-for="w in waiting" :key="w" @click="w === 'uncommitted' || w === 'branch' ? chooseScope(w) : show(repoId, w)">{{ scopeName(w) }}</button>
        </p>
        <section v-if="adrift.length" class="file elsewhere">
          <p>Your unsaved comments are on files that are no longer in this diff. You can still finish and add them.</p>
          <div v-for="d in adrift" :key="d.key">
            <strong class="path"><SeenText :text="d.draft.path" /></strong>
            <DraftForm :id="d.key" :submit="submit" show-code />
          </div>
        </section>
        <section v-if="outside.length" class="file elsewhere">
          <p>These comments are on files outside this diff.</p>
          <div v-for="c in outside" :key="c.id">
            <strong class="path"><SeenText :text="c.path" /></strong>
            <CommentThread :comment="c" :to-text="commentText" :reply="reply" show-code @update="update" @remove="remove" @edit="edit(c.path, $event)" />
          </div>
        </section>
        <details v-if="otherBranches.length" :key="`other:${repoId}`" class="file elsewhere" :open="otherBranches.some((c) => edits[c.id] !== undefined)">
          <summary>{{ otherBranches.length }} {{ otherBranches.length === 1 ? "comment" : "comments" }} from other branches</summary>
          <div v-for="c in otherBranches" :key="c.id">
            <strong class="path"><SeenText :text="c.path" /></strong>
            <CommentThread :comment="c" :to-text="commentText" :reply="reply" show-code @update="update" @remove="remove" @edit="edit(c.path, $event)" />
          </div>
        </details>
        <LazyFiles v-if="diff" v-slot="{ file }" :files="diff.files" :lazy="lazy" :diff="`${repoId}:${scope}:${diff.ignoreSpace}`">
          <FileDiff
            :ref="(v) => keep(file.path, v)" :was="kept.files?.get(file.path)"
            :file="file" :split="settings.diffView === 'split' && roomy" :ignore-space="diff!.ignoreSpace" :edit-binary="settings.editBinary" :comments="commentsFor(file.path)" :draft-id="draftKey(repoId, scope, file.path)" :submit="submit" :to-text="commentText" :reply="reply"
            :read-whole="() => api.wholeFile(repoId, scope, file, pairs[repoId])" :sizes="() => api.sizes(repoId, scope, file, pairs[repoId])" :image-url="(side) => api.imageUrl(repoId, scope, file, side, pairs[repoId])" @problem="complain"
            @view="view(file.path)" @edit="edit(file.path, $event)" @viewed="setViewed(file, $event)" @update="update" @remove="remove"
          />
        </LazyFiles>
      </template>
      <div v-if="error && error === noBranches.message" class="empty no-branches">
        <p>{{ error }}</p>
        <button v-if="noBranches.uncommitted" @click="chooseScope('uncommitted')">Show uncommitted changes</button>
      </div>
      <div v-else-if="error" class="error" role="alert">
        <strong>{{ down ? "diffgrip is not running" : "Could not load this" }}</strong>
        <p>{{ error }}</p>
      </div>
    </main>

    <FolderPicker
      v-if="picker" :session="picker.session" :name="nameOf(picker.session)" :choices="picker.choices" :note="picker.note" :added="repos.map((r) => r.path)"
      @added="addPicked" @close="closePicker"
    />
    <SettingsDialog v-if="settingsOpen" :settings="settings" :roomy="roomy" @change="changeSettings" @editor="(command, args) => attempt(() => saveEditor(command, args))" @close="settingsOpen = false" />
    <ErrorDialog
      v-if="failures.length" :title="failures.length === 1 ? 'Could not add repository' : `Could not add ${failures.length} repositories`"
      :items="failures" @close="failures = []"
    />
    <div class="problem" role="alert">
      <template v-if="problem">
        <svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
          <circle cx="12" cy="12" r="9" /><path d="M12 7v6M12 16.5v.1" />
        </svg>
        <span>{{ problem }}</span>
      </template>
    </div>
  </div>
</template>
