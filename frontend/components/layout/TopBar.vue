<script setup lang="ts">
// Sticky glassmorphic top bar.
//   - Brand mark (left)
//   - Search (center, full-width on md+, expandable on mobile)
//   - Auth/profile control (right)
//
// Behavior preserved: search submits to /search?q=...

const search = ref('')
const router = useRouter()
const auth = useAuthStore()

function onSubmit(e: Event) {
  e.preventDefault()
  const q = search.value.trim()
  if (!q) return
  router.push({ path: '/search', query: { q } })
}

async function logout() {
  await auth.logout()
  router.push('/')
}

const menuOpen = ref(false)
</script>

<template>
  <header
    class="sticky top-0 z-30 fy-glass border-b"
  >
    <div class="mx-auto flex h-16 max-w-7xl items-center gap-3 px-4 sm:px-6 lg:px-10">
      <!-- Brand -->
      <NuxtLink
        to="/"
        class="flex shrink-0 items-center gap-2 select-none"
      >
        <span class="grid place-items-center size-8 rounded-xl bg-blue-600 text-white shadow-sm">
          <svg viewBox="0 0 24 24" fill="none" class="size-4">
            <path d="M5 7h14M5 12h10M5 17h7" stroke="currentColor" stroke-width="2" stroke-linecap="round"/>
          </svg>
        </span>
        <span class="hidden sm:inline text-lg font-semibold tracking-tight text-slate-900">
          Fyphost
        </span>
      </NuxtLink>

      <!-- Search -->
      <form
        class="flex-1 mx-1 sm:mx-4 max-w-2xl"
        role="search"
        @submit="onSubmit"
      >
        <label class="sr-only" for="topbar-search">Search</label>
        <div class="relative">
          <span class="pointer-events-none absolute inset-y-0 left-3 flex items-center text-slate-400">
            <svg viewBox="0 0 24 24" fill="none" class="size-5">
              <circle cx="11" cy="11" r="7" stroke="currentColor" stroke-width="1.6"/>
              <path d="m20 20-3.5-3.5" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"/>
            </svg>
          </span>
          <input
            id="topbar-search"
            v-model="search"
            type="search"
            placeholder="Search your library…"
            autocomplete="off"
            class="w-full rounded-xl bg-slate-100/80 hover:bg-slate-100 focus:bg-white
                   border-2 border-transparent ring-4 ring-transparent
                   focus:border-blue-500 focus:ring-blue-100
                   pl-10 pr-3 py-2.5 text-sm text-slate-900 placeholder:text-slate-400
                   focus:outline-none transition"
          >
        </div>
      </form>

      <!-- Right side -->
      <div class="flex shrink-0 items-center gap-2">
        <NuxtLink
          to="/"
          class="hidden md:fy-btn-secondary md:inline-flex"
        >
          <svg viewBox="0 0 24 24" fill="none" class="size-4">
            <path d="M12 5v14M5 12h14" stroke="currentColor" stroke-width="2" stroke-linecap="round"/>
          </svg>
          New media
        </NuxtLink>

        <template v-if="!auth.isAuthenticated">
          <NuxtLink to="/login" class="fy-btn-primary">
            Sign in
          </NuxtLink>
        </template>

        <template v-else>
          <div class="relative">
            <button
              type="button"
              class="grid size-9 place-items-center rounded-full bg-blue-600 text-sm font-semibold text-white
                     ring-2 ring-white shadow-sm hover:ring-blue-100 transition"
              :title="auth.user?.email"
              @click="menuOpen = !menuOpen"
            >
              {{ auth.user?.email?.[0]?.toUpperCase() }}
            </button>
            <div
              v-if="menuOpen"
              class="absolute right-0 mt-2 w-56 fy-card p-2 shadow-lg z-40"
              @click.outside="menuOpen = false"
            >
              <p class="px-3 py-2 text-xs text-slate-500 truncate">
                {{ auth.user?.email }}
              </p>
              <NuxtLink
                to="/library"
                class="block rounded-lg px-3 py-2 text-sm text-slate-700 hover:bg-slate-50"
                @click="menuOpen = false"
              >
                My library
              </NuxtLink>
              <button
                type="button"
                class="w-full text-left rounded-lg px-3 py-2 text-sm text-slate-700 hover:bg-slate-50"
                @click="logout(); menuOpen = false"
              >
                Sign out
              </button>
            </div>
          </div>
        </template>
      </div>
    </div>
  </header>
</template>
