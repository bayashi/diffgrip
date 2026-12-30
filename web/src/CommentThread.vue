<script setup lang="ts">
import { computed, ref, watch } from "vue";
import type { Comment, ReplyChange } from "./api";
import CopyButton from "./CopyButton.vue";
import { hasEditor } from "./editor";
import { edits, lineLabel, replyKey, setEdit } from "./drafts";
import CommentReplies from "./CommentReplies.vue";
import RemoveButton from "./RemoveButton.vue";
import { SeenText } from "./seen";

const props = defineProps<{ comment: Comment; toText: (id: string) => Promise<string>; reply: (id: string, change: ReplyChange) => Promise<boolean>; showCode?: boolean; /** The file is deleted. */ gone?: boolean }>();
const emit = defineEmits<{
  update: [id: string, change: { body?: string; status?: string }];
  remove: [id: string];
  edit: [line: number];
}>();
const label = computed(() => lineLabel(props.comment.side, props.comment.line || props.comment.startLine, props.comment.endLine - props.comment.startLine + 1));

const draft = computed(() => edits[props.comment.id]);
const replies = ref<InstanceType<typeof CommentReplies>>();
const replying = computed(() => edits[replyKey(props.comment.id)] !== undefined);
const origin = computed(() => {
  const { scope, branch, commit } = props.comment;
  if (scope === "branch") return ""; // the branch name says it
  const what = scope === "commit" ? `Commit ${commit?.slice(0, 7)}` : scope && "Uncommitted";
  return what && branch ? `${what} on` : what;
});

function save() {
  const body = draft.value?.trim();
  if (!body) return;
  if (body === props.comment.body) setEdit(props.comment.id);
  else emit("update", props.comment.id, { body });
}
function toggle(e: Event) {
  const { id, status } = props.comment;
  (e.target as HTMLInputElement).checked = status === "resolved"; // until the change is saved
  emit("update", id, { status: status === "open" ? "resolved" : "open" });
}
// The text goes away only when it is saved.
watch(() => props.comment.body, (body) => body === draft.value?.trim() && setEdit(props.comment.id));
</script>

<template>
  <article class="comment" :class="{ resolved: comment.status === 'resolved' }">
    <header>
      <button v-if="hasEditor && !gone" class="where" title="Open in Editor" @click="emit('edit', comment.line || comment.startLine)">{{ label }}</button>
      <span v-else class="where">{{ label }}</span>
      <time :datetime="comment.createdAt">{{ new Date(comment.createdAt).toLocaleString("en-US") }}</time>
      <span v-if="origin || comment.branch" class="origin">{{ origin }} <span v-if="comment.branch" class="ref">{{ comment.branch }}</span></span>
      <CopyButton class="primary" icon="only" label="Copy comment" :text="() => toText(comment.id)" />
      <label class="done">
        <input type="checkbox" :checked="comment.status === 'resolved'" @change="toggle" />
        {{ comment.resolvedBy === "ai" ? "Resolved by AI" : "Resolved" }}
      </label>
    </header>
    <pre v-if="showCode && comment.code.some((l) => l.trim())" class="quote"><SeenText code :text="comment.code.join('\n')" /></pre>
    <span v-if="draft !== undefined" class="field">
      <textarea
        :value="draft" rows="3" aria-label="Edit comment"
        @input="setEdit(comment.id, ($event.target as HTMLTextAreaElement).value)" @keydown.ctrl.enter="save" @keydown.meta.enter="save"
      />
    </span>
    <p v-else class="body">{{ comment.body }}</p>
    <div class="actions">
      <template v-if="draft !== undefined">
        <button class="primary" :disabled="!draft.trim()" @click="save">Save</button>
        <button @click="setEdit(comment.id)">Cancel</button>
      </template>
      <button v-else class="primary" @click="setEdit(comment.id, comment.body)">Edit</button>
      <button v-if="draft === undefined && !comment.replies?.length && !replying" class="primary" @click="replies!.write()">Reply</button>
      <RemoveButton label="Remove comment" @remove="emit('remove', comment.id)" />
    </div>
    <CommentReplies ref="replies" :comment="comment" :reply="reply" />
    <div v-if="comment.replies?.length && !replying" class="actions reply-more"><button class="primary" @click="replies!.write()">Reply</button></div>
  </article>
</template>
