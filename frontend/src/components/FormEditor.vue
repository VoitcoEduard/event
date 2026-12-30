<template>
  <div class="form-editor" :class="{ 'form-editor--page-flow': pageFlow }">
    <div class="scroll-content">
      <div v-if="localTimeline.length === 0" class="empty-state">
        <AppIcon class="empty-icon" name="edit" :size="42" aria-hidden="true" />
        <p class="empty-text">{{ $t('form_editor.empty_text') }}</p>
      </div>
      <div v-else>
        <div v-for="(step, index) in localTimeline" :key="step.id" class="step-card">
          <div class="step-header" :class="{ 'field-step': step.type === 'field', 'message-step': step.type === 'message' }">
            <div class="step-title-container">
              <AppIcon class="step-icon" :name="step.type === 'field' ? 'question' : 'message'" :size="18" aria-hidden="true" />
              <span class="step-index">{{ $t('form_module.step_counter', { current: index + 1, total: localTimeline.length }) }}</span>
              <span class="step-type-label">{{ step.type === 'field' ? $t('form_editor.question') : $t('form_editor.message') }}</span>
            </div>
            <div class="step-actions">
              <button
                type="button"
                class="action-icon"
                @click="moveStep(index, 'up')"
                :disabled="index === 0"
                :title="$t('form_editor.move_up')"
                :aria-label="$t('form_editor.move_up')"
              >
                <AppIcon name="chevronUp" :size="16" aria-hidden="true" />
              </button>
              <button
                type="button"
                class="action-icon"
                @click="moveStep(index, 'down')"
                :disabled="index === localTimeline.length - 1"
                :title="$t('form_editor.move_down')"
                :aria-label="$t('form_editor.move_down')"
              >
                <AppIcon name="chevronDown" :size="16" aria-hidden="true" />
              </button>
              <button
                type="button"
                class="action-icon delete-btn"
                @click="removeStep(step.id)"
                :title="$t('form_editor.delete_step')"
                :aria-label="$t('form_editor.delete_step')"
              >
                <AppIcon name="trash" :size="16" aria-hidden="true" />
              </button>
            </div>
          </div>

          <div class="step-body">
            <template v-if="step.type === 'field'">
              <p class="label">{{ $t('form_editor.question_label') }}</p>
              <input
                :value="step.data.label"
                @input="updateStep(step.id, 'label', $event.target.value)"
                :placeholder="$t('form_editor.question_placeholder')"
                :aria-label="$t('form_editor.question_label')"
                class="input"
              />

              <p class="label">{{ $t('form_editor.response_type') }}</p>
              <div class="type-selector">
                <button
                  v-for="type in ['text', 'number', 'date', 'radio', 'checkbox', 'dropdown']"
                  :key="type"
                  type="button"
                  class="type-option"
                  :class="{ active: step.data.fieldType === type }"
                  :aria-pressed="step.data.fieldType === type"
                  @click="updateStep(step.id, 'fieldType', type)"
                >
                  {{ $t(`form_editor.types.${type}`) }}
                </button>
              </div>

              <template v-if="['radio', 'checkbox', 'dropdown'].includes(step.data.fieldType)">
                <div class="predefined-answers-section">
                  <p class="label">{{ $t('form_editor.predefined_answers') }}</p>
                  
                  <div class="answers-list">
                    <div 
                      v-for="(answer, answerIndex) in (step.data.predefinedAnswers || [])" 
                      :key="answer.id" 
                      class="answer-item"
                    >
                      <input
                        :value="answer.text"
                        @input="updateAnswer(step.id, answerIndex, 'text', $event.target.value)"
                        :placeholder="$t('form_editor.display_text')"
                        :aria-label="$t('form_editor.display_text')"
                        class="input answer-input"
                      />
                      <input
                        :value="answer.value"
                        @input="updateAnswer(step.id, answerIndex, 'value', $event.target.value)"
                        :placeholder="$t('form_editor.value')"
                        :aria-label="$t('form_editor.value')"
                        class="input answer-value-input"
                      />
                      <button
                        type="button"
                        class="remove-answer-btn"
                        @click="removeAnswer(step.id, answerIndex)"
                        :aria-label="$t('form_editor.remove_answer')"
                      >
                        <AppIcon name="close" :size="14" aria-hidden="true" />
                      </button>
                    </div>
                  </div>
                  
                  <button type="button" class="add-answer-btn" @click="addAnswer(step.id)">
                    {{ $t('form_editor.add_answer') }}
                  </button>

                  <div v-if="step.data.fieldType === 'checkbox'" class="option-toggle">
                    <label class="toggle-label">
                      <input
                        type="checkbox"
                        :checked="step.data.allowMultiple"
                        @change="updateStep(step.id, 'allowMultiple', $event.target.checked)"
                      />
                      <span>{{ $t('form_editor.allow_multiple') }}</span>
                    </label>
                  </div>

                  <div class="option-toggle">
                    <label class="toggle-label">
                      <input
                        type="checkbox"
                        :checked="step.data.allowOther"
                        @change="updateStep(step.id, 'allowOther', $event.target.checked)"
                      />
                      <span>{{ $t('form_editor.allow_other') }}</span>
                    </label>
                  </div>

                  <div v-if="step.data.allowOther" class="other-option-section">
                    <p class="label">{{ $t('form_editor.other_placeholder_label') }}</p>
                    <input
                      :value="step.data.otherPlaceholder || $t('form_module.other_placeholder')"
                      @input="updateStep(step.id, 'otherPlaceholder', $event.target.value)"
                      :placeholder="$t('form_module.other_placeholder')"
                      :aria-label="$t('form_editor.other_placeholder_label')"
                      class="input"
                    />
                  </div>
                </div>
              </template>
            </template>

            <template v-else>
              <p class="label">{{ $t('form_editor.message_content') }}</p>
              <textarea
                :value="step.data.content"
                @input="updateStep(step.id, 'content', $event.target.value)"
                :placeholder="$t('form_editor.message_placeholder')"
                :aria-label="$t('form_editor.message_content')"
                class="input text-area"
              ></textarea>
            </template>
          </div>
        </div>
      </div>
      <div class="modal-bottom-spacer"></div>
    </div>

    <div class="action-bar">
      <div class="add-buttons">
        <button type="button" class="add-btn add-question" @click="addStep('field')">
          {{ $t('form_editor.add_question_btn') }}
        </button>
        <button type="button" class="add-btn add-message" @click="addStep('message')">
          {{ $t('form_editor.add_message_btn') }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { extractLabel } from '../utils/labelExtractor'
import { useDialog } from '../composables/useDialog'
import AppIcon from './AppIcon.vue'

const { t } = useI18n()
const { confirm: confirmDialog } = useDialog()
const props = defineProps({
  timeline: { type: Array, default: () => [] },
  pageFlow: { type: Boolean, default: false }
})

const emit = defineEmits(['update:timeline'])

const localTimeline = ref([])

watch(() => props.timeline, (newVal) => {
  if (newVal === localTimeline.value) return
  localTimeline.value = JSON.parse(JSON.stringify(newVal || []))
}, { immediate: true })

const emitTimeline = () => {
  emit('update:timeline', localTimeline.value)
}

const addStep = (type) => {
  const defaultLabels = {
    text: t('form_module.type_answer'),
    number: t('form_module.type_number'),
    date: t('form_editor.date_label'),
    radio: t('form_editor.radio_label'),
    checkbox: t('form_editor.checkbox_label'),
    dropdown: t('form_module.select_option')
  }
  const defaultQuestion = defaultLabels.text
  
  const newStep = {
    id: Date.now().toString(),
    type,
    data: type === 'field'
      ? { label: defaultQuestion, fieldType: 'text' }
      : { content: t('form_editor.welcome_msg') }
  }
  
  if (type === 'field') {
    newStep.data.compactLabel = extractLabel(defaultQuestion)
  }
  
  localTimeline.value = [...localTimeline.value, newStep]
  emitTimeline()
}

const updateStep = (id, key, value) => {
  localTimeline.value = localTimeline.value.map(step => {
    if (step.id === id) {
      const updates = { [key]: value }
      
      if (key === 'label' && value) {
        updates.compactLabel = extractLabel(value)
      }
      
      return { ...step, data: { ...step.data, ...updates } }
    }
    return step
  })
  emitTimeline()
}

const addAnswer = (stepId) => {
  localTimeline.value = localTimeline.value.map(step => {
    if (step.id === stepId) {
      const answers = step.data.predefinedAnswers || []
      return {
        ...step,
        data: {
          ...step.data,
          predefinedAnswers: [
            ...answers,
            { id: Date.now().toString() + Math.random().toString(36).substr(2, 9), text: '', value: '' }
          ]
        }
      }
    }
    return step
  })
  emitTimeline()
}

const updateAnswer = (stepId, answerIndex, key, value) => {
  localTimeline.value = localTimeline.value.map(step => {
    if (step.id === stepId) {
      const answers = [...(step.data.predefinedAnswers || [])]
      answers[answerIndex] = { ...answers[answerIndex], [key]: value }
      return { ...step, data: { ...step.data, predefinedAnswers: answers } }
    }
    return step
  })
  emitTimeline()
}

const removeAnswer = (stepId, answerIndex) => {
  localTimeline.value = localTimeline.value.map(step => {
    if (step.id === stepId) {
      const answers = [...(step.data.predefinedAnswers || [])]
      answers.splice(answerIndex, 1)
      return { ...step, data: { ...step.data, predefinedAnswers: answers } }
    }
    return step
  })
  emitTimeline()
}

const removeStep = async (id) => {
  const confirmed = await confirmDialog({
    title: t('form_editor.delete_step_title'),
    message: t('form_editor.delete_step_confirm'),
    confirmLabel: t('form_editor.delete_step_btn'),
    cancelLabel: t('common.cancel'),
    destructive: true
  })
  if (!confirmed) return
  localTimeline.value = localTimeline.value.filter(step => step.id !== id)
  emitTimeline()
}

const moveStep = (index, direction) => {
  if (direction === 'up' && index > 0) {
    const newTimeline = [...localTimeline.value]
    ;[newTimeline[index], newTimeline[index - 1]] = [newTimeline[index - 1], newTimeline[index]]
    localTimeline.value = newTimeline
    emitTimeline()
  } else if (direction === 'down' && index < localTimeline.value.length - 1) {
    const newTimeline = [...localTimeline.value]
    ;[newTimeline[index], newTimeline[index + 1]] = [newTimeline[index + 1], newTimeline[index]]
    localTimeline.value = newTimeline
    emitTimeline()
  }
}
</script>

<style scoped>
.form-editor {
  display: flex;
  flex-direction: column;
  min-height: 0;
  min-width: 0;
  width: 100%;
  box-sizing: border-box;
  container: form-editor / inline-size;
}

.form-editor *,
.form-editor *::before,
.form-editor *::after {
  box-sizing: border-box;
}

.scroll-content {
  flex: 1;
  min-height: 0;
  overflow-y: visible;
  padding: 0 0 24px;
}

.modal-bottom-spacer {
  display: none;
}

.form-editor:not(.form-editor--page-flow) .scroll-content {
  overflow-y: auto;
  overscroll-behavior: contain;
  padding: 20px;
  padding-bottom: 80px;
}

.form-editor:not(.form-editor--page-flow) .modal-bottom-spacer {
  display: block;
  height: 100px;
}

.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 80px 20px;
  color: var(--admin-text-muted, var(--app-muted));
}

.empty-icon { font-size: 48px; margin-bottom: 14px; color: var(--admin-text-dim, var(--app-dim)); }
.empty-text { color: var(--admin-text-muted, var(--app-muted)); font-size: 15px; font-weight: 600; }

.step-card {
  background-color: var(--admin-surface, var(--app-card));
  border-radius: var(--admin-radius-md, 10px);
  margin-bottom: 16px;
  overflow: hidden;
  border: 1px solid var(--admin-border, var(--app-border));
  box-shadow: var(--admin-shadow, var(--app-shadow-soft));
}

.step-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  padding: 14px 16px;
  background-color: var(--admin-surface-subtle, var(--app-surface));
  border-bottom: 1px solid var(--admin-border, var(--app-border));
  border-left: 4px solid;
}

.step-header.field-step { border-left-color: var(--admin-primary, var(--app-accent)); }
.step-header.message-step { border-left-color: var(--admin-warning, var(--app-amber-ink)); }

.step-title-container {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  min-width: 0;
}

.step-icon { font-size: 18px; color: var(--admin-text-muted, var(--app-muted)); }
.step-index { font-size: 12px; color: var(--admin-text-muted, var(--app-muted)); font-weight: 700; text-transform: uppercase; letter-spacing: 0.04em; }
.step-type-label { font-size: 15px; font-weight: 700; color: var(--admin-text, var(--app-ink)); }

.step-actions {
  display: flex;
  gap: 8px;
  flex-shrink: 0;
}

.action-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 8px;
  border-radius: var(--admin-radius-sm, 8px);
  border: 1px solid var(--admin-border-strong, var(--app-border-strong));
  background-color: var(--admin-surface, var(--app-card));
  color: var(--admin-text, var(--app-ink));
  font-size: 14px;
  cursor: pointer;
}
.action-icon:hover:not(:disabled) {
  background-color: var(--admin-surface-hover, var(--app-surface-hover));
}
.action-icon:disabled { opacity: 0.38; cursor: not-allowed; }
.delete-btn {
  background-color: var(--admin-danger-soft, var(--app-rose-bg));
  border-color: color-mix(in srgb, var(--admin-danger, var(--app-rose-ink)) 32%, transparent);
  color: var(--admin-danger, var(--app-rose-ink));
}

.step-body { padding: 16px; }

.label {
  font-size: 12px;
  color: var(--admin-text-muted, var(--app-muted));
  margin-bottom: 8px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.04em;
}

.input {
  background-color: var(--admin-surface-subtle, var(--app-surface));
  border: 1px solid var(--admin-border-strong, var(--app-border-strong));
  border-radius: var(--admin-radius-sm, 8px);
  padding: 11px 14px;
  color: var(--admin-text, var(--app-ink));
  font-size: 15px;
  width: 100%;
  min-inline-size: 0;
  box-sizing: border-box;
  margin-bottom: 12px;
}

.input::placeholder {
  color: var(--admin-text-muted, var(--app-muted));
  opacity: 1;
}

.input:focus {
  background-color: var(--admin-input-focus, var(--app-input-focus));
  border-color: var(--admin-primary, var(--app-accent));
  outline: none;
}

.input.text-area { min-height: 80px; resize: vertical; }

.type-selector {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.type-option {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 8px 14px;
  border-radius: var(--admin-radius-sm, 8px);
  border: 1px solid var(--admin-border-strong, var(--app-border-strong));
  background-color: var(--admin-surface-subtle, var(--app-surface));
  color: var(--admin-text-muted, var(--app-muted));
  font-size: 13.5px;
  font-weight: 600;
  cursor: pointer;
}
.type-option:hover {
  background-color: var(--admin-surface-hover, var(--app-surface-hover));
  color: var(--admin-text, var(--app-ink));
}
.type-option.active {
  background-color: var(--admin-primary-solid, var(--app-accent-solid));
  border-color: var(--admin-primary-solid, var(--app-accent-solid));
  color: #ffffff;
}

.predefined-answers-section {
  margin-top: 16px;
  padding-top: 16px;
  border-top: 1px solid var(--admin-border, var(--app-border));
}

.answers-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-bottom: 12px;
}

.answer-item { display: flex; gap: 8px; align-items: center; }
.answer-input { flex: 2; min-inline-size: 0; box-sizing: border-box; margin-bottom: 0; }
.answer-value-input { flex: 1; min-inline-size: 0; box-sizing: border-box; margin-bottom: 0; }

.remove-answer-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  padding: 8px 12px;
  border-radius: var(--admin-radius-sm, 8px);
  border: 1px solid color-mix(in srgb, var(--admin-danger, var(--app-rose-ink)) 32%, transparent);
  background-color: var(--admin-danger-soft, var(--app-rose-bg));
  color: var(--admin-danger, var(--app-rose-ink));
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
}

.add-answer-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 10px 16px;
  border-radius: var(--admin-radius-sm, 8px);
  border: 1px solid color-mix(in srgb, var(--admin-success, var(--app-mint-ink)) 32%, transparent);
  background-color: var(--admin-success-soft, var(--app-mint-bg));
  color: var(--admin-success, var(--app-mint-ink));
  font-size: 14px;
  font-weight: 700;
  width: 100%;
  margin-bottom: 16px;
  cursor: pointer;
}

.option-toggle { margin-top: 12px; }
.toggle-label {
  display: flex;
  align-items: center;
  gap: 10px;
  cursor: pointer;
  color: var(--admin-text, var(--app-ink));
  font-size: 14px;
  font-weight: 600;
}
.toggle-label input[type="checkbox"] {
  width: 18px;
  height: 18px;
  flex-shrink: 0;
  accent-color: var(--admin-primary-solid, var(--app-accent-solid));
}
.other-option-section { margin-top: 12px; }

.action-bar {
  display: flex;
  justify-content: flex-start;
  gap: 12px;
  padding: 16px 20px;
  background-color: var(--admin-surface, var(--app-card));
  border-top: 1px solid var(--admin-border, var(--app-border));
}

.add-buttons {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.add-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 10px 16px;
  border-radius: var(--admin-radius-sm, 8px);
  font-size: 14px;
  font-weight: 700;
  cursor: pointer;
}
.add-question {
  background-color: var(--admin-primary-solid, var(--app-accent-solid));
  border: 1px solid var(--admin-primary-solid, var(--app-accent-solid));
  color: #ffffff;
}
.add-message {
  background-color: var(--admin-warning-soft, var(--app-amber-bg));
  border: 1px solid color-mix(in srgb, var(--admin-warning, var(--app-amber-ink)) 35%, var(--admin-border, var(--app-border)));
  color: var(--admin-warning, var(--app-amber-ink));
}

:global(html[data-admin-appearance="true"] .form-editor .action-bar) {
  background: var(--admin-surface) !important;
  border-color: var(--admin-border) !important;
}

:global(html[data-admin-appearance="true"] .form-editor .add-btn.add-question) {
  background: var(--admin-primary-solid) !important;
  border-color: var(--admin-primary-solid) !important;
  color: #fff !important;
}

:global(html[data-admin-appearance="true"] .form-editor .add-btn.add-message) {
  background: var(--admin-warning-soft) !important;
  border: 1px solid color-mix(in srgb, var(--admin-warning) 35%, var(--admin-border)) !important;
  color: var(--admin-warning) !important;
}

@container form-editor (inline-size <= 540px) {
  .form-editor:not(.form-editor--page-flow) .scroll-content {
    padding: 12px;
    padding-bottom: 84px;
  }

  .step-header {
    flex-wrap: wrap;
    gap: 8px;
    padding: 12px;
  }

  .step-actions {
    margin-inline-start: auto;
  }

  .step-body {
    padding: 12px;
  }

  .answer-item {
    flex-direction: column;
    align-items: stretch;
    gap: 8px;
  }

  .answer-input,
  .answer-value-input {
    flex: none;
    width: 100%;
    min-inline-size: 0;
    box-sizing: border-box;
  }

  .remove-answer-btn {
    width: 100%;
  }

  .action-bar {
    padding: 12px;
  }

  .add-buttons {
    width: 100%;
    flex-wrap: wrap;
    gap: 8px;
  }

  .add-btn {
    flex: 1 1 130px;
    min-inline-size: 0;
  }
}

@media (pointer: coarse) {
  .action-icon,
  .type-option,
  .remove-answer-btn,
  .add-answer-btn,
  .add-btn,
  .toggle-label {
    min-block-size: var(--target-size, 44px);
    min-inline-size: var(--target-size, 44px);
  }
}
</style>
