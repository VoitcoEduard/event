<template>
  <div
    class="quiz-timer-ring"
    :class="[`theme-${theme}`, { 'is-hurry': isHurry, 'is-critical': isCritical, 'is-reveal': phase === 'reveal' }]"
    :style="{ width: `${size}px`, height: `${size}px` }"
  >
    <svg class="quiz-timer-ring__svg" viewBox="0 0 56 56" aria-hidden="true">
      <circle class="quiz-timer-ring__bg" cx="28" cy="28" r="23" />
      <circle
        class="quiz-timer-ring__fg"
        cx="28"
        cy="28"
        r="23"
        :stroke-dasharray="CIRCUMFERENCE"
        :stroke-dashoffset="dashOffset"
        :style="{ stroke: ringColor }"
      />
    </svg>
    <div class="quiz-timer-ring__center">
      <slot />
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const CIRCUMFERENCE = 2 * Math.PI * 23

const props = defineProps({
  progress: { type: Number, default: 1 },
  phase: { type: String, default: 'active' }, // active | presenting | reveal
  isHurry: { type: Boolean, default: false },
  isCritical: { type: Boolean, default: false },
  size: { type: Number, default: 58 },
  theme: { type: String, default: 'stage' } // stage | adaptive
})

const dashOffset = computed(() => {
  const clamped = Math.max(0, Math.min(1, props.progress))
  return CIRCUMFERENCE * (1 - clamped)
})

const ringColor = computed(() => {
  if (props.theme === 'adaptive') {
    if (props.phase === 'reveal') return 'var(--admin-success-solid, #15803d)'
    if (props.isCritical) return 'var(--admin-danger-solid, #b91c1c)'
    if (props.isHurry) return 'var(--admin-warning, #d97706)'
    return 'var(--admin-primary-solid, #2563eb)'
  }
  if (props.phase === 'reveal') return '#92cfa8'
  if (props.isCritical) return '#eea3ab'
  if (props.isHurry) return '#f0c980'
  return '#4c7cf0'
})
</script>

<style scoped>
.quiz-timer-ring {
  position: relative;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.quiz-timer-ring__svg {
  width: 100%;
  height: 100%;
  transform: rotate(-90deg);
}

.quiz-timer-ring__bg {
  fill: none;
  stroke: rgba(255, 255, 255, 0.14);
  stroke-width: 5;
}

.quiz-timer-ring.theme-adaptive .quiz-timer-ring__bg {
  stroke: var(--admin-border-strong, rgba(20, 33, 61, 0.18));
}

.quiz-timer-ring__fg {
  fill: none;
  stroke: #4c7cf0;
  stroke-width: 5;
  stroke-linecap: round;
  transition: stroke-dashoffset 110ms linear, stroke 200ms ease;
}

.quiz-timer-ring__center {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
}

@keyframes ringPulse {
  0%, 100% { transform: scale(1); }
  50% { transform: scale(1.06); }
}

.quiz-timer-ring.is-hurry,
.quiz-timer-ring.is-critical {
  animation: ringPulse 0.85s ease-in-out infinite;
}

@media (prefers-reduced-motion: reduce) {
  .quiz-timer-ring.is-hurry,
  .quiz-timer-ring.is-critical {
    animation: none;
  }
}
</style>
