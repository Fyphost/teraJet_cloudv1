# Fyphost — Frontend

Nuxt 3 + Vue 3 + TypeScript + Tailwind + Pinia + hls.js. SPA mode
(`ssr: false`) — see [`docs/ARCHITECTURE.md`](../docs/ARCHITECTURE.md) §6
for the rationale.

## Run

```bash
pnpm install
cp .env.example .env       # set NUXT_PUBLIC_API_BASE if not localhost
pnpm dev                   # http://localhost:3000
```

## Layout

```
app.vue                   root, picks layouts/{default,auth}.vue
layouts/                  default chrome (TopBar + Sidebar + MobileNav)
pages/
  index.vue               dashboard (paste URL, recents)
  login.vue               OTP flow (auth layout)
  library/index.vue       saved-media grid
  media/[id].vue          saved-media player
  stream/[token].vue      upstream player + Save
  search.vue              search saved media
components/
  layout/                 TopBar, Sidebar, MobileNav
  ingest/                 UrlInput, QualityPickerModal
  media/                  MediaCard, MediaGrid, MediaSkeleton, QualityBadge
  player/                 HlsPlayer, QualitySwitcher
  auth/                   EmailForm, OtpInput
composables/
  useApi.ts               typed fetch wrapper, 401 → refresh
  useAuth.ts              OTP flow state machine
  useHls.ts               hls.js lifecycle, levels, switcher
  useIngest.ts            URL helpers around the ingest store
stores/
  auth.ts                 user + access token (memory only)
  ingest.ts               last analysed media + recents
  library.ts              paginated saved media
assets/css/main.css       tailwind entry + tiny resets
```

## Conventions

- **Mobile-first** — base styles target phones, `md:` flips to desktop.
- **No `localStorage` for the access token.** It lives in Pinia memory
  only; the refresh cookie is httpOnly. See `docs/SECURITY.md`.
- Pages call composables, composables call stores or `useApi.call`.
  Components are presentational; they emit, they don't fetch.
- `hls.js` is loaded via the player composable — never imported into
  pages directly.
