<template>
  <div v-if="eventId" class="etp-anchor">
    <button
      ref="pillRef"
      type="button"
      class="etp-pill-btn"
      :class="pillClass"
      :aria-expanded="isOpen ? 'true' : 'false'"
      :title="$t('event_timer.open_panel')"
      @click="toggleOpen"
    >
      <span class="etp-dot" aria-hidden="true"></span>
      <AppIcon name="clock" :size="15" aria-hidden="true" />
      <span class="etp-pill-text">{{ pillLabel }}</span>
    </button>

    <Teleport to="body">
      <div
        v-if="isOpen"
        class="etp-backdrop"
        aria-hidden="true"
        @click="collapse"
      ></div>
      <div
        v-if="isOpen"
        class="etp-popover"
        :style="popoverDesktopStyle"
        role="dialog"
        :aria-label="$t('event_timer.title')"
      >
        <div class="etp-pop-head">
          <div class="etp-pop-title">
            <AppIcon name="clock" :size="16" aria-hidden="true" />
            <span>{{ $t('event_timer.title') }}</span>
          </div>
          <div class="etp-pop-head-right">
            <button
              type="button"
              class="etp-collapse-btn"
              :title="$t('event_timer.collapse')"
              @click="collapse"
            >
              {{ $t('event_timer.collapse') }}
            </button>
          </div>
        </div>

        <p v-if="errorMessage" class="etp-error" role="alert">{{ errorMessage }}</p>

        <div class="etp-pop-grid">
          <div class="etp-col">
            <div class="etp-inline-2">
              <div>
                <label class="etp-label" for="etp-mode">{{ $t('event_timer.mode') }}</label>
                <select
                  id="etp-mode"
                  v-model="draft.mode"
                  class="etp-select"
                  :disabled="metrics.isLocked"
                >
                  <option value="countdown">{{ $t('event_timer.mode_countdown') }}</option>
                  <option value="target_time">{{ $t('event_timer.mode_target_time') }}</option>
                  <option value="stopwatch">{{ $t('event_timer.mode_stopwatch') }}</option>
                </select>
              </div>

              <div v-if="draft.mode === 'countdown'">
                <label class="etp-label" for="etp-duration">{{ $t('event_timer.duration') }}</label>
                <input
                  id="etp-duration"
                  v-model="durationInput"
                  type="text"
                  class="etp-input"
                  placeholder="05:00"
                  :disabled="metrics.isLocked"
                  @change="syncDurationFromInput"
                />
              </div>

              <div v-else-if="draft.mode === 'target_time'">
                <label class="etp-label" for="etp-target">{{ $t('event_timer.target_time') }}</label>
                <input
                  id="etp-target"
                  v-model="draft.targetTime"
                  type="time"
                  class="etp-input"
                  :disabled="metrics.isLocked"
                />
              </div>
            </div>

            <div class="etp-inline-2">
              <div>
                <label class="etp-label" for="etp-kicker">{{ $t('event_timer.kicker') }}</label>
                <input
                  id="etp-kicker"
                  v-model="draft.kicker"
                  type="text"
                  maxlength="60"
                  class="etp-input"
                  :placeholder="$t('event_timer.kicker_placeholder')"
                />
              </div>
              <div>
                <label class="etp-label" for="etp-title">{{ $t('event_timer.heading') }}</label>
                <input
                  id="etp-title"
                  v-model="draft.title"
                  type="text"
                  maxlength="160"
                  class="etp-input"
                  :placeholder="$t('event_timer.heading_placeholder')"
                />
              </div>
            </div>

            <div class="etp-inline-2">
              <div>
                <label class="etp-label" for="etp-subtitle">{{ $t('event_timer.subtitle') }}</label>
                <input
                  id="etp-subtitle"
                  v-model="draft.subtitle"
                  type="text"
                  maxlength="160"
                  class="etp-input"
                  :placeholder="$t('event_timer.subtitle_placeholder')"
                />
              </div>
              <div>
                <label class="etp-label" for="etp-finish">{{ $t('event_timer.finish_text') }}</label>
                <input
                  id="etp-finish"
                  v-model="draft.finishText"
                  type="text"
                  maxlength="160"
                  class="etp-input"
                  :placeholder="$t('event_timer.finish_placeholder')"
                />
              </div>
            </div>

            <div>
              <span class="etp-label">{{ $t('event_timer.style') }}</span>
              <div class="etp-swatches">
                <button
                  v-for="s in STYLE_OPTIONS"
                  :key="s.id"
                  type="button"
                  class="etp-sw"
                  :class="[`sw-${s.id}`, { 'is-active': draft.style === s.id }]"
                  @click="selectStyle(s.id)"
                >
                  {{ $t(s.labelKey) }}
                </button>
              </div>
            </div>

            <div v-if="draft.mode !== 'stopwatch'" class="etp-checks">
              <label>
                <input v-model="draft.pulseEnabled" type="checkbox" @change="pushLiveUpdate" />
                <span>{{ $t('event_timer.pulse_label') }}</span>
              </label>
              <input
                v-model.number="draft.pulseThresholdSec"
                type="number"
                min="3"
                max="300"
                class="etp-input etp-num"
                @change="pushLiveUpdate"
              />
              <span class="etp-unit">{{ $t('event_timer.sec_short') }}</span>
              <label>
                <input v-model="draft.soundEnabled" type="checkbox" @change="pushLiveUpdate" />
                <span>{{ $t('event_timer.sound_label') }}</span>
              </label>
            </div>

            <div v-if="draft.mode !== 'stopwatch' && draft.soundEnabled" class="etp-vol-row">
              <span>{{ $t('event_timer.volume') }}</span>
              <input
                v-model.number="draft.soundVolume"
                type="range"
                min="0"
                max="1"
                step="0.05"
                @change="pushLiveUpdate"
              />
              <span>{{ Math.round((draft.soundVolume ?? 0.75) * 100) }}%</span>
            </div>

            <div class="etp-actions">
              <button
                v-if="!metrics.isLocked"
                type="button"
                class="etp-btn primary"
                :disabled="isLoading"
                @click="handleStart"
              >
                <AppIcon name="play" :size="14" aria-hidden="true" />
                <span>{{ $t('event_timer.start') }}</span>
              </button>
              <template v-else>
                <button
                  v-if="activeTimer?.mode !== 'target_time'"
                  type="button"
                  class="etp-btn primary"
                  :disabled="isLoading"
                  @click="handlePauseResume"
                >
                  <AppIcon :name="metrics.isPaused ? 'play' : 'stop'" :size="14" aria-hidden="true" />
                  <span>{{ metrics.isPaused ? $t('event_timer.resume') : $t('event_timer.pause') }}</span>
                </button>
                <button
                  v-if="activeTimer?.mode === 'countdown'"
                  type="button"
                  class="etp-btn"
                  :disabled="isLoading"
                  @click="sendAction('adjust', { deltaSec: 60 })"
                >
                  <AppIcon name="plus" :size="14" aria-hidden="true" />
                  <span>1 {{ $t('event_timer.min_short') }}</span>
                </button>
                <button
                  type="button"
                  class="etp-btn"
                  :disabled="isLoading"
                  @click="pushLiveUpdate"
                >
                  <AppIcon name="check" :size="14" aria-hidden="true" />
                  <span>{{ $t('event_timer.apply') }}</span>
                </button>
              </template>

              <button
                v-if="activeTimer"
                type="button"
                class="etp-btn"
                :disabled="isLoading"
                @click="sendAction('reset')"
              >
                {{ $t('event_timer.reset') }}
              </button>
              <button
                v-if="activeTimer"
                type="button"
                class="etp-btn danger"
                :disabled="isLoading"
                @click="handleDismiss"
              >
                <AppIcon name="close" :size="14" aria-hidden="true" />
                <span>{{ $t('event_timer.dismiss') }}</span>
              </button>
            </div>
          </div>

          <div class="etp-col">
            <span class="etp-label">{{ $t('event_timer.presets') }}</span>
            <div v-if="presets.length === 0" class="etp-empty-presets">
              {{ $t('event_timer.no_presets') }}
            </div>
            <div v-else class="etp-preset-list">
              <div
                v-for="preset in presets"
                :key="preset.id"
                class="etp-preset"
              >
                <button
                  type="button"
                  class="etp-preset-launch"
                  @click="launchPreset(preset)"
                >
                  <span class="etp-preset-info">
                    <span class="etp-preset-name">{{ preset.name }}</span>
                    <span class="etp-preset-meta">
                      {{ modeLabel(preset.mode) }} · {{ preset.style }}
                    </span>
                  </span>
                  <span class="etp-preset-time">{{ presetTimeLabel(preset) }}</span>
                </button>
                <button
                  type="button"
                  class="etp-icon-btn"
                  :aria-label="`${$t('admin.delete_btn')}: ${preset.name}`"
                  @click="deletePreset(preset.id)"
                >
                  <AppIcon name="trash" :size="14" aria-hidden="true" />
                </button>
              </div>
            </div>

            <div class="etp-save-preset-row">
              <input
                v-model="newPresetName"
                type="text"
                maxlength="80"
                class="etp-input"
                :placeholder="$t('event_timer.preset_name_placeholder')"
              />
              <button
                type="button"
                class="etp-btn"
                :disabled="!newPresetName.trim()"
                @click="saveCurrentAsPreset"
              >
                {{ $t('event_timer.save_preset') }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { formatTimerClock, useEventTimer } from '../composables/useEventTimer'
import AppIcon from './AppIcon.vue'

const STYLE_OPTIONS = [
  { id: 'minimal', labelKey: 'event_timer.style_minimal' },
  { id: 'glass', labelKey: 'event_timer.style_glass' },
  { id: 'neon', labelKey: 'event_timer.style_neon' },
  { id: 'bold', labelKey: 'event_timer.style_bold' }
]

const props = defineProps({
  eventId: {
    type: String,
    required: true
  }
})

const { t } = useI18n()
const timerStore = useEventTimer(() => props.eventId, { admin: true })
const {
  activeTimer,
  presets,
  draft,
  metrics,
  isLoading,
  errorMessage,
  isExpanded,
  savePresets,
  sendAction
} = timerStore

const durationInput = ref(formatTimerClock((draft.value.durationSec || 300) * 1000))
const newPresetName = ref('')

watch(
  () => draft.value.durationSec,
  (sec) => {
    if (typeof sec === 'number' && sec > 0) {
      durationInput.value = formatTimerClock(sec * 1000)
    }
  }
)

const pillRef = ref(null)
const anchorPos = ref({ top: 108, right: 16 })

function updateAnchorPos() {
  const el = pillRef.value
  if (!el || typeof window === 'undefined' || window.innerWidth <= 768) return
  const rect = el.getBoundingClientRect()
  anchorPos.value = {
    top: Math.round(rect.bottom + 8),
    right: Math.max(16, Math.round(window.innerWidth - rect.right))
  }
}

const popoverDesktopStyle = computed(() => ({
  '--etp-top': `${anchorPos.value.top}px`,
  '--etp-right': `${anchorPos.value.right}px`
}))

const isOpen = computed(() => isExpanded.value)

watch(isOpen, (open) => {
  if (open) updateAnchorPos()
})

onMounted(() => {
  window.addEventListener('resize', updateAnchorPos)
  window.addEventListener('scroll', updateAnchorPos, { passive: true })
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', updateAnchorPos)
  window.removeEventListener('scroll', updateAnchorPos)
})

const pillClass = computed(() => {
  if (metrics.value.isLow) return 'is-low'
  if (metrics.value.isPaused) return 'is-paused'
  if (metrics.value.isLocked) return 'is-live'
  return ''
})

const pillLabel = computed(() => {
  if (!activeTimer.value) return t('event_timer.pill_idle')
  if (metrics.value.isFinished) return t('event_timer.status_finished')
  if (metrics.value.isPaused) return `${metrics.value.displayText} · ${t('event_timer.status_paused')}`
  const name = activeTimer.value.title ? ` · ${activeTimer.value.title.split(' ')[0]}` : ''
  return `${metrics.value.displayText}${name}`
})

function toggleOpen() {
  isExpanded.value = !isExpanded.value
}

function collapse() {
  isExpanded.value = false
}

function parseDuration(raw) {
  const parts = String(raw || '').trim().split(':').map(Number)
  if (parts.some((n) => !Number.isFinite(n) || n < 0)) return null
  if (parts.length === 1 && parts[0] > 0) return Math.round(parts[0] * 60)
  if (parts.length === 2) return Math.round(parts[0] * 60 + parts[1])
  if (parts.length === 3) return Math.round(parts[0] * 3600 + parts[1] * 60 + parts[2])
  return null
}

function syncDurationFromInput() {
  const sec = parseDuration(durationInput.value)
  if (sec && sec >= 1 && sec <= 86400) {
    draft.value.durationSec = sec
    durationInput.value = formatTimerClock(sec * 1000)
  } else {
    durationInput.value = formatTimerClock((draft.value.durationSec || 300) * 1000)
  }
}

function browserTimeZone() {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC'
  } catch {
    return 'UTC'
  }
}

async function handleStart() {
  if (draft.value.mode === 'countdown') {
    syncDurationFromInput()
  }
  const ok = await sendAction('start', {
    mode: draft.value.mode,
    style: draft.value.style,
    durationSec: draft.value.durationSec,
    targetTime: draft.value.targetTime,
    timeZone: browserTimeZone(),
    kicker: draft.value.kicker,
    title: draft.value.title,
    subtitle: draft.value.subtitle,
    finishText: draft.value.finishText,
    pulseEnabled: draft.value.pulseEnabled,
    pulseThresholdSec: draft.value.pulseThresholdSec,
    soundEnabled: draft.value.soundEnabled,
    soundVolume: draft.value.soundVolume
  })
  if (ok) isExpanded.value = false
}

async function handlePauseResume() {
  if (metrics.value.isPaused) {
    await sendAction('resume')
  } else {
    await sendAction('pause')
  }
}

async function pushLiveUpdate() {
  if (!activeTimer.value) return
  await sendAction('update', {
    style: draft.value.style,
    kicker: draft.value.kicker,
    title: draft.value.title,
    subtitle: draft.value.subtitle,
    finishText: draft.value.finishText,
    pulseEnabled: draft.value.pulseEnabled,
    pulseThresholdSec: draft.value.pulseThresholdSec,
    soundEnabled: draft.value.soundEnabled,
    soundVolume: draft.value.soundVolume
  })
}

function selectStyle(styleId) {
  draft.value.style = styleId
  if (activeTimer.value) {
    pushLiveUpdate()
  }
}

async function handleDismiss() {
  const ok = await sendAction('dismiss')
  if (ok) isExpanded.value = false
}

function modeLabel(mode) {
  if (mode === 'target_time') return t('event_timer.mode_target_time')
  if (mode === 'stopwatch') return t('event_timer.mode_stopwatch')
  return t('event_timer.mode_countdown')
}

function presetTimeLabel(preset) {
  if (preset.mode === 'target_time') return preset.targetTime || '--:--'
  if (preset.mode === 'stopwatch') return '00:00 ↑'
  return formatTimerClock((preset.durationSec || 0) * 1000)
}

async function launchPreset(preset) {
  draft.value = {
    mode: preset.mode || 'countdown',
    style: preset.style || 'minimal',
    durationSec: preset.durationSec || 300,
    targetTime: preset.targetTime || '19:30',
    kicker: preset.kicker || '',
    title: preset.title || preset.name || '',
    subtitle: preset.subtitle || '',
    finishText: preset.finishText || '',
    pulseEnabled: Boolean(preset.pulseEnabled),
    pulseThresholdSec: Number(preset.pulseThresholdSec || 15),
    soundEnabled: Boolean(preset.soundEnabled),
    soundVolume: Number.isFinite(preset.soundVolume) ? preset.soundVolume : 0.75
  }
  await handleStart()
}

async function saveCurrentAsPreset() {
  const name = newPresetName.value.trim()
  if (!name) return
  if (draft.value.mode === 'countdown') {
    syncDurationFromInput()
  }
  const next = [
    ...presets.value,
    {
      id: `preset-${Date.now()}`,
      name,
      mode: draft.value.mode,
      style: draft.value.style,
      kicker: draft.value.kicker,
      title: draft.value.title || name,
      subtitle: draft.value.subtitle,
      finishText: draft.value.finishText,
      durationSec: draft.value.mode === 'countdown' ? draft.value.durationSec : 0,
      targetTime: draft.value.mode === 'target_time' ? draft.value.targetTime : '',
      pulseEnabled: draft.value.pulseEnabled,
      pulseThresholdSec: draft.value.pulseThresholdSec,
      soundEnabled: draft.value.soundEnabled,
      soundVolume: draft.value.soundVolume
    }
  ]
  const ok = await savePresets(next)
  if (ok) newPresetName.value = ''
}

async function deletePreset(id) {
  const next = presets.value.filter((p) => p.id !== id)
  await savePresets(next)
}
</script>

<style scoped>
.etp-anchor {
  position: relative;
  display: inline-flex;
  align-items: center;
}

.etp-pill-btn {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  min-height: 38px;
  padding: 0 14px;
  border-radius: var(--admin-radius-sm, 8px);
  border: 1px solid var(--admin-border-strong, rgba(20, 33, 61, 0.24));
  background: var(--admin-surface-subtle, #eef2f9);
  color: var(--admin-text, #14213d);
  font-family: inherit;
  font-size: 13px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  cursor: pointer;
  white-space: nowrap;
  transition: background 0.15s ease, border-color 0.15s ease, color 0.15s ease;
}
.etp-pill-btn:hover {
  background: var(--admin-surface-hover, #e3eaf7);
}
.etp-pill-btn:focus-visible {
  outline: 2px solid var(--admin-focus, #2563eb);
  outline-offset: 2px;
}
@keyframes etpLivePulse {
  0%, 100% {
    box-shadow: 0 0 0 0 color-mix(in srgb, var(--admin-danger-solid, #b91c1c) 38%, transparent);
  }
  50% {
    box-shadow: 0 0 0 7px color-mix(in srgb, var(--admin-danger-solid, #b91c1c) 0%, transparent);
  }
}
@keyframes etpDotPulse {
  0%, 100% { opacity: 1; transform: scale(1); }
  50% { opacity: 0.55; transform: scale(1.2); }
}
.etp-pill-btn.is-live {
  background: color-mix(in srgb, var(--admin-danger-solid, #b91c1c) 82%, var(--admin-primary-solid, #2563eb));
  border-color: color-mix(in srgb, var(--admin-danger-solid, #b91c1c) 65%, transparent);
  color: #fff;
  animation: etpLivePulse 2.1s ease-in-out infinite;
}
.etp-pill-btn.is-live:hover {
  background: var(--admin-danger-solid, #b91c1c);
}
.etp-pill-btn.is-paused {
  background: var(--admin-warning-soft, #fef3c7);
  border-color: color-mix(in srgb, var(--admin-warning, #92400e) 38%, var(--admin-border, rgba(20, 33, 61, 0.14)));
  color: var(--admin-warning, #92400e);
}
.etp-pill-btn.is-low {
  background: var(--admin-danger-solid, #b91c1c);
  border-color: var(--admin-danger-solid, #b91c1c);
  color: #fff;
  animation: etpLivePulse 1s ease-in-out infinite;
}
.etp-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: currentColor;
  opacity: 0.65;
}
.etp-pill-btn.is-live .etp-dot,
.etp-pill-btn.is-low .etp-dot {
  background: #ffffff;
  opacity: 1;
  animation: etpDotPulse 1.6s ease-in-out infinite;
}
@media (prefers-reduced-motion: reduce) {
  .etp-pill-btn.is-live,
  .etp-pill-btn.is-low,
  .etp-pill-btn.is-live .etp-dot,
  .etp-pill-btn.is-low .etp-dot {
    animation: none;
  }
}

.etp-backdrop {
  position: fixed;
  inset: 0;
  z-index: 590;
  background: transparent;
}

.etp-popover {
  position: fixed;
  top: var(--etp-top, calc(108px + env(safe-area-inset-top, 0px)));
  right: var(--etp-right, 16px);
  width: min(640px, calc(100vw - 32px));
  max-height: calc(100dvh - var(--etp-top, 108px) - 20px);
  overflow-y: auto;
  z-index: 600;
  background: var(--admin-surface, #ffffff);
  color: var(--admin-text, #14213d);
  border: 1px solid var(--admin-border-strong, rgba(20, 33, 61, 0.24));
  border-radius: var(--admin-radius-lg, 12px);
  box-shadow: var(--admin-shadow, 0 1px 2px rgba(20, 33, 61, 0.06), 0 8px 20px -12px rgba(20, 33, 61, 0.14));
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.etp-pop-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding-bottom: 10px;
  border-bottom: 1px solid var(--admin-border, rgba(20, 33, 61, 0.14));
}
.etp-pop-title {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  font-weight: 700;
}
.etp-pop-head-right {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}
.etp-lock-chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 11px;
  font-weight: 700;
  padding: 4px 10px;
  border-radius: var(--admin-radius-sm, 8px);
  background: var(--admin-warning-soft, #fef3c7);
  color: var(--admin-warning, #92400e);
  border: 1px solid color-mix(in srgb, var(--admin-warning, #92400e) 28%, var(--admin-border, rgba(20, 33, 61, 0.14)));
}
.etp-collapse-btn {
  min-height: 32px;
  border: 1px solid var(--admin-border-strong, rgba(20, 33, 61, 0.24));
  background: var(--admin-surface-subtle, #eef2f9);
  color: var(--admin-text, #14213d);
  border-radius: var(--admin-radius-sm, 8px);
  padding: 0 12px;
  font-family: inherit;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  transition: background 0.15s ease, border-color 0.15s ease;
}
.etp-collapse-btn:hover:not(:disabled) {
  background: var(--admin-surface-hover, #e3eaf7);
}
.etp-collapse-btn:focus-visible {
  outline: 2px solid var(--admin-focus, #2563eb);
  outline-offset: 2px;
}
.etp-collapse-btn:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.etp-error {
  margin: 0;
  padding: 8px 12px;
  border-radius: var(--admin-radius-sm, 8px);
  background: var(--admin-danger-soft, #fee2e2);
  color: var(--admin-danger, #b91c1c);
  border: 1px solid color-mix(in srgb, var(--admin-danger, #b91c1c) 35%, var(--admin-border, rgba(20, 33, 61, 0.14)));
  font-size: 12px;
  font-weight: 600;
}

.etp-pop-grid {
  display: grid;
  grid-template-columns: 1.25fr 1fr;
  gap: 16px;
}
.etp-col {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.etp-inline-2 {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px;
}
.etp-label {
  display: block;
  font-size: 11px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--admin-text-muted, #465472);
  margin-bottom: 4px;
}
.etp-input,
.etp-select {
  width: 100%;
  min-height: 36px;
  padding: 6px 10px;
  border-radius: var(--admin-radius-sm, 8px);
  border: 1px solid var(--admin-border-strong, rgba(20, 33, 61, 0.24));
  background: var(--admin-surface-subtle, #eef2f9);
  color: var(--admin-text, #14213d);
  font-family: inherit;
  font-size: 13px;
  transition: background 0.15s ease, border-color 0.15s ease, box-shadow 0.15s ease;
}
.etp-input:focus,
.etp-select:focus {
  outline: none;
  background: var(--admin-input-focus, #ffffff);
  border-color: var(--admin-primary, #2563eb);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--admin-primary, #2563eb) 20%, transparent);
}
.etp-input:disabled,
.etp-select:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}
.etp-num {
  width: 64px;
  min-height: 32px;
  padding: 4px 8px;
}
.etp-unit {
  font-size: 12px;
  color: var(--admin-text-muted, #465472);
}

.etp-swatches {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 6px;
}
.etp-sw {
  min-height: 34px;
  padding: 0 6px;
  border-radius: var(--admin-radius-sm, 8px);
  font-family: inherit;
  font-size: 12px;
  font-weight: 700;
  color: #fff;
  border: 2px solid transparent;
  cursor: pointer;
  transition: box-shadow 0.15s ease, border-color 0.15s ease, opacity 0.15s ease;
}
.etp-sw:hover {
  opacity: 0.92;
}
.etp-sw:focus-visible {
  outline: 2px solid var(--admin-focus, #2563eb);
  outline-offset: 2px;
}
.etp-sw.is-active {
  border-color: #ffffff;
  box-shadow: 0 0 0 2px var(--admin-primary, #2563eb), 0 0 0 5px color-mix(in srgb, var(--admin-primary, #2563eb) 28%, transparent);
}
.sw-minimal { background: linear-gradient(135deg, #08101d, #101827); }
.sw-glass { background: linear-gradient(135deg, #0a84ff, #32d74b); }
.sw-neon { background: #050a14; color: #0a84ff; box-shadow: inset 0 0 0 1px rgba(10, 132, 255, 0.55); }
.sw-bold { background: linear-gradient(135deg, #0d1524, #0a84ff); color: #ffd60a; }

.etp-checks {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 10px;
  font-size: 12px;
  font-weight: 600;
}
.etp-checks label {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  cursor: pointer;
}
.etp-checks input[type='checkbox'] {
  accent-color: var(--admin-primary, #2563eb);
  width: 16px;
  height: 16px;
}
.etp-checks input[type='checkbox']:focus-visible,
.etp-vol-row input[type='range']:focus-visible {
  outline: 2px solid var(--admin-focus, #2563eb);
  outline-offset: 2px;
}
.etp-vol-row {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
  color: var(--admin-text-muted, #465472);
}
.etp-vol-row input[type='range'] {
  flex: 1;
  accent-color: var(--admin-primary, #2563eb);
}

.etp-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.etp-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-height: 36px;
  padding: 0 12px;
  border-radius: var(--admin-radius-sm, 8px);
  font-family: inherit;
  font-size: 13px;
  font-weight: 600;
  border: 1px solid var(--admin-border-strong, rgba(20, 33, 61, 0.24));
  background: var(--admin-surface-subtle, #eef2f9);
  color: var(--admin-text, #14213d);
  cursor: pointer;
  transition: background 0.15s ease, border-color 0.15s ease, color 0.15s ease;
}
.etp-btn:hover:not(:disabled) {
  background: var(--admin-surface-hover, #e3eaf7);
}
.etp-btn:focus-visible {
  outline: 2px solid var(--admin-focus, #2563eb);
  outline-offset: 2px;
}
.etp-btn:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}
.etp-btn.primary {
  background: var(--admin-primary-solid, #2563eb);
  border-color: var(--admin-primary-solid, #2563eb);
  color: #fff;
  box-shadow: var(--admin-btn-shadow, 0 8px 20px -10px rgba(37, 99, 235, 0.62));
}
.etp-btn.primary:hover:not(:disabled) {
  background: var(--admin-primary-hover, #1d4ed8);
}
.etp-btn.danger {
  background: var(--admin-danger-soft, #fee2e2);
  border-color: color-mix(in srgb, var(--admin-danger, #b91c1c) 35%, var(--admin-border, rgba(20, 33, 61, 0.14)));
  color: var(--admin-danger, #b91c1c);
}
.etp-btn.danger:hover:not(:disabled) {
  background: color-mix(in srgb, var(--admin-danger, #b91c1c) 14%, var(--admin-danger-soft, #fee2e2));
}

.etp-preset-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
  max-height: 260px;
  overflow-y: auto;
}
.etp-empty-presets {
  font-size: 12px;
  color: var(--admin-text-muted, #465472);
  padding: 12px;
  border-radius: var(--admin-radius-md, 10px);
  border: 1px dashed var(--admin-border-strong, rgba(20, 33, 61, 0.24));
  text-align: center;
}
.etp-preset {
  display: flex;
  align-items: center;
  gap: 6px;
  border-radius: var(--admin-radius-md, 10px);
  border: 1px solid var(--admin-border, rgba(20, 33, 61, 0.14));
  background: var(--admin-surface-subtle, #eef2f9);
  padding: 2px 4px 2px 2px;
  transition: border-color 0.15s ease, background 0.15s ease;
}
.etp-preset:hover {
  border-color: var(--admin-primary-border, rgba(37, 99, 235, 0.36));
  background: var(--admin-surface-hover, #e3eaf7);
}
.etp-preset-launch {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 6px 8px;
  border: none;
  background: transparent;
  color: inherit;
  font-family: inherit;
  text-align: left;
  cursor: pointer;
  border-radius: var(--admin-radius-sm, 8px);
}
.etp-preset-launch:focus-visible {
  outline: 2px solid var(--admin-focus, #2563eb);
  outline-offset: -2px;
}
.etp-preset-info {
  display: flex;
  flex-direction: column;
  min-width: 0;
}
.etp-preset-name {
  font-size: 13px;
  font-weight: 700;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.etp-preset-meta {
  font-size: 11px;
  color: var(--admin-text-muted, #465472);
}
.etp-preset-time {
  font-family: inherit;
  font-size: 13px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  flex-shrink: 0;
}
.etp-icon-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 32px;
  min-height: 32px;
  border: none;
  border-radius: var(--admin-radius-sm, 8px);
  background: transparent;
  color: var(--admin-text-dim, #586887);
  cursor: pointer;
  transition: background 0.15s ease, color 0.15s ease;
}
.etp-icon-btn:hover {
  background: var(--admin-danger-soft, #fee2e2);
  color: var(--admin-danger, #b91c1c);
}
.etp-icon-btn:focus-visible {
  outline: 2px solid var(--admin-focus, #2563eb);
  outline-offset: 2px;
}
.etp-save-preset-row {
  display: flex;
  gap: 8px;
  margin-top: auto;
}

@media (max-width: 768px) {
  .etp-backdrop {
    background: var(--admin-overlay, rgba(20, 33, 61, 0.36));
  }
  .etp-popover {
    top: auto;
    bottom: 0;
    left: 0;
    right: 0;
    width: 100%;
    max-height: 84dvh;
    border-radius: var(--admin-radius-lg, 12px) var(--admin-radius-lg, 12px) 0 0;
    border-bottom: none;
    padding-bottom: calc(16px + env(safe-area-inset-bottom, 0px));
  }
  .etp-pop-grid {
    grid-template-columns: 1fr;
  }
  .etp-input,
  .etp-select {
    font-size: 16px;
    min-height: 44px;
  }
  .etp-pill-btn,
  .etp-btn,
  .etp-collapse-btn,
  .etp-sw,
  .etp-preset-launch,
  .etp-checks label {
    min-height: 44px;
  }
  .etp-icon-btn {
    min-width: 44px;
    min-height: 44px;
  }
}

@media (pointer: coarse) {
  .etp-pill-btn,
  .etp-btn,
  .etp-collapse-btn,
  .etp-sw,
  .etp-preset-launch,
  .etp-input,
  .etp-select,
  .etp-num,
  .etp-checks label {
    min-height: 44px;
  }
  .etp-icon-btn {
    min-width: 44px;
    min-height: 44px;
  }
}
</style>
