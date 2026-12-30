<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { api } from "./api";
import { errorText } from "./errors";
import { SeenText, seenText } from "./seen";

// Read only when the person opens the folder, because all of node_modules would be slow.
const props = defineProps<{ repo: string; path: string; folders?: Record<string, boolean>; /** Changes when it should be read again. */ tick: number }>();
const emit = defineEmits<{ view: [path: string]; fold: [path: string, open: boolean | null] }>();

const PAGE = 500;
const shown = ref(PAGE);
const entries = ref<{ name: string; path: string; folder: boolean }[]>();
const error = ref("");
let reads = 0;
watch(() => props.tick, async () => {
  const id = ++reads;
  try {
    const paths = await api.ignoredFolder(props.repo, props.path);
    if (id !== reads) return;
    const start = props.path.length + 1;
    entries.value = paths
      .map((p) => ({ name: p.slice(start), path: p.replace(/\/$/, ""), folder: p.endsWith("/") }))
      .sort((a, b) => Number(b.folder) - Number(a.folder) || a.name.localeCompare(b.name));
    error.value = "";
  } catch (e) {
    if (id === reads) error.value = errorText(e);
  }
}, { immediate: true });
const page = computed(() => entries.value?.slice(0, shown.value) ?? []);
const rest = computed(() => (entries.value?.length ?? 0) - page.value.length);
const isOpen = (path: string) => !!props.folders?.[path];
</script>

<template>
  <p v-if="error" class="tree-note">{{ error }}</p>
  <p v-else-if="entries && !entries.length" class="tree-note">Empty folder</p>
  <ul v-else class="tree">
    <li v-for="e in page" :key="e.path">
      <template v-if="e.folder">
        <button class="entry folder ignored" :aria-expanded="isOpen(e.path)" :title="seenText(e.path)" @click="emit('fold', e.path, isOpen(e.path) ? null : true)">
          <span class="mark fold-mark" aria-hidden="true">{{ isOpen(e.path) ? "▾" : "▸" }}</span><SeenText :text="e.name" />
        </button>
        <IgnoredFolder v-if="isOpen(e.path)" :repo="repo" :path="e.path" :folders="folders" :tick="tick" @view="emit('view', $event)" @fold="(path, open) => emit('fold', path, open)" />
      </template>
      <button v-else class="entry ignored" :title="seenText(e.path)" @click="emit('view', e.path)"><span class="mark" /><SeenText :text="e.name" /></button>
    </li>
    <li v-if="rest"><button class="entry more-entries" @click="shown += PAGE"><span class="mark" />Show {{ Math.min(rest, PAGE).toLocaleString("en-US") }} more of {{ rest.toLocaleString("en-US") }}</button></li>
  </ul>
</template>
