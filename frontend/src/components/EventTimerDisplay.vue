<template>
  <div
    v-if="timer"
    class="etd-root"
    :class="[
      variant === 'compact' ? 'etd-compact' : 'etd-stage',
      `style-${timer.style || 'minimal'}`,
      `mode-${timer.mode || 'countdown'}`,
      stateClass,
      metrics.isLong ? 'is-long' : '',
      timer.pulseEnabled && timer.mode !== 'stopwatch' ? 'pulse-on' : ''
    ]"
    role="timer"
    aria-live="polite"
  >
    <template v-if="variant === 'compact'">
      <div class="etd-compact-left">
        <span v-if="kickerLabel" class="etd-compact-kicker">{{ kickerLabel }}</span>
        <span class="etd-compact-title">{{ timer.title || $t('event_timer.title') }}</span>
      </div>
      <div class="etd-compact-time">
        {{ metrics.isFinished ? (timer.finishText || '00:00') : metrics.displayText }}
      </div>
    </template>

    <template v-else>
      <div class="etd-inner">
        <div class="etd-kicker-row">
          <span v-if="kickerLabel" class="etd-kicker" :style="{ fontSize: kickerFontSize }">{{ kickerLabel }}</span>
          <span v-if="metrics.isPaused" class="etd-pause-chip">{{ $t('event_timer.status_paused') }}</span>
        </div>

        <h2 v-if="timer.title" class="etd-title" :style="{ fontSize: titleFontSize }">{{ timer.title }}</h2>

        <div class="etd-clock-wrap">
          <svg
            v-if="timer.style === 'neon' && !metrics.isFinished && timer.mode !== 'stopwatch'"
            class="etd-ring"
            viewBox="0 0 120 120"
            aria-hidden="true"
          >
            <circle cx="60" cy="60" r="52" fill="none" stroke="rgba(10, 132, 255, 0.22)" stroke-width="5" />
            <circle
              cx="60"
              cy="60"
              r="52"
              fill="none"
              :stroke="ringColor"
              stroke-width="5"
              stroke-linecap="round"
              :stroke-dasharray="RING_CIRCUMFERENCE"
              :stroke-dashoffset="ringDashOffset"
              transform="rotate(-90 60 60)"
            />
          </svg>
          <div class="etd-time">{{ metrics.displayText }}</div>
        </div>

        <div v-if="metrics.isFinished" class="etd-finish-block">
          <div class="etd-finish-zero">00:00</div>
          <div class="etd-finish-headline" :style="{ fontSize: finishFontSize }">{{ finishLabel }}</div>
        </div>

        <p v-if="!metrics.isFinished && timer.subtitle" class="etd-subtitle" :style="{ fontSize: subtitleFontSize }">{{ timer.subtitle }}</p>

        <div v-if="metrics.progress !== null && timer.style !== 'neon'" class="etd-progress-track">
          <div class="etd-progress-fill" :style="{ width: `${metrics.progress * 100}%` }"></div>
        </div>
      </div>

      <button
        v-if="showUnmute"
        type="button"
        class="etd-unmute"
        @click="$emit('unlock-audio')"
      >
        <AppIcon name="volumeX" :size="16" aria-hidden="true" />
        <span>{{ $t('projector.enable_sound') }}</span>
      </button>
    </template>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { computeTimerMetrics } from '../composables/useEventTimer'
import AppIcon from './AppIcon.vue'

const { t } = useI18n()

const RING_CIRCUMFERENCE = 326.7256

const props = defineProps({
  timer: {
    type: Object,
    default: null
  },
  nowMs: {
    type: Number,
    default: () => Date.now()
  },
  variant: {
    type: String,
    default: 'fullscreen',
    validator: (v) => v === 'fullscreen' || v === 'compact'
  },
  showUnmute: {
    type: Boolean,
    default: false
  }
})

defineEmits(['unlock-audio'])

const metrics = computed(() => computeTimerMetrics(props.timer, props.nowMs))

const stateClass = computed(() => {
  if (metrics.value.isFinished) return 'state-finished'
  if (metrics.value.isLow) return 'state-low'
  if (metrics.value.isPaused) return 'state-paused'
  return 'state-running'
})

const kickerLabel = computed(() => {
  if (!props.timer) return ''
  if (props.timer.mode === 'target_time' && props.timer.targetTime) {
    return `${props.timer.kicker ? props.timer.kicker + ' · ' : ''}${props.timer.targetTime}`
  }
  return props.timer.kicker || ''
})

const finishLabel = computed(() => props.timer?.finishText || t('event_timer.default_finish'))

const titleFontSize = computed(() => {
  const len = (props.timer?.title || '').trim().length
  if (len <= 16) return 'max(24px, min(7.2cqw, 11dvh))'
  if (len <= 30) return 'max(22px, min(5.8cqw, 9dvh))'
  if (len <= 50) return 'max(20px, min(4.6cqw, 7.2dvh))'
  if (len <= 80) return 'max(18px, min(3.7cqw, 5.8dvh))'
  return 'max(16px, min(3cqw, 4.8dvh))'
})

const subtitleFontSize = computed(() => {
  const len = (props.timer?.subtitle || '').trim().length
  if (len <= 24) return 'max(18px, min(3.8cqw, 6dvh))'
  if (len <= 48) return 'max(16px, min(3cqw, 4.8dvh))'
  if (len <= 80) return 'max(14px, min(2.4cqw, 3.8dvh))'
  return 'max(13px, min(2cqw, 3.2dvh))'
})

const kickerFontSize = computed(() => {
  const len = kickerLabel.value.trim().length
  if (len <= 18) return 'max(14px, min(2.6cqw, 4.2dvh))'
  if (len <= 36) return 'max(13px, min(2.1cqw, 3.4dvh))'
  return 'max(12px, min(1.7cqw, 2.8dvh))'
})

const finishFontSize = computed(() => {
  const len = finishLabel.value.trim().length
  if (len <= 18) return 'max(34px, min(9.5cqw, 15dvh))'
  if (len <= 36) return 'max(30px, min(7.6cqw, 12dvh))'
  if (len <= 64) return 'max(24px, min(5.8cqw, 9.2dvh))'
  return 'max(20px, min(4.4cqw, 7dvh))'
})

const ringDashOffset = computed(() => {
  const p = metrics.value.progress ?? 0
  return RING_CIRCUMFERENCE * (1 - p)
})

const ringColor = computed(() => {
  if (metrics.value.isLow) return '#f44336'
  if (metrics.value.isFinished) return '#FFD60A'
  if (metrics.value.isPaused) return '#FF9500'
  return '#0A84FF'
})
</script>

<style scoped>
/* Anchored in ProjectorView's Manrope + obsidian-navy (#08101d–#101827) + Apple accent palette */
.etd-stage {
  container-type: inline-size;
  position: relative;
  width: 100%;
  height: 100dvh;
  min-height: 100dvh;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  text-align: center;
  padding: clamp(20px, 4.5vw, 72px) clamp(20px, 5.5vw, 88px);
  overflow: hidden;
  font-family: inherit;
  transition: background 0.35s ease, color 0.35s ease;
}

.style-minimal {
  background: linear-gradient(160deg, #08101d 0%, #0d1524 55%, #101827 100%);
  color: #f8fafc;
}
.style-glass {
  background:
    radial-gradient(circle at 18% 22%, rgba(10, 132, 255, 0.42) 0%, transparent 48%),
    radial-gradient(circle at 82% 78%, rgba(50, 215, 75, 0.28) 0%, transparent 48%),
    linear-gradient(160deg, #08101d 0%, #0d1524 55%, #101827 100%);
  color: #f8fafc;
}
.style-neon {
  background:
    radial-gradient(circle at 50% 50%, rgba(10, 132, 255, 0.24) 0%, transparent 56%),
    #08101d;
  color: #f5f9ff;
}
.style-bold {
  background:
    linear-gradient(to right, rgba(255, 255, 255, 0.04) 1px, transparent 1px),
    linear-gradient(to bottom, rgba(255, 255, 255, 0.04) 1px, transparent 1px),
    linear-gradient(145deg, #08101d 0%, #0d1524 52%, #0A84FF 100%);
  background-size: 6cqw 6cqw, 6cqw 6cqw, 100% 100%;
  color: #ffffff;
}
.etd-stage.style-bold::before {
  content: '';
  position: absolute;
  left: 0;
  top: 0;
  bottom: 0;
  width: 1.3cqw;
  background: #FFD60A;
}

.etd-inner {
  position: relative;
  z-index: 2;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  width: 100%;
  max-height: 100%;
  gap: 1.2cqw;
}
.etd-stage.style-glass .etd-inner {
  max-width: 84cqw;
  padding: 3.8cqw 5.2cqw;
  border-radius: 24px;
  background: rgba(255, 255, 255, 0.08);
  backdrop-filter: blur(18px);
  -webkit-backdrop-filter: blur(18px);
  border: 1px solid rgba(255, 255, 255, 0.18);
  box-shadow: 0 24px 64px rgba(0, 0, 0, 0.38);
}
.etd-stage.style-bold .etd-inner {
  align-items: flex-start;
  text-align: left;
  padding-left: 3.2cqw;
}

.etd-kicker-row {
  display: inline-flex;
  align-items: center;
  gap: 1.2cqw;
}
.etd-kicker {
  font-size: max(12px, 1.7cqw);
  font-weight: 800;
  letter-spacing: 0.16em;
  text-transform: uppercase;
  opacity: 0.78;
}
.etd-stage.style-bold .etd-kicker {
  background: #FFD60A;
  color: #08101d;
  padding: 0.35cqw 1.2cqw;
  border-radius: 8px;
  opacity: 1;
}
.etd-pause-chip {
  font-size: max(12px, 1.45cqw);
  font-weight: 800;
  letter-spacing: 0.1em;
  text-transform: uppercase;
  padding: 0.3cqw 1cqw;
  border-radius: 999px;
  background: rgba(255, 214, 10, 0.18);
  color: #FFD60A;
  border: 1px solid rgba(255, 214, 10, 0.55);
}
.etd-stage.state-paused .etd-time {
  opacity: 0.64;
}

.etd-title {
  margin: 0;
  line-height: 1.1;
  font-weight: 700;
  letter-spacing: -0.015em;
  overflow-wrap: anywhere;
  max-width: 92cqw;
}
.etd-stage.style-bold .etd-title {
  font-weight: 800;
  text-transform: uppercase;
  letter-spacing: 0.02em;
}

.etd-clock-wrap {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
}
.etd-stage.style-bold .etd-clock-wrap {
  justify-content: flex-start;
}
.etd-ring {
  width: min(31cqw, 44dvh);
  height: min(31cqw, 44dvh);
}

.etd-time {
  font-family: inherit;
  font-size: max(48px, min(18cqw, 30dvh));
  font-weight: 800;
  line-height: 0.96;
  letter-spacing: -0.03em;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.etd-stage.is-long .etd-time {
  font-size: max(36px, min(13.2cqw, 24dvh));
}
.etd-stage.style-bold .etd-time {
  font-size: max(50px, min(19cqw, 31dvh));
  text-shadow: 0 8px 32px rgba(0, 0, 0, 0.35);
}
.etd-stage.style-bold.is-long .etd-time {
  font-size: max(36px, min(13cqw, 23dvh));
}
.etd-stage.style-neon:not(.state-finished):not(.mode-stopwatch) .etd-time {
  position: absolute;
  font-size: max(28px, min(8cqw, 12dvh));
  text-shadow: 0 0 24px rgba(10, 132, 255, 0.8), 0 0 48px rgba(10, 132, 255, 0.35);
}
.etd-stage.style-neon.is-long:not(.state-finished):not(.mode-stopwatch) .etd-time {
  font-size: max(15px, min(4.8cqw, 7.6dvh));
  letter-spacing: -0.04em;
}
.etd-stage.state-finished .etd-clock-wrap {
  display: none;
}

.etd-finish-block {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 1cqw;
}
.etd-stage.style-bold .etd-finish-block {
  align-items: flex-start;
}
.etd-finish-zero {
  font-family: inherit;
  font-size: max(18px, 3.8cqw);
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  opacity: 0.72;
  letter-spacing: 0.04em;
}
.etd-finish-headline {
  font-size: max(30px, 7cqw);
  font-weight: 800;
  line-height: 1.05;
  color: #FFD60A;
  letter-spacing: -0.02em;
  text-shadow: 0 0 28px rgba(255, 214, 10, 0.32);
  overflow-wrap: anywhere;
}

.etd-subtitle {
  margin: 0.2cqw 0 0;
  font-size: max(14px, 2cqw);
  opacity: 0.84;
  overflow-wrap: anywhere;
}

.etd-progress-track {
  width: 72cqw;
  max-width: 100%;
  height: max(6px, 0.9cqw);
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.16);
  overflow: hidden;
  margin-top: 0.8cqw;
}
.etd-stage.style-bold .etd-progress-track {
  width: 82cqw;
}
.etd-progress-fill {
  height: 100%;
  border-radius: 999px;
  background: #32D74B;
  transition: width 0.25s linear, background 0.25s ease;
}
.etd-stage.style-glass .etd-progress-fill {
  background: linear-gradient(90deg, #0A84FF, #32D74B);
}
.etd-stage.style-bold .etd-progress-fill {
  background: #FFD60A;
}

/* Mirrors projector.css .unmute-btn exactly */
.etd-unmute {
  position: absolute;
  bottom: calc(20px + env(safe-area-inset-bottom, 0px));
  right: calc(20px + env(safe-area-inset-right, 0px));
  z-index: 4;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 10px 16px;
  border-radius: 20px;
  background: rgba(255, 255, 255, 0.2);
  backdrop-filter: blur(10px);
  -webkit-backdrop-filter: blur(10px);
  border: 1px solid rgba(255, 255, 255, 0.4);
  color: #fff;
  font-family: inherit;
  font-size: 1rem;
  font-weight: 600;
  cursor: pointer;
  transition: transform 0.15s ease, background 0.15s ease;
}
.etd-unmute:hover {
  transform: scale(1.05);
  background: rgba(255, 255, 255, 0.3);
}
.etd-unmute:focus-visible {
  outline: 2px solid #ffffff;
  outline-offset: 2px;
}

@keyframes etdPulseBorder {
  0%, 100% { box-shadow: inset 0 0 0 0 rgba(244, 67, 54, 0); }
  50% { box-shadow: inset 0 0 0 10px rgba(244, 67, 54, 0.82), inset 0 0 80px rgba(244, 67, 54, 0.4); }
}
@keyframes etdBeat {
  0%, 100% { transform: scale(1); }
  50% { transform: scale(1.04); }
}
.etd-stage.state-low.pulse-on {
  animation: etdPulseBorder 1s ease-in-out infinite;
}
.etd-stage.state-low.pulse-on .etd-time {
  color: #f44336;
  animation: etdBeat 1s ease-in-out infinite;
}
.etd-stage.state-low.pulse-on .etd-progress-fill {
  background: #f44336;
}
.etd-stage.state-finished.pulse-on {
  animation: etdPulseBorder 1.4s ease-in-out infinite;
}

@media (prefers-reduced-motion: reduce) {
  .etd-stage.state-low.pulse-on,
  .etd-stage.state-finished.pulse-on {
    animation: none;
    box-shadow: inset 0 0 0 6px rgba(244, 67, 54, 0.85);
  }
  .etd-stage.state-low.pulse-on .etd-time {
    animation: none;
  }
  .etd-unmute:hover {
    transform: none;
  }
}

/* Compact variant for future reuse between game questions/blocks (dark stage surface) */
.etd-compact {
  container-type: inline-size;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 16px;
  border-radius: 12px;
  border: 1px solid rgba(255, 255, 255, 0.16);
  color: #f8fafc;
  font-family: inherit;
}
.etd-compact.style-bold {
  border-left: 4px solid #FFD60A;
}
.etd-compact-left {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.etd-compact-kicker {
  font-size: 11px;
  font-weight: 800;
  letter-spacing: 0.1em;
  text-transform: uppercase;
  opacity: 0.72;
}
.etd-compact-title {
  font-size: 14px;
  font-weight: 700;
}
.etd-compact-time {
  font-family: inherit;
  font-size: 26px;
  font-weight: 800;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}
.etd-compact.state-low .etd-compact-time {
  color: #f44336;
}
.etd-compact.state-finished .etd-compact-time {
  font-size: 16px;
  color: #FFD60A;
}
</style>
