<script setup lang="ts">
const tabs = [
  { to: '/',        label: 'Home' },
  { to: '/library', label: 'Library' },
  { to: '/search',  label: 'Search' }
]
</script>

<template>
  <nav class="fixed bottom-0 inset-x-0 z-40 border-t border-neutral-900 bg-neutral-950/95 backdrop-blur">
    <div class="grid grid-cols-3">
      <NuxtLink
        v-for="t in tabs"
        :key="t.to"
        :to="t.to"
        class="flex flex-col items-center justify-center py-3 text-xs text-neutral-400"
        active-class="text-white"
      >
        <span>{{ t.label }}</span>
      </NuxtLink>
    </div>
  </nav>
</template>
