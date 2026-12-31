<template>
  <div class="map-picker-container" ref="container">
    <div 
      class="map-overflow-wrapper"
      @touchstart="handleTouchStart"
      @touchmove="handleTouchMove"
      @touchend="handleTouchEnd"
      @mousedown="handleMouseDown"
      @mousemove="handleMouseMove"
      @mouseup="handleMouseUp"
      @mouseleave="handleMouseUp"
      @wheel="handleWheel"
    >
      <div 
        class="image-transform-layer"
        :style="transformStyle"
      >
        <div class="image-wrapper" ref="imageElement">
          <img :src="imageUrl" @load="onImageLoad" @error="imageReady = false" draggable="false" decoding="async" />
          
          <div 
            v-for="(marker, index) in localMarkers" 
            :key="index"
            class="dropped-marker"
            :class="{ 'is-readonly': viewOnly }"
            :style="{ left: marker.xPercent + '%', top: marker.yPercent + '%' }"
            @click.stop="removeMarker(index)"
          >
            <div class="marker-pulse"></div>
            <div class="marker-pin">
              <span class="marker-index">{{ index + 1 }}</span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <Transition name="scale">
      <div class="fixed-selector-overlay" v-if="!viewOnly && isPlacementMode && !isMaxTargets">
        <div class="center-crosshair">
          <div class="crosshair-v"></div>
          <div class="crosshair-h"></div>
        </div>
        <div class="center-marker-floating">
          <div class="floating-pin-head">
            <div class="pin-inner"></div>
          </div>
          <div class="floating-pin-bottom"></div>
          <div class="floating-shadow"></div>
        </div>
      </div>
    </Transition>

    <Transition name="fade">
      <div class="placement-layer-overlay" v-if="!viewOnly && isPlacementMode">
        <button type="button" class="exit-placement-btn" @click="isPlacementMode = false">
          <span>{{ $t('map_coordinate_picker.close_selection') }}</span>
          <AppIcon name="close" :size="16" />
        </button>
      </div>
    </Transition>

    <div class="picker-controls">
      <div class="top-controls">
          <div class="target-counter" v-if="!viewOnly && showTargetCount">
            <span class="count">{{ localMarkers.length }}</span> / {{ maxTargets }} 
            <span class="label">{{ $t('map_coordinate_picker.answers') }}</span>
          </div>
      </div>
      
      <div class="bottom-controls" v-if="!viewOnly">
          <button 
            v-if="!isPlacementMode"
            type="button"
            class="enter-placement-btn" 
            @click="isPlacementMode = true"
            :disabled="isMaxTargets || !imageReady"
          >
            <AppIcon class="btn-icon" name="pin" :size="18" />
            <span class="btn-text">{{ $t('map_coordinate_picker.place_answer') }}</span>
          </button>

          <button 
            v-else
            type="button"
            class="confirm-placement-btn" 
            @click="addCurrentPosition" 
            :disabled="isMaxTargets || !imageReady"
          >
            <AppIcon class="btn-icon" name="check" :size="18" />
            <span class="btn-text">{{ $t('map_coordinate_picker.drop_pin') }}</span>
          </button>
      </div>

      <div class="side-controls">
          <div class="zoom-controls">
            <button 
              v-for="step in ZOOM_STEPS" 
              :key="step"
              type="button"
              :class="{ active: scale === step }"
              @click="setZoomStep(step)"
            >
              {{ step }}x
            </button>
            <button type="button" @click="toggleZoom" class="toggle-btn" :aria-label="$t('map_coordinate_picker.toggle_zoom')">
              <AppIcon name="search" :size="18" />
            </button>
          </div>
      </div>
    </div>

    <Transition name="fade">
      <div v-if="showHint && !viewOnly" class="interaction-hint">
        {{ $t('map_coordinate_picker.interaction_hint') }}
      </div>
    </Transition>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import AppIcon from './AppIcon.vue'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()

const props = defineProps({
  imageUrl: { type: String, required: true },
  maxTargets: { type: Number, default: 3 },
  initialMarkers: { type: Array, default: () => [] },
  showTargetCount: { type: Boolean, default: false },
  viewOnly: { type: Boolean, default: false }
})

const emit = defineEmits(['update:markers'])

const container = ref(null)
const imageElement = ref(null)
const scale = ref(1)
const ZOOM_STEPS = [1, 5]
const translateX = ref(0)
const translateY = ref(0)
const localMarkers = ref([...props.initialMarkers])
const showHint = ref(true)
const imageReady = ref(false)
watch(() => props.imageUrl, () => {
  imageReady.value = false
  scale.value = 1
  translateX.value = 0
  translateY.value = 0
  isPlacementMode.value = false
  clearTimeout(hintTimer)
})
const isPlacementMode = ref(false)

watch(() => props.viewOnly, (readonly) => {
  if (readonly) isPlacementMode.value = false
})

watch(() => props.initialMarkers, (newVal) => {
  if (newVal === localMarkers.value) return
  localMarkers.value = [...(Array.isArray(newVal) ? newVal : [])]
})

const isDragging = ref(false)
const lastClientX = ref(0)
const lastClientY = ref(0)
const initialDistance = ref(0)
const initialScale = ref(1)

const isMaxTargets = computed(() => localMarkers.value.length >= props.maxTargets)

const transformStyle = computed(() => ({
  transform: `translate(-50%, -50%) translate(${translateX.value}px, ${translateY.value}px) scale(${scale.value})`,
  transition: isDragging.value ? 'none' : 'transform 0.1s ease-out'
}))

let hintTimer = null
const onImageLoad = () => {
  const img = imageElement.value?.querySelector('img')
  imageReady.value = !!(img?.naturalWidth && img?.naturalHeight)
  clearTimeout(hintTimer)
  hintTimer = setTimeout(() => {
    showHint.value = false
    hintTimer = null
  }, 4000)
}
onUnmounted(() => clearTimeout(hintTimer))

const addCurrentPosition = () => {
  if (props.viewOnly || isMaxTargets.value || !container.value || !imageElement.value) return
  
  const rect = container.value.getBoundingClientRect()
  const centerX = rect.width / 2
  const centerY = rect.height / 2

  const img = imageElement.value.querySelector('img')
  if (!img) return
  
  const imgNaturalWidth = img.naturalWidth
  const imgNaturalHeight = img.naturalHeight
  
  const imgDisplayRect = img.getBoundingClientRect()
  if (!img.naturalWidth || !img.naturalHeight || !imgDisplayRect.width || !imgDisplayRect.height) return
  
  const centerRelToImgX = centerX + rect.left - imgDisplayRect.left
  const centerRelToImgY = centerY + rect.top - imgDisplayRect.top
  
  const xPercent = (centerRelToImgX / imgDisplayRect.width) * 100
  const yPercent = (centerRelToImgY / imgDisplayRect.height) * 100

  if (xPercent >= 0 && xPercent <= 100 && yPercent >= 0 && yPercent <= 100) {
    localMarkers.value.push({
      xPercent,
      yPercent,
      isPlaced: true
    })

    isPlacementMode.value = false

    emit('update:markers', localMarkers.value)
  }
}

const removeMarker = (index) => {
  if (props.viewOnly) return
  localMarkers.value.splice(index, 1)
  emit('update:markers', localMarkers.value)
}

const setZoomStep = (step) => {
  const newStep = ZOOM_STEPS.includes(step) ? step : 1
  scale.value = newStep
  if (newStep === 1) {
    translateX.value = 0
    translateY.value = 0
  }
}

const toggleZoom = () => {
  setZoomStep(scale.value === 1 ? 5 : 1)
}

const adjustZoom = (direction) => {
  if (scale.value === 1) {
    setZoomStep(5)
  } else {
    setZoomStep(1)
  }
}

const getDistance = (touches) => {
  const dx = touches[0].clientX - touches[1].clientX
  const dy = touches[0].clientY - touches[1].clientY
  return Math.sqrt(dx * dx + dy * dy)
}

const handleTouchStart = (e) => {
  if (e.touches.length === 2) {
    initialDistance.value = getDistance(e.touches)
    initialScale.value = scale.value
    isDragging.value = false
  } else if (e.touches.length === 1) {
    isDragging.value = true
    lastClientX.value = e.touches[0].clientX
    lastClientY.value = e.touches[0].clientY
  }
}

const handleTouchMove = (e) => {
  if (e.touches.length === 2) {
    e.preventDefault()
    const newDistance = getDistance(e.touches)
    const ratio = newDistance / initialDistance.value
    if (ratio > 1.5 && scale.value === 1) {
      setZoomStep(5)
    } else if (ratio < 0.7 && scale.value === 5) {
      setZoomStep(1)
    }
  } else if (e.touches.length === 1 && isDragging.value) {
    e.preventDefault()
    const deltaX = e.touches[0].clientX - lastClientX.value
    const deltaY = e.touches[0].clientY - lastClientY.value
    translateX.value += deltaX
    translateY.value += deltaY
    lastClientX.value = e.touches[0].clientX
    lastClientY.value = e.touches[0].clientY
  }
}

const handleTouchEnd = () => isDragging.value = false

const handleWheel = (e) => {
  e.preventDefault()
  adjustZoom()
}

const handleMouseDown = (e) => {
  isDragging.value = true
  lastClientX.value = e.clientX
  lastClientY.value = e.clientY
}

const handleMouseMove = (e) => {
  if (isDragging.value) {
    e.preventDefault()
    const deltaX = e.clientX - lastClientX.value
    const deltaY = e.clientY - lastClientY.value
    translateX.value += deltaX
    translateY.value += deltaY
    lastClientX.value = e.clientX
    lastClientY.value = e.clientY
  }
}

const handleMouseUp = () => isDragging.value = false

</script>

<style scoped>
.map-picker-container {
  position: relative;
  width: 100%;
  height: 100%;
  background: var(--app-surface, #eef2f9);
  overflow: hidden;
  touch-action: none;
}

.map-picker-container button:focus-visible {
  outline: 3px solid var(--app-accent, #2563eb);
  outline-offset: 2px;
}

.map-overflow-wrapper {
  width: 100%;
  height: 100%;
  cursor: grab;
  position: absolute;
  top: 0;
  left: 0;
}

.map-overflow-wrapper:active {
  cursor: grabbing;
}

.image-transform-layer {
  will-change: transform;
  position: absolute;
  top: 50%;
  left: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
}

.image-wrapper {
  position: relative;
  display: inline-block;
}

.image-wrapper img {
  display: block;
  max-width: none;
  width: min(100vw, 960px);
  height: auto;
  pointer-events: none;
  -webkit-user-drag: none;
}

.fixed-selector-overlay {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  pointer-events: none;
  display: flex;
  flex-direction: column;
  align-items: center;
  z-index: 10;
}

.center-crosshair {
  position: absolute;
  width: 40px;
  height: 40px;
  opacity: 0.3;
}

.crosshair-v, .crosshair-h {
  position: absolute;
  background: white;
}

.crosshair-v { width: 1px; height: 100%; left: 50%; }
.crosshair-h { height: 1px; width: 100%; top: 50%; }

.center-marker-floating {
  position: relative;
  width: 44px;
  height: 44px;
  margin-top: -44px;
  animation: float-pin 2s ease-in-out infinite;
}

@keyframes float-pin {
  0%, 100% { transform: translateY(0); }
  50% { transform: translateY(-8px); }
}

.floating-pin-head {
  width: 44px;
  height: 44px;
  background: linear-gradient(135deg, #3b82f6, #2563eb);
  border: 3px solid white;
  border-radius: 50% 50% 50% 0;
  transform: rotate(-45deg);
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 10px 15px -3px rgba(0, 0, 0, 0.3);
}

.pin-inner {
  width: 14px;
  height: 14px;
  background: white;
  border-radius: 50%;
}

.floating-shadow {
  position: absolute;
  bottom: -15px;
  left: 50%;
  width: 20px;
  height: 6px;
  background: rgba(0,0,0,0.4);
  filter: blur(4px);
  border-radius: 50%;
  transform: translateX(-50%) scale(var(--shadow-scale, 1));
  animation: float-shadow 2s ease-in-out infinite;
}

@keyframes float-shadow {
  0%, 100% { transform: translateX(-50%) scale(1); opacity: 0.4; }
  50% { transform: translateX(-50%) scale(0.6); opacity: 0.2; }
}

.dropped-marker {
  position: absolute;
  transform: translate(-50%, -100%);
  z-index: 5;
  cursor: pointer;
}

.dropped-marker.is-readonly {
  cursor: default;
  pointer-events: none;
}

.marker-pin {
  width: 32px;
  height: 32px;
  background: var(--app-rose-ink, #b91c1c);
  border: 2px solid #ffffff;
  border-radius: 50% 50% 50% 0;
  transform: rotate(-45deg);
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 4px 6px -1px rgba(0,0,0,0.25);
}

.marker-index {
  color: var(--app-rose-bg, #fee2e2);
  font-weight: 800;
  font-size: 14px;
  transform: rotate(45deg);
}

.marker-pulse {
  position: absolute;
  bottom: 0;
  left: 50%;
  width: 4px;
  height: 4px;
  background: var(--app-rose-ink, #b91c1c);
  border-radius: 50%;
  transform: translateX(-50%);
}

.marker-pulse::after {
  content: '';
  position: absolute;
  width: 40px;
  height: 40px;
  border: 2px solid var(--app-rose-ink, #b91c1c);
  border-radius: 50%;
  left: 50%;
  top: 50%;
  transform: translate(-50%, -50%);
  animation: marker-ripple 2s infinite;
}

@keyframes marker-ripple {
  0% { transform: translate(-50%, -50%) scale(0.2); opacity: 0.8; }
  100% { transform: translate(-50%, -50%) scale(1.5); opacity: 0; }
}

.picker-controls {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  pointer-events: none;
  z-index: 200;
  display: flex;
  flex-direction: column;
}

.top-controls {
    padding: 1rem;
    pointer-events: none;
}

.bottom-controls {
    margin-top: auto;
    padding: 1rem;
    padding-bottom: 16px;
    display: flex;
    justify-content: center;
    pointer-events: none;
}

.side-controls {
    position: absolute;
    right: 1rem;
    top: 50%;
    transform: translateY(-50%);
    pointer-events: none;
}

.placement-layer-overlay {
    position: absolute;
    inset: 0;
    background: radial-gradient(circle at center, transparent 10%, rgba(20, 33, 61, 0.28) 100%);
    pointer-events: none;
    z-index: 50;
    border: 2px solid var(--app-accent-border, rgba(37, 99, 235, 0.36));
}

.exit-placement-btn {
    position: absolute;
    top: max(1rem, env(safe-area-inset-top, 0px));
    right: max(1rem, env(safe-area-inset-right, 0px));
    pointer-events: auto;
    background: var(--app-card, #ffffff);
    border: 1px solid var(--app-border-strong, rgba(20, 33, 61, 0.24));
    color: var(--app-ink, #14213d);
    padding: 0.6rem 1rem;
    min-height: 40px;
    border-radius: 9999px;
    font-size: 0.9rem;
    font-weight: 700;
    display: flex;
    align-items: center;
    gap: 0.5rem;
    box-shadow: var(--app-shadow-soft, 0 4px 12px rgba(20, 33, 61, 0.14));
}

@media (pointer: coarse) {
  .exit-placement-btn {
    min-height: 44px;
  }
}

.enter-placement-btn, .confirm-placement-btn {
  pointer-events: auto;
  background: var(--app-accent-solid, #2563eb);
  color: #ffffff;
  border: none;
  padding: 12px 24px;
  min-height: 48px;
  border-radius: 9999px;
  font-weight: 800;
  font-size: 1rem;
  display: flex;
  align-items: center;
  gap: 0.65rem;
  box-shadow: var(--app-shadow-btn, 0 10px 24px -10px rgba(37, 99, 235, 0.65));
  transition: background-color 0.15s ease, transform 0.12s ease;
}

.confirm-placement-btn {
    background: var(--app-mint-ink, #15803d);
    color: var(--app-mint-bg, #dcfce7);
    box-shadow: var(--app-shadow-lift, 0 12px 28px rgba(20, 33, 61, 0.18));
}

.enter-placement-btn:hover:not(:disabled) {
  background: var(--app-accent-hover, #1d4ed8);
}

.confirm-placement-btn:hover {
  filter: brightness(0.95);
}

.enter-placement-btn:active, .confirm-placement-btn:active {
  transform: scale(0.985);
}

.enter-placement-btn:disabled {
  background: var(--app-surface, #eef2f9);
  color: var(--app-dim, #60708f);
  border: 1px solid var(--app-border-strong, rgba(20, 33, 61, 0.24));
  opacity: 0.7;
  box-shadow: none;
}

.target-counter {
  pointer-events: auto;
  background: var(--app-card, #ffffff);
  border: 1px solid var(--app-border-strong, rgba(20, 33, 61, 0.24));
  padding: 0.45rem 0.9rem;
  border-radius: 999px;
  color: var(--app-ink, #14213d);
  font-size: 0.85rem;
  font-weight: 700;
  display: inline-block;
  box-shadow: var(--app-shadow-soft, 0 4px 12px rgba(20, 33, 61, 0.1));
}

.zoom-controls {
  pointer-events: auto;
  display: flex;
  flex-direction: column;
  background: var(--app-card, #ffffff);
  border: 1px solid var(--app-border-strong, rgba(20, 33, 61, 0.24));
  border-radius: var(--app-radius-lg, 12px);
  overflow: hidden;
  box-shadow: var(--app-shadow-soft, 0 6px 18px rgba(20, 33, 61, 0.14));
  gap: 2px;
  padding: 4px;
}

.zoom-controls button {
  background: var(--app-surface, #eef2f9);
  border: none;
  color: var(--app-muted, #465472);
  width: 40px;
  height: 30px;
  font-size: 0.75rem;
  font-weight: 800;
  cursor: pointer;
  transition: background-color 0.15s, color 0.15s;
  border-radius: 8px;
}

.zoom-controls button:hover {
  background: var(--app-surface-hover, #e3eaf7);
  color: var(--app-ink, #14213d);
}

.zoom-controls button.active {
  background: var(--app-accent-solid, #2563eb);
  color: #ffffff;
}

@media (pointer: coarse) {
  .zoom-controls button {
    min-width: 44px;
    min-height: 44px;
  }
}

.interaction-hint {
  position: absolute;
  top: 1.5rem;
  left: 50%;
  transform: translateX(-50%);
  background: var(--app-card, #ffffff);
  color: var(--app-ink, #14213d);
  padding: 0.5rem 1rem;
  border-radius: 9999px;
  font-size: 0.85rem;
  font-weight: 700;
  white-space: nowrap;
  border: 1px solid var(--app-border-strong, rgba(20, 33, 61, 0.24));
  box-shadow: var(--app-shadow-soft, 0 6px 18px rgba(20, 33, 61, 0.14));
  z-index: 30;
}

@media (prefers-reduced-motion: reduce) {
  .center-marker-floating,
  .floating-shadow,
  .marker-pulse::after {
    animation: none;
  }
}

.fade-enter-active, .fade-leave-active {
  transition: opacity 0.5s ease, transform 0.5s ease;
}
.fade-enter-from, .fade-leave-to {
  opacity: 0;
}

.scale-enter-active, .scale-leave-active {
  transition: all 0.3s cubic-bezier(0.34, 1.56, 0.64, 1);
}

.scale-enter-from, .scale-leave-to {
  opacity: 0;
  transform: translate(-50%, -50%) scale(0.5);
}
</style>
