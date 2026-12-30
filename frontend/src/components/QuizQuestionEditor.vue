<template>
  <div class="question-editor" :class="{ 'is-active': active, 'has-errors': hasAnyErrors }" @paste="handleQuestionPaste">
    <div class="question-editor-inner">
    <div class="editor-header">
      <div class="header-left">
        <span class="question-number">{{ $t('quiz_config.question_editor.question_number', { number: index + 1 }) }}</span>
        <span
          v-if="isTypeLocked"
          class="question-type-tag question-type-tag--locked"
        >{{ $t('quiz_config.question_editor.types.' + localQuestion.type) }}</span>
        <button
          v-else
          type="button"
          class="question-type-tag question-type-tag--interactive"
          :title="$t('quiz_config.question_editor.change_type')"
          @click="$emit('change-type')"
        >
          <span>{{ $t('quiz_config.question_editor.types.' + localQuestion.type) }}</span>
          <AppIcon name="chevronDown" :size="12" aria-hidden="true" />
        </button>
      </div>
      <button type="button" class="delete-btn" @click="$emit('delete')" :title="$t('form_editor.delete_question')" :aria-label="$t('form_editor.delete_question')">
        <AppIcon name="trash" :size="16" aria-hidden="true" />
      </button>
    </div>

    <div v-if="fieldError('type')" class="field-error-banner" role="alert">
      <AppIcon name="alert" :size="16" aria-hidden="true" />
      <span>{{ fieldError('type') }}</span>
    </div>

    <div class="editor-main-row">
      <div v-if="localQuestion.type !== 'wrong_pictures'" class="image-section">
        <label>{{ $t('quiz_config.question_editor.image_label') }}</label>
        <ImageUploader
          ref="mainImageUploaderRef"
          v-model="localQuestion.imageId"
          v-model:altText="localQuestion.imageAlt"
          :event-id="eventId"
          :module-id="moduleId"
        />
      </div>

      <div class="settings-stack">
        <div class="input-group">
          <label :for="`q-${index}-time-limit`">
            {{ $t('quiz_config.question_editor.time_limit') }}
            <span v-if="localQuestion.timeLimit === 20" class="default-hint">({{ $t('quiz_config.question_editor.default_hint') }})</span>
          </label>
          <select :id="`q-${index}-time-limit`" v-model.number="localQuestion.timeLimit" class="select-input" @change="emitUpdate">
            <option v-if="localQuestion.type === 'simple_text' || localQuestion.timeLimit === 0" :value="0">{{ $t('quiz_config.question_editor.no_limit') }}</option>
            <option v-for="sec in timeLimitOptions" :key="sec" :value="sec">{{ sec }}{{ timeUnit }}</option>
          </select>
        </div>
        <div v-if="localQuestion.type !== 'simple_text'" class="input-group">
          <label :for="`q-${index}-explain-time`">
            {{ $t('quiz_config.question_editor.explain_time') }}
            <span v-if="localQuestion.explainTime === 5" class="default-hint">({{ $t('quiz_config.question_editor.default_hint') }})</span>
          </label>
          <select :id="`q-${index}-explain-time`" v-model.number="localQuestion.explainTime" class="select-input" @change="emitUpdate">
            <option :value="0">0{{ timeUnit }}</option>
            <option :value="5">5{{ timeUnit }}</option>
            <option :value="10">10{{ timeUnit }}</option>
            <option :value="15">15{{ timeUnit }}</option>
            <option :value="20">20{{ timeUnit }}</option>
            <option :value="30">30{{ timeUnit }}</option>
            <option :value="40">40{{ timeUnit }}</option>
          </select>
        </div>
        <div class="input-group">
          <label :for="`q-${index}-points`">
            {{ $t('quiz_config.question_editor.points') }}
            <span v-if="localMaxPoints === 100 && localQuestion.type === 'range'" class="default-hint">({{ $t('quiz_config.question_editor.default_hint') }})</span>
            <span v-if="localMaxPoints === 50 && localQuestion.type !== 'range'" class="default-hint">({{ $t('quiz_config.question_editor.default_hint') }})</span>
          </label>
          <input
            :id="`q-${index}-points`"
            type="number"
            min="1"
            v-model.number="localMaxPoints"
            class="select-input"
            :class="{ 'has-field-error': !!fieldError('points') }"
            :aria-invalid="!!fieldError('points') || undefined"
            @input="emitUpdate"
          />
          <p v-if="fieldError('points')" class="field-error" role="alert">{{ fieldError('points') }}</p>
        </div>
      </div>
    </div>
    
    <div class="input-group text-group">
      <label :for="`q-${index}-text`">{{ $t('quiz_config.question_editor.text_label') }}</label>
      <textarea
        :id="`q-${index}-text`"
        v-model="localQuestion.text"
        rows="2"
        class="main-input question-text-input"
        :class="{ 'has-field-error': !!fieldError('text') }"
        :aria-invalid="!!fieldError('text') || undefined"
        :placeholder="$t('quiz_config.question_editor.text_placeholder')"
        @input="emitUpdate"
      ></textarea>
      <p v-if="fieldError('text')" class="field-error" role="alert">{{ fieldError('text') }}</p>
    </div>

    <div v-if="localQuestion.type === 'multi_select' && multiSelectWarning && !choiceSectionError" class="multi-select-warning">
      <AppIcon name="alert" :size="16" aria-hidden="true" /> {{ $t('quiz_config.question_editor.multi_select_warning', { count: 2 }) }}
    </div>
    <div v-if="isChoiceType && choiceSectionError" class="field-error-banner" role="alert">
      <AppIcon name="alert" :size="16" aria-hidden="true" />
      <span>{{ choiceSectionError }}</span>
    </div>
    <div
      v-if="isChoiceType"
      class="answers-grid"
      :class="{
        'true-false-grid': localQuestion.type === 'true_false',
        'has-field-error': !!choiceSectionError
      }"
    >
      <div 
        v-for="(answer, idx) in localQuestion.answers" 
        :key="idx"
        class="answer-card"
        :class="[getAnswerColorClass(idx), { 'hidden-answer': !isAnswerVisible(idx), 'is-correct': isCorrect(idx) }]"
        v-show="isAnswerVisible(idx)"
      >
        <div class="answer-header">
          <span class="shape-badge" aria-hidden="true">
            <AppIcon class="shape-icon" :name="getShapeIcon(idx)" :size="16" aria-hidden="true" />
          </span>
          <label class="correct-toggle" :title="$t('quiz_config.question_editor.mark_correct')">
            <input 
              :type="localQuestion.type === 'multi_select' ? 'checkbox' : 'radio'"
              :name="`correct-${question.id}`" 
              :checked="isCorrect(idx)"
              @change="toggleCorrect(idx)"
            />
            <span class="checkmark"></span>
            <span class="correct-label">{{ $t('quiz_editor.correct_label') }}</span>
          </label>
        </div>
        <textarea 
          v-model="localQuestion.answers[idx]" 
          :placeholder="$t('quiz_config.question_editor.answer_placeholder')"
          class="answer-input"
          :readonly="isAnswerReadOnly(idx)"
          @input="emitUpdate"
        ></textarea>
      </div>
    </div>

    <div v-if="localQuestion.type === 'range'" class="range-config-panel">
      
      <div class="config-section">
        <h4 class="section-title">{{ $t('quiz_config.question_editor.range.range_unit') }}</h4>
        <div class="config-grid">
           <div class="input-group">
              <label>{{ $t('quiz_config.question_editor.range.min_value') }}</label>
              <input
                type="number"
                v-model.number="localQuestion.rangeConfig.minValue"
                class="config-input"
                :class="{ 'has-field-error': !!fieldError('rangeConfig') }"
                @input="emitUpdate"
              />
           </div>
           <div class="input-group">
              <label>{{ $t('quiz_config.question_editor.range.max_value') }}</label>
              <input
                type="number"
                v-model.number="localQuestion.rangeConfig.maxValue"
                class="config-input"
                :class="{ 'has-field-error': !!fieldError('rangeConfig') }"
                @input="emitUpdate"
              />
           </div>
           <div class="input-group">
              <label>{{ $t('quiz_config.question_editor.range.step') }}</label>
              <input
                type="number"
                v-model.number="localQuestion.rangeConfig.step"
                class="config-input"
                :class="{ 'has-field-error': !!fieldError('step') }"
                min="0"
                step="any"
                @input="emitUpdate"
              />
              <p v-if="fieldError('step')" class="field-error" role="alert">{{ fieldError('step') }}</p>
           </div>
           <div class="input-group">
              <label>{{ $t('quiz_config.question_editor.range.unit') }}</label>
              <input type="text" v-model="localQuestion.rangeConfig.unit" class="config-input" :placeholder="$t('quiz_config.question_editor.range.unit_placeholder')" @input="emitUpdate" />
           </div>
        </div>
        <p v-if="fieldError('rangeConfig')" class="field-error" role="alert">{{ fieldError('rangeConfig') }}</p>
      </div>

      <div class="config-section">
        <h4 class="section-title">{{ $t('quiz_config.question_editor.range.correct_scoring') }}</h4>
        <div class="config-grid">
           <div class="input-group">
              <label>{{ $t('quiz_config.question_editor.range.correct_value') }}</label>
              <input
                type="number"
                v-model.number="localQuestion.correctValue"
                class="config-input correct-value-input"
                :class="{ 'has-field-error': !!fieldError('correctValue') }"
                @input="emitUpdate"
              />
              <p v-if="fieldError('correctValue')" class="field-error" role="alert">{{ fieldError('correctValue') }}</p>
           </div>
           
           <div class="input-group">
              <label>{{ $t('quiz_config.question_editor.range.decimals') }}</label>
              <select v-model.number="localQuestion.rangeConfig.decimalPlaces" class="select-input small-select" @change="emitUpdate">
                <option :value="0">0</option>
                <option :value="1">1</option>
                <option :value="2">2</option>
              </select>
           </div>
        </div>
        
        <div class="config-grid mt-2">
            <div class="input-group">
              <label>{{ $t('quiz_config.question_editor.range.scoring_mode') }}</label>
              <select v-model="localQuestion.scoringConfig.mode" class="select-input small-select" @change="emitUpdate">
                <option value="symmetric">{{ $t('quiz_config.question_editor.range.symmetric') }}</option>
                <option value="asymmetric">{{ $t('quiz_config.question_editor.range.asymmetric') }}</option>
              </select>
           </div>
           <div class="input-group">
              <label>{{ $t('quiz_config.question_editor.range.tolerance') }}</label>
              <input
                type="number"
                v-model.number="localQuestion.scoringConfig.tolerance"
                class="config-input"
                :class="{ 'has-field-error': !!fieldError('tolerance') }"
                @input="emitUpdate"
              />
              <p v-if="fieldError('tolerance')" class="field-error" role="alert">{{ fieldError('tolerance') }}</p>
           </div>
        </div>
      </div>

      <div class="range-preview-container">
         <label>{{ $t('quiz_config.question_editor.range.preview') }}</label>
         <div class="preview-box">
            <RangeComponent
                :min="localQuestion.rangeConfig.minValue"
                :max="localQuestion.rangeConfig.maxValue"
                :step="localQuestion.rangeConfig.step"
                :unit="localQuestion.rangeConfig.unit"
                :decimalPlaces="localQuestion.rangeConfig.decimalPlaces"
                :modelValue="localQuestion.correctValue" 
                :readonly="true"
                :showCorrectMarker="true"
                :correctValue="localQuestion.correctValue"
            />
         </div>
         <p class="preview-note">{{ $t('quiz_config.question_editor.range.preview_note') }}</p>
      </div>

    </div>
    
    <div v-if="localQuestion.type === 'number'" class="number-config-panel">
      <div class="config-section">
        <h4 class="section-title">{{ $t('quiz_config.question_editor.number.configuration') }}</h4>
        <div class="config-grid">
           <div class="input-group">
              <label>{{ $t('quiz_config.question_editor.number.correct_answer') }}</label>
              <input
                type="number"
                v-model.number="localQuestion.correctNumber"
                class="config-input correct-value-input"
                :class="{ 'has-field-error': !!fieldError('correctNumber') }"
                @input="emitUpdate"
              />
              <p v-if="fieldError('correctNumber')" class="field-error" role="alert">{{ fieldError('correctNumber') }}</p>
           </div>
        </div>
        <p v-if="fieldError('tolerance')" class="field-error" role="alert">{{ fieldError('tolerance') }}</p>
        <p class="config-note">{{ $t('quiz_config.question_editor.number.configuration_hint') }}</p>
      </div>

      <div class="number-input-preview">
        <div class="input-placeholder">
          {{ $t('quiz.player.enter_number') }}
        </div>
      </div>
    </div>

    <div
      v-if="localQuestion.type === 'correct_picture'"
      class="image-options-section"
      :class="{ 'has-field-error': !!(fieldError('imageOptions') || fieldError('correctIndex')) }"
    >
      <div v-if="fieldError('imageOptions') || fieldError('correctIndex')" class="field-error-banner" role="alert">
        <AppIcon name="alert" :size="16" aria-hidden="true" />
        <span>{{ fieldError('imageOptions') || fieldError('correctIndex') }}</span>
      </div>
      <ImageOptionEditor
        v-model="localQuestion.imageOptions"
        v-model:correct-index="localQuestion.correctIndex"
        :event-id="eventId"
        :module-id="moduleId"
        @update:modelValue="emitUpdate"
        @update:correctIndex="emitUpdate"
      />
    </div>

    <div v-if="localQuestion.type === 'wrong_pictures'" class="wrong-pictures-config">
      <div class="config-compact-row">
        <div class="input-group mini">
          <label>{{ $t('quiz_config.question_editor.wrong_pictures.tolerance_short') }}</label>
          <input 
            type="number" 
            min="0"
            v-model.number="localQuestion.wrongPictureConfig.tolerancePercent"
            class="config-input"
            :class="{ 'has-field-error': !!fieldError('tolerancePercent') }"
            @input="emitUpdate"
          />
          <p v-if="fieldError('tolerancePercent')" class="field-error" role="alert">{{ fieldError('tolerancePercent') }}</p>
        </div>

        <div class="input-group mini center">
          <label>{{ $t('quiz_config.question_editor.wrong_pictures.show_count') }}</label>
          <label class="switch-small">
            <input 
              type="checkbox" 
              v-model="localQuestion.wrongPictureConfig.showTargetCount"
              @change="emitUpdate"
            >
            <span class="slider-round"></span>
          </label>
        </div>
      </div>
      
      <div class="image-management-section">
        <ImageUploader
          ref="wrongPictureUploaderRef"
          v-model="localQuestion.imageId"
          v-model:altText="localQuestion.imageAlt"
          :event-id="eventId"
          :module-id="moduleId"
          :hidePreview="true"
        />

        <div
          v-if="localQuestion.imageId"
          class="coordinate-picker-wrapper"
          :class="{ 'has-field-error': !!fieldError('targets') }"
        >
          <p v-if="fieldError('targets')" class="field-error" role="alert">{{ fieldError('targets') }}</p>
          <CoordinatePicker
            :image-id="localQuestion.imageId"
            :targets="localQuestion.wrongPictureConfig.targets"
            @update:targets="updateTargets"
          />
        </div>
        <div v-else class="image-required-warning" :class="{ 'has-field-error': !!fieldError('imageId') }">
          <AppIcon name="alert" :size="16" aria-hidden="true" /> {{ fieldError('imageId') || $t('quiz_config.question_editor.wrong_pictures.image_required') }}
        </div>
      </div>
    </div>

    <div v-if="localQuestion.type === 'simple_text'" class="simple-text-config">
      <AudioClipsEditor
        v-model="localQuestion.audioClips"
        :event-id="eventId"
        :module-id="moduleId"
        @update:modelValue="emitUpdate"
      />
      <div class="input-group">
        <label>{{ $t('quiz_config.question_editor.simple_text.judge_notes') }}</label>
        <textarea
          v-model="localQuestion.judgeNotes"
          class="main-input judge-notes-input"
          :placeholder="$t('quiz_config.question_editor.simple_text.judge_notes_placeholder')"
          @input="emitUpdate"
        ></textarea>
        <p class="config-note">{{ $t('quiz_config.question_editor.simple_text.judge_notes_hint') }}</p>
      </div>
      <div class="input-group">
        <label>{{ $t('quiz_config.question_editor.simple_text.correct_answer') }}</label>
        <textarea
          v-model="localQuestion.correctAnswerText"
          class="main-input"
          :placeholder="$t('quiz_config.question_editor.simple_text.correct_answer_placeholder')"
          @input="emitUpdate"
        ></textarea>
        <p class="config-note">{{ $t('quiz_config.question_editor.simple_text.correct_answer_hint') }}</p>
      </div>
    </div>

    </div>
  </div>
</template>

<script setup>
import { reactive, ref, watch, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import RangeComponent from './RangeComponent.vue'
import ImageUploader from './ImageUploader.vue'
import AudioClipsEditor from './AudioClipsEditor.vue'
import ImageOptionEditor from './ImageOptionEditor.vue'
import CoordinatePicker from './CoordinatePicker.vue'
import AppIcon from './AppIcon.vue'

const { t, locale } = useI18n()
const timeUnit = computed(() => (locale.value === 'ru' ? 'с' : 's'))
const props = defineProps({
  question: {
    type: Object,
    required: true
  },
  index: {
    type: Number,
    required: true
  },
  eventId: {
    type: String,
    default: ''
  },
  moduleId: {
    type: String,
    default: ''
  },
  lockedType: {
    type: [String, Boolean],
    default: ''
  },
  errors: {
    type: Object,
    default: null
  },
  active: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['update', 'delete', 'change-type'])

const mainImageUploaderRef = ref(null)
const wrongPictureUploaderRef = ref(null)

const handleQuestionPaste = (event) => {
  if (event?.defaultPrevented) return false
  if (localQuestion.type === 'correct_picture') return false
  const uploader = localQuestion.type === 'wrong_pictures'
    ? wrongPictureUploaderRef.value
    : mainImageUploaderRef.value
  return uploader?.handleClipboardPasteEvent?.(event) ?? false
}

defineExpose({
  handleClipboardPasteEvent: handleQuestionPaste
})

const isTypeLocked = computed(() => Boolean(props.lockedType))
const hasAnyErrors = computed(() => Boolean(props.errors && Object.keys(props.errors).length > 0))
const fieldError = (field) => {
  const err = props.errors?.[field]
  return err ? t(err.messageKey, err.params || {}) : ''
}
const isChoiceType = computed(() => (
  !['range', 'number', 'correct_picture', 'wrong_pictures', 'simple_text'].includes(localQuestion.type)
))
const choiceSectionError = computed(() => (
  fieldError('answers') || fieldError('correctIndex') || fieldError('correctIndices')
))

const localQuestion = reactive({
  ...props.question,
  type: props.question.type || 'classic',
  answers: props.question.answers && props.question.answers.length >= 2 
    ? [...props.question.answers] 
    : ['', '', '', ''],
  explainTime: props.question.explainTime !== undefined ? props.question.explainTime : 5,
  timeLimit: props.question.timeLimit !== undefined ? props.question.timeLimit : 20,
  correctIndices: props.question.correctIndices || [],
  rangeConfig: props.question.rangeConfig || {
      minValue: 0,
      maxValue: 100,
      step: 1,
      unit: '',
      decimalPlaces: 0
  },
  scoringConfig: props.question.scoringConfig || {
      mode: 'symmetric',
      maxPoints: props.question.type === 'range' ? 100 : 50,
      tolerance: 10,
      partialPercent: 0
  },
  correctValue: props.question.correctValue !== undefined ? props.question.correctValue : 0,
  correctNumber: props.question.correctNumber !== undefined ? props.question.correctNumber : 0,
  imageId: props.question.imageId || null,
  imageAlt: props.question.imageAlt || '',
  audioClips: Array.isArray(props.question.audioClips) ? props.question.audioClips.map(c => ({ ...c })) : [],
  imageOptions: props.question.imageOptions || [
    { id: '1', imageId: '', label: '' },
    { id: '2', imageId: '', label: '' }
  ],
  wrongPictureConfig: props.question.wrongPictureConfig || {
      targets: [],
      tolerancePercent: 5,
      maxPoints: 50
  },
  judgeNotes: props.question.judgeNotes || '',
  correctAnswerText: props.question.correctAnswerText || ''
})

const localMaxPoints = computed({
  get() {
    if (localQuestion.type === 'wrong_pictures') {
      return localQuestion.wrongPictureConfig.maxPoints
    }
    return localQuestion.scoringConfig.maxPoints
  },
  set(val) {
    if (localQuestion.type === 'wrong_pictures') {
      localQuestion.wrongPictureConfig.maxPoints = val
    } else {
      localQuestion.scoringConfig.maxPoints = val
    }
  }
})

const BASE_TIME_LIMITS = [5, 10, 15, 20, 30, 45, 60, 90, 120]
const timeLimitOptions = computed(() => {
  const options = [...BASE_TIME_LIMITS]
  const current = Number(localQuestion.timeLimit)
  if (Number.isFinite(current) && current > 0 && !options.includes(current)) {
    options.push(current)
    options.sort((a, b) => a - b)
  }
  return options
})

watch(() => localQuestion.imageId, () => {
  emitUpdate()
})

watch(() => localQuestion.imageAlt, () => {
  emitUpdate()
})

watch(() => props.question, (newVal) => {
  
  if (newVal.id !== localQuestion.id || newVal.type !== localQuestion.type) {
       const sameQuestion = newVal.id === localQuestion.id
       const previousType = localQuestion.type
       const typeChanged = newVal.type !== localQuestion.type
       Object.assign(localQuestion, {
          ...newVal,
          type: newVal.type || 'classic',
          answers: newVal.answers && newVal.answers.length >= 2 ? [...newVal.answers] : ['', '', '', ''],
          correctIndices: Array.isArray(newVal.correctIndices) ? [...newVal.correctIndices] : [],
          rangeConfig: newVal.rangeConfig || { minValue: 0, maxValue: 100, step: 1, unit: '', decimalPlaces: 0 },
          scoringConfig: newVal.scoringConfig || { mode: 'symmetric', maxPoints: newVal.type === 'range' ? 100 : 50, tolerance: 10, partialPercent: 0 },
          explainTime: newVal.explainTime !== undefined ? newVal.explainTime : 5,
          correctValue: newVal.correctValue !== undefined ? newVal.correctValue : 0,
          correctNumber: newVal.correctNumber !== undefined ? newVal.correctNumber : 0,
          imageId: newVal.imageId || null,
          imageAlt: newVal.imageAlt || '',
          audioClips: Array.isArray(newVal.audioClips) ? newVal.audioClips.map(c => ({ ...c })) : [],
          imageOptions: newVal.imageOptions || [{ id: '1', imageId: '', label: '' }, { id: '2', imageId: '', label: '' }],
          wrongPictureConfig: newVal.wrongPictureConfig || { targets: [], tolerancePercent: 5, maxPoints: 50 },
          judgeNotes: newVal.judgeNotes || '',
          correctAnswerText: newVal.correctAnswerText || ''
      })
      if (typeChanged) {
          handleTypeChange(sameQuestion ? previousType : null)
      }
  }
}, { deep: true })

const emitUpdate = () => {
  emit('update', { ...localQuestion })
}

const handleTypeChange = (previousType = null) => {
    if (localQuestion.type === 'true_false') {
        localQuestion.answers = [t('quiz.player.true'), t('quiz.player.false'), '', '']
        if (localQuestion.correctIndex > 1) localQuestion.correctIndex = 0
        if (!localQuestion.scoringConfig) {
            localQuestion.scoringConfig = { mode: 'symmetric', maxPoints: 50, tolerance: 0, partialPercent: 0 }
        } else if (!localQuestion.scoringConfig.maxPoints) {
            localQuestion.scoringConfig.maxPoints = 50
        }
    } else if (localQuestion.type === 'range') {
        if (!localQuestion.rangeConfig.maxValue) localQuestion.rangeConfig.maxValue = 100
        if (!localQuestion.scoringConfig.maxPoints) localQuestion.scoringConfig.maxPoints = 100
    } else if (localQuestion.type === 'number') {
        if (!localQuestion.scoringConfig.maxPoints) localQuestion.scoringConfig.maxPoints = 50
    } else if (localQuestion.type === 'correct_picture') {
        if (!localQuestion.imageOptions || localQuestion.imageOptions.length === 0) {
            localQuestion.imageOptions = [
                { id: Date.now().toString(), imageId: '', label: '' },
                { id: (Date.now() + 1).toString(), imageId: '', label: '' }
            ]
        }
        if (!localQuestion.scoringConfig) {
            localQuestion.scoringConfig = { mode: 'symmetric', maxPoints: 50, tolerance: 0, partialPercent: 0 }
        } else if (!localQuestion.scoringConfig.maxPoints) {
            localQuestion.scoringConfig.maxPoints = 50
        }
    } else if (localQuestion.type === 'wrong_pictures') {
        if (!localQuestion.wrongPictureConfig) {
             localQuestion.wrongPictureConfig = { targets: [], tolerancePercent: 5, maxPoints: 50 }
        }
    } else if (localQuestion.type === 'simple_text') {
        if (!localQuestion.scoringConfig) {
            localQuestion.scoringConfig = { mode: 'symmetric', maxPoints: 100, tolerance: 0, partialPercent: 0 }
        } else if (!localQuestion.scoringConfig.maxPoints) {
            localQuestion.scoringConfig.maxPoints = 100
        }
        if (localQuestion.judgeNotes === undefined) localQuestion.judgeNotes = ''
        if (localQuestion.correctAnswerText === undefined) localQuestion.correctAnswerText = ''
        if (!Array.isArray(localQuestion.audioClips)) localQuestion.audioClips = []
        if (localQuestion.timeLimit === undefined) localQuestion.timeLimit = 0
    } else {
        if (previousType === 'true_false') {
             localQuestion.answers = ['', '', '', '']
        }
        if (['classic', 'true_false', 'multi_select'].includes(localQuestion.type)) {
            if (!localQuestion.scoringConfig) {
                localQuestion.scoringConfig = { mode: 'symmetric', maxPoints: 50, tolerance: 0, partialPercent: 0 }
            } else if (!localQuestion.scoringConfig.maxPoints) {
                localQuestion.scoringConfig.maxPoints = 50
            }
        }
    }

    if (localQuestion.type === 'multi_select' && localQuestion.correctIndices.length === 0) {
        if (typeof localQuestion.correctIndex === 'number') {
            localQuestion.correctIndices = [localQuestion.correctIndex]
        }
    }
    emitUpdate()
}

const updateTargets = (newTargets) => {
    localQuestion.wrongPictureConfig.targets = [...newTargets]
    emitUpdate()
}

const multiSelectWarning = computed(() => {
  if (localQuestion.type !== 'multi_select') return false
  return (localQuestion.correctIndices || []).length < 2
})

const isCorrect = (idx) => {
    if (localQuestion.type === 'multi_select') {
        return localQuestion.correctIndices.includes(idx)
    }
    return localQuestion.correctIndex === idx
}

const toggleCorrect = (idx) => {
    if (localQuestion.type === 'multi_select') {
        const i = localQuestion.correctIndices.indexOf(idx)
        if (i > -1) {
            localQuestion.correctIndices.splice(i, 1)
        } else {
            localQuestion.correctIndices.push(idx)
            localQuestion.correctIndices.sort()
        }
    } else {
        localQuestion.correctIndex = idx
    }
    emitUpdate()
}

const getAnswerColorClass = (idx) => {
  if (localQuestion.type === 'true_false') {
      return idx === 0 ? 'answer-blue' : 'answer-red'
  }
  const colors = ['red', 'blue', 'yellow', 'green']
  return `answer-${colors[idx]}`
}

const getShapeIcon = (idx) => {
  if (localQuestion.type === 'true_false') {
      return idx === 0 ? 'check' : 'close'
  }
  const shapes = ['triangle', 'diamond', 'circle', 'square']
  return shapes[idx]
}

const isAnswerVisible = (idx) => {
    if (localQuestion.type === 'true_false') return idx < 2
    return true
}

const isAnswerReadOnly = (idx) => {
    return localQuestion.type === 'true_false'
}
</script>

<style scoped>
.question-editor {
  container: question-editor / inline-size;
  background-color: var(--admin-surface, var(--app-card, #ffffff));
  border-radius: var(--admin-radius-lg, 12px);
  padding: 0;
  margin-bottom: 24px;
  border: 1px solid var(--admin-border, var(--app-border, rgba(20, 33, 61, 0.14)));
  box-shadow: var(--admin-shadow, var(--app-shadow-soft));
  width: 100%;
  min-inline-size: 0;
  transition: border-color 0.2s, box-shadow 0.2s;
}

.question-editor.is-active {
  border-color: var(--admin-primary-border, var(--app-accent-border, rgba(37, 99, 235, 0.36)));
  box-shadow: 0 0 0 2px color-mix(in srgb, var(--admin-primary-solid, #2563eb) 18%, transparent), var(--admin-shadow, var(--app-shadow-soft));
}

.question-editor.has-errors {
  border-color: var(--admin-danger, #FF453A);
}

.question-editor,
.question-editor *,
.question-editor *::before,
.question-editor *::after {
  box-sizing: border-box;
}

.question-editor-inner {
  padding: 20px;
}

.editor-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 8px;
  margin-bottom: 16px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--admin-border, #3A3A3C);
}

.header-left {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px 12px;
  min-inline-size: 0;
}

.question-type-tag {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  background-color: var(--admin-primary-soft, #3A3A3C);
  border: 1.5px solid var(--admin-primary-border, transparent);
  color: var(--admin-primary, #E5E5EA);
  font-family: inherit;
  font-size: 12px;
  font-weight: 700;
  line-height: 1.2;
  padding: 5px 12px;
  border-radius: 8px;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  cursor: pointer;
  transition: background-color 0.16s, border-color 0.16s;
}

.question-type-tag:hover {
  background-color: var(--admin-surface-hover, #48484A);
}

.question-type-tag.question-type-tag--locked {
  cursor: default;
}

.question-type-tag.question-type-tag--locked:hover {
  background-color: var(--admin-primary-soft, #3A3A3C);
}

.question-number {
  font-weight: 800;
  color: var(--admin-text-muted, #8E8E93);
  text-transform: uppercase;
  letter-spacing: 0.04em;
  font-size: 12px;
}

.delete-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  min-width: 44px;
  min-height: 44px;
  background: none;
  border: 1px solid transparent;
  border-radius: 8px;
  padding: 6px;
  color: var(--admin-danger, var(--app-rose-ink, #b91c1c));
  cursor: pointer;
  font-size: 16px;
  transition: background-color 0.15s, border-color 0.15s;
}

.delete-btn:hover {
  opacity: 1;
}

.input-group {
  margin-bottom: 16px;
  display: flex;
  flex-direction: column;
  min-inline-size: 0;
}

.input-group label {
  font-size: 12.5px;
  color: var(--admin-text-muted, #8E8E93);
  margin-bottom: 6px;
  font-weight: 700;
}

.main-input, .select-input, .config-input {
  width: 100%;
  min-inline-size: 0;
  box-sizing: border-box;
  background-color: var(--admin-surface-subtle, var(--app-surface, #eef2f9));
  border: 1.5px solid var(--admin-border-strong, var(--app-border-strong, rgba(20, 33, 61, 0.24)));
  border-radius: 8px;
  padding: 10px 12px;
  color: var(--admin-text, var(--app-ink, #14213d));
  font-size: 14.5px;
  font-weight: 600;
  transition: border-color 0.16s, background-color 0.16s, box-shadow 0.16s;
}

.main-input {
  padding: 13px 15px;
  font-size: 16.5px;
  font-weight: 700;
  line-height: 1.35;
}

.question-text-input {
  resize: none;
  min-height: 58px;
  field-sizing: content;
  font-family: inherit;
  overflow-wrap: break-word;
}

.editor-main-row {
  display: flex;
  gap: 20px;
  margin-bottom: 16px;
  align-items: flex-start;
}

.image-section {
  flex: 60;
  min-inline-size: 0;
  display: flex;
  flex-direction: column;
}

.image-section label {
  font-size: 12.5px;
  color: var(--admin-text-muted, var(--app-muted, #465472));
  margin-bottom: 6px;
  font-weight: 700;
}

.settings-stack {
  display: flex;
  flex-direction: column;
  gap: 12px;
  flex: 40;
  flex-shrink: 0;
  min-inline-size: 0;
}

.settings-stack .input-group {
  margin-bottom: 0;
}

.question-type-tag--interactive {
  display: inline-flex;
  align-items: center;
  gap: 5px;
}

.text-group {
  margin-top: 20px;
  padding-top: 16px;
  border-top: 1px solid var(--admin-border, #3A3A3C);
}

.default-hint {
  color: var(--admin-text-muted, #8E8E93);
  font-weight: 500;
  font-style: normal;
  font-size: 11px;
  margin-left: 4px;
}

.answers-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}

.true-false-grid {
  grid-template-columns: 1fr;
}

.answer-card {
  border-radius: 10px;
  padding: 12px 14px;
  position: relative;
  min-inline-size: 0;
  background-color: var(--admin-surface-subtle, #33363c);
  border: 1.5px solid var(--admin-border-strong, #494d56);
  transition: border-color 0.16s ease, background-color 0.16s ease, box-shadow 0.16s ease;
}

.answer-card.is-correct {
  background-color: var(--admin-option-correct-bg, #253148);
  border: 2px solid var(--admin-primary-solid, #4c7cf0);
}

.answer-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}

.shape-badge {
  width: 28px;
  height: 28px;
  border-radius: 7px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  background: var(--admin-surface, #292b2f);
  border: 1px solid var(--admin-border-strong, #494d56);
  color: var(--admin-text-muted, #a6abb5);
  transition: background-color 0.15s ease, border-color 0.15s ease, color 0.15s ease;
}

.answer-card.is-correct .shape-badge {
  background: var(--admin-primary-solid, #4c7cf0);
  border-color: var(--admin-primary-solid, #4c7cf0);
  color: #ffffff;
}

.shape-icon {
  font-size: 14px;
  opacity: 1;
}

.answer-input {
  width: 100%;
  background: transparent;
  border: none;
  color: var(--admin-text, white);
  font-size: 14.5px;
  font-weight: 600;
  line-height: 1.4;
  padding: 4px 6px;
  border-radius: 6px;
  resize: none;
  field-sizing: content;
  font-family: inherit;
  min-height: 40px;
}

.answer-input:focus {
  outline: none;
  background-color: rgba(37, 99, 235, 0.08);
  border-radius: 6px;
}

.correct-toggle {
  position: relative;
  display: inline-flex;
  align-items: center;
  justify-content: flex-start;
  gap: 7px;
  min-width: 24px;
  min-height: 28px;
  padding: 3px 10px 3px 5px;
  border-radius: 999px;
  border: 1px solid var(--admin-border-strong, #494d56);
  background: var(--admin-surface, #292b2f);
  cursor: pointer;
  flex-shrink: 0;
  transition: border-color 0.15s ease, background-color 0.15s ease;
}

.correct-label {
  font-size: 12px;
  font-weight: 700;
  color: var(--admin-text-muted, #E5E5EA);
  user-select: none;
}

.answer-card.is-correct .correct-label {
  color: var(--admin-primary, #4c7cf0);
  font-weight: 800;
}

.field-error {
  margin: 6px 0 0;
  color: var(--admin-danger, #FF453A);
  font-size: 12px;
  font-weight: 600;
  line-height: 1.35;
}

.field-error-banner {
  display: flex;
  align-items: center;
  gap: 8px;
  background-color: var(--admin-danger-soft, rgba(255, 69, 58, 0.14));
  border: 1px solid var(--admin-danger, #FF453A);
  border-radius: 8px;
  padding: 10px 14px;
  margin-bottom: 12px;
  color: var(--admin-danger, #FF6961);
  font-size: 13px;
  font-weight: 600;
  line-height: 1.4;
}

.has-field-error {
  border-color: var(--admin-danger, #FF453A) !important;
  box-shadow: 0 0 0 2px rgba(255, 69, 58, 0.24) !important;
}

.answers-grid.has-field-error,
.image-options-section.has-field-error,
.coordinate-picker-wrapper.has-field-error {
  border: 1px solid var(--admin-danger, #FF453A);
  border-radius: 10px;
  padding: 8px;
}

:global(html[data-admin-appearance="true"] .question-editor.is-active) {
  border-color: var(--admin-primary-border) !important;
  box-shadow: 0 0 0 2px color-mix(in srgb, var(--admin-primary-solid) 18%, transparent), var(--admin-shadow) !important;
}

:global(html[data-admin-appearance="true"] .question-editor.has-errors) {
  border-color: var(--admin-danger) !important;
}

:global(html[data-admin-appearance="true"] .question-editor .has-field-error) {
  border-color: var(--admin-danger) !important;
  box-shadow: 0 0 0 2px color-mix(in srgb, var(--admin-danger) 24%, transparent) !important;
}

:global(html[data-admin-appearance="true"] .question-editor .correct-label) {
  color: var(--admin-text-muted);
}

:global(html[data-admin-appearance="true"] .question-editor .answer-card.is-correct .correct-label) {
  color: var(--admin-primary);
}

:global(html[data-admin-appearance="true"] .question-editor .question-type-tag--locked:hover) {
  background: var(--admin-primary-soft) !important;
}

.correct-toggle input {
  position: absolute;
  inset: 0;
  opacity: 0;
  width: 100%;
  height: 100%;
  margin: 0;
  cursor: pointer;
}

.checkmark {
  position: relative;
  display: block;
  height: 18px;
  width: 18px;
  background-color: var(--admin-surface-subtle, rgba(255,255,255,0.1));
  border: 1.5px solid var(--admin-border-strong, rgba(255,255,255,0.3));
  border-radius: 5px;
  cursor: pointer;
  flex-shrink: 0;
}

.correct-toggle input:focus-visible ~ .checkmark {
  outline: 3px solid var(--admin-focus, #0A84FF);
  outline-offset: 2px;
}

.correct-toggle input:checked ~ .checkmark {
  background-color: var(--admin-primary-solid, #2563eb);
  border-color: var(--admin-primary-solid, #2563eb);
}

.checkmark:after {
  content: "";
  position: absolute;
  display: none;
}

.correct-toggle input:checked ~ .checkmark:after {
  display: block;
}

.correct-toggle .checkmark:after {
  left: 5px;
  top: 2px;
  width: 4px;
  height: 8px;
  border: solid white;
  border-width: 0 2px 2px 0;
  transform: rotate(45deg);
}

.range-config-panel {
  background: var(--admin-surface-subtle, var(--app-sidebar, #f7f9fd));
  padding: 16px;
  border-radius: var(--admin-radius-md, 10px);
  border: 1px solid var(--admin-border, var(--app-border, rgba(20, 33, 61, 0.14)));
}

.section-title {
  font-size: 12px;
  font-weight: 800;
  color: var(--admin-text-muted, var(--app-muted, #465472));
  margin-bottom: 12px;
  text-transform: uppercase;
  letter-spacing: 0.05em;
}

.config-section {
  margin-bottom: 20px;
}

.config-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}

.mt-2 { margin-top: 12px; }

.small-select {
  padding: 10px;
}

.correct-value-input {
  border-color: var(--admin-success, var(--app-mint-ink, #15803d));
  background: var(--admin-success-soft, var(--app-mint-bg, #dcfce7));
}

:global(html[data-admin-appearance="true"] .question-editor .input-group input.config-input.correct-value-input) {
  background: var(--admin-success-soft) !important;
  border-color: var(--admin-success) !important;
  color: var(--admin-text) !important;
}

.preview-box {
  background: var(--admin-surface, var(--app-card, #ffffff));
  border: 1px solid var(--admin-border, var(--app-border, rgba(20, 33, 61, 0.14)));
  border-radius: var(--admin-radius-md, 10px);
  padding: 16px 20px;
  display: flex;
  justify-content: center;
}

.preview-note {
  font-size: 11.5px;
  color: var(--admin-text-dim, var(--app-dim, #60708f));
  text-align: center;
  margin-top: 6px;
}

.multi-select-warning,
.image-required-warning {
  display: flex;
  align-items: center;
  gap: 8px;
  background-color: var(--admin-warning-soft, var(--app-amber-bg, #fef3c7));
  border: 1px solid color-mix(in srgb, var(--admin-warning, #92400e) 35%, transparent);
  border-radius: var(--admin-radius-sm, 8px);
  padding: 10px 14px;
  margin-bottom: 12px;
  color: var(--admin-warning, var(--app-amber-ink, #92400e));
  font-size: 13px;
  font-weight: 600;
  line-height: 1.4;
}

.multi-select-warning strong {
  color: var(--admin-warning, var(--app-amber-ink, #92400e));
}

.wrong-pictures-config {
  background: var(--admin-surface-subtle, var(--app-sidebar, #f7f9fd));
  padding: 16px;
  border-radius: var(--admin-radius-md, 10px);
  border: 1px solid var(--admin-border, var(--app-border, rgba(20, 33, 61, 0.14)));
}

.config-compact-row {
  display: flex;
  gap: 12px;
  margin-bottom: 20px;
  align-items: flex-end;
}

.mini {
  width: 88px;
}

.center {
  align-items: center;
}

.image-management-section {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.coordinate-picker-wrapper {
  border-top: 1px solid var(--admin-border, var(--app-border, rgba(20, 33, 61, 0.14)));
  padding-top: 16px;
}

.coordinate-picker-wrapper > label {
  font-size: 12.5px;
  color: var(--admin-text, var(--app-ink, #14213d));
  font-weight: 700;
  display: block;
  margin-bottom: 8px;
}

.number-config-panel {
  background: var(--admin-surface-subtle, var(--app-sidebar, #f7f9fd));
  padding: 16px;
  border-radius: var(--admin-radius-md, 10px);
  border: 1px solid var(--admin-border, var(--app-border, rgba(20, 33, 61, 0.14)));
}

.simple-text-config {
  background: var(--admin-surface-subtle, var(--app-sidebar, #f7f9fd));
  padding: 16px;
  border-radius: var(--admin-radius-md, 10px);
  border: 1px solid var(--admin-border, var(--app-border, rgba(20, 33, 61, 0.14)));
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.judge-notes-input {
  min-height: 64px;
  resize: vertical;
}

.config-note {
  font-size: 11.5px;
  color: var(--admin-text-dim, var(--app-dim, #60708f));
  margin-top: 8px;
}

.number-input-preview {
  margin-top: 16px;
  background: var(--admin-surface, var(--app-card, #ffffff));
  border: 1.5px solid var(--admin-border-strong, var(--app-border-strong, rgba(20, 33, 61, 0.24)));
  border-radius: var(--admin-radius-md, 10px);
  height: 58px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.input-placeholder {
  color: var(--admin-text-dim, var(--app-dim, #60708f));
  font-size: 16px;
  font-weight: 600;
}

.switch-small {
  position: relative;
  display: inline-block;
  width: 38px;
  height: 22px;
}

.switch-small input {
  opacity: 0;
  width: 0;
  height: 0;
}

.slider-round {
  position: absolute;
  cursor: pointer;
  inset: 0;
  background-color: var(--admin-border-strong, var(--app-border-strong, rgba(20, 33, 61, 0.24)));
  transition: background-color 0.2s var(--app-ease, ease);
  border-radius: 999px;
}

.slider-round:before {
  position: absolute;
  content: "";
  height: 16px;
  width: 16px;
  left: 3px;
  bottom: 3px;
  background-color: #ffffff;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.2);
  transition: transform 0.2s var(--app-ease, ease);
  border-radius: 50%;
}

.switch-small input:checked + .slider-round {
  background-color: var(--admin-primary-solid, var(--app-accent, #2563eb));
}

.switch-small input:checked + .slider-round:before {
  transform: translateX(16px);
}

.switch-small input:focus-visible + .slider-round {
  outline: 3px solid var(--admin-focus, #0A84FF);
  outline-offset: 2px;
}

@container question-editor (inline-size <= 580px) {
  .question-editor-inner {
    padding: 12px;
  }

  .editor-main-row {
    flex-direction: column;
    gap: 14px;
  }

  .image-section,
  .settings-stack {
    flex: none;
    width: 100%;
  }

  .answers-grid {
    grid-template-columns: 1fr;
  }

  .config-compact-row {
    flex-wrap: wrap;
    align-items: stretch;
  }

  .config-compact-row .mini {
    flex: 1 1 135px;
    width: auto;
    min-inline-size: 0;
  }

  .config-compact-row .mini.center {
    align-items: flex-start;
  }

  .range-config-panel,
  .number-config-panel,
  .wrong-pictures-config,
  .simple-text-config {
    padding: 12px;
  }

  .preview-box {
    padding: 0 12px;
  }
}

@container question-editor (inline-size <= 460px) {
  .config-grid {
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 135px), 1fr));
  }
}

@media (pointer: coarse) {
  .delete-btn,
  .question-type-tag {
    min-block-size: 44px;
    min-inline-size: 44px;
  }

  .question-type-tag {
    padding: 8px 12px;
  }

  .correct-toggle {
    width: auto;
    height: auto;
    padding: 0 6px;
    min-block-size: 44px;
    min-inline-size: 44px;
  }

  .select-input,
  .main-input,
  .config-input {
    min-block-size: 44px;
  }

  .answer-input {
    min-block-size: 44px;
    font-size: 16px;
  }

  .switch-small::after {
    content: "";
    position: absolute;
    top: 50%;
    left: 50%;
    width: 44px;
    height: 44px;
    transform: translate(-50%, -50%);
  }
}
</style>
