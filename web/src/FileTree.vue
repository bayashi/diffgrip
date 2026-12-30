<script setup lang="ts">
import { computed } from "vue";
import type { TreeFile } from "./api";
import IgnoredFolder from "./IgnoredFolder.vue";
import { SeenText, seenText } from "./seen";
import { buildTree, counts, MARKS, type Dir } from "./tree";

const props = defineProps<{ repo: string; /** Changes when open folders should be read again. */ tick: number; files?: TreeFile[]; dir?: Dir; /** Folders that the person opened or closed. */ folders?: Record<string, boolean>; /** The files are what a filter found, so folders start open. */ found?: boolean }>();
const emit = defineEmits<{ open: [path: string]; view: [path: string]; fold: [path: string, open: boolean | null] }>();

const node = computed(() => props.dir ?? buildTree(props.files ?? []));
const MANY = 500; // changed files. A folder with more starts closed, because drawing them is slow
const changed = (d: Dir) => Object.values(d.changes).reduce((n, c) => n + c, 0);
const usual = (d: Dir) => (props.found ? !d.ignored : changed(d) > 0 && changed(d) <= MANY);
const summary = (d: Dir) => counts(d.changes).map((c) => `${c.n} ${c.kind[0]!.toUpperCase()}${c.kind.slice(1)}`).join(", ");
const isOpen = (d: Dir) => (props.folders && Object.hasOwn(props.folders, d.path) ? props.folders[d.path]! : usual(d));
/** Back at the usual state, nothing needs to be kept. */
const toggle = (d: Dir) => emit("fold", d.path, isOpen(d) === usual(d) ? !isOpen(d) : null);
</script>

<template>
  <ul class="tree">
    <li v-for="d in node.dirs" :key="d.path">
      <button class="entry folder" :class="{ ignored: d.ignored }" :aria-expanded="isOpen(d)" :title="seenText(d.path)" @click="toggle(d)">
        <span class="mark fold-mark" aria-hidden="true">{{ isOpen(d) ? "▾" : "▸" }}</span><SeenText :text="d.name" />/<span v-if="changed(d)" class="dots" role="img" :title="summary(d)" :aria-label="counts(d.changes).map((c) => c.text).join(', ')"><svg v-for="c in counts(d.changes)" :key="c.kind" :class="c.kind" viewBox="0 0 8 8"><circle cx="4" cy="4" r="2.75" /></svg></span>
      </button>
      <IgnoredFolder v-if="d.ignored && isOpen(d)" :repo="repo" :path="d.path" :folders="folders" :tick="tick" @fold="(path, open) => emit('fold', path, open)" @view="emit('view', $event)" />
      <FileTree v-else-if="isOpen(d)" :repo="repo" :tick="tick" :dir="d" :folders="folders" :found="found" @fold="(path, open) => emit('fold', path, open)" @open="emit('open', $event)" @view="emit('view', $event)" />
    </li>
    <li v-for="f in node.files" :key="f.path">
      <button v-if="f.status" class="entry" :class="[f.status, { done: f.viewed }]" :title="seenText(f.path)" @click="emit('open', f.path)">
        <span class="mark" role="img" :aria-label="f.status">{{ MARKS[f.status] }}</span><SeenText :text="f.name" />
      </button>
      <button v-else class="entry" :class="f.ignored ? 'ignored' : 'same'" :title="seenText(f.path)" @click="emit('view', f.path)"><span class="mark" /><SeenText :text="f.name" /></button>
    </li>
  </ul>
</template>
