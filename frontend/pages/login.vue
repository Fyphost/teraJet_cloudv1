<script setup lang="ts">
definePageMeta({ layout: 'auth' })

const { step, email, errorMessage, resendIn, requestOTP, verifyOTP } = useAuth()
const router = useRouter()

async function onEmail(addr: string) {
  await requestOTP(addr)
}

async function onCode(code: string) {
  await verifyOTP(code)
  if (step.value === 'success') router.push('/library')
}
</script>

<template>
  <div>
    <template v-if="step === 'idle' || step === 'error'">
      <h1 class="text-xl font-semibold mb-1 text-center">Welcome</h1>
      <p class="text-sm text-neutral-400 mb-6 text-center">
        Sign in with email — no password required.
      </p>
      <EmailForm :pending="false" @submit="onEmail" />
      <p v-if="errorMessage" class="mt-3 text-sm text-red-400 text-center">{{ errorMessage }}</p>
    </template>

    <template v-else>
      <h1 class="text-xl font-semibold mb-1 text-center">Enter your code</h1>
      <p class="text-sm text-neutral-400 mb-6 text-center">
        We sent a code to <span class="text-neutral-200">{{ email }}</span>.
      </p>
      <OtpInput @complete="onCode" />
      <p class="mt-4 text-center text-sm text-neutral-500">
        <template v-if="resendIn > 0">Resend in {{ resendIn }}s</template>
        <button
          v-else
          class="text-brand-400 hover:underline"
          @click="onEmail(email)"
        >
          Resend code
        </button>
      </p>
      <p v-if="errorMessage" class="mt-3 text-sm text-red-400 text-center">{{ errorMessage }}</p>
    </template>
  </div>
</template>
