<script lang="ts">
import { reactive } from "vue";

const opened = reactive(new Set<string>()); // stays when Settings closes, until the page is loaded again
</script>

<script setup lang="ts">
const props = defineProps<{ title: string }>();
const flip = () => opened.delete(props.title) || opened.add(props.title);
</script>

<template>
  <section>
    <h3>
      <button class="fold" :aria-expanded="opened.has(title)" @click="flip"><span class="mark fold-mark" aria-hidden="true">{{ opened.has(title) ? "▾" : "▸" }}</span>{{ title }}</button>
    </h3>
    <!-- Hidden, not removed, so that text that is not saved yet stays. -->
    <div v-show="opened.has(title)" class="inside"><slot /></div>
  </section>
</template>
