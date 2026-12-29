<script setup lang="ts">
import { onMounted, ref } from "vue";

defineProps<{ title: string; items: { what: string; why: string }[] }>();
const emit = defineEmits<{ close: [] }>();

const dialog = ref<HTMLDialogElement>();
onMounted(() => dialog.value!.showModal());
</script>

<template>
  <dialog ref="dialog" class="confirm failed" role="alertdialog" aria-labelledby="error-title" aria-describedby="error-text" @close="emit('close')">
    <h2 id="error-title">
      <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
        <circle cx="12" cy="12" r="9" /><path d="M12 7v6M12 16.5v.1" />
      </svg>
      <span>{{ title }}</span>
    </h2>
    <div id="error-text">
      <div v-for="i in items" :key="i.what" class="failure">
        <p>{{ i.why }}</p>
        <p v-if="i.what" class="path">{{ i.what }}</p>
      </div>
    </div>
    <footer><button autofocus @click="dialog!.close()">OK</button></footer>
  </dialog>
</template>
