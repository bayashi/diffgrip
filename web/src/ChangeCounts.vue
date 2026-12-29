<script setup lang="ts">
import type { Changes } from "./api";
import { counts } from "./tree";

defineProps<{ changes: Changes }>();
</script>

<template>
  <span v-for="c in counts(changes)" :key="c.kind" class="count" :class="c.kind" :title="c.text" :aria-label="c.text">{{ `${c.n}${c.mark} ` }}</span>
</template>
