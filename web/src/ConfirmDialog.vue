<script setup lang="ts">
import { onMounted, ref } from "vue";

defineProps<{ title: string; action: string }>();
const emit = defineEmits<{ confirm: []; close: [] }>();

const dialog = ref<HTMLDialogElement>();
const agreed = ref(false);
onMounted(() => {
  dialog.value!.showModal();
  dialog.value!.focus(); // not on a control, so no key press can confirm by accident
});
</script>

<template>
  <dialog ref="dialog" class="confirm" role="alertdialog" aria-labelledby="confirm-title" aria-describedby="confirm-text" tabindex="-1" @close="emit('close')">
    <h2 id="confirm-title">
      <svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
        <path d="M4 6h16M9 6V4h6v2M6.5 6l1 14h9l1-14M10 10v6M14 10v6" />
      </svg>
      <span>{{ title }}</span>
    </h2>
    <div id="confirm-text"><slot /></div>
    <footer>
      <label><input v-model="agreed" type="checkbox" /> I agree to</label>
      <button class="fill-red" :disabled="!agreed" @click="emit('confirm'); dialog!.close()">{{ action }}</button>
      <button @click="dialog!.close()">Cancel</button>
    </footer>
    <button class="close" aria-label="Close" @click="dialog!.close()">
      <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" aria-hidden="true"><path d="M5 5l14 14M19 5L5 19" /></svg>
    </button>
  </dialog>
</template>
