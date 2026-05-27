<script setup lang="ts">
// Drive-style chrome: top bar, desktop sidebar (>= md), mobile bottom nav.
</script>

<template>
  <div class="min-h-full flex flex-col">
    <TopBar />

    <div class="flex flex-1 min-h-0">
      <Sidebar class="hidden md:flex" />
      <main class="flex-1 min-w-0 px-4 md:px-8 py-4 md:py-8 pb-24 md:pb-8">
        <slot />
      </main>
    </div>

    <MobileNav class="md:hidden" />
  </div>
</template>
