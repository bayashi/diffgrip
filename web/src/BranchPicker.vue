<script setup lang="ts">
import { computed, ref } from "vue";
import { api, type BranchSort } from "./api";
import { vCloseMenu, vSelectText } from "./directives";
import { errorText } from "./errors";

const props = defineProps<{ repo: string; label: string; value: string; current: string; sort: BranchSort; /** What the color for a merged branch means. */ note?: string }>();
const emit = defineEmits<{ pick: [name: string]; sort: [by: BranchSort] }>();

const open = ref(false);
const names = ref<string[]>();
const error = ref("");
const filter = ref("");
const byName = new Intl.Collator("en", { numeric: true });
const found = computed(() => {
  const list = (names.value ?? []).filter((n) => n.toLowerCase().includes(filter.value.trim().toLowerCase()));
  return props.sort === "name" ? list.sort(byName.compare) : list; // the server sends the latest commit first
});
const LIMIT = 100;

async function toggle() {
  open.value = !open.value;
  if (!open.value) return;
  filter.value = error.value = "";
  names.value = undefined;
  try {
    names.value = await api.branches(props.repo);
  } catch (e) {
    error.value = errorText(e);
  }
}
function pick(name?: string) {
  if (!name) return;
  open.value = false;
  if (name !== props.value) emit("pick", name);
}
</script>

<template>
  <span class="picker-at">
    <button class="branch" :class="{ here: value === current, merged: note }" :aria-label="`${label}: ${value || 'choose a branch'}${note ? `. ${note}` : ''}`" :aria-expanded="open" :title="note ? `${value}\n${note}` : value" @click="toggle">
      <span>{{ value || "choose a branch" }}</span> <span aria-hidden="true">▾</span>
    </button>
    <span v-if="open" v-close-menu="() => (open = false)" class="menu branches">
      <input v-model="filter" v-select-text aria-label="Find a branch" placeholder="Find a branch" spellcheck="false" @keydown.enter="pick(found[0])" />
      <span class="sort" role="group" aria-label="Sort branches">
        Sort by
        <button :aria-pressed="sort === 'recent'" title="The latest commit first" @click="emit('sort', 'recent')">Recent</button>
        <button :aria-pressed="sort === 'name'" @click="emit('sort', 'name')">Name</button>
      </span>
      <span v-if="error" class="hint">{{ error }}</span>
      <span v-else-if="names && !found.length" class="hint">No matching branches</span>
      <button v-for="n in found.slice(0, LIMIT)" :key="n" class="choice" :aria-pressed="n === value" :title="n === current ? 'Checked out' : undefined" @click="pick(n)">
        <span class="mark" :class="{ here: n === current }" aria-hidden="true">{{ n === value ? "✓" : n === current ? "●" : "" }}</span>
        <span>{{ n }}</span>
      </button>
      <span v-if="found.length > LIMIT" class="hint">{{ found.length - LIMIT }} more. Type to find them.</span>
    </span>
  </span>
</template>
