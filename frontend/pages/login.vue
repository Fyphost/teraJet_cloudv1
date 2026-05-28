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
      <h1 class="text-2xl font-semibold tracking-tight text-slate-900 text-center">
        Welcome back
      </h1>
      <p class="mt-1 text-sm text-slate-500 text-center">
        Sign in with your email — no password required.
      </p>

      <div class="mt-6">
        <EmailForm :pending="false" @submit="onEmail" />
      </div>

      <p
        v-if="errorMessage"
        class="mt-4 rounded-lg bg-rose-50 px-3 py-2 text-sm text-rose-700 text-center"
      >
        {{ errorMessage }}
      </p>
    </template>

    <template v-else>
      <h1 class="text-2xl font-semibold tracking-tight text-slate-900 text-center">
        Enter your code
      </h1>
      <p class="mt-1 text-sm text-slate-500 text-center">
        We sent a code to
        <span class="font-medium text-slate-900">{{ email }}</span>.
      </p>

      <div class="mt-6">
        <OtpInput @complete="onCode" />
      </div>

      <p class="mt-5 text-center text-sm text-slate-500">
        <template v-if="resendIn > 0">
          Resend in <span class="font-medium text-slate-700">{{ resendIn }}s</span>
        </template>
        <button
          v-else
          type="button"
          class="font-medium text-blue-600 hover:text-blue-500"
          @click="onEmail(email)"
        >
          Resend code
        </button>
      </p>

      <p
        v-if="errorMessage"
        class="mt-4 rounded-lg bg-rose-50 px-3 py-2 text-sm text-rose-700 text-center"
      >
        {{ errorMessage }}
      </p>
    </template>
  </div>
</template>
