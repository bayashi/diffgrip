<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from "vue";
import { api, type Pair, type Scope } from "./api";
import { errorText } from "./errors";
import { resolve } from "./render";

const props = defineProps<{
  repo: string;
  scope: Scope;
  pair?: Pair;
  path: string;
  /** Changes when the file should be read again. */
  stamp: unknown;
  /** Pixels above the screen before the person went to another session. */
  was?: number;
}>();
const emit = defineEmits<{ open: [path: string] }>();

const box = ref<HTMLElement>();
const page = ref<HTMLElement>();
const error = ref("");
let shown: string | undefined;
let reads = 0;
let aim = props.was; // place to keep until the person scrolls, because images make the page longer as they load
const settle = () => aim !== undefined && (box.value!.scrollTop = aim);
const release = () => (aim = undefined);

async function load() {
  const id = ++reads;
  try {
    const [text, { render, colorCode }] = await Promise.all([api.rawText(props.repo, props.scope, props.path, props.pair), import("./markdown")]);
    if (id !== reads) return;
    error.value = "";
    if (text === shown) return;
    shown = text;
    page.value!.replaceChildren(render(text, props.path, (path) => api.rawUrl(props.repo, props.scope, path, props.pair)));
    settle();
    await colorCode(page.value!);
  } catch (e) {
    if (id === reads) error.value = errorText(e);
  }
}
onMounted(() => {
  box.value!.focus({ preventScroll: true }); // the arrow and Page keys scroll
  void load();
});
onBeforeUnmount(() => reads++);
watch(() => props.stamp, load);

/** The address of the page says what diffgrip shows, so links must not change it. */
function follow(e: MouseEvent) {
  const a = (e.target as Element).closest("a");
  const link = a?.getAttribute("href");
  if (e.button === 2 || !a || link == null || a.target === "_blank") return;
  e.preventDefault();
  if (link.startsWith("#")) {
    let name = link.slice(1);
    try {
      name = decodeURIComponent(name);
    } catch {
      // a % that is part of the name
    }
    page.value!.querySelector(`[data-anchor="${CSS.escape(name)}"]`)?.scrollIntoView();
    return;
  }
  const path = resolve(props.path, link);
  if (path && path !== props.path) emit("open", path);
}
defineExpose({ top: () => box.value?.scrollTop ?? 0 });
</script>

<template>
  <div ref="box" class="rendered" tabindex="0" aria-label="Rendered file" @load.capture="settle" @wheel.passive="release" @pointerdown="release" @keydown="release">
    <div v-if="error" class="error" role="alert"><strong>Could not render this file</strong><p>{{ error }}</p></div>
    <article v-show="!error" ref="page" class="markdown" @click="follow" @auxclick="follow" />
  </div>
</template>
