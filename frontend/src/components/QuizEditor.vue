<template>
  <div ref="quizEditorRef" class="quiz-editor" :class="{ 'quiz-editor--page-flow': pageFlow, 'quiz-editor--with-outline': showOutline && questions.length > 0 }">
    <aside
      v-if="showOutline && questions.length > 0"
      class="quiz-outline-sidebar"
      :aria-label="$t('quiz_editor.outline_title')"
    >
      <div class="outline-header">
        <span class="outline-title">{{ $t('quiz_editor.outline_title') }}</span>
        <span class="outline-count">{{ questions.length }}</span>
      </div>
      <div class="outline-list" role="list">
        <div
          v-for="(question, index) in questions"
          :key="question.id || index"
          class="outline-item"
          :class="{
            'is-active': highlightedIndex === index,
            'has-error': hasQuestionErrors(index)
          }"
          role="listitem"
        >
          <button
            type="button"
            class="outline-select-btn"
            :title="getOutlineTitle(question)"
            :aria-current="highlightedIndex === index ? 'true' : undefined"
            @click="selectAndScrollToQuestion(index)"
          >
            <span class="outline-num">{{ $t('quiz_editor.question_short', { number: index + 1 }) }}</span>
            <AppIcon class="outline-type-icon" :name="getTypeIcon(question.type)" :size="15" aria-hidden="true" />
            <span class="outline-text">{{ getOutlineTitle(question) }}</span>
            <span
              v-if="hasQuestionErrors(index)"
              class="outline-error-dot"
              :title="$t('quiz_editor.has_errors')"
              :aria-label="$t('quiz_editor.has_errors')"
            ></span>
          </button>
          <div class="outline-reorder">
            <button
              type="button"
              class="outline-move-btn"
              :disabled="index === 0"
              :title="$t('quiz_editor.move_up')"
              :aria-label="$t('quiz_editor.move_up')"
              @click.stop="emit('move-question', index, -1)"
            >
              <AppIcon name="chevronUp" :size="13" aria-hidden="true" />
            </button>
            <button
              type="button"
              class="outline-move-btn"
              :disabled="index === questions.length - 1"
              :title="$t('quiz_editor.move_down')"
              :aria-label="$t('quiz_editor.move_down')"
              @click.stop="emit('move-question', index, 1)"
            >
              <AppIcon name="chevronDown" :size="13" aria-hidden="true" />
            </button>
          </div>
        </div>
      </div>
      <button
        type="button"
        class="outline-add-btn"
        @click="lockedType ? handleAddLocked() : handleAddClassic()"
      >
        {{ lockedType ? $t('quiz_editor.add_question') : $t('quiz_editor.add_classic') }}
      </button>
    </aside>

    <div class="scroll-content">
      <div v-if="questions.length === 0" class="empty-state">
        <AppIcon class="empty-icon" name="quiz" :size="42" aria-hidden="true" />
        <p class="empty-text">{{ $t('quiz_editor.empty_text') }}</p>
      </div>
      
      <div v-else class="questions-list">
        <div
          v-for="(question, index) in questions"
          :key="question.id"
          :ref="(el) => setQuestionEl(index, el)"
          :data-question-index="index"
          class="question-wrapper-outer"
          :class="{ 'is-active': activeIndex === index, 'has-error': hasQuestionErrors(index) }"
          @click="handleQuestionInteract(index)"
          @focusin="handleQuestionInteract(index)"
        >
           <div class="question-sort-controls">
              <button
                type="button"
                @click.stop="emit('move-question', index, -1)"
                :disabled="index === 0"
                class="move-btn"
                :title="$t('quiz_editor.move_up')"
                :aria-label="$t('quiz_editor.move_up')"
              >↑</button>
              <button
                type="button"
                @click.stop="emit('move-question', index, 1)"
                :disabled="index === questions.length - 1"
                class="move-btn"
                :title="$t('quiz_editor.move_down')"
                :aria-label="$t('quiz_editor.move_down')"
              >↓</button>
           </div>
           <div class="question-component-wrapper">
              <QuizQuestionEditor 
                 :ref="(el) => setQuestionEditorRef(index, el)"
                 :question="question" 
                 :index="index"
                 :event-id="eventId"
                 :module-id="moduleId"
                 :locked-type="lockedType"
                 :errors="errorsByIndex?.[index] || null"
                 :active="activeIndex === index"
                 @update="(updatedQ) => emit('update-question', index, updatedQ)"
                 @delete="emit('remove-question', index)"
                 @change-type="handleChangeType(index)"
              />
            </div>
        </div>
      </div>
      
      <div class="add-section">
        <button
          v-if="lockedType"
          type="button"
          class="add-btn add-classic-btn"
          @click="handleAddLocked"
        >
          {{ $t('quiz_editor.add_question') }}
        </button>
        <div v-else class="quick-add-toolbar">
          <button
            type="button"
            class="add-classic-btn"
            @click="handleAddClassic"
          >
            {{ $t('quiz_editor.add_classic') }}
          </button>
          <button
            type="button"
            class="add-btn add-other-btn"
            @click="handleAddOtherClick"
          >
            {{ $t('quiz_editor.add_other_type') }}
          </button>
        </div>
      </div>

      <QuestionTypeSelector 
        v-if="!lockedType"
        :visible="showTypeSelector"
        @close="showTypeSelector = false"
        @select="handleTypeSelect"
      />

      <div v-if="!pageFlow" class="modal-bottom-spacer"></div>
    </div>
  </div>
</template>

<script setup>
import { ref, watch, nextTick, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import QuizQuestionEditor from './QuizQuestionEditor.vue'
import QuestionTypeSelector from './QuestionTypeSelector.vue'
import AppIcon from './AppIcon.vue'
import { hasActiveBlockingModal, isPasteTargetInContainer } from '../utils/clipboard'

const TYPE_ICONS = {
  classic: 'quiz',
  multiple_choice: 'quiz',
  single_select: 'quiz',
  multi_select: 'listCheck',
  true_false: 'check',
  range: 'sliders',
  number: 'hash',
  correct_picture: 'image',
  wrong_pictures: 'search',
  simple_text: 'form'
}

const { t } = useI18n()

const props = defineProps({
  questions: { type: Array, default: () => [] },
  eventId: { type: String, default: '' },
  moduleId: { type: String, default: '' },
  lockedType: { type: String, default: '' },
  activeIndex: { type: Number, default: -1 },
  errorsByIndex: { type: Object, default: () => ({}) },
  showOutline: { type: Boolean, default: false },
  pageFlow: { type: Boolean, default: false }
})

const emit = defineEmits([
  'update-question',
  'remove-question',
  'add-question',
  'move-question',
  'update:activeIndex',
  'select-question'
])

const quizEditorRef = ref(null)
const showTypeSelector = ref(false)
const editingQuestionIndex = ref(null)
const lastInteractedIndex = ref(-1)
const questionEls = new Map()
const questionEditorRefs = new Map()
let selfSelectedIndex = -1

const setQuestionEditorRef = (index, el) => {
  if (el) {
    questionEditorRefs.set(index, el)
  } else {
    questionEditorRefs.delete(index)
  }
}

const effectiveActiveIndex = computed(() => {
  if (props.activeIndex >= 0 && props.activeIndex < props.questions.length) {
    return props.activeIndex
  }
  if (lastInteractedIndex.value >= 0 && lastInteractedIndex.value < props.questions.length) {
    return lastInteractedIndex.value
  }
  return props.questions.length === 1 ? 0 : -1
})

const highlightedIndex = computed(() => (
  effectiveActiveIndex.value >= 0
    ? effectiveActiveIndex.value
    : (props.questions.length > 0 ? 0 : -1)
))

const handleWindowPaste = (event) => {
  if (event?.defaultPrevented || showTypeSelector.value) return
  const targetIndex = effectiveActiveIndex.value
  if (targetIndex < 0) return
  if (hasActiveBlockingModal(quizEditorRef.value)) return
  if (!isPasteTargetInContainer(event?.target, quizEditorRef.value)) return

  questionEditorRefs.get(targetIndex)?.handleClipboardPasteEvent?.(event)
}

onMounted(() => {
  if (typeof window !== 'undefined') {
    window.addEventListener('paste', handleWindowPaste)
  }
})

onUnmounted(() => {
  if (typeof window !== 'undefined') {
    window.removeEventListener('paste', handleWindowPaste)
  }
})

const setQuestionEl = (index, el) => {
  if (el) {
    questionEls.set(index, el)
  } else {
    questionEls.delete(index)
  }
}

const getTypeIcon = (type) => TYPE_ICONS[type] || 'quiz'

const getOutlineTitle = (question) => {
  const text = String(question?.text || '').trim()
  return text || t('quiz_editor.untitled_question')
}

const hasQuestionErrors = (index) => {
  const errMap = props.errorsByIndex?.[index]
  return Boolean(errMap && Object.keys(errMap).length > 0)
}

const scrollToQuestion = (index) => {
  if (typeof index !== 'number' || index < 0) return
  nextTick(() => {
    const el = questionEls.get(index)
    if (el && typeof el.scrollIntoView === 'function') {
      el.scrollIntoView({ behavior: 'smooth', block: 'start' })
    }
  })
}

const selectAndScrollToQuestion = (index) => {
  selfSelectedIndex = -1
  lastInteractedIndex.value = index
  emit('update:activeIndex', index)
  emit('select-question', index)
  scrollToQuestion(index)
}

const handleQuestionInteract = (index) => {
  lastInteractedIndex.value = index
  if (props.activeIndex === index) return
  selfSelectedIndex = index
  emit('update:activeIndex', index)
  emit('select-question', index)
}

watch(() => props.activeIndex, (newIndex) => {
  if (newIndex === selfSelectedIndex) {
    selfSelectedIndex = -1
    return
  }
  selfSelectedIndex = -1
  if (typeof newIndex === 'number' && newIndex >= 0 && newIndex < props.questions.length) {
    scrollToQuestion(newIndex)
  }
})

const handleAddLocked = () => {
  if (!props.lockedType) return
  emit('add-question', props.lockedType)
}

const handleAddClassic = () => {
  emit('add-question', 'classic')
}

const handleAddOtherClick = () => {
  if (props.lockedType) {
    emit('add-question', props.lockedType)
    return
  }
  editingQuestionIndex.value = null
  showTypeSelector.value = true
}

const handleChangeType = (index) => {
  if (props.lockedType) return
  editingQuestionIndex.value = index
  showTypeSelector.value = true
}

const handleTypeSelect = (type) => {
  showTypeSelector.value = false
  if (editingQuestionIndex.value !== null) {
    const question = { ...props.questions[editingQuestionIndex.value], type }
    emit('update-question', editingQuestionIndex.value, question)
  } else {
    emit('add-question', type)
  }
}

defineExpose({
  scrollToQuestion
})
</script>

<style scoped>
.quiz-editor {
  container: quiz-editor / inline-size;
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  height: 100%;
  width: 100%;
  max-width: 100%;
  box-sizing: border-box;
  min-inline-size: 0;
}

.quiz-editor--with-outline {
  flex-direction: row;
  align-items: stretch;
  gap: 20px;
}

.quiz-editor--page-flow {
  height: auto;
  overflow: visible;
}

.quiz-outline-sidebar {
  width: 264px;
  max-width: 100%;
  min-inline-size: 0;
  box-sizing: border-box;
  flex-shrink: 0;
  background-color: var(--admin-surface, var(--app-card));
  border: 1px solid var(--admin-border, var(--app-border));
  border-radius: 10px;
  box-shadow: var(--admin-shadow, var(--app-shadow-soft));
  padding: 14px 12px;
  display: flex;
  flex-direction: column;
  gap: 10px;
  align-self: flex-start;
  max-height: calc(100vh - var(--module-editor-sticky-top, 107px) - 96px);
  overflow-y: auto;
  position: sticky;
  top: calc(var(--module-editor-sticky-top, 107px) + 74px);
}

.outline-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 2px 6px;
}

.outline-title {
  font-size: 12px;
  font-weight: 800;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--admin-text-muted, #8E8E93);
}

.outline-count {
  font-size: 11.5px;
  font-weight: 800;
  padding: 2px 8px;
  border-radius: 6px;
  background: var(--admin-surface-subtle, #2C2C2E);
  border: 1px solid var(--admin-border, transparent);
  color: var(--admin-text-muted, #E5E5EA);
}

.outline-list {
  display: flex;
  flex-direction: column;
  gap: 5px;
  min-inline-size: 0;
  max-width: 100%;
}

.outline-item {
  display: flex;
  align-items: center;
  gap: 4px;
  box-sizing: border-box;
  border: 1px solid transparent;
  border-left: 3px solid transparent;
  border-radius: 8px;
  background: transparent;
  padding: 4px 5px;
  transition: border-color 0.15s, background-color 0.15s;
}

.outline-item:hover {
  background: var(--admin-surface-subtle, var(--app-surface));
}

.outline-item.is-active {
  border-color: var(--admin-primary-border, var(--app-accent-border));
  border-left-color: var(--admin-primary-solid, var(--app-accent));
  background: var(--admin-primary-soft, var(--app-accent-soft));
}

.outline-item.has-error {
  border-color: var(--admin-danger, #FF453A);
}

.outline-select-btn {
  flex: 1;
  min-inline-size: 0;
  display: flex;
  align-items: center;
  gap: 7px;
  background: transparent;
  border: none;
  padding: 6px 4px;
  color: var(--admin-text, #FFFFFF);
  font: inherit;
  font-size: 13px;
  text-align: left;
  cursor: pointer;
}

.outline-num {
  font-weight: 800;
  font-size: 11px;
  color: var(--admin-primary, var(--app-accent-deep));
  background: var(--app-chip-inner, var(--admin-surface));
  border: 1px solid var(--admin-border-strong, var(--app-border));
  padding: 2px 6px;
  border-radius: 6px;
  flex-shrink: 0;
}

.outline-item.is-active .outline-num {
  border-color: var(--admin-primary-border, var(--app-accent-border));
  color: var(--admin-primary, var(--app-accent-deep));
}

.outline-type-icon {
  color: var(--admin-text-muted, #8E8E93);
  flex-shrink: 0;
}

.outline-item.is-active .outline-type-icon {
  color: var(--admin-primary, var(--app-accent-deep));
}

.outline-text {
  flex: 1;
  min-inline-size: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-weight: 600;
}

.outline-item.is-active .outline-text {
  font-weight: 700;
  color: var(--admin-primary, var(--app-accent-deep));
}

.outline-add-btn {
  width: 100%;
  min-height: 38px;
  padding: 8px 12px;
  border-radius: 8px;
  border: 1.5px dashed var(--admin-primary-border, var(--app-accent-border));
  background: var(--admin-primary-soft, var(--app-accent-soft));
  color: var(--admin-primary, var(--app-accent-deep));
  font: inherit;
  font-size: 12.5px;
  font-weight: 700;
  cursor: pointer;
  margin-top: 4px;
  transition: background-color 0.15s, border-color 0.15s;
}

.outline-add-btn:hover {
  border-color: var(--admin-primary-solid, var(--app-accent));
  background: color-mix(in srgb, var(--admin-primary-soft, var(--app-accent-soft)) 78%, var(--admin-primary-solid, var(--app-accent)) 22%);
}

.outline-error-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--admin-danger, #FF453A);
  flex-shrink: 0;
}

.outline-reorder {
  display: flex;
  flex-direction: column;
  gap: 2px;
  flex-shrink: 0;
}

.outline-move-btn {
  width: 22px;
  height: 18px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: 1px solid var(--admin-border, #3A3A3C);
  border-radius: 4px;
  background: var(--admin-surface, #1C1C1E);
  color: var(--admin-text-muted, #E5E5EA);
  cursor: pointer;
  padding: 0;
}

.outline-move-btn:disabled {
  opacity: 0.3;
  cursor: not-allowed;
}

.scroll-content {
  flex: 1;
  min-inline-size: 0;
  overflow-y: auto;
  padding: 20px;
  box-sizing: border-box;
}

.quiz-editor--page-flow .scroll-content {
  overflow-y: visible;
  padding: 0 0 24px;
}

.modal-bottom-spacer {
  height: 100px;
}

.empty-state {
  text-align: center;
  padding: 60px 20px;
  color: var(--admin-text-muted, #8E8E93);
}
.empty-icon { font-size: 48px; margin-bottom: 16px; }
.empty-text { font-size: 14px; }

.questions-list {
  display: flex;
  flex-direction: column;
}

.question-wrapper-outer {
  display: flex;
  gap: 12px;
  margin-bottom: 24px;
  scroll-margin-top: calc(var(--module-editor-sticky-top, 107px) + 84px);
}

.quiz-editor--with-outline .question-sort-controls {
  display: none;
}

.question-sort-controls {
  display: flex;
  flex-direction: column;
  justify-content: flex-start;
  padding-top: 10px;
  gap: 8px;
}

.move-btn {
  background-color: var(--admin-surface-subtle, #3A3A3C);
  color: var(--admin-text, white);
  border: none;
  padding: 8px;
  border-radius: 6px;
  cursor: pointer;
  width: 32px;
  height: 32px;
  display: flex;
  align-items: center;
  justify-content: center;
}
.move-btn:disabled { opacity: 0.3; cursor: not-allowed; }
.move-btn:hover:not(:disabled) { background-color: var(--admin-surface-hover, #48484A); }

.question-component-wrapper {
  flex: 1;
  min-inline-size: 0;
}

.add-section {
  display: flex;
  justify-content: center;
  margin-top: 20px;
}

.quick-add-toolbar {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 10px;
}

.add-classic-btn {
  background-color: var(--admin-primary-solid, var(--app-accent));
  color: #FFFFFF;
  padding: 10px 22px;
  border-radius: 999px;
  font-weight: 700;
  border: 1px solid var(--admin-primary-solid, var(--app-accent));
  cursor: pointer;
  min-block-size: 44px;
  box-shadow: var(--app-shadow-btn);
}

.add-classic-btn:hover {
  background-color: var(--admin-primary-hover, var(--app-accent-hover));
}

.add-other-btn {
  background-color: var(--admin-surface, var(--app-card));
  color: var(--admin-text, var(--app-ink));
  padding: 10px 20px;
  border-radius: 999px;
  font-weight: 700;
  border: 1px solid var(--admin-border-strong, var(--app-border-strong));
  cursor: pointer;
  min-block-size: 44px;
}

.add-other-btn:hover {
  background-color: var(--admin-surface-hover, #3A3A3C);
}

:global(html[data-admin-appearance="true"] .quiz-editor .add-classic-btn) {
  background: var(--admin-primary-solid) !important;
  border-color: var(--admin-primary-solid) !important;
  color: #fff !important;
  box-shadow: var(--admin-btn-shadow) !important;
}

:global(html[data-admin-appearance="true"] .quiz-editor .add-classic-btn:hover) {
  background: var(--admin-primary-hover) !important;
}

:global(html[data-admin-appearance="true"] .quiz-editor .add-other-btn) {
  background: var(--admin-surface) !important;
  border: 1.5px solid var(--admin-border-strong) !important;
  color: var(--admin-text) !important;
}

:global(html[data-admin-appearance="true"] .quiz-editor .add-other-btn:hover) {
  background: var(--admin-surface-hover) !important;
  border-color: var(--admin-primary-border) !important;
}

:global(html[data-admin-appearance="true"] .quiz-editor .outline-select-btn),
:global(html[data-admin-appearance="true"] .quiz-editor .outline-select-btn:hover) {
  background: transparent !important;
  border: none !important;
  color: var(--admin-text) !important;
}

:global(html[data-admin-appearance="true"] .quiz-editor .outline-item.is-active .outline-select-btn) {
  color: var(--admin-primary) !important;
}

:global(html[data-admin-appearance="true"] .quiz-editor .outline-add-btn) {
  background: var(--admin-primary-soft) !important;
  border: 1.5px dashed var(--admin-primary-border) !important;
  color: var(--admin-primary) !important;
}

:global(html[data-admin-appearance="true"] .quiz-editor .outline-add-btn:hover) {
  border-color: var(--admin-primary-solid) !important;
  background: color-mix(in srgb, var(--admin-primary-soft) 78%, var(--admin-primary-solid) 22%) !important;
}

.quiz-editor::-webkit-scrollbar {
  display: none;
}

@media (max-width: 768px) {
  .quiz-editor--with-outline {
    flex-direction: column;
    gap: 12px;
  }
}

@container quiz-editor (inline-size <= 760px) {
  .quiz-outline-sidebar {
    width: 100%;
    max-width: 100%;
    min-inline-size: 0;
    box-sizing: border-box;
    position: static;
    max-height: none;
    padding: 10px;
  }

  .outline-list {
    flex-direction: row;
    overflow-x: auto;
    scroll-snap-type: x proximity;
    max-width: 100%;
    min-inline-size: 0;
    padding-bottom: 4px;
    padding-right: 18px;
    -webkit-mask-image: linear-gradient(to right, #000 calc(100% - 20px), transparent);
    mask-image: linear-gradient(to right, #000 calc(100% - 20px), transparent);
  }

  .outline-item {
    flex: 0 0 auto;
    scroll-snap-align: start;
    max-width: min(220px, 100%);
  }

  .outline-reorder {
    flex-direction: row;
  }

  .outline-move-btn {
    min-block-size: 36px;
    min-inline-size: 36px;
  }
}

@container quiz-editor (inline-size <= 580px) {
  .scroll-content {
    padding: 12px;
  }

  .quiz-editor--page-flow .scroll-content {
    padding: 0 0 20px;
  }

  .question-wrapper-outer {
    flex-direction: column;
    gap: 8px;
  }

  .question-sort-controls {
    flex-direction: row;
    justify-content: flex-end;
    padding-top: 0;
  }

  .question-component-wrapper {
    flex: none;
    width: 100%;
    min-inline-size: 0;
  }

  .quick-add-toolbar {
    width: 100%;
  }

  .add-classic-btn,
  .add-other-btn {
    flex: 1 1 140px;
  }
}

@media (pointer: coarse) {
  .move-btn {
    min-block-size: 44px;
    min-inline-size: 44px;
  }

  .outline-select-btn,
  .add-classic-btn,
  .add-other-btn {
    min-block-size: 44px;
  }

  .outline-move-btn {
    min-block-size: 44px;
    min-inline-size: 44px;
  }
}
</style>
