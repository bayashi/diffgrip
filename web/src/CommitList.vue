<script setup lang="ts">
import { computed, ref, watch } from "vue";
import type { BranchState } from "./api";
import ChangeCounts from "./ChangeCounts.vue";

const props = defineProps<{ state: BranchState; /** Without scrolling, from the settings. */ rows: number; commit: string }>();
const emit = defineEmits<{ commit: [id: string] }>();

const list = ref<HTMLOListElement>();
const own = ref<number>(); // rows after the edge was moved, until the page or another repository is loaded
const held = ref(false);
watch(() => props.rows, () => (own.value = undefined));
const most = computed(() => props.state.commits.length);
const shown = computed(() => Math.min(own.value ?? props.rows, most.value));
function set(rows: number) {
  rows = Math.min(Math.max(rows, 1), most.value);
  if (rows !== shown.value) own.value = rows;
}
function resize(e: PointerEvent) {
  const edge = e.currentTarget as HTMLElement;
  edge.setPointerCapture(e.pointerId);
  held.value = true;
  const before = shown.value;
  const height = list.value!.firstElementChild!.getBoundingClientRect().height;
  const move = (m: PointerEvent) => set(before + Math.round((m.clientY - e.clientY) / height));
  edge.addEventListener("pointermove", move);
  edge.addEventListener("lostpointercapture", () => {
    edge.removeEventListener("pointermove", move);
    held.value = false;
  }, { once: true });
}

const relative = new Intl.RelativeTimeFormat("en", { numeric: "auto" });
function ago(date: string) {
  const minutes = (Date.parse(date) - Date.now()) / 60_000;
  for (const [unit, size] of [["year", 525_600], ["month", 43_800], ["day", 1440], ["hour", 60]] as const)
    if (Math.abs(minutes) >= size) return relative.format(Math.round(minutes / size), unit);
  return relative.format(Math.round(minutes), "minute");
}
</script>

<template>
  <div class="commit-list">
    <ol ref="list" class="commits" :style="{ '--rows': own ?? rows }" aria-label="Commits, newest first" tabindex="0">
      <li v-for="c in state.commits" :key="c.id">
        <button class="commit" :aria-pressed="c.id === commit" @click="emit('commit', c.id)">
          <code>{{ c.id.slice(0, 7) }}</code>
          <span class="subject" :title="c.subject">{{ c.subject }}</span>
          <span class="commit-counts"><ChangeCounts :changes="c.changes" /></span>
          <span class="by">{{ c.author }}, <time :datetime="c.date" :title="new Date(c.date).toLocaleString('en-US')">{{ ago(c.date) }}</time></span>
        </button>
      </li>
      <li v-if="state.count > state.commits.length" class="by">{{ state.count - state.commits.length }} older commits are not listed</li>
    </ol>
    <div
      v-if="most > 1" class="edge" :class="{ held }" role="separator" aria-orientation="horizontal" aria-label="Commits shown without scrolling" tabindex="0"
      :aria-valuenow="shown" aria-valuemin="1" :aria-valuemax="most"
      @pointerdown.prevent="resize" @dblclick="own = undefined" @keydown.up.prevent="set(shown - 1)" @keydown.down.prevent="set(shown + 1)"
    />
  </div>
</template>
