<script setup lang="ts">
// Top app bar: brand mark, search box, profile/login link.
const search = ref('')
const router = useRouter()

function onSubmit(e: Event) {
  e.preventDefault()
  if (!search.value.trim()) return
  router.push({ path: '/search', query: { q: search.value.trim() } })
}

const auth = useAuthStore()
</script>

<template>
  <header class="sticky top-0 z-30 bg-neutral-950/80 backdrop-blur border-b border-neutral-900">
    <div class="h-14 px-4 md:px-6 flex items-center gap-3">
      <NuxtLink to="/" class="text-lg font-semibold tracking-tight shrink-0">
        Fyphost
      </NuxtLink>

      <form class="flex-1 max-w-xl" @submit="onSubmit">
        <input
          v-model="search"
          type="search"
          placeholder="Search your library"
          class="w-full bg-neutral-900 border border-neutral-800 rounded-full px-4 py-2 text-sm
                 placeholder:text-neutral-500 focus:outline-none focus:border-brand-500"
        >
      </form>

      <NuxtLink
        v-if="!auth.isAuthenticated"
        to="/login"
        class="text-sm font-medium text-neutral-300 hover:text-white"
      >
        Sign in
      </NuxtLink>
      <button
        v-else
        class="size-8 rounded-full bg-brand-600 text-sm font-semibold"
        :title="auth.user?.email"
      >
        {{ auth.user?.email?.[0]?.toUpperCase() }}
      </button>
    </div>
  </header>
</template>
