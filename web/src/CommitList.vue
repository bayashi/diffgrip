<script setup lang="ts">
import type { BranchState } from "./api";
import ChangeCounts from "./ChangeCounts.vue";

defineProps<{ state: BranchState; /** Without scrolling. */ rows: number; commit: string }>();
const emit = defineEmits<{ commit: [id: string] }>();

const relative = new Intl.RelativeTimeFormat("en", { numeric: "auto" });
function ago(date: string) {
  const minutes = (Date.parse(date) - Date.now()) / 60_000;
  for (const [unit, size] of [["year", 525_600], ["month", 43_800], ["day", 1440], ["hour", 60]] as const)
    if (Math.abs(minutes) >= size) return relative.format(Math.round(minutes / size), unit);
  return relative.format(Math.round(minutes), "minute");
}
</script>

<template>
  <ol class="commits" :style="{ '--rows': rows }" aria-label="Commits, newest first" tabindex="0">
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
</template>
