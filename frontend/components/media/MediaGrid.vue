<script setup lang="ts">
defineProps<{ title?: string }>()
</script>

<template>
  <section>
    <h2 v-if="title" class="text-sm font-semibold text-neutral-400 mb-3">{{ title }}</h2>
    <div class="grid gap-4 grid-cols-2 sm:grid-cols-3 md:grid-cols-4 xl:grid-cols-5">
      <slot />
    </div>
  </section>
</template>
