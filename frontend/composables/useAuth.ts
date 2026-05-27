// Thin façade over /auth/* endpoints. Pages call into useAuth() rather than
// the API directly so the OTP UX state machine stays in one place.

export type OTPStep = 'idle' | 'requested' | 'verifying' | 'success' | 'error'

export function useAuth() {
  const { call } = useApi()
  const auth = useAuthStore()

  const step = useState<OTPStep>('auth.step', () => 'idle')
  const email = useState<string>('auth.email', () => '')
  const errorMessage = useState<string>('auth.error', () => '')
  const resendIn = useState<number>('auth.resendIn', () => 0)

  async function requestOTP(addr: string) {
    email.value = addr.trim().toLowerCase()
    errorMessage.value = ''
    try {
      const r = await call<{ ok: boolean; resend_after_sec: number }>('/auth/otp/request', {
        method: 'POST',
        body: { email: email.value, purpose: 'login' }
      })
      step.value = 'requested'
      resendIn.value = r.resend_after_sec
      startResendCountdown()
    } catch (e: any) {
      step.value = 'error'
      errorMessage.value = e?.message || 'failed to request code'
    }
  }

  async function verifyOTP(code: string) {
    step.value = 'verifying'
    errorMessage.value = ''
    try {
      const r = await call<{
        user: { id: string; email: string }
        access_token: string
        expires_in: number
      }>('/auth/otp/verify', {
        method: 'POST',
        body: { email: email.value, code, purpose: 'login' }
      })
      auth.set(r.user, r.access_token, r.expires_in)
      step.value = 'success'
    } catch (e: any) {
      step.value = 'error'
      errorMessage.value = e?.message || 'invalid code'
    }
  }

  function reset() {
    step.value = 'idle'
    email.value = ''
    errorMessage.value = ''
    resendIn.value = 0
  }

  function startResendCountdown() {
    if (!import.meta.client) return
    const id = window.setInterval(() => {
      if (resendIn.value <= 0) {
        window.clearInterval(id)
        return
      }
      resendIn.value -= 1
    }, 1000)
  }

  return { step, email, errorMessage, resendIn, requestOTP, verifyOTP, reset }
}
