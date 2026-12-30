<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import type { NewComment } from "./api";
import { cursor, drafts, lineLabel, setDraft } from "./drafts";
import { SeenText } from "./seen";

const props = defineProps<{ id: string; submit: (c: NewComment) => Promise<boolean>; showCode?: boolean }>();

const draft = computed(() => drafts[props.id]);
const area = ref<HTMLTextAreaElement>();
const saving = ref(false);
const key = props.id;
let leaving = false;

onMounted(() => {
  if (cursor.key !== key) return;
  area.value!.focus({ preventScroll: cursor.at > 0 });
  area.value!.setSelectionRange(cursor.at, cursor.at);
});
onBeforeUnmount(() => {
  leaving = true;
  if (cursor.key === key) cursor.at = area.value?.selectionStart ?? 0;
});
const focus = () => (cursor.key = key);
const blur = () => {
  if (!leaving && document.hasFocus()) cursor.key = "";
};

const type = (e: Event) => setDraft(props.id, { ...draft.value!, body: (e.target as HTMLTextAreaElement).value });
const cancel = () => setDraft(props.id);
async function save() {
  const d = draft.value;
  if (!d?.body.trim() || saving.value) return;
  const id = props.id;
  saving.value = true;
  const ok = await props.submit(d);
  saving.value = false;
  if (ok) setDraft(id);
}
</script>

<template>
  <form v-if="draft" class="comment" @submit.prevent="save">
    <header><span class="where">{{ lineLabel(draft.side, draft.startLine, draft.code.length) }}</span></header>
    <pre v-if="showCode && draft.code.some((l) => l.trim())" class="quote"><SeenText code :text="draft.code.join('\n')" /></pre>
    <span class="field">
      <textarea
        ref="area" :value="draft.body" rows="3" aria-label="New comment" :readonly="saving"
        @input="type" @focus="focus" @blur="blur"
        @keydown.ctrl.enter="save" @keydown.meta.enter="save" @keydown.esc="!draft.body && cancel()"
      />
    </span>
    <div class="actions">
      <button class="primary" :disabled="!draft.body.trim() || saving">Save</button>
      <button type="button" @click="cancel">Cancel</button>
    </div>
  </form>
</template>
