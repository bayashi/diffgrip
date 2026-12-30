<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, shallowRef, watch } from "vue";
import type { DiffFile, FileSizes, Side } from "./api";
import { hasImage, isSvg, MAX_IMAGE, sizesText } from "./binary";

const props = defineProps<{
  file: DiffFile;
  sizes: () => Promise<FileSizes>;
  imageUrl: (side: Side) => string;
}>();

const root = ref<HTMLElement>();
const near = ref(false);
const sizes = shallowRef<FileSizes>();
const pixels = reactive<Partial<Record<Side, string>>>({});
const broken = reactive<Partial<Record<Side, boolean>>>({});

let asked = 0;
async function read() {
  const mine = ++asked;
  const got = await props.sizes().catch(() => undefined); // the rest is still useful
  if (mine !== asked) return;
  for (const side of ["old", "new"] as const) delete pixels[side], delete broken[side];
  sizes.value = got;
}

let watcher: IntersectionObserver | undefined;
onMounted(() => {
  watcher = new IntersectionObserver((seen) => {
    if (!seen.some((e) => e.isIntersecting)) return;
    watcher!.disconnect();
    near.value = true;
    void read();
  }, { root: root.value!.closest("main"), rootMargin: "600px 0px" });
  watcher.observe(root.value!);
});
onBeforeUnmount(() => {
  asked++;
  watcher?.disconnect();
});
watch(() => props.file.hash, () => {
  if (near.value) void read();
});

const images = computed(() => {
  const s = sizes.value;
  if (!s) return [];
  return (["old", "new"] as const)
    .map((side) => ({ side, bytes: s[side], name: side === "old" ? "Before" : "After", path: side === "old" ? (props.file.oldPath ?? props.file.path) : props.file.path }))
    .filter((i) => i.bytes !== undefined && hasImage(i.path))
    .map((i) => ({ ...i, bytes: i.bytes!, svg: isSvg(i.path) }));
});
function loaded(side: Side, svg: boolean, e: Event) {
  const img = e.target as HTMLImageElement;
  const { naturalWidth: w, naturalHeight: h } = img;
  pixels[side] = `${w} × ${h}`;
  // An SVG without width and height would fill the pane, and an icon can be too
  // small to compare. 480 is the most that the style allows for any image.
  if (svg && w && h) img.style.width = `${(w / h) * Math.min(480, Math.max(200, h))}px`;
}
</script>

<template>
  <div ref="root">
    <p v-if="file.binary" class="note">Binary file<template v-if="sizes && sizesText(sizes)">, {{ sizesText(sizes) }}</template></p>
    <div v-if="images.length" class="images" :class="{ first: !file.binary }">
      <figure v-for="i in images" :key="i.side">
        <figcaption>
          <strong>{{ i.name }}</strong>
          <!-- Browsers make up pixels for an SVG that has no width and height. -->
          <span v-if="pixels[i.side] && !i.svg">{{ pixels[i.side] }}</span>
        </figcaption>
        <p v-if="i.bytes > MAX_IMAGE">This image is larger than 20 MB.</p>
        <p v-else-if="broken[i.side]">Could not show this image.</p>
        <img v-else :key="file.hash" :src="imageUrl(i.side)" :alt="`${file.path}, ${i.name.toLowerCase()}`" @load="loaded(i.side, i.svg, $event)" @error="broken[i.side] = true" />
      </figure>
    </div>
  </div>
</template>
