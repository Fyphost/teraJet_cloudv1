<script setup lang="ts">
const emit = defineEmits<{ (e: 'submit', email: string): void }>()
const email = ref('')
const props = defineProps<{ pending?: boolean }>()

function submit() {
  if (!email.value.trim()) return
  emit('submit', email.value.trim())
}
</script>

<template>
  <form class="flex flex-col gap-3" @submit.prevent="submit">
    <label class="text-sm text-neutral-400">Email address</label>
    <input
      v-model="email"
      type="email"
      autocomplete="email"
      required
      class="bg-neutral-900 border border-neutral-800 rounded-lg px-3 py-2 text-sm focus:outline-none focus:border-brand-500"
    >
    <button
      type="submit"
      :disabled="props.pending"
      class="rounded-lg bg-brand-600 hover:bg-brand-500 disabled:opacity-60 px-4 py-2 text-sm font-medium"
    >
      {{ props.pending ? 'Sending…' : 'Send code' }}
    </button>
  </form>
</template>
