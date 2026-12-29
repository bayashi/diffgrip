<template>
  <svg viewBox="0 0 16 16" width="16" height="16" fill="currentColor" aria-hidden="true">
    <circle v-for="y in [3, 8, 13]" :key="y" cx="8" :cy="y" r="1.6" />
  </svg>
</template>
