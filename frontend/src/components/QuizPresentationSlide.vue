<template>
  <div
    class="state-container presentation-slide-root"
    :class="showAnswer ? 'results-container-new' : 'question-container'"
  >
    <div class="question-header">
      <div class="question-header-left">
        <div class="proj-phase-meta">
          <div class="presentation-header-row">
            <span v-if="title" class="presentation-slide-title">{{ title }}</span>
            <span class="presentation-mode-badge" :class="{ 'is-answer': showAnswer }">
              {{ $t(showAnswer ? 'teams_module.presentation_status_answer' : 'teams_module.presentation_status_question') }}
            </span>
          </div>
        </div>
      </div>
      <div class="proj-header-right">
        <div v-if="showStepPips" class="proj-step-pips" aria-hidden="true">
          <span
            v-for="n in totalQuestions"
            :key="n"
            class="proj-step-pip"
            :class="{
              'is-done': showAnswer ? n - 1 <= questionIndex : n - 1 < questionIndex,
              'is-current': !showAnswer && n - 1 === questionIndex
            }"
          ></span>
        </div>
        <div class="question-counter">{{ questionIndex + 1 }} / {{ totalQuestions }}</div>
      </div>
    </div>

    <template v-if="isCorrectPicture">
      <div v-if="!showAnswer" class="correct-picture-layout">
        <div class="cp-images-grid">
          <div
            v-for="(option, idx) in slide.imageOptions || []"
            :key="option.id || idx"
            class="cp-image-card"
          >
            <img
              v-if="option.imageId"
              :src="getImageUrl(option.imageId)"
              :alt="option.label || ''"
              class="cp-image"
              decoding="async"
              loading="eager"
            />
            <div class="cp-number-badge">{{ idx + 1 }}</div>
          </div>
        </div>
        <div class="cp-question-text">
          <h2>{{ slide.text }}</h2>
        </div>
      </div>

      <div v-else class="correct-picture-results">
        <div class="cp-correct-hero">
          <template v-for="(option, idx) in slide.imageOptions || []" :key="option.id || idx">
            <div v-if="isAnswerCorrect(idx)" class="cp-hero-frame">
              <div class="cp-hero-glow"></div>
              <img
                v-if="option.imageId"
                :src="getImageUrl(option.imageId)"
                :alt="option.label || ''"
                class="cp-hero-img"
                decoding="async"
                loading="eager"
              />
              <div class="cp-hero-check"><AppIcon name="check" :size="24" /></div>
              <div class="cp-hero-label">{{ slide.text }}</div>
            </div>
          </template>
        </div>
        <div class="cp-wrong-thumbnails">
          <template v-for="(option, idx) in slide.imageOptions || []" :key="option.id || idx">
            <div v-if="!isAnswerCorrect(idx)" class="cp-thumb-card">
              <img
                v-if="option.imageId"
                :src="getImageUrl(option.imageId)"
                :alt="option.label || ''"
                class="cp-thumb-img"
                decoding="async"
                loading="eager"
              />
            </div>
          </template>
        </div>
      </div>
    </template>

    <template v-else-if="isWrongPictures">
      <div class="wrong-picture-layout">
        <div class="question-text-overlay-wp">
          <h2>{{ slide.text }}</h2>
        </div>
        <div class="wp-image-container presentation-wp-stage">
          <div class="presentation-wp-frame">
            <img
              v-if="questionImageUrl"
              :src="questionImageUrl"
              :alt="slide.imageAlt || $t('projector.question_image')"
              class="wp-big-img"
              decoding="async"
              loading="eager"
            />
            <template v-if="showAnswer && wrongPictureTargets.length">
              <div
                v-for="(target, tIdx) in wrongPictureTargets"
                :key="target.id || tIdx"
                class="presentation-wp-target"
                :style="getWrongPictureTargetStyle(target)"
              >
                <span class="presentation-wp-target-num">{{ tIdx + 1 }}</span>
              </div>
            </template>
          </div>
          <div v-if="showAnswer && wrongPictureTargetLabels.length" class="presentation-wp-legend">
            <span
              v-for="(item, lIdx) in wrongPictureTargetLabels"
              :key="item.id || lIdx"
              class="presentation-wp-legend-chip"
            >
              <b>{{ item.index }}</b> {{ item.label }}
            </span>
          </div>
        </div>
      </div>
    </template>

    <template v-else-if="isRange">
      <div v-if="!showAnswer" class="question-main-content">
        <div class="question-column">
          <div class="question-card" :class="{ 'has-image': !!questionImageUrl }">
            <div v-if="questionImageUrl" class="question-image-container">
              <img :src="questionImageUrl" :alt="slide.imageAlt || $t('projector.question_image')" class="question-image" decoding="async" loading="eager" />
              <div class="image-overlay-gradient"></div>
            </div>
            <div class="question-text-overlay">
              <h2 class="question-text" :style="{ fontSize: questionFontSize }">{{ slide.text }}</h2>
            </div>
          </div>
        </div>
        <div class="answers-column">
          <div class="range-projector-view">
            <div class="sbs-label sbs-label-max">
              {{ formatWithUnit(slide.rangeConfig?.maxValue, slide.rangeConfig?.unit) }}
            </div>
            <div class="sbs-track">
              <div class="sbs-track-fill sbs-fill-anim"></div>
              <div class="sbs-thumb sbs-thumb-pulse">
                <div class="sbs-thumb-lines"><span></span><span></span><span></span></div>
              </div>
            </div>
            <div class="sbs-label sbs-label-min">
              {{ formatWithUnit(slide.rangeConfig?.minValue, slide.rangeConfig?.unit) }}
            </div>
            <div class="sbs-hint">{{ $t('teams_module.presentation_live_answer') }}</div>
          </div>
        </div>
      </div>

      <div v-else class="range-results-new">
        <div class="question-column">
          <div class="question-card" :class="{ 'has-image': !!questionImageUrl }">
            <div v-if="questionImageUrl" class="question-image-container">
              <img :src="questionImageUrl" :alt="slide.imageAlt || $t('projector.question_image')" class="question-image" decoding="async" loading="eager" />
              <div class="image-overlay-gradient"></div>
            </div>
            <div class="question-text-overlay">
              <h2 class="question-text" :style="{ fontSize: questionFontSize }">{{ slide.text }}</h2>
            </div>
          </div>
        </div>
        <div class="answers-column">
          <div class="range-result-timeline">
            <div class="srt-correct-badge srt-reveal">
              <AppIcon class="srt-check" name="check" :size="18" />
              <span class="srt-value">{{ formatWithUnit(slide.correctValue, slide.rangeConfig?.unit) }}</span>
            </div>
            <div class="srt-label srt-label-max">
              {{ formatWithUnit(slide.rangeConfig?.maxValue, slide.rangeConfig?.unit) }}
            </div>
            <div class="srt-track">
              <div class="srt-fill" :style="{ height: correctMarkerPercentage + '%' }"></div>
              <div class="srt-marker srt-marker-reveal" :style="{ bottom: correctMarkerPercentage + '%' }">
                <div class="srt-marker-line"></div>
                <div class="srt-marker-bubble">
                  {{ formatWithUnit(slide.correctValue, slide.rangeConfig?.unit) }}
                </div>
              </div>
            </div>
            <div class="srt-label srt-label-min">
              {{ formatWithUnit(slide.rangeConfig?.minValue, slide.rangeConfig?.unit) }}
            </div>
          </div>
        </div>
      </div>
    </template>

    <template v-else-if="isNumber || isSimpleText">
      <div :class="showAnswer ? 'number-results-host' : 'question-main-content'">
        <div class="question-column">
          <div class="question-card" :class="{ 'has-image': !!questionImageUrl }">
            <div v-if="questionImageUrl" class="question-image-container">
              <img :src="questionImageUrl" :alt="slide.imageAlt || $t('projector.question_image')" class="question-image" decoding="async" loading="eager" />
              <div class="image-overlay-gradient"></div>
            </div>
            <div class="question-text-overlay">
              <h2 class="question-text" :style="{ fontSize: questionFontSize }">{{ slide.text }}</h2>
            </div>
          </div>
        </div>
        <div class="answers-column">
          <div v-if="!showAnswer" class="number-host-view">
            <div class="nh-input-icon"><AppIcon :name="isNumber ? 'hash' : 'message'" :size="32" /></div>
            <div class="nh-label">{{ $t('teams_module.presentation_live_answer') }}</div>
          </div>
          <div v-else class="number-result-card">
            <div class="nr-label">{{ $t('quiz.host.correct_answer') }}</div>
            <div class="nr-value">{{ isNumber ? slide.correctNumber : (slide.correctAnswerText || '—') }}</div>
            <div class="nr-check"><AppIcon name="check" :size="20" /></div>
          </div>
        </div>
      </div>
    </template>

    <div v-else class="question-main-content">
      <div class="question-column">
        <div class="question-card" :class="{ 'has-image': !!questionImageUrl }">
          <div v-if="questionImageUrl" class="question-image-container">
            <img :src="questionImageUrl" :alt="slide.imageAlt || $t('projector.question_image')" class="question-image" decoding="async" loading="eager" />
            <div class="image-overlay-gradient"></div>
          </div>
          <div class="question-text-overlay">
            <h2 class="question-text" :style="{ fontSize: questionFontSize }">{{ slide.text }}</h2>
          </div>
        </div>
      </div>

      <div class="answers-column">
        <div
          v-for="(answer, idx) in visibleAnswers"
          :key="idx"
          class="answer-card-stacked"
          :class="[
            getAnswerColorClass(idx),
            showAnswer ? 'result-card' : '',
            showAnswer ? (isAnswerCorrect(idx) ? 'result-correct' : 'result-wrong') : ''
          ]"
        >
          <span class="answer-shape-chip">
            <AppIcon class="answer-icon" :name="getShapeIcon(idx)" :size="30" />
          </span>
          <div class="answer-text" :style="{ fontSize: getAnswerFontSize(answer) }">
            {{ isTrueFalse ? (idx === 0 ? $t('quiz.player.true') : $t('quiz.player.false')) : answer }}
          </div>
          <AppIcon v-if="showAnswer && isAnswerCorrect(idx)" class="result-check-icon" name="check" :size="24" />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import AppIcon from './AppIcon.vue'
import { getImageUrl as resolveMediaImageUrl } from '../services/media'

const props = defineProps({
  slide: { type: Object, required: true },
  showAnswer: { type: Boolean, default: false },
  questionIndex: { type: Number, default: 0 },
  totalQuestions: { type: Number, default: 1 },
  title: { type: String, default: '' }
})

const isTrueFalse = computed(() => props.slide?.type === 'true_false')
const isCorrectPicture = computed(() => props.slide?.type === 'correct_picture')
const isWrongPictures = computed(() => props.slide?.type === 'wrong_pictures')
const isRange = computed(() => props.slide?.type === 'range')
const isNumber = computed(() => props.slide?.type === 'number')
const isSimpleText = computed(() => props.slide?.type === 'simple_text')
const showStepPips = computed(() => props.totalQuestions > 1 && props.totalQuestions <= 20)

const wrongPictureTargets = computed(() => (
  Array.isArray(props.slide?.wrongPictureConfig?.targets) ? props.slide.wrongPictureConfig.targets : []
))

const wrongPictureTargetLabels = computed(() => (
  wrongPictureTargets.value
    .map((target, idx) => ({ id: target?.id || idx, index: idx + 1, label: String(target?.label || '').trim() }))
    .filter(item => item.label)
))

const getWrongPictureTargetStyle = (target) => {
  const x = Math.max(0, Math.min(100, Number(target?.xPercent || 0)))
  const y = Math.max(0, Math.min(100, Number(target?.yPercent || 0)))
  const radius = Math.max(2, Math.min(50, Number(target?.radius || 4)))
  return {
    left: `${x}%`,
    top: `${y}%`,
    width: `${radius * 2}%`,
    aspectRatio: '1 / 1'
  }
}

const visibleAnswers = computed(() => {
  const list = Array.isArray(props.slide?.answers) ? props.slide.answers : []
  if (isTrueFalse.value) return list.slice(0, 2)
  return list
})

const getImageUrl = (imageId) => {
  if (!imageId) return ''
  const raw = String(imageId).trim()
  if (!raw || raw.startsWith('//')) return ''
  if (raw.startsWith('/api/media/') || raw.startsWith('/media/')) return raw
  return resolveMediaImageUrl(encodeURIComponent(raw)) || ''
}

const questionImageUrl = computed(() => getImageUrl(props.slide?.imageId))

const questionFontSize = computed(() => {
  const len = props.slide?.text?.length || 0
  if (len > 150) return '1.8rem'
  if (len > 100) return '2.2rem'
  if (len > 50) return '2.6rem'
  return '3.1rem'
})

const getAnswerFontSize = (text) => {
  const len = String(text || '').length
  if (len > 80) return '1.25rem'
  if (len > 45) return '1.55rem'
  return '1.9rem'
}

const getShapeIcon = (idx) => {
  if (isTrueFalse.value) return idx === 0 ? 'check' : 'close'
  return ['triangle', 'diamond', 'circle', 'square'][idx % 4]
}

const getAnswerColorClass = (idx) => {
  if (isTrueFalse.value) return idx === 0 ? 'color-true' : 'color-false'
  return `color-${idx % 4}`
}

const isAnswerCorrect = (idx) => {
  if (!props.showAnswer || !props.slide) return false
  if (props.slide.type === 'multi_select' && Array.isArray(props.slide.correctIndices)) {
    return props.slide.correctIndices.includes(idx)
  }
  return props.slide.correctIndex === idx
}

const formatWithUnit = (val, unit) => {
  if (val === undefined || val === null) return ''
  return unit ? `${val} ${unit}` : String(val)
}

const correctMarkerPercentage = computed(() => {
  const cfg = props.slide?.rangeConfig
  if (!cfg || props.slide?.correctValue === undefined || props.slide?.correctValue === null) return 0
  const min = Number(cfg.minValue)
  const max = Number(cfg.maxValue)
  const range = max - min
  if (!Number.isFinite(range) || range === 0) return 0
  const pct = ((Number(props.slide.correctValue) - min) / range) * 100
  return Math.max(0, Math.min(100, pct))
})
</script>

<style scoped src="../styles/projector.css"></style>
<style scoped>
.presentation-slide-root {
  min-height: 100vh;
}

.presentation-wp-stage {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 14px;
}

.presentation-wp-frame {
  position: relative;
  display: inline-flex;
  max-width: 100%;
  max-height: 70vh;
}

.presentation-wp-target {
  position: absolute;
  transform: translate(-50%, -50%);
  border: 4px solid #22c55e;
  border-radius: 50%;
  background: rgba(34, 197, 94, 0.18);
  box-shadow: 0 0 0 3px rgba(15, 23, 42, 0.55), 0 0 22px rgba(34, 197, 94, 0.55);
  pointer-events: none;
  display: flex;
  align-items: flex-start;
  justify-content: flex-end;
}

.presentation-wp-target-num {
  transform: translate(35%, -35%);
  min-width: 28px;
  height: 28px;
  padding: 0 6px;
  border-radius: 999px;
  background: #22c55e;
  color: #052e16;
  font-size: 0.95rem;
  font-weight: 800;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.presentation-wp-legend {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 8px;
}

.presentation-wp-legend-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 12px;
  border-radius: 999px;
  background: rgba(34, 197, 94, 0.16);
  border: 1px solid rgba(34, 197, 94, 0.4);
  color: #dcfce7;
  font-size: 1rem;
  font-weight: 600;
}

.presentation-wp-legend-chip b {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 22px;
  height: 22px;
  border-radius: 999px;
  background: #22c55e;
  color: #052e16;
  font-size: 0.85rem;
}

:global([data-projector-theme="light"]) .presentation-wp-legend-chip {
  background: rgba(22, 163, 74, 0.12);
  border-color: rgba(22, 163, 74, 0.35);
  color: #14532d;
}

.presentation-header-row {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}

.presentation-slide-title {
  font-size: clamp(1.05rem, 1.5vw, 1.5rem);
  font-weight: 700;
  letter-spacing: -0.01em;
}

.presentation-mode-badge {
  display: inline-flex;
  align-items: center;
  padding: 5px 12px;
  border-radius: 999px;
  font-size: 0.85rem;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  background: rgba(157, 185, 251, 0.16);
  color: #cfe0ff;
  border: 1px solid rgba(157, 185, 251, 0.34);
}

.presentation-mode-badge.is-answer {
  background: rgba(34, 197, 94, 0.2);
  color: #bbf7d0;
  border-color: rgba(34, 197, 94, 0.45);
}

:global([data-projector-theme="light"]) .presentation-mode-badge {
  background: rgba(37, 99, 235, 0.1);
  color: #1d4ed8;
  border-color: rgba(37, 99, 235, 0.25);
}

:global([data-projector-theme="light"]) .presentation-mode-badge.is-answer {
  background: rgba(22, 163, 74, 0.12);
  color: #15803d;
  border-color: rgba(22, 163, 74, 0.3);
}
</style>
