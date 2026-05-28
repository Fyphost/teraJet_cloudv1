<script setup lang="ts">
// Persistent desktop sidebar. Mirrors a Drive-style nav:
//   - "Add new media" CTA (routes to /)
//   - primary destinations
//   - storage usage hint footer
//
// Active route gets blue tinted state via NuxtLink active-class.

const items = [
  {
    to: '/',
    label: 'Dashboard',
    icon: 'M3 11.5 12 4l9 7.5M5 10v10h14V10'
  },
  {
    to: '/library',
    label: 'My Library',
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
  <aside
    class="w-64 shrink-0 border-r border-slate-200 bg-white px-4 py-6
           flex-col gap-3 sticky top-16 h-[calc(100vh-4rem)]"
  >
    <NuxtLink
      to="/"
      class="fy-btn-primary w-full justify-center !py-3 !text-sm"
    >
      <svg viewBox="0 0 24 24" fill="none" class="size-4">
        <path d="M12 5v14M5 12h14" stroke="currentColor" stroke-width="2" stroke-linecap="round"/>
      </svg>
      Add new media
    </NuxtLink>

    <nav class="mt-2 flex flex-col gap-1">
      <NuxtLink
        v-for="item in items"
        :key="item.to"
        :to="item.to"
        class="group flex items-center gap-3 rounded-xl px-3 py-2.5
               text-sm font-medium text-slate-600 hover:bg-slate-50 hover:text-slate-900
               transition"
        active-class="!bg-blue-50 !text-blue-700"
      >
        <svg viewBox="0 0 24 24" fill="none" class="size-5 shrink-0">
          <path :d="item.icon" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/>
        </svg>
        <span class="truncate">{{ item.label }}</span>
      </NuxtLink>
    </nav>

    <!-- Footer hint -->
    <div class="mt-auto rounded-2xl border border-slate-200 bg-slate-50 p-4">
      <p class="text-xs font-medium text-slate-700">Free tier</p>
      <p class="mt-1 text-xs text-slate-500">
        Personal cloud streaming, no ads, no fake download buttons.
      </p>
    </div>
  </aside>
</template>
