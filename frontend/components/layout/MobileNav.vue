<script setup lang="ts">
// Bottom-aligned mobile nav. White glass surface, 3 primary destinations.
// Touch targets are 56px tall to satisfy iOS HIG and Android Material specs.

const tabs = [
  {
    to: '/',
    label: 'Home',
    icon: 'M3 11.5 12 4l9 7.5M5 10v10h14V10'
  },
  {
    to: '/library',
    label: 'Library',
    icon: 'M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V7Z'
  },
  {
    to: '/search',
    label: 'Search',
    icon: 'M11 4a7 7 0 1 1 0 14 7 7 0 0 1 0-14Zm9 16-3.5-3.5'
  }
]
</script>

<template>
  <nav
    class="fixed inset-x-0 bottom-0 z-40 fy-glass border-t pb-[env(safe-area-inset-bottom)]"
    aria-label="Primary"
  >
    <ul class="grid grid-cols-3">
      <li v-for="t in tabs" :key="t.to">
        <NuxtLink
          :to="t.to"
          class="group flex h-14 flex-col items-center justify-center gap-0.5
                 text-xs font-medium text-slate-500 hover:text-slate-700 transition"
          active-class="!text-blue-600"
        >
          <svg viewBox="0 0 24 24" fill="none" class="size-6">
            <path :d="t.icon" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/>
          </svg>
          <span>{{ t.label }}</span>
        </NuxtLink>
      </li>
    </ul>
  </nav>
</template>
