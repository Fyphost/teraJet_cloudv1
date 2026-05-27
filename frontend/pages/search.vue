<script setup lang="ts">
const route = useRoute()
const lib = useLibraryStore()

const q = computed(() => String(route.query.q || '').trim())

watch(q, async (nq) => {
  lib.query = nq
  await lib.fetch(true)
}, { immediate: true })
</script>

<template>
  <div class="space-y-6">
    <h1 class="text-xl font-semibold tracking-tight">
      Search results for <span class="text-brand-400">{{ q || '…' }}</span>
    </h1>

    <MediaGrid v-if="lib.items.length">
      <MediaCard
        v-for="item in lib.items"
        :key="item.id"
        :to="`/media/${item.id}`"
        :title="item.media.name"
        :thumbnail="item.thumbnail_url"
        :quality="item.quality"
      />
    </MediaGrid>

    <p v-else-if="!lib.pending" class="text-sm text-neutral-400">
      No matching saved media.
    </p>
  </div>
</template>
