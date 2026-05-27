<script setup lang="ts">
const lib = useLibraryStore()
const auth = useAuthStore()

onMounted(async () => {
  if (!auth.isAuthenticated) return
  await lib.fetch(true)
})

async function remove(id: string) {
  if (!confirm('Delete this saved media?')) return
  await lib.remove(id)
}
</script>

<template>
  <div class="space-y-6">
    <header class="flex items-end justify-between gap-4">
      <div>
        <h1 class="text-2xl font-semibold tracking-tight">Library</h1>
        <p class="text-sm text-neutral-400">{{ lib.total }} saved {{ lib.total === 1 ? 'item' : 'items' }}</p>
      </div>
    </header>

    <div v-if="!auth.isAuthenticated" class="rounded-xl border border-neutral-800 bg-neutral-900 p-6 text-center">
      <p class="text-sm text-neutral-400 mb-3">Sign in to see your saved media.</p>
      <NuxtLink to="/login" class="inline-block rounded-lg bg-brand-600 hover:bg-brand-500 px-4 py-2 text-sm font-medium">
        Sign in
      </NuxtLink>
    </div>

    <MediaGrid v-else-if="lib.items.length">
      <div v-for="item in lib.items" :key="item.id" class="space-y-2">
        <MediaCard
          :to="`/media/${item.id}`"
          :title="item.media.name"
          :thumbnail="item.thumbnail_url"
          :quality="item.quality"
        />
        <button
          class="text-xs text-neutral-500 hover:text-red-400"
          @click="remove(item.id)"
        >
          Delete
        </button>
      </div>
    </MediaGrid>

    <MediaGrid v-else-if="lib.pending">
      <MediaSkeleton v-for="n in 8" :key="n" />
    </MediaGrid>

    <p v-else class="text-sm text-neutral-400">Nothing saved yet. Paste a TeraBox URL on the dashboard to get started.</p>

    <button
      v-if="lib.items.length < lib.total"
      class="mx-auto block rounded-lg border border-neutral-800 px-4 py-2 text-sm hover:bg-neutral-900"
      :disabled="lib.pending"
      @click="lib.loadMore"
    >
      {{ lib.pending ? 'Loading…' : 'Load more' }}
    </button>
  </div>
</template>
