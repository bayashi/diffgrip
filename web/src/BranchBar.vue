<script setup lang="ts">
import type { BranchSort, BranchState, Pair } from "./api";
import BranchPicker from "./BranchPicker.vue";

const props = defineProps<{ repo: string; state: BranchState; merged: boolean; sort: BranchSort; /** Whether the commits are listed. */ open: boolean }>();
const emit = defineEmits<{ compare: [pair: Pair]; sort: [by: BranchSort]; toggle: [] }>();

const pickInto = (into: string) => emit("compare", { into, from: props.state.from });
const pickFrom = (from: string) => emit("compare", { into: props.state.into, from });
</script>

<template>
  <section class="branch-line" aria-label="Branch">
    <button class="count-commits" :disabled="!state.count" :aria-expanded="open && !!state.count" @click="emit('toggle')">
      <span v-if="state.count" class="mark fold-mark" aria-hidden="true">{{ open ? "▾" : "▸" }}</span>{{ state.count }} {{ state.count === 1 ? "commit" : "commits" }}
    </button>
    into <BranchPicker :repo="repo" label="Into" :value="state.into" :current="state.current" :sort="sort" @sort="emit('sort', $event)" @pick="pickInto" />
    from <BranchPicker :repo="repo" label="From" :value="state.from" :note="merged ? `Merged into ${state.into}` : ''" :current="state.current" :sort="sort" @sort="emit('sort', $event)" @pick="pickFrom" />
    <span v-if="state.from !== state.current" class="checked-out">
      , checking out <button class="branch here" :title="`Compare from ${state.current}`" @click="pickFrom(state.current)"><span>{{ state.current }}</span></button>
    </span>
    <a v-if="state.gitHub" class="github" :href="state.gitHub" target="_blank" rel="noreferrer" title="View diff on GitHub" aria-label="View diff on GitHub">
      <svg viewBox="0 0 16 16" width="16" height="16" fill="currentColor" aria-hidden="true"><path d="M8 0C3.58 0 0 3.58 0 8c0 3.54 2.29 6.53 5.47 7.59.4.07.55-.17.55-.38 0-.19-.01-.82-.01-1.49-2.01.37-2.53-.49-2.69-.94-.09-.23-.48-.94-.82-1.13-.28-.15-.68-.52-.01-.53.63-.01 1.08.58 1.23.82.72 1.21 1.87.87 2.33.66.07-.52.28-.87.51-1.07-1.78-.2-3.64-.89-3.64-3.95 0-.87.31-1.59.82-2.15-.08-.2-.36-1.02.08-2.12 0 0 .67-.21 2.2.82.64-.18 1.32-.27 2-.27s1.36.09 2 .27c1.53-1.04 2.2-.82 2.2-.82.44 1.1.16 1.92.08 2.12.51.56.82 1.27.82 2.15 0 3.07-1.87 3.75-3.65 3.95.29.25.54.73.54 1.48 0 1.07-.01 1.93-.01 2.2 0 .21.15.46.55.38A8.01 8.01 0 0 0 16 8c0-4.42-3.58-8-8-8" /></svg>
    </a>
  </section>
</template>
