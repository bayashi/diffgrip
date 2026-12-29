<script setup lang="ts">
import { nextTick, ref } from "vue";
import TrashIcon from "./TrashIcon.vue";

defineProps<{ label: string }>();
const emit = defineEmits<{ remove: [] }>();

const asking = ref(false);
const agreed = ref(false);
const question = ref<HTMLElement>();
const trash = ref<HTMLElement>();
async function ask() {
  agreed.value = false;
  asking.value = true;
  await nextTick();
  question.value?.querySelector("input")?.focus();
}
async function stopAsking() {
  asking.value = false;
  await nextTick();
  trash.value?.focus();
}
function left(e: FocusEvent) {
  if (!question.value?.contains(e.relatedTarget as Node | null)) asking.value = false;
}
</script>

<template>
  <!-- tabindex: a click on the words keeps the focus in here. -->
  <span v-if="asking" ref="question" class="agree" tabindex="-1" @focusout="left" @keydown.esc="stopAsking">
    <label><input v-model="agreed" type="checkbox" /> I agree to</label>
    <button class="fill-red" :disabled="!agreed" @click="emit('remove')">Remove</button>
  </span>
  <button v-else ref="trash" class="trash" :title="label" :aria-label="label" @click="ask"><TrashIcon /></button>
</template>
