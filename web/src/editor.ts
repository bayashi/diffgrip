import { computed, ref } from "vue";
import { api, type Editor } from "./api";

export const editor = ref<Editor>({ command: "", args: [], problem: "" });
export const loadEditor = async () => void (editor.value = await api.editor());
export async function saveEditor(command: string, args: string[]) {
  await api.setEditor(command, args);
  await loadEditor();
}

export const hasEditor = computed(() => !!editor.value.command);
