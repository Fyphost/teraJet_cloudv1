// useHls wraps an HTMLVideoElement with hls.js when needed. iOS Safari has
// native HLS, so we fall back to the native path there.
//
//   const { attach, levels, currentLevel, setLevel, destroy } = useHls()
//   onMounted(() => attach(videoRef.value!, src))
//   onBeforeUnmount(() => destroy())

import Hls from 'hls.js'

export interface HlsLevel {
  index: number
  height: number
  bitrate: number
  label: string
}

export function useHls() {
  let hls: Hls | null = null
  const levels = ref<HlsLevel[]>([])
  const currentLevel = ref<number>(-1) // -1 = auto

  function attach(video: HTMLVideoElement, src: string) {
    destroy()

    if (Hls.isSupported()) {
      hls = new Hls({
        // Sensible mobile defaults; further tuning can use NetworkInformation.
        lowLatencyMode: false,
        backBufferLength: 30,
        maxBufferLength: 30
      })
      hls.loadSource(src)
      hls.attachMedia(video)
      hls.on(Hls.Events.MANIFEST_PARSED, () => {
        levels.value = (hls?.levels || []).map((lv, i) => ({
          index: i,
          height: lv.height,
          bitrate: lv.bitrate,
          label: lv.height ? `${lv.height}p` : `${Math.round(lv.bitrate / 1000)}kbps`
        }))
      })
      hls.on(Hls.Events.LEVEL_SWITCHED, (_e, data) => {
        currentLevel.value = data.level
      })
      // Cap auto level on slow connections.
      const conn = (navigator as any).connection
      if (conn?.effectiveType && /2g|3g/.test(conn.effectiveType)) {
        hls.autoLevelCapping = 0
      }
    } else if (video.canPlayType('application/vnd.apple.mpegurl')) {
      // Native HLS (iOS Safari, Safari macOS).
      video.src = src
    } else {
      // Last-resort: try native MP4.
      video.src = src
    }
  }

  function setLevel(idx: number) {
    if (!hls) return
    hls.currentLevel = idx // -1 = auto
    currentLevel.value = idx
  }

  function destroy() {
    if (hls) {
      hls.destroy()
      hls = null
    }
    levels.value = []
    currentLevel.value = -1
  }

  return { attach, destroy, levels, currentLevel, setLevel }
}
