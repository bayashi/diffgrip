<script setup lang="ts">
import { onMounted, ref } from "vue";
import { api, type Listing } from "./api";
import { errorText } from "./errors";

const props = defineProps<{ session: string; name: string; choices: string[]; note: string; added: string[] }>();
const emit = defineEmits<{ added: [id: string]; close: [] }>();

const dialog = ref<HTMLDialogElement>();
const listing = ref<Listing>();
const path = ref("");
const error = ref("");

async function open(to: string) {
  try {
    listing.value = await api.folders(to);
    path.value = listing.value.path;
    error.value = "";
  } catch (e) {
    error.value = errorText(e);
  }
}
async function add(repo: string) {
  try {
    const { id } = await api.addRepo(props.session, repo);
    error.value = "";
    emit("added", id);
  } catch (e) {
    error.value = errorText(e);
  }
}
onMounted(() => {
  dialog.value!.showModal();
  void open("");
});
</script>

<template>
  <dialog ref="dialog" class="picker" aria-labelledby="picker-title" @close="emit('close')">
    <h2 id="picker-title">Add repositories to {{ name }}</h2>
    <p v-if="note">{{ note }}</p>
    <ul v-if="choices.length" style="height: auto" aria-label="Matching folders">
      <li v-for="c in choices" :key="c">
        <span class="path">{{ c }}</span>
        <button :disabled="added.includes(c)" @click="add(c)">{{ added.includes(c) ? "Added" : "Add" }}</button>
      </li>
    </ul>
    <form @submit.prevent="open(path)">
      <input v-model="path" class="path" aria-label="Folder path" spellcheck="false" />
      <button>Go</button>
      <button type="button" :disabled="!listing?.parent" @click="open(listing!.parent)">Up</button>
    </form>
    <p v-if="error" class="error" role="alert">{{ error }}</p>
    <ul v-if="listing" aria-label="Folders">
      <li v-if="listing.isRepo">
        <span>This folder</span>
        <button :disabled="added.includes(listing.path)" @click="add(listing.path)">{{ added.includes(listing.path) ? "Added" : "Add" }}</button>
      </li>
      <li v-for="f in listing.folders" :key="f.path">
        <button class="folder" @click="open(f.path)">{{ f.name }}</button>
        <button v-if="f.isRepo" :aria-label="`Add ${f.name}`" :disabled="added.includes(f.path)" @click="add(f.path)">
          {{ added.includes(f.path) ? "Added" : "Add" }}
        </button>
      </li>
      <li v-if="!listing.folders.length && !listing.isRepo" class="hint">No folders here</li>
    </ul>
    <footer><button class="primary" @click="dialog!.close()">Done</button></footer>
  </dialog>
</template>
