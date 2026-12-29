<script setup lang="ts">
import { useId } from "vue";

const hole = useId();
</script>

<template>
  <svg viewBox="0 0 16 16" width="18" height="18" aria-hidden="true">
    <mask :id="hole" maskUnits="userSpaceOnUse" x="0" y="0" width="16" height="16">
      <rect width="16" height="16" fill="#fff" /><circle cx="8" cy="8" r="1.85" fill="#000" />
    </mask>
    <g fill="currentColor" :mask="`url(#${hole})`">
      <circle cx="8" cy="8" r="4.6" />
      <rect v-for="turn in 8" :key="turn" x="6.9" y="1.3" width="2.2" height="2.8" :transform="`rotate(${turn * 45} 8 8)`" />
    </g>
  </svg>
</template>
