<script setup lang="ts">
defineProps<{ quality: string }>()
</script>

<template>
  <span
    class="inline-flex shrink-0 items-center rounded-md
           bg-blue-50 px-1.5 py-0.5
           text-[10px] font-semibold tracking-wide text-blue-700
           ring-1 ring-blue-100"
  >
    {{ quality }}
  </span>
</template>
