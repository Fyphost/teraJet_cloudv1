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
  <div class="space-y-8">
    <header>
      <h1 class="text-2xl sm:text-3xl font-semibold tracking-tight text-slate-900">
        <template v-if="q">
          Results for
          <span class="bg-gradient-to-r from-blue-600 to-cyan-500 bg-clip-text text-transparent">
            "{{ q }}"
          </span>
        </template>
        <template v-else>
          Search your library
        </template>
      </h1>
      <p v-if="q" class="mt-1 text-sm text-slate-500">
        {{ lib.total }} match{{ lib.total === 1 ? '' : 'es' }} in your saved media.
      </p>
    </header>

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

    <MediaGrid v-else-if="lib.pending">
      <MediaSkeleton v-for="n in 6" :key="n" />
    </MediaGrid>

    <div v-else class="fy-card p-8 sm:p-10 text-center">
      <span class="grid size-12 mx-auto place-items-center rounded-2xl bg-blue-50 text-blue-600">
        <svg viewBox="0 0 24 24" fill="none" class="size-6">
          <circle cx="11" cy="11" r="7" stroke="currentColor" stroke-width="1.6"/>
          <path d="m20 20-3.5-3.5" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"/>
        </svg>
      </span>
      <p class="mt-4 text-sm text-slate-500">
        No matching saved media. Try a different search term.
      </p>
    </div>
  </div>
</template>
