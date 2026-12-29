<script setup lang="ts">
import { computed, nextTick, ref } from "vue";
import type { Comment, ReplyChange } from "./api";
import { edits, replyKey, setEdit } from "./drafts";
import RemoveButton from "./RemoveButton.vue";

const props = defineProps<{ comment: Comment; reply: (id: string, change: ReplyChange) => Promise<boolean> }>();

const replies = computed(() => props.comment.replies ?? []);
const fresh = computed(() => replyKey(props.comment.id));
const root = ref<HTMLElement>();
const saving = ref(false);

async function save(key: string, id?: string) {
  const body = edits[key]?.trim();
  if (!body || saving.value) return;
  if (id && body === replies.value.find((r) => r.id === id)?.body) return setEdit(key);
  saving.value = true;
  const ok = await props.reply(props.comment.id, { id, body });
  saving.value = false;
  if (ok) setEdit(key); // the text goes away only when it is saved
}
async function remove(id: string) {
  if (await props.reply(props.comment.id, { id })) setEdit(id);
}
defineExpose({
  async write() {
    if (edits[fresh.value] === undefined) setEdit(fresh.value, "");
    await nextTick();
    root.value?.querySelector<HTMLElement>(".new-reply textarea")?.focus();
  },
});
const rows = computed(() => [...replies.value.map((r) => ({ key: r.id, reply: r })), ...(edits[fresh.value] === undefined ? [] : [{ key: fresh.value, reply: undefined }])]);
</script>

<template>
  <div v-if="rows.length" ref="root" class="replies">
    <div v-for="{ key, reply: r } in rows" :key="key" class="reply" :class="{ 'new-reply': !r }">
      <header v-if="r"><time :datetime="r.createdAt">{{ new Date(r.createdAt).toLocaleString("en-US") }}</time></header>
      <template v-if="edits[key] !== undefined">
        <span class="field">
          <textarea
            :value="edits[key]" rows="2" :aria-label="r ? 'Edit reply' : 'New reply'" :readonly="saving"
            @input="setEdit(key, ($event.target as HTMLTextAreaElement).value)"
            @keydown.ctrl.enter="save(key, r?.id)" @keydown.meta.enter="save(key, r?.id)" @keydown.esc="!r && !edits[key] && setEdit(key)"
          />
        </span>
        <div class="actions">
          <button class="primary" :disabled="!edits[key]!.trim() || saving" @click="save(key, r?.id)">Save</button>
          <button @click="setEdit(key)">Cancel</button>
        </div>
      </template>
      <template v-else-if="r">
        <p class="body">{{ r.body }}</p>
        <div class="actions">
          <button class="primary" @click="setEdit(key, r.body)">Edit</button>
          <RemoveButton label="Remove reply" @remove="remove(r.id)" />
        </div>
      </template>
    </div>
  </div>
</template>
