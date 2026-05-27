<script setup lang="ts">
defineProps<{
  to: string
  thumbnail?: string
  title: string
  subtitle?: string
  quality?: string
}>()
</script>

<template>
  <NuxtLink :to="to" class="group block">
    <div class="aspect-video w-full overflow-hidden rounded-xl bg-neutral-900 border border-neutral-800">
      <img
        v-if="thumbnail"
        :src="thumbnail"
        loading="lazy"
        class="size-full object-cover transition group-hover:scale-[1.02]"
        alt=""
      >
    </div>
    <div class="mt-2 flex items-start justify-between gap-2">
      <div class="min-w-0">
        <p class="truncate text-sm font-medium">{{ title }}</p>
        <p v-if="subtitle" class="truncate text-xs text-neutral-500">{{ subtitle }}</p>
      </div>
      <QualityBadge v-if="quality" :quality="quality" />
    </div>
  </NuxtLink>
</template>
