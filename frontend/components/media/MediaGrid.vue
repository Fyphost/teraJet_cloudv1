<script setup lang="ts">
defineProps<{ title?: string; subtitle?: string }>()
</script>

<template>
  <section>
    <header v-if="title || subtitle" class="mb-4">
      <h2 v-if="title" class="text-base font-semibold text-slate-900">
        {{ title }}
      </h2>
      <p v-if="subtitle" class="text-sm text-slate-500">{{ subtitle }}</p>
    </header>

    <div
      class="grid gap-5
             grid-cols-2 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5"
    >
      <slot />
    </div>
  </section>
</template>
