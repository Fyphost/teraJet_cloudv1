<script setup lang="ts">
// Centered auth shell with a soft hero gradient. Used by /login.
</script>

<template>
  <div class="min-h-full fy-hero-bg flex flex-col items-center justify-center px-4 py-10">
    <div class="w-full max-w-md">
      <NuxtLink
        to="/"
        class="mb-8 flex items-center justify-center gap-2 select-none"
      >
        <span class="grid place-items-center size-8 rounded-xl bg-blue-600 text-white shadow-sm">
          <!-- brand mark -->
          <svg viewBox="0 0 24 24" fill="none" class="size-4">
            <path d="M5 7h14M5 12h10M5 17h7" stroke="currentColor" stroke-width="2" stroke-linecap="round"/>
          </svg>
        </span>
        <span class="text-xl font-semibold tracking-tight text-slate-900">Fyphost</span>
      </NuxtLink>

      <div class="fy-card p-6 sm:p-8 shadow-xl shadow-blue-100/40">
        <slot />
      </div>

      <p class="mt-6 text-center text-xs text-slate-500">
        By continuing you agree to the Fyphost terms and privacy policy.
      </p>
    </div>
  </div>
</template>
