<script setup lang="ts">
defineProps<{ quality: string }>()
</script>

<template>
  <span class="shrink-0 rounded-md bg-neutral-800 px-1.5 py-0.5 text-[10px] font-medium tracking-wide text-neutral-300">
    {{ quality }}
  </span>
</template>
