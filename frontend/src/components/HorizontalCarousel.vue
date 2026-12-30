<template>
  <div class="carousel-container" ref="containerRef">
    <div class="carousel-track" ref="trackRef" @scroll="onScroll">
      <div 
        v-for="(image, idx) in images" 
        :key="idx"
        class="carousel-item"
        :class="{ 
          'is-center': idx === centerIndex,
          'is-side': idx !== centerIndex 
        }"
        :style="getItemStyle(idx)"
        @click="snapToIndex(idx)"
      >
        <div class="image-wrapper" :style="{ transform: idx === centerIndex && zoomScale > 1 ? `scale(${zoomScale})` : '' }">
          <img 
            :src="image.url" 
            :alt="image.alt || $t('common.option_alt', { n: idx + 1 })"
            class="option-image"
            @load="onImageLoad"
            draggable="false"
            decoding="async"
            loading="eager"
          />
        </div>
      </div>
    </div>
    
    <div class="carousel-dots">
      <button
        v-for="(_, idx) in images"
        :key="idx"
        type="button"
        class="dot"
        :class="{ 'active': idx === centerIndex }"
        :aria-label="$t('common.option_alt', { n: idx + 1 })"
        :aria-current="idx === centerIndex ? 'true' : undefined"
        @click="snapToIndex(idx)"
      >
        <span class="dot-indicator" aria-hidden="true"></span>
      </button>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'

const props = defineProps({
  images: { type: Array, required: true },
  initialIndex: { type: Number, default: 0 }
})

const emit = defineEmits(['snap', 'zoom-change'])

const centerIndex = ref(props.initialIndex)
const zoomScale = ref(1)
const containerRef = ref(null)
const trackRef = ref(null)

const getItemStyle = (idx) => {
  const isCenter = idx === centerIndex.value
  return {
    transform: isCenter ? 'scale(1)' : 'scale(0.85)',
    opacity: isCenter ? 1 : 0.6,
    filter: isCenter ? 'none' : 'blur(1px)',
    zIndex: isCenter ? 10 : 1
  }
}

const onScroll = () => {
  if (!trackRef.value || !props.images.length || !trackRef.value.scrollWidth) return
  
  const track = trackRef.value
  const itemWidth = track.scrollWidth / props.images.length
  const scrollLeft = track.scrollLeft
  
  const rawIndex = Math.round(scrollLeft / itemWidth)
  const newIndex = Math.max(0, Math.min(props.images.length - 1, rawIndex))
  
  if (newIndex !== centerIndex.value) {
    centerIndex.value = newIndex
    emit('snap', newIndex)
  }
}

const snapToIndex = (idx) => {
  if (!trackRef.value || !props.images.length || !trackRef.value.scrollWidth) return
  idx = Math.max(0, Math.min(props.images.length - 1, Math.trunc(idx)))
  if (!Number.isFinite(idx)) return
  
  const track = trackRef.value
  const itemWidth = track.scrollWidth / props.images.length
  
  const prefersReducedMotion = typeof window !== 'undefined' &&
    typeof window.matchMedia === 'function' &&
    window.matchMedia('(prefers-reduced-motion: reduce)').matches

  track.scrollTo({
    left: idx * itemWidth,
    behavior: prefersReducedMotion ? 'auto' : 'smooth'
  })
  
  centerIndex.value = idx
  emit('snap', idx)
}

onMounted(() => {
    setTimeout(() => {
        snapToIndex(props.initialIndex)
    }, 100)
    
})

const onImageLoad = () => {
}
</script>

<style scoped>
.carousel-container {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  justify-content: center;
  overflow: hidden;
  position: relative;
}

.carousel-track {
  display: flex;
  overflow-x: auto;
  scroll-snap-type: x mandatory;
  -webkit-overflow-scrolling: touch;
  scrollbar-width: none;
  height: 80%;
  align-items: center;
  padding: 0;
  scroll-padding: 0;
}

.carousel-track::-webkit-scrollbar {
  display: none;
}

.carousel-item {
  flex: 0 0 100%;
  width: 100%;
  height: 90%;
  scroll-snap-align: center;
  display: flex;
  justify-content: center;
  align-items: center;
  transition: all 0.3s ease;
  position: relative;
  margin: 0;
}

.image-wrapper {
    width: 85%;
    height: 100%;
    display: flex;
    justify-content: center;
    align-items: center;
    transition: transform 0.2s ease;
}

.option-image {
  max-width: 100%;
  max-height: 100%;
  object-fit: contain;
  border-radius: var(--app-radius-lg, 12px);
  box-shadow: var(--app-shadow-soft, 0 8px 24px rgba(20, 33, 61, 0.14));
  border: 2px solid var(--app-border, rgba(20, 33, 61, 0.14));
  background: var(--app-card, #ffffff);
  transition: border-color 0.2s var(--app-ease, ease), box-shadow 0.2s var(--app-ease, ease);
}

.is-center .option-image {
  border-color: var(--app-accent, #2563eb);
  box-shadow: 0 0 0 3px var(--app-accent-soft, #e3ecff), var(--app-shadow-lift, 0 12px 28px rgba(20, 33, 61, 0.18));
}

.carousel-dots {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  align-items: center;
  gap: 0;
  max-width: 100%;
  margin-top: 8px;
  min-height: 44px;
}

.dot {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 44px;
  min-height: 44px;
  padding: 0;
  border: 0;
  background: transparent;
  cursor: pointer;
}

.dot:focus-visible {
  outline: 3px solid var(--app-accent, #2563eb);
  outline-offset: -4px;
  border-radius: 999px;
}

.dot-indicator {
  width: 8px;
  height: 8px;
  background-color: var(--app-border-strong, rgba(20, 33, 61, 0.24));
  border-radius: 999px;
  transition: width 0.2s var(--app-ease, ease), background-color 0.2s var(--app-ease, ease);
}

.dot.active .dot-indicator {
  width: 22px;
  background-color: var(--app-accent, #2563eb);
}

@media (prefers-reduced-motion: reduce) {
  .carousel-item,
  .image-wrapper,
  .option-image,
  .dot-indicator {
    transition: none;
  }
}
</style>
