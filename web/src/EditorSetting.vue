<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from "vue";
import type { EditorCommand } from "./api";
import { editor, loadEditor } from "./editor";
import SettingsSection from "./SettingsSection.vue";
import TrashIcon from "./TrashIcon.vue";

const emit = defineEmits<{ save: [command: string, args: string[]] }>();

// An argument without text is not saved, but its field stays.
const command = ref("");
const args = ref<string[]>([]);
const filled = computed(() => args.value.filter((a) => a.trim()));
const same = (a: EditorCommand) => a.command === command.value.trim() && a.args.join("\0") === filled.value.join("\0");
function fill(e: EditorCommand) {
  command.value = e.command;
  args.value = [...e.args];
}
watch(editor, (e) => same(e) || fill(e), { immediate: true });
onMounted(() => loadEditor().catch(() => {})); // config.json may have changed; what was read before stays

const save = () => same(editor.value) || emit("save", command.value.trim(), filled.value);
const helping = ref(false);
const list = ref<HTMLElement>();
async function add() {
  args.value.push("");
  await nextTick();
  list.value?.querySelector<HTMLInputElement>("li:last-of-type input")?.focus();
}
function removeArg(i: number) {
  args.value.splice(i, 1);
  save();
}
</script>

<template>
  <SettingsSection title="Open Editor">
    <input v-model="command" type="text" aria-label="Command Path" placeholder="Command Path" autocomplete="off" spellcheck="false" @change="save" />
    <p v-if="editor.problem && same(editor)" class="trouble">{{ editor.problem }}</p>
    <ul ref="list" class="args" aria-label="Arguments">
      <li v-for="(_, i) in args" :key="i">
        <input v-model="args[i]" type="text" placeholder="Argument" :aria-label="`Argument ${i + 1}`" autocomplete="off" spellcheck="false" @change="save" @keydown.enter="add" />
        <button class="drop-arg" :title="`Remove argument ${i + 1}`" :aria-label="`Remove argument ${i + 1}`" @click="removeArg(i)"><TrashIcon /></button>
      </li>
    </ul>
    <div class="under-args">
      <button @click="add">+Argument</button>
      <button class="help" aria-label="What can be used in arguments" title="What can be used in arguments" :aria-expanded="helping" aria-controls="editor-help" @click="helping = !helping">?</button>
    </div>
    <div v-show="helping" id="editor-help" class="templates">
      <h4>Templates for arguments</h4>
      <dl>
        <dt>{path}</dt><dd>Full path of the file</dd>
        <dt>{file}</dt><dd>Name of the file</dd>
        <dt>{line}</dt><dd>Line number</dd>
        <dt>{repo}</dt><dd>Full path of the repository</dd>
      </dl>
    </div>
  </SettingsSection>
</template>
