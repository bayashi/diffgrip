<script setup lang="ts">
import { onBeforeUnmount, ref } from "vue";
import { errorText } from "./errors";

const props = defineProps<{ label: string; title?: string; icon?: boolean | "only"; /** Shows the result as a mark only, so the button stays narrow. */ short?: boolean; text: () => string | Promise<string> }>();

const result = ref<"" | "ok" | "failed">("");
const reason = ref("");
let timer = 0;

async function copy() {
  try {
    await navigator.clipboard.writeText(await props.text());
    result.value = "ok";
    reason.value = "";
  } catch (e) {
    result.value = "failed";
    reason.value = errorText(e);
  }
  clearTimeout(timer);
  timer = window.setTimeout(() => (result.value = reason.value = ""), 2500);
}
onBeforeUnmount(() => clearTimeout(timer));
</script>

<template>
  <!-- All texts share one place, so the button keeps its size. -->
  <button class="copy" aria-live="polite" :title="reason || title || (icon === 'only' ? label : undefined)" @click="copy">
    <span :class="{ off: result, 'with-icon': icon }">
      <!-- The squares are 3 whole pixels apart. With a fraction, one of them looks thicker. -->
      <svg v-if="icon" viewBox="0 0 14 14" width="14" height="14" fill="none" stroke="currentColor" stroke-width="1.2" stroke-linecap="round" role="img" :aria-label="icon === 'only' ? label : 'Copy'">
        <rect x="4.5" y="4.5" width="8" height="8" rx="1.4" />
        <path d="M2.9 9.5Q1.5 9.5 1.5 8.1V2.9Q1.5 1.5 2.9 1.5H8.1Q9.5 1.5 9.5 2.9" />
      </svg>
      <template v-if="icon !== 'only'">{{ label }}</template>
    </span>
    <template v-if="short || icon === 'only'">
      <span class="ok" :class="{ off: result !== 'ok' }" role="img" aria-label="Copied">✓</span>
      <span class="failed" :class="{ off: result !== 'failed' }" role="img" aria-label="Could not copy">✕</span>
    </template>
    <template v-else>
      <span class="ok" :class="{ off: result !== 'ok' }">✓ Copied</span>
      <span class="failed" :class="{ off: result !== 'failed' }">Could not copy</span>
    </template>
  </button>
</template>
