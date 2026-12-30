<script setup lang="ts">
import { computed } from "vue";
import type { DiffFile } from "./api";
import type { LazyFiles } from "./lazy";
import { SeenText } from "./seen";

// A component of its own, so that one file that is ready does not draw the whole list again.
// all comes from the parent: thousands of these that watch the whole diff would make Vue very slow.
const props = defineProps<{ file: DiffFile; lazy: LazyFiles; /** Draw it even far from the screen. */ all: boolean }>();
const ready = computed(() => props.lazy.ready(props.file, props.all));
const error = computed(() => props.lazy.error(props.file));
const { vNear } = props.lazy;
</script>

<template>
  <slot v-if="ready" :file="ready" />
  <section v-else v-near="file.path" class="file" :aria-label="file.path">
    <header class="file-head"><span class="path"><SeenText :text="file.path" /></span></header>
    <p v-if="error" class="note">Could not load this file: {{ error }}</p>
    <div v-else :style="{ height: `calc(var(--row) * ${lazy.rows(file)})` }" />
  </section>
</template>
