<template>
  <div class="form-module">
    <div v-if="completed" class="completed-view">
      <AppIcon class="success-icon" name="check" :size="34" />
      <h2 class="completed-title">{{ isOnboarding ? $t('form_module.welcome_completed_title') : $t('form_module.completed_title') }}</h2>
      <p class="completed-text">{{ isOnboarding ? $t('form_module.welcome_completed_text') : $t('form_module.completed_text') }}</p>
      <p v-if="!isOnboarding" class="completed-sub">{{ $t('form_module.completed_sub') }}</p>
    </div>

    <template v-else-if="currentStep">
      <div class="progress-bar">
        <div class="progress-fill" :style="{ width: progressWidth + '%' }"></div>
      </div>

      <div class="scroll-content">
        <p class="step-counter">{{ $t('form_module.step_counter', { current: currentStepIndex + 1, total: timeline.length }) }}</p>

        <div v-if="currentStep.type === 'message'" class="message-card">
          <p class="message-text">{{ currentStep.data.content }}</p>
        </div>

        <div v-else class="field-card">
          <p class="field-label">{{ currentStep.data.label }}</p>
          
          <textarea
            v-if="currentStep.data.fieldType === 'text'"
            :value="answers[currentStep.id] || ''"
            @input="updateAnswer"
            :placeholder="$t('form_module.type_answer')"
            class="field-input text-area"
          ></textarea>
          
          <input
            v-else-if="currentStep.data.fieldType === 'number'"
            type="number"
            :value="answers[currentStep.id] || ''"
            @input="updateAnswer"
            :placeholder="$t('form_module.type_number')"
            class="field-input"
          />
          
          <input
            v-else-if="currentStep.data.fieldType === 'date'"
            type="date"
            :value="answers[currentStep.id] || ''"
            @input="updateAnswer"
            class="field-input"
          />
          
          <div v-else-if="currentStep.data.fieldType === 'radio'" class="selection-options">
            <div
              v-for="option in currentStep.data.predefinedAnswers"
              :key="option.id"
              class="selection-option radio-option"
              @click="selectRadioOption(currentStep.id, option.value)"
            >
              <div class="selection-indicator" :class="{ selected: answers[currentStep.id] === option.value }">
                <div class="selection-dot" v-if="answers[currentStep.id] === option.value"></div>
              </div>
              <span class="selection-text">{{ option.text }}</span>
            </div>
            <div
              v-if="currentStep.data.allowOther"
              class="selection-option radio-option"
              @click="selectRadioOption(currentStep.id, '__other__')"
            >
              <div class="selection-indicator" :class="{ selected: answers[currentStep.id] === '__other__' }">
                <div class="selection-dot" v-if="answers[currentStep.id] === '__other__'"></div>
              </div>
              <span class="selection-text">{{ $t('form_module.other') }}</span>
            </div>
            <input
              v-if="currentStep.data.allowOther && answers[currentStep.id] === '__other__'"
              type="text"
              :value="otherAnswers[currentStep.id] || ''"
              @input="updateOtherAnswer"
              :placeholder="currentStep.data.otherPlaceholder || $t('form_module.other_placeholder')"
              class="field-input other-input"
            />
          </div>
          
          <div v-else-if="currentStep.data.fieldType === 'checkbox'" class="selection-options">
            <div
              v-for="option in currentStep.data.predefinedAnswers"
              :key="option.id"
              class="selection-option checkbox-option"
              @click="toggleCheckboxOption(currentStep.id, option.value)"
            >
              <div class="selection-indicator" :class="{ selected: isCheckboxSelected(currentStep.id, option.value) }">
                <AppIcon v-if="isCheckboxSelected(currentStep.id, option.value)" class="checkbox-check" name="check" :size="14" />
              </div>
              <span class="selection-text">{{ option.text }}</span>
            </div>
            <div
              v-if="currentStep.data.allowOther"
              class="selection-option checkbox-option"
              @click="toggleCheckboxOption(currentStep.id, '__other__')"
            >
              <div class="selection-indicator" :class="{ selected: isCheckboxSelected(currentStep.id, '__other__') }">
                <AppIcon v-if="isCheckboxSelected(currentStep.id, '__other__')" class="checkbox-check" name="check" :size="14" />
              </div>
              <span class="selection-text">{{ $t('form_module.other') }}</span>
            </div>
            <input
              v-if="currentStep.data.allowOther && isCheckboxSelected(currentStep.id, '__other__')"
              type="text"
              :value="otherAnswers[currentStep.id] || ''"
              @input="updateOtherAnswer"
              :placeholder="currentStep.data.otherPlaceholder || $t('form_module.other_placeholder')"
              class="field-input other-input"
            />
          </div>
          
          <div v-else-if="currentStep.data.fieldType === 'dropdown'" class="dropdown-wrapper">
            <select
              :value="answers[currentStep.id] || ''"
              @change="updateDropdownAnswer"
              class="field-input dropdown-select"
            >
              <option value="" disabled>{{ $t('form_module.select_option') }}</option>
              <option
                v-for="option in currentStep.data.predefinedAnswers"
                :key="option.id"
                :value="option.value"
              >
                {{ option.text }}
              </option>
              <option v-if="currentStep.data.allowOther" value="__other__">{{ $t('form_module.other') }}</option>
            </select>
            <input
              v-if="currentStep.data.allowOther && answers[currentStep.id] === '__other__'"
              type="text"
              :value="otherAnswers[currentStep.id] || ''"
              @input="updateOtherAnswer"
              :placeholder="currentStep.data.otherPlaceholder || $t('form_module.other_placeholder')"
              class="field-input other-input"
            />
          </div>
          
          <input
            v-else
            type="text"
            :value="answers[currentStep.id] || ''"
            @input="updateAnswer"
            :placeholder="$t('form_module.type_answer')"
            class="field-input"
          />
        </div>
      </div>

      <div class="footer">
        <button 
          v-if="currentStepIndex > 0" 
          class="back-button" 
          @click="handleBack"
          :disabled="submitting"
        >
          {{ $t('form_module.back') }}
        </button>
        <button 
          class="next-button" 
          @click="handleNext"
          :disabled="submitting"
        >
          <span v-if="submitting" class="loading-spinner-small"></span>
          <span v-else>{{ isLastStep ? $t('form_module.submit') : $t('form_module.next') }}</span>
        </button>
      </div>
    </template>

    <div v-if="!currentStep" class="empty-view">
      <p>{{ $t('form_module.empty_config') }}</p>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import AppIcon from './AppIcon.vue'
import { API_BASE_URL } from '../utils'
import { useToast } from '../composables/useToast'

const { t } = useI18n()
const props = defineProps({
  module: { type: Object, required: true },
  eventId: { type: String, required: true },
  userId: { type: String, required: true },
  isOnboarding: { type: Boolean, default: false }
})

const emit = defineEmits(['complete'])

const timeline = computed(() => props.module.data?.timeline || [])
const currentStepIndex = ref(0)
const answers = ref({})
const otherAnswers = ref({})
const submitting = ref(false)
const completed = ref(false)

const currentStep = computed(() => timeline.value[currentStepIndex.value])
const isLastStep = computed(() => currentStepIndex.value === timeline.value.length - 1)
const progressWidth = computed(() => ((currentStepIndex.value + 1) / timeline.value.length) * 100)

const { error, info } = useToast()

const updateAnswer = (e) => {
  const value = e.target.value
  answers.value = { ...answers.value, [currentStep.value.id]: value }
}

const updateOtherAnswer = (e) => {
  const value = e.target.value
  otherAnswers.value = { ...otherAnswers.value, [currentStep.value.id]: value }
}

const selectRadioOption = (stepId, value) => {
  answers.value = { ...answers.value, [stepId]: value }
}

const toggleCheckboxOption = (stepId, value) => {
  const step = timeline.value.find(s => s.id === stepId) || currentStep.value
  const allowMultiple = Boolean(step?.data?.allowMultiple)
  const currentValues = answers.value[stepId] || []
  const newValues = Array.isArray(currentValues) ? [...currentValues] : []

  const existingIndex = newValues.indexOf(value)
  if (existingIndex >= 0) {
    newValues.splice(existingIndex, 1)
  } else if (allowMultiple) {
    newValues.push(value)
  } else {
    newValues.splice(0, newValues.length, value)
  }

  answers.value = { ...answers.value, [stepId]: newValues }
}

const isCheckboxSelected = (stepId, value) => {
  const currentValues = answers.value[stepId]
  return Array.isArray(currentValues) && currentValues.includes(value)
}

const updateDropdownAnswer = (e) => {
  const value = e.target.value
  answers.value = { ...answers.value, [currentStep.value.id]: value }
}

const handleBack = () => {
  if (currentStepIndex.value > 0) {
    currentStepIndex.value--
  }
}

const isSelectionType = (fieldType) => {
  return ['radio', 'checkbox', 'dropdown'].includes(fieldType)
}

const hasSelection = (stepId) => {
  const answer = answers.value[stepId]
  if (!answer) return false
  if (Array.isArray(answer)) return answer.length > 0
  return !!answer
}

const handleNext = async () => {
  if (currentStep.value.type === 'field') {
    const fieldType = currentStep.value.data?.fieldType
    const stepId = currentStep.value.id
    const answer = answers.value[stepId]
    
    if (isSelectionType(fieldType)) {
      if (!hasSelection(stepId)) {
        info(t('form_module.validation.select_option'))
        return
      }
      
      const isOtherSelected = Array.isArray(answer)
        ? answer.includes('__other__')
        : answer === '__other__'
      if (isOtherSelected) {
        const otherValue = otherAnswers.value[stepId]
        if (!otherValue || !otherValue.trim()) {
          info(t('form_module.validation.specify_other'))
          return
        }
      }
    } else {
      if (!answer || (typeof answer === 'string' && !answer.trim())) {
        info(t('form_module.validation.provide_answer'))
        return
      }
    }
  }

  if (isLastStep.value) {
    await handleSubmit()
  } else {
    currentStepIndex.value++
  }
}

const buildSubmittedAnswers = () => {
  const resolved = {}
  for (const [stepId, value] of Object.entries(answers.value)) {
    const customText = typeof otherAnswers.value[stepId] === 'string'
      ? otherAnswers.value[stepId].trim()
      : ''

    if (value === '__other__') {
      resolved[stepId] = customText || value
    } else if (Array.isArray(value)) {
      resolved[stepId] = value.map(item => (item === '__other__' && customText ? customText : item))
    } else {
      resolved[stepId] = value
    }
  }
  return resolved
}

const handleSubmit = async () => {
  submitting.value = true
  try {
    const submittedData = buildSubmittedAnswers()
    const response = await fetch(`${API_BASE_URL}/events/${props.eventId}/modules/${props.module.id}/response`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        userId: props.userId,
        data: submittedData,
        otherAnswers: otherAnswers.value
      })
    })

    if (response.ok) {
      completed.value = true
      emit('complete', submittedData)
    } else {
      error(t('form_module.error_submit'))
    }
  } catch (err) {
    console.error('Error submitting response:', err)
    error(t('form_module.error_submit'))
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
* { font-family: inherit; box-sizing: border-box; }

.form-module {
  width: 100%;
  height: 100%;
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  position: relative;
  overflow: hidden;
  background: var(--app-bg);
  color: var(--app-ink);
  font-family: var(--app-font);
}

.progress-bar {
  width: 100%;
  height: 4px;
  background: var(--app-surface);
  flex-shrink: 0;
}

.progress-fill {
  height: 100%;
  background: var(--app-accent);
  transition: width 0.4s var(--app-ease, cubic-bezier(0.22, 1, 0.36, 1));
  border-radius: 0 2px 2px 0;
}

.scroll-content {
  width: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 24px 20px 120px;
  flex: 1;
  overflow-y: auto;
  -webkit-overflow-scrolling: touch;
}

.scroll-content::-webkit-scrollbar { width: 4px; }
.scroll-content::-webkit-scrollbar-track { background: transparent; }
.scroll-content::-webkit-scrollbar-thumb { background: var(--app-border-strong); border-radius: 4px; }

.step-counter {
  color: var(--app-muted);
  margin-bottom: 16px;
  font-size: 12px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  align-self: flex-start;
}

.message-card {
  background: var(--app-card);
  border-radius: var(--app-radius-lg);
  padding: 28px 22px;
  width: 100%;
  border: 1px solid var(--app-border);
  box-shadow: var(--app-shadow-soft);
  display: flex;
  align-items: center;
  justify-content: center;
}

.message-text {
  font-size: 18px;
  color: var(--app-ink);
  line-height: 1.6;
  text-align: center;
  font-weight: 500;
}

.field-card {
  background: var(--app-card);
  border-radius: var(--app-radius-lg);
  padding: 22px 20px;
  width: 100%;
  border: 1px solid var(--app-border);
  box-shadow: var(--app-shadow-soft);
}

.field-label {
  font-size: 17px;
  color: var(--app-ink);
  font-weight: 700;
  margin-bottom: 16px;
  line-height: 1.4;
}

.field-input {
  background: var(--app-surface);
  border-radius: var(--app-radius-sm);
  padding: 13px 15px;
  font-size: 16px;
  color: var(--app-ink);
  border: 1.5px solid var(--app-border-strong);
  width: 100%;
  outline: none;
  transition: border-color 0.2s, box-shadow 0.2s, background-color 0.2s;
  caret-color: var(--app-accent);
  font-family: inherit;
}

.field-input.text-area {
  min-height: 110px;
  resize: vertical;
  line-height: 1.5;
}

.field-input:focus {
  background: var(--app-input-focus);
  border-color: var(--app-accent);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--app-accent) 20%, transparent);
}

.field-input::placeholder { color: var(--app-muted); opacity: 1; }

.selection-options {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.selection-option {
  display: flex;
  align-items: center;
  padding: 13px 15px;
  background: var(--app-surface);
  border-radius: var(--app-radius-sm);
  cursor: pointer;
  transition: border-color 0.15s, background-color 0.15s;
  border: 1.5px solid var(--app-border);
  user-select: none;
}

.selection-option:hover {
  border-color: var(--app-border-strong);
  background: var(--app-surface-hover);
}

.selection-option:has(.selection-indicator.selected) {
  border-color: var(--app-accent);
  background: var(--app-accent-soft);
}

.selection-indicator {
  width: 22px;
  height: 22px;
  border-radius: 50%;
  border: 2px solid var(--app-border-strong);
  background: var(--app-card);
  margin-right: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: border-color 0.2s, background-color 0.2s;
  flex-shrink: 0;
}

.selection-indicator.selected {
  border-color: var(--app-accent-solid);
  background: var(--app-accent-solid);
}

.selection-dot {
  width: 9px;
  height: 9px;
  border-radius: 50%;
  background: #ffffff;
}

.checkbox-option .selection-indicator {
  border-radius: 6px;
}

.checkbox-check {
  color: #ffffff;
  font-size: 13px;
  font-weight: 800;
}

.selection-text {
  color: var(--app-ink);
  font-size: 15px;
  font-weight: 500;
}

.other-input {
  margin-top: 10px;
}

.dropdown-select {
  appearance: none;
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='12' height='12' viewBox='0 0 12 12'%3E%3Cpath fill='%234c7cf0' d='M6 8L1 3h10z'/%3E%3C/svg%3E");
  background-repeat: no-repeat;
  background-position: right 16px center;
  padding-right: 44px;
  cursor: pointer;
}

.dropdown-select option {
  background: var(--app-card);
  color: var(--app-ink);
}

.footer {
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  display: flex;
  gap: 10px;
  padding: 16px 20px max(24px, env(safe-area-inset-bottom));
  background: linear-gradient(to top, var(--app-bg) 72%, transparent 100%);
  z-index: 10;
}

.back-button {
  flex: 1;
  min-height: 46px;
  padding: 12px 16px;
  border-radius: var(--app-radius-sm);
  background: var(--app-card);
  border: 1px solid var(--app-border-strong);
  color: var(--app-ink);
  font-size: 15px;
  font-weight: 700;
  cursor: pointer;
  transition: background-color 0.2s, border-color 0.2s;
  font-family: inherit;
}

.back-button:hover:not(:disabled) {
  background: var(--app-surface-hover);
}
.back-button:disabled { opacity: 0.45; cursor: not-allowed; }

.next-button {
  flex: 2;
  min-height: 46px;
  padding: 12px 18px;
  border-radius: var(--app-radius-sm);
  background: var(--app-accent-solid);
  border: 1px solid transparent;
  color: #ffffff;
  font-size: 15px;
  font-weight: 700;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: background-color 0.16s, transform 0.15s, box-shadow 0.2s, opacity 0.2s;
  box-shadow: var(--app-shadow-btn);
  font-family: inherit;
}

.next-button:hover:not(:disabled) {
  background: var(--app-accent-hover);
  transform: translateY(-1px);
}

.next-button:active:not(:disabled) { transform: translateY(0); }
.next-button:disabled { opacity: 0.45; cursor: not-allowed; box-shadow: none; }

.completed-view {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  flex: 1;
  padding: 48px 28px;
  text-align: center;
}

.success-icon {
  width: 80px;
  height: 80px;
  border-radius: 50%;
  background: var(--app-mint-bg);
  border: 2px solid color-mix(in srgb, var(--app-mint-ink) 32%, transparent);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 36px;
  color: var(--app-mint-ink);
  margin-bottom: 24px;
  box-shadow: var(--app-shadow-soft);
  animation: pop-in 0.45s cubic-bezier(0.34, 1.56, 0.64, 1) forwards;
}

@keyframes pop-in {
  from { transform: scale(0.5); opacity: 0; }
  to   { transform: scale(1);   opacity: 1; }
}

.completed-title {
  font-size: 24px;
  font-weight: 800;
  color: var(--app-ink);
  margin-bottom: 10px;
  letter-spacing: -0.02em;
}

.completed-text {
  font-size: 16px;
  color: var(--app-muted);
  margin-bottom: 6px;
  line-height: 1.5;
}

.completed-sub {
  font-size: 13px;
  color: var(--app-dim);
  font-style: italic;
}

.empty-view {
  display: flex;
  align-items: center;
  justify-content: center;
  flex: 1;
  color: var(--app-muted);
  font-size: 14px;
}

.loading-spinner-small {
  width: 20px;
  height: 20px;
  border: 2.5px solid rgba(255, 255, 255, 0.25);
  border-top-color: #ffffff;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}
</style>
