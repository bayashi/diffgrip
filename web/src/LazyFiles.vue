<script setup lang="ts">
import type { DiffFile } from "./api";
import type { LazyFiles } from "./lazy";
import LazyFile from "./LazyFile.vue";

// A component of its own, so that other changes on the page do not draw the whole list again.
defineProps<{ files: DiffFile[]; lazy: LazyFiles; /** Changes when the files are from another diff. */ diff: string }>();
</script>

<template>
  <LazyFile v-for="f in files" :key="`${diff}:${f.path}`" v-slot="{ file }" :file="f" :lazy="lazy" :all="!lazy.large.value">
    <slot :file="file" />
  </LazyFile>
</template>
