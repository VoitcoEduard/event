<template>
  <div class="quiz-edge-timer" :class="[`phase-${phase}`, `theme-${theme}`]" aria-hidden="true">
    <div class="quiz-edge-timer__track">
      <div
        class="quiz-edge-timer__fill"
        :style="{ width: `${pct}%`, backgroundColor: fillColor }"
      ></div>
      <span
        v-for="mark in notches"
        :key="mark.sec"
        class="quiz-edge-timer__tick"
        :style="{ left: `${mark.pct}%` }"
      ></span>
    </div>
    <span
      v-for="mark in notches"
      :key="`lbl-${mark.sec}`"
      class="quiz-edge-timer__tick-label"
      :style="{ left: `${mark.pct}%` }"
    >{{ mark.sec }}{{ timeUnit }}</span>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const { locale } = useI18n()
const timeUnit = computed(() => (locale.value === 'ru' ? 'с' : 's'))

const props = defineProps({
  progress: { type: Number, default: 0 },
  durationSec: { type: Number, default: 15 },
  phase: { type: String, default: 'active' }, // active | presenting | reveal
  isHurry: { type: Boolean, default: false },
  isCritical: { type: Boolean, default: false },
  theme: { type: String, default: 'stage' } // stage | adaptive
})

const pct = computed(() => Math.max(0, Math.min(100, props.progress * 100)))

const fillColor = computed(() => {
  if (props.theme === 'adaptive') {
    if (props.phase === 'reveal') return 'var(--admin-success-solid, #15803d)'
    if (props.isCritical) return 'var(--admin-danger-solid, #b91c1c)'
    if (props.isHurry) return 'var(--admin-warning, #d97706)'
    return 'var(--admin-primary-solid, #2563eb)'
  }
  if (props.phase === 'reveal') return '#2b8a57'
  if (props.isCritical) return '#eea3ab'
  if (props.isHurry) return '#f0c980'
  return '#4c7cf0'
})

const notches = computed(() => {
  if (props.phase !== 'active') return []
  const dur = Number(props.durationSec) || 0
  if (dur <= 6) return []
  const candidates = dur <= 20 ? [5, 10, 15] : dur <= 45 ? [10, 20, 30] : [15, 30, 45]
  return candidates
    .filter((sec) => sec > 0 && sec < dur - 2)
    .map((sec) => ({ sec, pct: (sec / dur) * 100 }))
})
</script>

<style scoped>
.quiz-edge-timer {
  position: relative;
  width: 100%;
  flex-shrink: 0;
  z-index: 15;
}

.quiz-edge-timer__track {
  position: relative;
  width: 100%;
  height: 10px;
  background: rgba(255, 255, 255, 0.1);
  overflow: hidden;
}

.quiz-edge-timer.theme-adaptive .quiz-edge-timer__track {
  background: var(--admin-surface-subtle, rgba(20, 33, 61, 0.1));
}

.quiz-edge-timer.theme-adaptive .quiz-edge-timer__tick {
  background: var(--admin-bg, rgba(255, 255, 255, 0.85));
}

.quiz-edge-timer.theme-adaptive .quiz-edge-timer__tick-label {
  color: var(--admin-text-dim, rgba(70, 84, 114, 0.78));
}

.quiz-edge-timer__fill {
  position: relative;
  height: 100%;
  border-radius: 0 4px 4px 0;
  transition: width 110ms linear, background-color 200ms ease;
}

.quiz-edge-timer__fill::after {
  content: '';
  position: absolute;
  top: 0;
  right: 0;
  bottom: 0;
  width: 18px;
  background: linear-gradient(90deg, rgba(255, 255, 255, 0), rgba(255, 255, 255, 0.35));
}

.quiz-edge-timer__tick {
  position: absolute;
  top: 0;
  bottom: 0;
  width: 2px;
  background: rgba(20, 22, 26, 0.72);
  transform: translateX(-50%);
  pointer-events: none;
}

.quiz-edge-timer__tick-label {
  position: absolute;
  top: 12px;
  transform: translateX(-50%);
  font-size: 0.68rem;
  font-weight: 800;
  letter-spacing: 0.03em;
  color: rgba(241, 243, 245, 0.52);
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
  pointer-events: none;
}

@media (max-width: 640px) {
  .quiz-edge-timer__tick-label {
    display: none;
  }
}
</style>
