<template>
  <span class="prompt-timer-watermark" :style="{ color: watermarkColor }" aria-hidden="true">{{ seconds }}</span>
  <div class="prompt-timer-rail" role="timer" :aria-label="$t('solo.play.time_remaining')">
    <div
      class="prompt-timer-rail__fill"
      :style="{ width: `${pct}%`, backgroundColor: fillColor }"
    ></div>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  progress: { type: Number, default: 1 },
  seconds: { type: Number, default: 0 },
  isHurry: { type: Boolean, default: false },
  isCritical: { type: Boolean, default: false }
})

const pct = computed(() => Math.max(0, Math.min(100, props.progress * 100)))

const fillColor = computed(() => {
  if (props.isCritical) return 'var(--app-rose-ink, #b91c1c)'
  if (props.isHurry) return 'var(--app-amber-ink, #d97706)'
  return 'var(--app-accent, #2563eb)'
})

const watermarkColor = computed(() => {
  if (props.isCritical) return 'color-mix(in srgb, var(--app-rose-ink, #b91c1c) 24%, transparent)'
  if (props.isHurry) return 'color-mix(in srgb, var(--app-amber-ink, #d97706) 24%, transparent)'
  return 'color-mix(in srgb, var(--app-accent, #2563eb) 18%, transparent)'
})
</script>

<style scoped>
.prompt-timer-watermark {
  position: absolute;
  right: 12px;
  top: 50%;
  transform: translateY(-50%);
  font-size: 3.1rem;
  font-weight: 800;
  line-height: 1;
  letter-spacing: -0.05em;
  font-variant-numeric: tabular-nums;
  pointer-events: none;
  z-index: 0;
  transition: color 200ms ease;
}

.prompt-timer-rail {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  height: 5px;
  background: var(--app-surface);
  overflow: hidden;
  z-index: 2;
}

.prompt-timer-rail__fill {
  height: 100%;
  transition: width 110ms linear, background-color 200ms ease;
}
</style>
