<template>
  <div class="range-wrapper" ref="wrapperEl">

    <div class="range-left">

      <div class="scale-col">
        <div
          v-for="tick in ticks"
          :key="tick.value"
          class="tick-row"
          :style="{ bottom: tick.pct + '%' }"
        >
          <span class="tick-label" :class="{ active: tick.isActive }">{{ tick.label }}</span>
          <div class="tick-mark" :class="{ active: tick.isActive }"></div>
        </div>
      </div>

      <div class="track-bar" ref="trackEl">
        <div class="track-fill" :style="{ height: fillPercentage + '%' }"></div>

        <div
          v-if="showCorrectMarker && correctValue !== null"
          class="correct-marker"
          :style="{ bottom: correctPercentage + '%' }"
        >
          <div class="correct-tag">{{ formatWithUnit(correctValue, unit) }}</div>
        </div>

        <div
          class="thumb"
          :style="{ bottom: fillPercentage + '%' }"
          :class="{ dragging: isScrolling }"
        >
          <div class="thumb-lines">
            <span></span><span></span><span></span>
          </div>
        </div>
      </div>
    </div>

    <div class="value-display">
      <span class="value-num">{{ formattedValue }}</span>
      <span v-if="unit" class="value-unit">{{ unit }}</span>
    </div>

    <div
      class="scroll-zone"
      :class="{ active: isScrolling, hint: interactive && !hasInteracted && !isScrolling }"
      ref="scrollZoneEl"
      @touchstart.prevent="onTouchStart"
      @touchmove.prevent="onTouchMove"
      @touchend="onTouchEnd"
      @touchcancel="onTouchEnd"
      @mousedown="onMouseDown"
      @wheel.prevent="onWheel"
    >
      <div v-if="interactive && !hasInteracted && !isScrolling" class="hint-arrows">
        <AppIcon class="arrow arrow-up" name="chevronUp" :size="24" />
        <AppIcon class="arrow arrow-down" name="chevronDown" :size="24" />
      </div>
      <div class="notches" :class="{ faded: !hasInteracted && !isScrolling }">
        <div v-for="i in 20" :key="i" class="notch" :class="{ center: i === 10 || i === 11 }"></div>
      </div>
    </div>

  </div>
</template>

<script setup>
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import AppIcon from './AppIcon.vue'

const props = defineProps({
  min:               { type: Number,  default: 0 },
  max:               { type: Number,  default: 100 },
  step:              { type: Number,  default: 1 },
  modelValue:        { type: Number,  default: 50 },
  unit:              { type: String,  default: '' },
  decimalPlaces:     { type: Number,  default: 0 },
  orientation:       { type: String,  default: 'vertical' },
  readonly:          { type: Boolean, default: false },
  showCorrectMarker: { type: Boolean, default: false },
  correctValue:      { type: Number,  default: null },
})
const emit = defineEmits(['update:modelValue', 'change'])

const wrapperEl    = ref(null)
const trackEl      = ref(null)
const scrollZoneEl = ref(null)
const isScrolling  = ref(false)
const hasInteracted = ref(false)

const formatNumber = (n) => {
  if (n === null || n === undefined || !Number.isFinite(Number(n))) return ''
  return Number(n).toFixed(props.decimalPlaces)
}
const formatWithUnit = (n, unit) => {
  const formatted = formatNumber(n)
  if (!formatted) return ''
  const cleanUnit = typeof unit === 'string' ? unit.trim() : ''
  if (!cleanUnit) return formatted
  return /^[%°'"′″]/.test(cleanUnit) ? `${formatted}${cleanUnit}` : `${formatted} ${cleanUnit}`
}
const formattedValue = computed(() => formatNumber(props.modelValue))

const range = computed(() => props.max - props.min)
const interactive = computed(() => !props.readonly && Number.isFinite(props.min) && Number.isFinite(props.max) && Number.isFinite(props.step) && props.max > props.min && props.step > 0)

const fillPercentage = computed(() => {
  if (!Number.isFinite(range.value) || range.value <= 0) return 0
  return Math.max(0, Math.min(100, ((props.modelValue - props.min) / range.value) * 100))
})

const correctPercentage = computed(() => {
  if (props.correctValue === null || !Number.isFinite(range.value) || range.value <= 0) return 0
  return Math.max(0, Math.min(100, ((props.correctValue - props.min) / range.value) * 100))
})

const ticks = computed(() => {
  const result = []
  const r = range.value
  if (!Number.isFinite(r) || r <= 0) {
    return Number.isFinite(props.min) ? [{ value: props.min, pct: 0, label: formatNumber(props.min), isActive: true }] : []
  }
  const idealTicks = 6
  let ts = r / idealTicks
  const mag = Math.pow(10, Math.floor(Math.log10(ts)))
  ts = Math.ceil(ts / mag) * mag

  for (let v = props.min; v <= props.max + 1e-9; v += ts) {
    const snapped = Math.round(v / ts) * ts
    const pct = ((snapped - props.min) / r) * 100
    if (pct < -0.5 || pct > 100.5) continue
    result.push({
      value: snapped,
      pct: Math.max(0, Math.min(100, pct)),
      label: formatNumber(snapped),
      isActive: snapped <= props.modelValue,
    })
  }
  return result
})

let lastHapticValue = null
const buzz = () => { if (navigator.vibrate) navigator.vibrate(10) }

const applyValue = (raw) => {
  if (!interactive.value || !Number.isFinite(raw)) return
  let v = Math.max(props.min, Math.min(props.max, raw))
  if (props.step > 0) {
    v = Math.round((v - props.min) / props.step) * props.step + props.min
  }
  const pow = Math.pow(10, props.decimalPlaces)
  v = Math.round(v * pow) / pow
  v = Math.max(props.min, Math.min(props.max, v))
  if (Object.is(v, -0)) v = 0
  if (v !== props.modelValue) {
    if (lastHapticValue === null || Math.abs(v - lastHapticValue) >= props.step) {
      buzz()
      lastHapticValue = v
    }
    emit('update:modelValue', v)
  }
}

const DRAG_PX_PER_FULL_RANGE = 600
const WHEEL_STEPS_PER_TICK = 1

let touchStartY   = null
let touchStartVal = null

const onTouchStart = (e) => {
  if (!interactive.value) return
  hasInteracted.value = true
  touchStartY   = e.touches[0].clientY
  touchStartVal = props.modelValue
  isScrolling.value = true
  buzz()
}

const onTouchMove = (e) => {
  if (!isScrolling.value || touchStartY === null) return
  const dy    = touchStartY - e.touches[0].clientY
  const delta = (dy / DRAG_PX_PER_FULL_RANGE) * range.value
  applyValue(touchStartVal + delta)
}

const onTouchEnd = () => {
  isScrolling.value = false
  touchStartY   = null
  touchStartVal = null
  if (navigator.vibrate) navigator.vibrate([15, 10, 15])
}

let activeMouseCleanup = null
const onMouseDown = (e) => {
  if (!interactive.value) return
  hasInteracted.value = true
  const startY   = e.clientY
  const startVal = props.modelValue
  isScrolling.value = true

  const onMove = (ev) => {
    const dy    = startY - ev.clientY
    const delta = (dy / DRAG_PX_PER_FULL_RANGE) * range.value
    applyValue(startVal + delta)
  }
  if (activeMouseCleanup) activeMouseCleanup()
  const onUp = () => {
    isScrolling.value = false
    document.removeEventListener('mousemove', onMove)
    document.removeEventListener('mouseup', onUp)
    window.removeEventListener('blur', onUp)
    if (activeMouseCleanup === onUp) activeMouseCleanup = null
  }
  activeMouseCleanup = onUp
  document.addEventListener('mousemove', onMove)
  document.addEventListener('mouseup', onUp)
  window.addEventListener('blur', onUp)
}
onBeforeUnmount(() => { if (activeMouseCleanup) activeMouseCleanup() })

const onWheel = (e) => {
  if (!interactive.value) return
  hasInteracted.value = true
  const dir  = e.deltaY > 0 ? -1 : 1
  const step = props.step > 0 ? props.step : range.value / 100
  applyValue(props.modelValue + dir * step * WHEEL_STEPS_PER_TICK)
}
</script>

<style scoped>
.range-wrapper {
  display: flex;
  flex-direction: row;
  align-items: stretch;
  width: 100%;
  max-width: 420px;
  height: 100%;
  min-height: 280px;
  margin: 0 auto;
  user-select: none;
  touch-action: none;
  font-family: var(--app-font, ui-sans-serif, system-ui, sans-serif);
}

.range-left {
  flex: 0 0 auto;
  display: flex;
  flex-direction: row;
  align-items: stretch;
  gap: 10px;
  padding: 26px 0;
}

.scale-col {
  position: relative;
  width: 56px;
}

.tick-row {
  position: absolute;
  right: 0;
  display: flex;
  align-items: center;
  gap: 5px;
  transform: translateY(50%);
}

.tick-label {
  font-size: 13px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  color: var(--app-dim, var(--admin-text-dim, #60708f));
  text-align: right;
  min-width: 36px;
  transition: color 0.2s;
}
.tick-label.active { color: var(--app-ink, var(--admin-text, #14213d)); }

.tick-mark {
  width: 10px;
  height: 2px;
  border-radius: 1px;
  background: var(--app-border-strong, var(--admin-border-strong, rgba(20, 33, 61, 0.24)));
  transition: background 0.2s;
}
.tick-mark.active { background: var(--app-accent, var(--admin-primary-solid, #2563eb)); }

.track-bar {
  position: relative;
  width: 8px;
  background: var(--app-surface-hover, var(--admin-surface-hover, #e3eaf7));
  border-radius: 999px;
  flex-shrink: 0;
}

.track-fill {
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  border-radius: 999px;
  background: var(--app-accent, var(--admin-primary-solid, #2563eb));
  transition: height 0.04s linear;
}

.thumb {
  position: absolute;
  left: 50%;
  transform: translate(-50%, 50%);
  width: 44px;
  height: 44px;
  background: var(--app-card, var(--admin-surface, #ffffff));
  border: 3px solid var(--app-accent, var(--admin-primary-solid, #2563eb));
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: var(--app-shadow-soft, 0 3px 12px rgba(20, 33, 61, 0.18));
  transition: box-shadow 0.15s, transform 0.04s linear;
  z-index: 5;
}
.thumb.dragging {
  box-shadow: 0 0 0 6px var(--app-accent-soft, #e3ecff), var(--app-shadow-lift, 0 8px 20px rgba(20, 33, 61, 0.22));
}

.thumb-lines {
  display: flex;
  flex-direction: column;
  gap: 3px;
}
.thumb-lines span {
  display: block;
  width: 14px;
  height: 2px;
  border-radius: 1px;
  background: var(--app-accent, var(--admin-primary-solid, #2563eb));
  opacity: 0.7;
}

.value-display {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 0 14px;
  gap: 2px;
  pointer-events: none;
}

.value-num {
  font-size: 42px;
  font-weight: 800;
  font-variant-numeric: tabular-nums;
  letter-spacing: -0.03em;
  color: var(--app-accent, var(--admin-primary, #2563eb));
  line-height: 1;
}
.value-unit {
  font-size: 14px;
  font-weight: 700;
  color: var(--app-dim, var(--admin-text-dim, #60708f));
  letter-spacing: 0.02em;
}

.correct-marker {
  position: absolute;
  left: 50%;
  transform: translate(-50%, 50%);
  width: 22px;
  height: 4px;
  background: var(--app-mint-ink, var(--admin-success, #15803d));
  border-radius: 999px;
  z-index: 4;
}
.correct-tag {
  position: absolute;
  left: 28px;
  top: 50%;
  transform: translateY(-50%);
  background: var(--app-mint-bg, var(--admin-success-soft, #dcfce7));
  color: var(--app-mint-ink, var(--admin-success, #15803d));
  border: 1px solid color-mix(in srgb, var(--app-mint-ink, #15803d) 35%, transparent);
  font-size: 11px;
  font-weight: 800;
  font-variant-numeric: tabular-nums;
  padding: 2px 7px;
  border-radius: 999px;
  white-space: nowrap;
}

.scroll-zone {
  width: 60px;
  flex-shrink: 0;
  margin: 8px 0 8px 10px;
  border-radius: 14px;
  background: var(--app-surface, var(--admin-surface-subtle, #eef2f9));
  border: 1.5px solid var(--app-border, var(--admin-border, rgba(20, 33, 61, 0.14)));
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  cursor: ns-resize;
  transition: background 0.25s, border-color 0.25s, box-shadow 0.25s;
  overflow: hidden;
  position: relative;
  gap: 6px;
}

@keyframes wheel-pulse {
  0%, 100% { box-shadow: 0 0 0 0 rgba(37, 99, 235, 0); }
  50% { box-shadow: 0 0 0 4px var(--app-accent-soft, #e3ecff); }
}

.scroll-zone.hint {
  background: var(--app-accent-soft, var(--admin-primary-soft, #e3ecff));
  border-color: var(--app-accent-border, var(--admin-primary-border, rgba(37, 99, 235, 0.36)));
  animation: wheel-pulse 2.2s ease-in-out infinite;
}

.scroll-zone.active {
  background: var(--app-accent-soft, var(--admin-primary-soft, #e3ecff));
  border-color: var(--app-accent, var(--admin-primary-solid, #2563eb));
  animation: none;
  box-shadow: 0 0 0 3px var(--app-accent-soft, #e3ecff);
}

.hint-arrows {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  justify-content: space-between;
  padding: 10px 0;
  pointer-events: none;
}

@keyframes arrow-bob-up {
  0%, 100% { transform: translateY(0); opacity: 0.6; }
  50% { transform: translateY(-4px); opacity: 1; }
}
@keyframes arrow-bob-down {
  0%, 100% { transform: translateY(0); opacity: 0.6; }
  50% { transform: translateY(4px); opacity: 1; }
}

.arrow {
  width: 22px;
  height: 22px;
  color: var(--app-accent, var(--admin-primary, #2563eb));
}
.arrow-up { animation: arrow-bob-up 1.4s ease-in-out infinite; }
.arrow-down { animation: arrow-bob-down 1.4s ease-in-out infinite; }

.notches {
  display: flex;
  flex-direction: column;
  gap: 9px;
  align-items: center;
  transition: opacity 0.25s;
}

.notches.faded {
  opacity: 0.4;
}

.notch {
  width: 30px;
  height: 2px;
  border-radius: 1px;
  background: var(--app-border-strong, var(--admin-border-strong, rgba(20, 33, 61, 0.24)));
}

.notch.center {
  width: 38px;
  background: var(--app-accent-border, var(--admin-primary-border, rgba(37, 99, 235, 0.36)));
}

.scroll-zone.active .notch {
  background: var(--app-accent-border, var(--admin-primary-border, rgba(37, 99, 235, 0.36)));
}
.scroll-zone.active .notch.center {
  background: var(--app-accent, var(--admin-primary-solid, #2563eb));
}

@media (prefers-reduced-motion: reduce) {
  .scroll-zone.hint,
  .arrow-up,
  .arrow-down {
    animation: none;
  }
}
</style>
