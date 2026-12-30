<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { api, type Pair, type Scope } from "./api";

const props = defineProps<{
  repo: string;
  scope: Scope;
  pair?: Pair;
  path: string;
  /** Changes with the content of the file. Empty until it is known. */
  version?: string;
  /** Pixels above the screen before the person went to another session. */
  was?: number;
}>();

const box = ref<HTMLElement>();
const url = computed(() => props.version && api.rawUrl(props.repo, props.scope, props.path, props.pair, props.version));
const broken = ref(false);
watch(url, () => (broken.value = false));

let aim = props.was; // place to keep until the picture has its size
function loaded(e: Event) {
  const img = e.target as HTMLImageElement;
  const { naturalWidth: w, naturalHeight: h } = img;
  // As large as fits on the screen. A picture that is larger than that by itself is only made as narrow as the screen.
  if (w && h) img.style.width = `min(100cqw, max(${(w / h) * 100}cqh, ${w}px))`;
  if (aim !== undefined) box.value!.scrollTop = aim;
  aim = undefined;
}
onMounted(() => box.value!.focus({ preventScroll: true })); // the arrow and Page keys scroll
defineExpose({ top: () => box.value?.scrollTop ?? 0 });
</script>

<template>
  <div ref="box" class="rendered picture" tabindex="0" aria-label="Rendered file">
    <div v-if="broken" class="error" role="alert"><strong>Could not render this file</strong><p>It is not a valid SVG, or it is larger than 20 MB.</p></div>
    <img v-else-if="url" :key="url" :src="url" :alt="path" @load="loaded" @error="broken = true" />
  </div>
</template>
