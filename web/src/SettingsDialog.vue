<script setup lang="ts">
import { nextTick, onMounted, ref } from "vue";
import { api, type Settings } from "./api";
import EditorSetting from "./EditorSetting.vue";
import GearIcon from "./GearIcon.vue";
import SettingsSection from "./SettingsSection.vue";
import { sizes } from "./text";
import { themes, type Theme } from "./theme";

const props = defineProps<{ settings: Settings; /** The pane is wide enough for two sides. */ roomy: boolean }>();
const emit = defineEmits<{ change: [change: Partial<Settings>]; editor: [command: string, args: string[]]; close: [] }>();

const dialog = ref<HTMLDialogElement>();
onMounted(() => dialog.value!.showModal());

function setRows(event: Event) {
  const box = event.target as HTMLInputElement;
  const rows = box.value ? Math.min(Math.max(Math.round(Number(box.value)), 1), 100) : props.settings.commitRows;
  box.value = String(rows);
  if (rows !== props.settings.commitRows) emit("change", { commitRows: rows });
}

const explaining = ref(false);

const about = ref(false);
const version = ref("");
const swap = ref<HTMLButtonElement>();
async function turn() {
  about.value = !about.value;
  if (about.value) api.version().then((v) => (version.value = v), () => (version.value = "unknown"));
  await nextTick();
  swap.value?.focus();
}
</script>

<template>
  <dialog ref="dialog" class="confirm settings" aria-labelledby="settings-title" @close="emit('close')">
    <h2 id="settings-title"><template v-if="about"><img src="/favicon.svg" alt="" /><span>About diffgrip</span></template><template v-else><GearIcon /><span>Settings</span></template></h2>
    <section v-if="about">
      <dl class="about">
        <dt>Version</dt><dd>{{ version }}</dd>
        <dt>Repo</dt><dd><a href="https://github.com/bayashi/diffgrip" target="_blank" rel="noreferrer">github.com/bayashi/diffgrip</a></dd>
        <dt>Author</dt><dd><a href="https://github.com/bayashi" target="_blank" rel="noreferrer">Dai Okabayashi</a></dd>
        <dt>License</dt><dd><a href="https://github.com/bayashi/diffgrip/blob/main/LICENSE" target="_blank" rel="noreferrer">The Artistic License 2.0</a></dd>
      </dl>
    </section>
    <template v-else>
      <SettingsSection title="Diff">
        <div class="scopes" role="group" aria-label="Diff view">
          <button :aria-pressed="settings.diffView === 'unified'" @click="emit('change', { diffView: 'unified' })">Unified</button>
          <button :aria-pressed="settings.diffView === 'split'" @click="emit('change', { diffView: 'split' })">Split</button>
        </div>
        <p v-if="settings.diffView === 'split' && !roomy" class="narrow">The window is too narrow for Split now.</p>
        <label class="check">
          <input type="checkbox" :checked="settings.ignoreSpace" @change="emit('change', { ignoreSpace: ($event.target as HTMLInputElement).checked })" />
          Ignore whitespace changes
        </label>
        <label class="check">
          <input type="checkbox" :checked="settings.stickyHeader" @change="emit('change', { stickyHeader: ($event.target as HTMLInputElement).checked })" />
          Sticky headers
        </label>
      </SettingsSection>
      <SettingsSection title="Repository">
        <label class="check">
          <input type="checkbox" :checked="settings.allFiles" @change="emit('change', { allFiles: ($event.target as HTMLInputElement).checked })" />
          Show all files by default
        </label>
        <label class="value-row">
          Commits shown without scrolling
          <input type="number" min="1" max="100" :value="settings.commitRows" @change="setRows" />
        </label>
        <label class="check">
          <input type="checkbox" :checked="settings.fetchOnReload" aria-describedby="fetch-note" @change="emit('change', { fetchOnReload: ($event.target as HTMLInputElement).checked })" />
          <span>Run <code>git fetch</code> with the reload button</span>
        </label>
        <p class="note">
          <span id="fetch-note">Use only with repositories you cloned yourself or trust.</span>
          <button class="help" aria-label="Why only these repositories" :aria-expanded="explaining" aria-controls="fetch-help" @click="explaining = !explaining">?</button>
        </p>
        <p v-show="explaining" id="fetch-help" class="why"><code>git fetch</code> can run commands that a repository's own Git configuration sets. Do not turn this on unless you cloned your repositories yourself or trust what is in them.</p>
      </SettingsSection>
      <SettingsSection title="Behavior">
        <label class="check">
          <input type="checkbox" :checked="settings.showSpaces" @change="emit('change', { showSpaces: ($event.target as HTMLInputElement).checked })" />
          Show spaces and tabs
        </label>
        <label class="check">
          <input type="checkbox" :checked="settings.markUnseen" @change="emit('change', { markUnseen: ($event.target as HTMLInputElement).checked })" />
          Mark invisible characters
        </label>
        <label class="check">
          <input type="checkbox" :checked="settings.editBinary" @change="emit('change', { editBinary: ($event.target as HTMLInputElement).checked })" />
          Show "Open in Editor" for binaries
        </label>
        <label class="value-row">
          Tab Action Location
          <select :value="settings.tabAction" @change="emit('change', { tabAction: ($event.target as HTMLSelectElement).value as Settings['tabAction'] })">
            <option value="left">Left</option>
            <option value="right">Right</option>
            <option value="menu">Menu only</option>
          </select>
        </label>
      </SettingsSection>
      <EditorSetting @save="(command, args) => emit('editor', command, args)" />
      <SettingsSection title="Color Theme">
        <select aria-label="Color Theme" :value="settings.theme" @change="emit('change', { theme: ($event.target as HTMLSelectElement).value as Theme })">
          <option v-for="t in themes" :key="t.id" :value="t.id">{{ t.name }}</option>
        </select>
      </SettingsSection>
      <SettingsSection title="Font Size">
        <div class="samples" aria-hidden="true">
          <span
            v-for="(s, i) in sizes" :key="s" :class="{ now: s === settings.fontSize }"
            :style="{ left: `${(i / (sizes.length - 1)) * 100}%` }" @click="emit('change', { fontSize: s })"
          >{{ s }}px</span>
        </div>
        <input
          aria-label="Font Size" type="range" :min="sizes[0]" :max="sizes.at(-1)" :value="settings.fontSize" :aria-valuetext="`${settings.fontSize} pixels`"
          :style="{ '--at': (settings.fontSize - sizes[0]!) / (sizes.at(-1)! - sizes[0]!) }"
          @input="emit('change', { fontSize: Number(($event.target as HTMLInputElement).value) })"
        />
      </SettingsSection>
    </template>
    <button :key="String(about)" ref="swap" class="swap" @click="turn">{{ about ? "Back to Settings" : "About diffgrip" }}</button>
    <!-- Last, so that the first setting has the focus when this opens. -->
    <button class="close" aria-label="Close" @click="dialog!.close()">
      <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" aria-hidden="true"><path d="M5 5l14 14M19 5L5 19" /></svg>
    </button>
  </dialog>
</template>
