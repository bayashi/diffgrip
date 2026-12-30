<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, toRaw, watch, type Directive } from "vue";
import { api, type Pair, type Repo, type RepoStatus, type Scope, type TreeFile } from "./api";
import { vCloseMenu } from "./directives";
import { errorText } from "./errors";
import FileTree from "./FileTree.vue";
import ChangeCounts from "./ChangeCounts.vue";
import CopyButton from "./CopyButton.vue";
import MenuIcon from "./MenuIcon.vue";
import type { ListPlace } from "./places";
import { counts, matching } from "./tree";

const props = defineProps<{
  repos: Repo[];
  current: string;
  scope: Scope;
  /** What repositories other than the current one show. */
  scopeOf: (id: string) => Scope;
  pairs: Record<string, Pair>;
  fresh: string[];
  /** Changes when the list should read Git again. */
  tick: number;
  /** Number of open comments by repository ID. */
  comments: Record<string, number>;
  /** How it was before the person went to another session. Counts only at the start. */
  was?: ListPlace;
}>();
const emit = defineEmits<{
  select: [id: string];
  open: [id: string, path: string];
  view: [id: string, path: string];
  tree: [id: string, change: { allFiles?: boolean; ignored?: boolean }];
  fold: [id: string, path: string, open: boolean | null];
  move: [id: string, before: string];
  remove: [id: string];
}>();

const statuses = ref<Record<string, RepoStatus>>({ ...props.was?.statuses });
const visible = new Set<string>();
let queue: string[] = [];
const oldTrees = new Set<string>(); // open trees to read again when they are on the screen
let running = 0;
let round = 0;

function request(id: string) {
  if (!queue.includes(id)) queue.push(id);
  work();
}
function free() {
  running--;
  work();
}
function work() {
  while (running < 4 && queue.length) {
    const id = queue.shift()!;
    if (!visible.has(id)) continue; // scrolled away while waiting
    if (oldTrees.delete(id)) {
      queue.push(id); // for its status
      running++;
      void loadTree(id).finally(free);
      continue;
    }
    running++;
    const started = round;
    void api
      .status(id)
      .catch((e): RepoStatus => ({ branch: "", changes: { modified: 0, added: 0, deleted: 0, renamed: 0 }, error: errorText(e) }))
      .then((s) => {
        if (started === round && visible.has(id)) statuses.value[id] = s;
      })
      .finally(free);
  }
}

const list = ref<HTMLElement>();
const rowIds = new WeakMap<Element, string>();
const waiting: Element[] = []; // rows mounted before the observer exists
let observer: IntersectionObserver | undefined;
const vRow: Directive<HTMLElement, string> = {
  mounted(el, { value }) {
    rowIds.set(el, value);
    if (observer) observer.observe(el);
    else waiting.push(el);
  },
  beforeUnmount(el, { value }) {
    observer?.unobserve(el);
    visible.delete(value);
    delete statuses.value[value];
  },
};
onMounted(() => {
  observer = new IntersectionObserver(
    (entries) => {
      for (const e of entries) {
        const id = rowIds.get(e.target)!;
        if (e.isIntersecting) {
          visible.add(id);
          request(id);
        } else if (visible.delete(id)) delete statuses.value[id];
      }
    },
    { root: list.value!.closest(".side"), rootMargin: "200px" },
  );
  for (const el of waiting.splice(0)) observer.observe(el);
});
onBeforeUnmount(() => observer?.disconnect());

const expanded = ref(new Set(props.was?.expanded));
const ticks = ref<Record<string, number>>({ ...props.was?.ticks }); // when each tree was read
const trees = ref<Record<string, TreeFile[] | string>>({ ...props.was?.trees }); // a string is an error
async function loadTree(id: string) {
  const started = round;
  oldTrees.delete(id);
  const tick = props.tick;
  let result: TreeFile[] | string;
  const repo = props.repos.find((r) => r.id === id);
  try {
    result = await api.files(id, id === props.current ? props.scope : props.scopeOf(id), !!repo?.allFiles, !!repo?.ignored, props.pairs[id]);
  } catch (e) {
    result = errorText(e);
  }
  if (started !== round || !expanded.value.has(id)) return;
  trees.value[id] = result;
  ticks.value[id] = tick;
}
const filters = ref<Record<string, string>>({ ...props.was?.filters }); // repositories whose filter box is open
const filterOf = (id: string) => filters.value[id]?.trim() ?? "";
const FOUND = 500; // files of a repository to draw at once
const found = computed(() => {
  const map: Record<string, { files: TreeFile[]; total: number }> = {};
  for (const id of Object.keys(filters.value)) {
    const tree = trees.value[id];
    if (!filterOf(id) || !tree || typeof tree === "string") continue;
    const files = matching(toRaw(tree), filterOf(id)); // a tree is only replaced as a whole, and watching each file is slow
    map[id] = { files: files.slice(0, FOUND), total: files.length };
  }
  return map;
});
// Folders that the person opened or closed among the found files. The usual tree does not change with them.
const foundFolders = ref<Record<string, Record<string, boolean>>>({});
function setFilter(id: string, text?: string) {
  if (text === undefined) delete filters.value[id];
  else filters.value[id] = text;
  delete foundFolders.value[id];
}
async function toggleFilter(id: string, e: Event) {
  const head = (e.currentTarget as Element).closest(".repo-head")!;
  setFilter(id, id in filters.value ? undefined : "");
  await nextTick();
  head.querySelector<HTMLElement>(".filter")?.focus({ preventScroll: true });
}
function foldFolder(id: string, path: string, open: boolean | null) {
  if (!filterOf(id)) return emit("fold", id, path, open);
  const folders = (foundFolders.value[id] ??= {});
  if (open === null) delete folders[path];
  else folders[path] = open;
}
function fold(id: string, open: boolean) {
  if (!open) {
    expanded.value.delete(id);
    oldTrees.delete(id);
    setFilter(id);
    delete trees.value[id];
    delete ticks.value[id];
  } else if (!expanded.value.has(id)) {
    expanded.value.add(id);
    void loadTree(id);
  }
}
watch([() => props.tick, () => props.scope], () => {
  round++;
  queue = [];
  const ids = new Set(props.repos.map((r) => r.id));
  for (const id of expanded.value) {
    if (ids.has(id)) oldTrees.add(id);
    else fold(id, false);
  }
  for (const id of visible) request(id);
});
let clicked = ""; // a click on a name only chooses the repository, and leaves its tree as it is
watch(() => props.current, (id) => {
  if (id && id !== clicked) fold(id, true);
  clicked = "";
}, { immediate: !props.was });
defineExpose({ place: (): ListPlace => ({ expanded: expanded.value, filters: filters.value, trees: trees.value, ticks: ticks.value, statuses: { ...statuses.value } }) });

function click(id: string, e: MouseEvent) {
  if (dragged) return;
  if (id !== props.current) {
    clicked = id;
    emit("select", id);
    return;
  }
  const open = !expanded.value.has(id);
  if (!open) toStart(e.currentTarget as Element);
  fold(id, open);
  if (open) emit("select", id);
}

/** Closing a tree under its sticky header would otherwise leave the list somewhere in the rows below. */
function toStart(name: Element) {
  const head = name.closest(".repo-head")!;
  head.closest(".side")!.scrollTop -= head.getBoundingClientRect().top - head.parentElement!.getBoundingClientRect().top;
}

watch(() => props.fresh, (ids) => {
  const id = ids.at(-1);
  if (id) list.value?.querySelector(`[data-repo="${CSS.escape(id)}"]`)?.scrollIntoView({ block: "nearest" });
}, { flush: "post" });

const menu = ref("");
const agreed = ref(false); // to remove the repository whose menu is open
watch(menu, () => (agreed.value = false));

// Drag a repository to reorder. The row stays where it is, because it can be
// long when its tree is open; its name follows the pointer.
const held = ref<{ id: string; name: string; x: number; y: number }>();
const spot = ref<{ id: string; after: boolean }>();
let dragged = false; // the click after a drag must not fold the row
let stop: AbortController | undefined;
let frame = 0;

function hold(r: Repo, e: PointerEvent) {
  if (e.button || e.pointerType === "touch") return;
  stop?.abort();
  stop = new AbortController();
  const on = { signal: stop.signal };
  const start = { x: e.clientX, y: e.clientY };
  const move = (m: PointerEvent) => {
    if (!held.value) {
      if (Math.hypot(m.clientX - start.x, m.clientY - start.y) < 6) return;
      dragged = true;
      menu.value = "";
      getSelection()?.removeAllRanges();
      frame = requestAnimationFrame(scroll);
    }
    held.value = { id: r.id, name: r.name, x: m.clientX, y: m.clientY };
    find();
  };
  window.addEventListener("pointermove", move, on);
  window.addEventListener("pointerup", () => drop(true), on);
  window.addEventListener("pointercancel", () => drop(false), on);
  window.addEventListener("keydown", (k) => k.key === "Escape" && drop(false), on);
}
function find() {
  const { id, x } = held.value!;
  const pane = list.value!.closest(".side")!.getBoundingClientRect();
  const y = Math.min(held.value!.y, pane.bottom - 1); // the pointer can leave the window at the bottom
  if (y < pane.top || x > pane.right + 60) {
    spot.value = undefined;
    return;
  }
  const box = list.value!.getBoundingClientRect();
  const last = props.repos.at(-1)!.id;
  if (y >= box.bottom) spot.value = { id: last, after: true };
  else {
    const row = document.elementFromPoint(box.left + 20, y)?.closest<HTMLElement>("[data-repo]");
    if (!row) return; // between two rows
    const r = row.getBoundingClientRect();
    spot.value = { id: row.dataset.repo!, after: y > (r.top + r.bottom) / 2 };
  }
  if (spot.value.id === id) spot.value = undefined; // stays where it is
}
function scroll() {
  if (!held.value) return;
  const side = list.value!.closest(".side")!;
  const pane = side.getBoundingClientRect();
  const { y } = held.value;
  const up = pane.top + 80 - y; // the buttons cover the first rows
  const down = y - (pane.bottom - 50);
  const by = up > 0 && y >= pane.top ? -up : down > 0 ? down : 0;
  if (by) {
    side.scrollTop += Math.max(-20, Math.min(20, by / 3));
    find();
  }
  frame = requestAnimationFrame(scroll);
}
function drop(save: boolean) {
  stop?.abort();
  cancelAnimationFrame(frame);
  setTimeout(() => (dragged = false)); // after the click
  const id = held.value?.id;
  const at = spot.value;
  held.value = spot.value = undefined;
  if (!save || !id || !at) return;
  const ids = props.repos.map((r) => r.id);
  const rest = ids.filter((r) => r !== id);
  const before = rest[rest.indexOf(at.id) + (at.after ? 1 : 0)] ?? "";
  if (before !== (ids[ids.indexOf(id) + 1] ?? "")) emit("move", id, before);
}
onBeforeUnmount(() => {
  stop?.abort();
  cancelAnimationFrame(frame);
});

const notable = (id: string) => {
  const s = statuses.value[id];
  return !!s && (!!s.error || counts(s.changes).length > 0);
};
const hint = (id: string) => {
  const s = statuses.value[id];
  return s && (s.error || [counts(s.changes).map((c) => c.text).join(", "), s.branch].filter(Boolean).join("\n"));
};
const openText = (n: number) => `${n} open ${n === 1 ? "comment" : "comments"}`;
</script>

<template>
  <ul ref="list" class="repos" :class="{ sorting: held }">
    <li v-for="r in repos" :key="r.id" v-row="r.id" :data-repo="r.id" :class="{ held: held?.id === r.id, before: spot?.id === r.id && !spot.after, after: spot?.id === r.id && spot.after, fresh: fresh.includes(r.id), open: r.id === current, lazy: r.id !== current && menu !== r.id && !expanded.has(r.id) }">
      <div class="repo-head" :class="{ expanded: expanded.has(r.id) }">
        <div class="repo" @pointerdown="hold(r, $event)">
          <button class="repo-name" :aria-expanded="expanded.has(r.id)" :aria-current="r.id === current" :title="`${r.name}\n${r.path}`" @click="click(r.id, $event)">
            <span class="mark fold-mark" aria-hidden="true">{{ expanded.has(r.id) ? "▾" : "▸" }}</span>{{ r.name }}
          </button>
          <div class="repo-info" :title="hint(r.id)">
            <template v-if="!statuses[r.id]">…</template>
            <template v-else-if="statuses[r.id]!.error">Could not read</template>
            <template v-else>
              <ChangeCounts :changes="statuses[r.id]!.changes" />
              <!-- Git does not allow a space in a branch name, so "(no commits)" is not one. -->
              <span :class="{ ref: !statuses[r.id]!.branch.includes(' ') }">{{ statuses[r.id]!.branch }}</span>
            </template>
            <span v-if="comments[r.id]" class="open-comments" role="img" :title="openText(comments[r.id]!)" :aria-label="openText(comments[r.id]!)">
              <svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linejoin="round" aria-hidden="true"><path d="M4 4h16v12h-9l-5 4v-4H4z" /></svg>{{ comments[r.id] }}
            </span>
          </div>
        </div>
        <button class="more" :aria-label="`Menu for repository ${r.name}`" :aria-expanded="menu === r.id" @click="menu = menu === r.id ? '' : r.id"><MenuIcon /></button>
        <button v-if="expanded.has(r.id)" class="more find" :title="r.id in filters ? 'Close the filter' : 'Filter files'" :aria-label="`Filter files of ${r.name}`" :aria-expanded="r.id in filters" @click="toggleFilter(r.id, $event)">
          <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" aria-hidden="true"><circle cx="10.5" cy="10.5" r="6.5" /><path d="m15.5 15.5 5 5" /></svg>
        </button>
        <input v-if="expanded.has(r.id) && r.id in filters" class="filter" type="search" :value="filters[r.id]" placeholder="Filter files" :aria-label="`Filter files of ${r.name}`" autocomplete="off" spellcheck="false" @input="setFilter(r.id, ($event.target as HTMLInputElement).value)" @keydown.esc="setFilter(r.id)" />
        <div v-if="menu === r.id" v-close-menu="() => (menu = '')" class="menu">
          <fieldset>
            <legend>Show changes</legend>
            <label><input type="radio" name="tree" :checked="r.allFiles" @change="emit('tree', r.id, { allFiles: true })" /> All files</label>
            <label><input type="radio" name="tree" :checked="!r.allFiles" @change="emit('tree', r.id, { allFiles: false })" /> Only changed</label>
          </fieldset>
          <hr />
          <label class="check"><input type="checkbox" :checked="r.ignored" @change="emit('tree', r.id, { ignored: ($event.target as HTMLInputElement).checked })" /> Show ignored</label>
          <hr />
          <CopyButton icon label="Path" title="Copy the full path" :text="() => r.path" />
          <hr />
          <div class="agree" role="group" aria-label="Remove from session">
            <label><input v-model="agreed" type="checkbox" /> I agree to</label>
            <button class="fill-red" :disabled="!agreed" title="Remove from session" @click="menu = ''; emit('remove', r.id)">Remove</button>
          </div>
        </div>
      </div>
      <template v-if="expanded.has(r.id)">
        <p v-if="typeof trees[r.id] === 'string'" class="hint">{{ trees[r.id] }}</p>
        <p v-else-if="trees[r.id]?.length === 0 && notable(r.id)" class="hint">No changed files</p>
        <p v-else-if="trees[r.id]?.length && found[r.id]?.total === 0" class="hint">No matching files</p>
        <FileTree v-else-if="trees[r.id]?.length" :repo="r.id" :tick="ticks[r.id]!" :files="found[r.id]?.files ?? (trees[r.id] as TreeFile[])" :found="!!filterOf(r.id)" :folders="filterOf(r.id) ? foundFolders[r.id] : r.folders" @fold="(path, open) => foldFolder(r.id, path, open)" @open="emit('open', r.id, $event)" @view="emit('view', r.id, $event)" />
        <p v-if="found[r.id] && found[r.id]!.total > FOUND" class="hint">Showing {{ FOUND }} of {{ found[r.id]!.total.toLocaleString("en-US") }} files. Type more to narrow them down.</p>
      </template>
    </li>
  </ul>
  <div v-if="held" class="held-repo" aria-hidden="true" :style="{ left: `${held.x + 12}px`, top: `${held.y + 8}px` }">{{ held.name }}</div>
</template>
