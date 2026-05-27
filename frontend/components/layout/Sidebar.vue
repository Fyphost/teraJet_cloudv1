<script setup lang="ts">
const items = [
  { to: '/',         label: 'Dashboard' },
  { to: '/library',  label: 'Library' },
  { to: '/search',   label: 'Search' }
]
</script>

<template>
  <aside class="w-56 shrink-0 border-r border-neutral-900 px-4 py-6 flex-col gap-2">
    <NuxtLink
      v-for="item in items"
      :key="item.to"
      :to="item.to"
      class="block rounded-lg px-3 py-2 text-sm text-neutral-300 hover:bg-neutral-900 hover:text-white"
      active-class="bg-neutral-900 text-white"
    >
      {{ item.label }}
    </NuxtLink>
  </aside>
</template>
