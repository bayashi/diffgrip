<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from "vue";
import { api, type Session, type Settings } from "./api";
import ConfirmDialog from "./ConfirmDialog.vue";
import { vCloseMenu, vSelectText } from "./directives";
import MenuIcon from "./MenuIcon.vue";

const props = defineProps<{ sessions: Session[]; /** IDs, like current and target. */ unseen: string[]; current: string; target?: string; openCount: number; resolvedCount: number; /** Where each tab has its remove button. */ action: Settings["tabAction"] }>();
const emit = defineEmits<{ select: [id: string]; create: []; rename: [id: string, name: string]; move: [id: string, before: string]; remove: [id: string] }>();

const menu = ref(false);
const flip = ref(false); // the menu opens to the left, near the right edge of the window
const open = computed(() => props.sessions.find((p) => p.id === props.current));
function toggleMenu(e: MouseEvent) {
  flip.value = (e.currentTarget as HTMLElement).getBoundingClientRect().left > window.innerWidth - 280;
  menu.value = !menu.value;
}
const removing = ref<Session>(); // to confirm
const counts = ref<{ open: number; resolved: number }>(); // of the comments in that session, undefined when unknown
async function askRemove(p: Session) {
  menu.value = false;
  counts.value = { open: props.openCount, resolved: props.resolvedCount };
  removing.value = p;
  if (p.id === props.current) return;
  counts.value = { open: 0, resolved: 0 };
  const found = await api.sessionComments(p.id).catch(() => undefined);
  if (removing.value === p) counts.value = found && { open: Object.values(found.counts).reduce((a, b) => a + b, 0), resolved: found.resolved };
}
const renaming = ref(""); // ID of the session whose tab has the field
const name = ref("");

function start(p: Session) {
  menu.value = false;
  renaming.value = p.id;
  name.value = p.name;
}
const close = () => (renaming.value = "");
function leave() {
  // The tabs move when the field closes, so a click on one must finish first.
  if (pressed) window.addEventListener("pointerup", () => setTimeout(close), { once: true });
  else close();
}
function save() {
  const to = name.value.trim();
  if (!to) return;
  if (renaming.value && to !== props.sessions.find((p) => p.id === renaming.value)?.name) emit("rename", renaming.value, to);
  close();
}
let pressed = false;
const presses = new AbortController();
for (const [type, down] of [["pointerdown", true], ["pointerup", false], ["pointercancel", false]] as const)
  window.addEventListener(type, () => (pressed = down), { capture: true, signal: presses.signal });
onBeforeUnmount(() => presses.abort());

// Pointer events, because some browsers do not start drag and drop from a button.
const bar = ref<HTMLElement>();
const held = ref<{ id: string; dx: number; dy: number }>();
const spot = ref<{ id: string; after: boolean }>();
let dragged = false; // the click after a drag must not switch sessions
let stop: AbortController | undefined;

function hold(p: string, e: PointerEvent) {
  dragged = false;
  if (e.button || e.pointerType === "touch") return;
  stop?.abort();
  stop = new AbortController();
  const on = { signal: stop.signal };
  const start = { x: e.clientX, y: e.clientY };
  const move = (m: PointerEvent) => {
    const dx = m.clientX - start.x;
    const dy = m.clientY - start.y;
    if (!dragged && Math.hypot(dx, dy) < 6) return;
    dragged = true;
    menu.value = false;
    held.value = { id: p, dx, dy };
    find(m.clientX, m.clientY);
  };
  window.addEventListener("pointermove", move, on);
  window.addEventListener("pointerup", () => drop(true), on);
  window.addEventListener("pointercancel", () => drop(false), on);
  window.addEventListener("keydown", (k) => k.key === "Escape" && drop(false), on);
}
function find(x: number, y: number) {
  const tabs = [...bar.value!.querySelectorAll<HTMLElement>("[data-session]")].filter((t) => t.dataset.session !== held.value!.id);
  const rows = tabs.map((t) => ({ id: t.dataset.session!, r: t.getBoundingClientRect() })).filter(({ r }) => y >= r.top - 6 && y <= r.bottom + 4);
  const hit = rows.find(({ r }) => x < r.right) ?? rows.at(-1);
  spot.value = hit && { id: hit.id, after: x > (hit.r.left + hit.r.right) / 2 };
}
function drop(save: boolean) {
  stop?.abort();
  const id = held.value?.id;
  const at = spot.value;
  held.value = spot.value = undefined;
  if (!save || !id || !at) return;
  const ids = props.sessions.map((p) => p.id);
  const rest = ids.filter((p) => p !== id);
  const before = rest[rest.indexOf(at.id) + (at.after ? 1 : 0)] ?? "";
  if (before !== (ids[ids.indexOf(id) + 1] ?? "")) emit("move", id, before);
}
const select = (p: string) => dragged || emit("select", p);
onBeforeUnmount(() => stop?.abort());
</script>

<template>
  <nav ref="bar" class="tabs" aria-label="Sessions">
    <div
      v-for="p in sessions" :key="p.id" class="tab"
      :class="[`action-${action}`, { current: p.id === current, target: p.id === target, held: p.id === held?.id, before: p.id === spot?.id && !spot.after, after: p.id === spot?.id && spot.after }]"
      :style="p.id === held?.id ? { transform: `translate(${held.dx}px, ${held.dy}px)` } : undefined" :data-session="p.id"
    >
      <form v-if="p.id === renaming" @submit.prevent="save">
        <input v-model="name" v-select-text aria-label="Session name" @keydown.esc="close" @blur="leave" />
      </form>
      <template v-else>
        <button class="tab-name" :aria-current="p.id === current" :title="p.name === p.id ? p.id : `${p.name} - ${p.id}`" @pointerdown="hold(p.id, $event)" @click="select(p.id)"><span v-if="unseen.includes(p.id)" class="unseen" role="img" aria-label="New:" />{{ p.name }}</button>
        <button v-if="action !== 'menu'" class="tab-remove" :aria-label="`Remove session ${p.name}`" title="Remove session" @click="askRemove(p)">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3.5" stroke-linecap="round" aria-hidden="true"><path d="M4 4l16 16M20 4L4 20" /></svg>
        </button>
      </template>
    </div>
    <div class="tabs-menu">
      <button class="more" aria-label="Session menu" :aria-expanded="menu" @click="toggleMenu"><MenuIcon /></button>
      <div v-if="menu" v-close-menu="() => (menu = false)" class="menu" :class="{ flip }">
        <button @click="menu = false; emit('create')">+Session</button>
        <template v-if="open">
          <hr />
          <div role="group" :aria-label="open.name">
            <p class="menu-title" :title="open.name">{{ open.name }}</p>
            <button @click="start(open)">Rename</button>
            <button @click="askRemove(open)">Remove</button>
          </div>
        </template>
      </div>
    </div>
    <ConfirmDialog v-if="removing" :title="`Remove session ${removing.name}?`" action="Remove" @confirm="emit('remove', removing.id)" @close="removing = undefined">
      <p>
        This cannot be undone.<br />
        <template v-if="!counts || counts.open || counts.resolved">
          The comments in this session will no longer be shown.<br />
          <template v-if="counts">({{ counts.open }} open, {{ counts.resolved }} resolved)<br /></template>
        </template>
        Your repositories do not change.
      </p>
    </ConfirmDialog>
  </nav>
</template>
