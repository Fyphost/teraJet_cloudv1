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
  <div class="space-y-8">
    <!-- Header -->
    <header class="flex flex-col sm:flex-row sm:items-end sm:justify-between gap-3">
      <div>
        <h1 class="text-2xl sm:text-3xl font-semibold tracking-tight text-slate-900">
          My Library
        </h1>
        <p class="mt-1 text-sm text-slate-500">
          {{ lib.total }} saved {{ lib.total === 1 ? 'item' : 'items' }} · streamed from your personal cloud
        </p>
      </div>

      <NuxtLink to="/" class="fy-btn-primary self-start sm:self-auto">
        <svg viewBox="0 0 24 24" fill="none" class="size-4">
          <path d="M12 5v14M5 12h14" stroke="currentColor" stroke-width="2" stroke-linecap="round"/>
        </svg>
        Add new media
      </NuxtLink>
    </header>

    <!-- Not signed in -->
    <div
      v-if="!auth.isAuthenticated"
      class="fy-card p-8 sm:p-10 text-center"
    >
      <span class="grid size-12 mx-auto place-items-center rounded-2xl bg-blue-50 text-blue-600">
        <svg viewBox="0 0 24 24" fill="none" class="size-6">
          <path d="M16 11V7a4 4 0 1 0-8 0v4M5 11h14a1 1 0 0 1 1 1v8a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1v-8a1 1 0 0 1 1-1Z" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/>
        </svg>
      </span>
      <h2 class="mt-4 text-lg font-semibold text-slate-900">
        Sign in to see your library
      </h2>
      <p class="mt-1 text-sm text-slate-500">
        Your saved media is private to your account.
      </p>
      <NuxtLink to="/login" class="fy-btn-primary mt-5">Sign in</NuxtLink>
    </div>

    <!-- Items -->
    <MediaGrid v-else-if="lib.items.length">
      <div v-for="item in lib.items" :key="item.id" class="space-y-2">
        <MediaCard
          :to="`/media/${item.id}`"
          :title="item.media.name"
          :thumbnail="item.thumbnail_url"
          :quality="item.quality"
        />
        <button
          type="button"
          class="text-xs font-medium text-slate-500 hover:text-rose-600 transition"
          @click="remove(item.id)"
        >
          Delete
        </button>
      </div>
    </MediaGrid>

    <!-- Loading -->
    <MediaGrid v-else-if="lib.pending">
      <MediaSkeleton v-for="n in 8" :key="n" />
    </MediaGrid>

    <!-- Empty -->
    <div v-else class="fy-card p-8 sm:p-10 text-center">
      <span class="grid size-12 mx-auto place-items-center rounded-2xl bg-blue-50 text-blue-600">
        <svg viewBox="0 0 24 24" fill="none" class="size-6">
          <path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V7Z" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"/>
        </svg>
      </span>
      <h2 class="mt-4 text-lg font-semibold text-slate-900">
        Nothing saved yet
      </h2>
      <p class="mt-1 text-sm text-slate-500">
        Paste a TeraBox URL on the dashboard, pick a quality, and it will land here.
      </p>
      <NuxtLink to="/" class="fy-btn-primary mt-5">Go to dashboard</NuxtLink>
    </div>

    <!-- Pagination -->
    <div v-if="lib.items.length < lib.total" class="flex justify-center">
      <button
        type="button"
        class="fy-btn-secondary"
        :disabled="lib.pending"
        @click="lib.loadMore"
      >
        {{ lib.pending ? 'Loading…' : 'Load more' }}
      </button>
    </div>
  </div>
</template>
