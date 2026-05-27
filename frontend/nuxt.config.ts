// https://nuxt.com/docs/api/configuration/nuxt-config
//
// Fyphost frontend config. Notes:
//   - We render as an SPA (`ssr: false`) because the experience is mostly
//     authenticated and player-driven; SSR would only add latency.
//   - `runtimeConfig.public.apiBase` is read by the useApi composable.
//   - Tailwind is wired via @nuxtjs/tailwindcss; theme lives in
//     tailwind.config.ts.
//   - Pinia is wired via @pinia/nuxt.

export default defineNuxtConfig({
  compatibilityDate: '2025-05-01',
  ssr: false,
  devtools: { enabled: true },

  modules: ['@nuxtjs/tailwindcss', '@pinia/nuxt'],

  app: {
    head: {
      title: 'Fyphost',
      meta: [
        { charset: 'utf-8' },
        { name: 'viewport', content: 'width=device-width, initial-scale=1, viewport-fit=cover' },
        { name: 'description', content: 'Fyphost — clean cloud media streaming.' },
        { name: 'theme-color', content: '#0a0a0a' }
      ],
      htmlAttrs: { lang: 'en', class: 'h-full bg-neutral-950' },
      bodyAttrs: { class: 'h-full bg-neutral-950 text-neutral-100 antialiased' }
    }
  },

  css: ['~/assets/css/main.css'],

  runtimeConfig: {
    public: {
      apiBase: process.env.NUXT_PUBLIC_API_BASE || 'http://localhost:8080/api/v1'
    }
  },

  typescript: {
    strict: true,
    typeCheck: false // run via `pnpm typecheck` in CI
  }
})
