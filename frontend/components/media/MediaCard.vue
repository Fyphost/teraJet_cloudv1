<script setup lang="ts">
// Premium media card. White surface, hover elevation, play overlay,
// quality pill, clean typography. Props match the existing API; nothing
// in calling code needs to change.

defineProps<{
  to: string
  thumbnail?: string
  title: string
  subtitle?: string
  quality?: string
}>()
</script>

<template>
  <NuxtLink
    :to="to"
    class="group block fy-card overflow-hidden
           transition-all duration-200
           hover:shadow-lg hover:-translate-y-0.5
           focus-visible:outline-none focus-visible:ring-4 focus-visible:ring-blue-100"
  >
    <!-- Thumbnail -->
    <div class="relative aspect-video w-full bg-slate-100 overflow-hidden">
      <img
        v-if="thumbnail"
        :src="thumbnail"
        loading="lazy"
        decoding="async"
        class="size-full object-cover transition-transform duration-300 ease-out group-hover:scale-[1.04]"
        alt=""
      >
      <div
        v-else
        class="size-full grid place-items-center text-slate-300"
      >
        <svg viewBox="0 0 24 24" fill="none" class="size-10">
          <rect x="3" y="5" width="18" height="14" rx="2" stroke="currentColor" stroke-width="1.6"/>
          <path d="M3 17l5-5 4 4 3-3 6 6" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/>
          <circle cx="9" cy="10" r="1.5" fill="currentColor"/>
        </svg>
      </div>

      <!-- Hover gradient -->
      <div
        class="pointer-events-none absolute inset-0
               bg-gradient-to-t from-slate-900/40 via-slate-900/0 to-slate-900/0
               opacity-0 group-hover:opacity-100 transition-opacity duration-200"
      />

      <!-- Play overlay -->
      <div
        class="pointer-events-none absolute inset-0 grid place-items-center
               opacity-0 group-hover:opacity-100
               transition-opacity duration-200"
      >
        <span class="grid size-12 place-items-center rounded-full bg-white/95 text-blue-600 shadow-lg">
          <svg viewBox="0 0 24 24" fill="currentColor" class="size-5 translate-x-[1px]">
            <path d="M8 5.5v13a1 1 0 0 0 1.55.83l9.5-6.5a1 1 0 0 0 0-1.66l-9.5-6.5A1 1 0 0 0 8 5.5Z"/>
          </svg>
        </span>
      </div>

      <!-- Quality badge (top-right) -->
      <span
        v-if="quality"
        class="absolute right-2 top-2
               inline-flex items-center rounded-md
               bg-white/90 backdrop-blur px-1.5 py-0.5
               text-[10px] font-semibold tracking-wide text-slate-700
               ring-1 ring-slate-200 shadow-sm"
      >
        {{ quality }}
      </span>
    </div>

    <!-- Body -->
    <div class="px-4 py-3">
      <p class="truncate text-sm font-semibold text-slate-900">
        {{ title }}
      </p>
      <p
        v-if="subtitle"
        class="mt-0.5 truncate text-xs text-slate-500"
      >
        {{ subtitle }}
      </p>
    </div>
  </NuxtLink>
</template>
