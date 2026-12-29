<script setup lang="ts">
import type { BranchSort, BranchState, Pair } from "./api";
import BranchPicker from "./BranchPicker.vue";

const props = defineProps<{ repo: string; state: BranchState; sort: BranchSort; /** Whether the commits are listed. */ open: boolean }>();
const emit = defineEmits<{ compare: [pair: Pair]; sort: [by: BranchSort]; toggle: [] }>();

const pickInto = (into: string) => emit("compare", { into, from: props.state.from });
const pickFrom = (from: string) => emit("compare", { into: props.state.into, from });
</script>

<template>
  <section class="branch-line" aria-label="Branch">
    <button class="count-commits" :disabled="!state.count" :aria-expanded="open && !!state.count" @click="emit('toggle')">
      <span v-if="state.count" class="mark" aria-hidden="true">{{ open ? "▾" : "▸" }}</span>{{ state.count }} {{ state.count === 1 ? "commit" : "commits" }}
    </button>
    into <BranchPicker :repo="repo" label="Into" :value="state.into" :current="state.current" :sort="sort" @sort="emit('sort', $event)" @pick="pickInto" />
    from <BranchPicker :repo="repo" label="From" :value="state.from" :current="state.current" :sort="sort" @sort="emit('sort', $event)" @pick="pickFrom" />
    <span v-if="state.from !== state.current" class="hint"><span class="ref">{{ state.current }}</span> is checked out</span>
  </section>
</template>
