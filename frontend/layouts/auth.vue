<script setup lang="ts">
// Minimal centred shell for /login and similar.
</script>

<template>
  <div class="min-h-full flex flex-col items-center justify-center px-6">
    <div class="w-full max-w-sm">
      <NuxtLink to="/" class="block mb-8 text-center text-2xl font-semibold tracking-tight">
        Fyphost
      </NuxtLink>
      <slot />
    </div>
  </div>
</template>
