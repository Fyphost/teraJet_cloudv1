<script setup lang="ts">
// Default app shell. Light cloud-storage layout:
//   - sticky glass TopBar
//   - persistent Sidebar on md+
//   - bottom MobileNav on phones
//
// Pages render inside <main>; the chrome stays consistent across routes.
</script>

<template>
  <div class="min-h-full flex flex-col bg-slate-50 text-slate-900">
    <TopBar />

    <div class="flex flex-1 min-h-0">
      <Sidebar class="hidden md:flex" />

      <main
        class="flex-1 min-w-0
               px-4 sm:px-6 lg:px-10
               pt-4 md:pt-8
               pb-24 md:pb-12"
      >
        <div class="mx-auto w-full max-w-6xl">
          <slot />
        </div>
      </main>
    </div>

    <MobileNav class="md:hidden" />
  </div>
</template>
