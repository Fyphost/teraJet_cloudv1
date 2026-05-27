<script setup lang="ts">
// HlsPlayer wraps the useHls composable. Pass an HLS or MP4 URL via `src`.
// On iOS Safari we fall back to native HLS automatically.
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
  <div class="relative w-full overflow-hidden rounded-xl bg-black aspect-video">
    <video
      ref="video"
      class="w-full h-full"
      controls
      playsinline
      :poster="poster"
      :autoplay="autoplay"
    />
    <QualitySwitcher
      v-if="levels.length > 1"
      :levels="levels"
      :current="currentLevel"
      class="absolute right-2 top-2"
      @select="setLevel"
    />
  </div>
</template>
