<script setup lang="ts">
const emit = defineEmits<{ (e: 'submit', email: string): void }>()
const props = defineProps<{ pending?: boolean }>()

const email = ref('')

function submit() {
  if (!email.value.trim()) return
  emit('submit', email.value.trim())
}
</script>

<template>
  <form class="flex flex-col gap-4" @submit.prevent="submit">
    <div>
      <label
        for="auth-email"
        class="mb-1.5 block text-sm font-medium text-slate-700"
      >
        Email address
      </label>
      <input
        id="auth-email"
        v-model="email"
        type="email"
        autocomplete="email"
        required
        placeholder="you@example.com"
        class="fy-input"
      >
    </div>

    <button
      type="submit"
      :disabled="props.pending"
      class="fy-btn-primary !py-3 w-full justify-center text-base"
    >
      <template v-if="props.pending">
        <svg viewBox="0 0 24 24" fill="none" class="size-4 animate-spin">
          <circle cx="12" cy="12" r="9" stroke="currentColor" stroke-width="3" opacity=".3"/>
          <path d="M21 12a9 9 0 0 0-9-9" stroke="currentColor" stroke-width="3" stroke-linecap="round"/>
        </svg>
        Sending…
      </template>
      <template v-else>
        Send code
      </template>
    </button>
  </form>
</template>
