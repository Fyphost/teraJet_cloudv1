<script setup lang="ts">
// HlsPlayer wraps useHls. The video itself stays on a black surface
// (correct for content), but the outer frame uses the same rounded card
// language as the rest of the redesigned app for visual continuity.

const props = defineProps<{
  src: string
  poster?: string
  autoplay?: boolean
}>()

const video = ref<HTMLVideoElement | null>(null)
const { attach, destroy, levels, currentLevel, setLevel } = useHls()

onMounted(() => {
  if (video.value) attach(video.value, props.src)
})

watch(() => props.src, (s) => {
  if (s && video.value) attach(video.value, s)
})

onBeforeUnmount(destroy)
</script>

<template>
  <div
    class="relative w-full overflow-hidden
           rounded-2xl bg-slate-950
           ring-1 ring-slate-200 shadow-lg shadow-slate-900/10
           aspect-video"
  >
    <video
      ref="video"
      class="size-full"
      controls
      playsinline
      :poster="poster"
      :autoplay="autoplay"
    />
    <QualitySwitcher
      v-if="levels.length > 1"
      :levels="levels"
      :current="currentLevel"
      class="absolute right-3 top-3"
      @select="setLevel"
    />
  </div>
</template>
