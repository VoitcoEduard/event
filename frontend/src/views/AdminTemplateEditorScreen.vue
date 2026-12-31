<template>
  <AdminLayout :breadcrumbs="breadcrumbs">
    <template #actions>
      <div class="editor-topbar-actions">
        <span v-if="isDirty" class="unsaved-pill" role="status" aria-live="polite">{{ $t('template_editor.unsaved_badge') }}</span>
        <RouterLink
          :to="libraryTabLocation"
          class="cancel-link"
          :aria-label="isGamesContext ? $t('games_hub.back_to_games') : $t('template_editor.back_to_library')"
        >
          <AppIcon name="arrowLeft" :size="16" aria-hidden="true" />
          <span class="cancel-link-text">{{ isGamesContext ? $t('games_hub.back_to_games') : $t('template_editor.back_to_library') }}</span>
        </RouterLink>
        <button
          v-if="!unsupportedTab && !loadError && isPlayableGameType"
          type="button"
          class="save-and-host-btn"
          :disabled="saving || loading"
          @click="saveAndHostTemplate"
        >
          <AppIcon name="play" :size="15" aria-hidden="true" />
          <span>{{ $t('games_hub.save_and_host_btn') }}</span>
        </button>
        <button
          v-if="!unsupportedTab && !loadError"
          type="button"
          class="save-btn"
          :disabled="saving || loading"
          @click="saveTemplate()"
        >
          {{ saving ? $t('library.actions.saving_btn') : $t('library.actions.save_btn') }}
        </button>
      </div>
    </template>

    <div class="library-screen template-editor-screen">
      <div class="template-editor-main">
        <div v-if="unsupportedTab" class="state-card">
          <p class="state-message">{{ $t('template_editor.unsupported_type') }}</p>
          <RouterLink :to="libraryTabLocation" class="state-action-link">
            {{ $t('template_editor.back_to_library') }}
          </RouterLink>
        </div>

        <div v-else-if="loading" class="state-card">
          <p class="state-message">{{ $t('common.loading') }}</p>
        </div>

        <div v-else-if="loadError" class="state-card">
          <p class="state-message state-error" role="alert">{{ loadError }}</p>
          <div class="state-actions">
            <button type="button" class="retry-btn" @click="loadTemplate">
              {{ $t('template_editor.retry') }}
            </button>
            <RouterLink :to="libraryTabLocation" class="state-action-link">
              {{ $t('template_editor.back_to_library') }}
            </RouterLink>
          </div>
        </div>

        <template v-else>
          <header class="template-editor-header">
            <p class="editor-eyebrow">{{ tabLabel }}</p>
            <h1 class="editor-title">{{ pageTitle }}</h1>
          </header>

          <section
            class="template-meta-card template-meta-grid"
            :class="{ 'template-meta-grid--single': !isAdmin }"
          >
            <div class="field-group">
              <label for="template-name-input" class="field-label field-label--required">
                {{ $t('template_editor.name_label') }}
              </label>
              <input
                id="template-name-input"
                ref="nameInputRef"
                v-model="form.name"
                type="text"
                required
                aria-required="true"
                class="field-input"
                :class="{ 'has-field-error': Boolean(nameError) }"
                :aria-invalid="nameError ? 'true' : undefined"
                :aria-describedby="nameError ? 'template-name-error' : undefined"
                :placeholder="$t('template_editor.name_placeholder')"
                @input="nameError = ''"
              />
              <p v-if="nameError" id="template-name-error" class="field-error" role="alert">
                {{ nameError }}
              </p>
            </div>

            <div v-if="isAdmin" class="field-group">
              <label for="template-visibility-select" class="field-label">
                {{ $t('games_hub.visibility_label') }}
              </label>
              <select
                id="template-visibility-select"
                v-model="form.visibility"
                class="field-input"
              >
                <option value="public">{{ $t('games_hub.visibility_public') }}</option>
                <option value="private">{{ $t('games_hub.visibility_private') }}</option>
              </select>
            </div>

            <div class="field-group field-group--full">
              <label for="template-description-input" class="field-label">
                {{ $t('template_editor.description_label') }}
              </label>
              <textarea
                id="template-description-input"
                v-model="form.description"
                rows="2"
                class="field-input field-textarea"
                :placeholder="$t('template_editor.description_placeholder')"
              ></textarea>
            </div>
          </section>

          <section
            v-if="isAdmin && (effectiveModuleType === 'quiz' || effectiveModuleType === 'wrong_pictures')"
            class="template-meta-card solo-mode-card"
            data-testid="template-solo-mode-card"
          >
            <div class="solo-mode-header">
              <div>
                <h2 class="solo-mode-title">{{ $t('template_editor.solo_title') }}</h2>
                <p class="solo-mode-desc">{{ $t('template_editor.solo_desc') }}</p>
              </div>
              <label class="solo-toggle-label">
                <input
                  v-model="form.soloConfig.enabled"
                  type="checkbox"
                  class="solo-checkbox"
                  data-testid="solo-enabled-checkbox"
                />
                <span>{{ $t('template_editor.solo_enabled') }}</span>
              </label>
            </div>

            <div v-if="form.soloConfig.enabled" class="solo-options-grid">
              <label class="solo-option-item">
                <input
                  v-model="form.soloConfig.leaderboardEnabled"
                  type="checkbox"
                  class="solo-checkbox"
                />
                <span>{{ $t('template_editor.solo_leaderboard_enabled') }}</span>
              </label>
              <label class="solo-option-item">
                <input
                  v-model="form.soloConfig.useQuestionTimers"
                  type="checkbox"
                  class="solo-checkbox"
                />
                <span>{{ $t('template_editor.solo_use_timers') }}</span>
              </label>
              <label class="solo-option-item">
                <input
                  v-model="form.soloConfig.showCorrectAnswer"
                  type="checkbox"
                  class="solo-checkbox"
                />
                <span>{{ $t('template_editor.solo_show_correct') }}</span>
              </label>
              <label class="solo-option-item">
                <input
                  v-model="form.soloConfig.shuffleQuestions"
                  type="checkbox"
                  class="solo-checkbox"
                />
                <span>{{ $t('template_editor.solo_shuffle_questions') }}</span>
              </label>
            </div>
          </section>

          <div v-if="validationBannerText" class="validation-banner" role="alert">
            <AppIcon name="alert" :size="18" aria-hidden="true" />
            <span>{{ validationBannerText }}</span>
          </div>

          <section class="template-body-editor">
            <QuizEditor
              v-if="effectiveModuleType === 'quiz'"
              :questions="form.questions"
              v-model:active-index="activeIndex"
              :errors-by-index="errorsByIndex"
              :show-outline="true"
              :page-flow="true"
              event-id=""
              module-id=""
              @update-question="handleUpdateQuestion"
              @remove-question="handleRemoveQuestion"
              @add-question="handleAddQuestion"
              @move-question="handleMoveQuestion"
            />

            <template v-else-if="effectiveModuleType === 'simple_quiz'">
              <QuizEditor
                :questions="form.questions"
                v-model:active-index="activeIndex"
                locked-type="simple_text"
                :errors-by-index="errorsByIndex"
                :show-outline="true"
                :page-flow="true"
                event-id=""
                module-id=""
                @update-question="handleUpdateQuestion"
                @remove-question="handleRemoveQuestion"
                @add-question="handleAddQuestion"
                @move-question="handleMoveQuestion"
              />

              <section class="template-meta-card simple-quiz-settings">
                <label class="solo-toggle-label">
                  <input v-model="form.allowReveal" type="checkbox" class="solo-checkbox" />
                  <span>{{ $t('simple_quiz.config.allow_reveal') }}</span>
                </label>
                <p class="field-help">{{ $t('simple_quiz.config.allow_reveal_hint') }}</p>

                <div class="field-group simple-quiz-audio-output">
                  <label for="template-sq-audio-output" class="field-label">{{ $t('quiz_config.settings.audio_output') }}</label>
                  <select id="template-sq-audio-output" v-model="form.audioOutput" class="field-input">
                    <option value="projector">{{ $t('quiz_config.settings.projector_only') }}</option>
                    <option value="admin">{{ $t('quiz_config.settings.admin_only') }}</option>
                    <option value="both">{{ $t('quiz_config.settings.both') }}</option>
                  </select>
                </div>

                <label class="solo-toggle-label">
                  <input v-model="form.autoPlayAudio" type="checkbox" class="solo-checkbox" />
                  <span>{{ $t('simple_quiz.config.auto_play_audio') }}</span>
                </label>
                <p class="field-help">{{ $t('simple_quiz.config.auto_play_audio_hint') }}</p>

                <label class="solo-toggle-label">
                  <input v-model="form.autoAdvance" type="checkbox" class="solo-checkbox" />
                  <span>{{ $t('simple_quiz.config.auto_advance') }}</span>
                </label>
                <p class="field-help">{{ $t('simple_quiz.config.auto_advance_hint') }}</p>

                <label class="solo-toggle-label">
                  <input v-model="form.aiJudgeEnabled" type="checkbox" class="solo-checkbox" />
                  <span>{{ $t('simple_quiz.config.ai_judge') }}</span>
                </label>
                <p class="field-help">{{ $t('simple_quiz.config.ai_judge_hint') }}</p>

                <div v-if="form.aiJudgeEnabled" class="ai-judge-models">
                  <label class="solo-toggle-label">
                    <input
                      type="checkbox"
                      class="solo-checkbox"
                      :checked="form.aiJudgeMode === 'decision'"
                      @change="selectTemplateAiJudgeMode('decision', $event)"
                    />
                    <span>{{ $t('simple_quiz.config.ai_judge_mode_decision') }}</span>
                  </label>
                  <p class="field-help ai-judge-model-help">{{ $t('simple_quiz.config.ai_judge_mode_decision_hint') }}</p>

                  <label class="solo-toggle-label">
                    <input
                      type="checkbox"
                      class="solo-checkbox"
                      :checked="form.aiJudgeMode === 'gemini'"
                      @change="selectTemplateAiJudgeMode('gemini', $event)"
                    />
                    <span>{{ $t('simple_quiz.config.ai_judge_mode_gemini') }}</span>
                  </label>
                  <p class="field-help ai-judge-model-help">{{ $t('simple_quiz.config.ai_judge_mode_gemini_hint') }}</p>
                </div>
              </section>
            </template>

            <FormEditor
              v-else-if="effectiveModuleType === 'form'"
              :timeline="form.timeline"
              :page-flow="true"
              @update:timeline="handleUpdateTimeline"
            />

            <WrongPicturesEditor
              v-else-if="effectiveModuleType === 'wrong_pictures'"
              v-model:rounds="form.questions"
              v-model:active-index="activeIndex"
              :errors-by-index="errorsByIndex"
              :page-flow="true"
              event-id=""
              module-id=""
            />
          </section>
        </template>
      </div>
    </div>
  </AdminLayout>
</template>

<script setup>
import { computed, nextTick, reactive, ref, watch } from 'vue'
import { onBeforeRouteUpdate, useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import AdminLayout from '../components/AdminLayout.vue'
import AppIcon from '../components/AppIcon.vue'
import QuizEditor from '../components/QuizEditor.vue'
import FormEditor from '../components/FormEditor.vue'
import WrongPicturesEditor from '../components/WrongPicturesEditor.vue'
import { API_BASE_URL, getAuthHeaders, newUUID, normalizeTemplates } from '../utils'
import {
  getLibraryTabConfig,
  resolveLibraryTab,
  resolveSafeReturnTo,
  sanitizeTemplateQuestions
} from '../utils/templateLibrary'
import {
  groupErrorsByIndex,
  validateQuizQuestions,
  validateWrongPicturesRounds
} from '../utils/quizValidation'
import { useToast } from '../composables/useToast'
import { useDialog } from '../composables/useDialog'
import { useUnsavedChanges } from '../composables/useUnsavedChanges'
import { session, isAdminOrAbove } from '../session'
import { launchQuickGame } from '../services/quickGames'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const { success, error } = useToast()
const { confirm: confirmDialog } = useDialog()

const isAdmin = computed(() => isAdminOrAbove(session.user))
const isGamesContext = computed(() => Boolean(route?.meta?.gamesContext || route?.path?.startsWith('/games')))

const templateId = computed(() => {
  const raw = route?.params?.templateId
  return raw ? String(raw) : ''
})
const isEditMode = computed(() => Boolean(templateId.value))

const canonicalTab = computed(() => resolveLibraryTab(route?.params?.tab))
const tabConfig = computed(() => getLibraryTabConfig(canonicalTab.value))
const unsupportedTab = computed(() => tabConfig.value.kind === 'media')
const tabLabel = computed(() => t(tabConfig.value.labelKey))

const safeReturnTo = computed(() => resolveSafeReturnTo(route?.query?.returnTo, router))
const libraryTabLocation = computed(() => {
  if (isGamesContext.value) {
    return {
      path: '/games',
      query: { scope: form.visibility === 'private' || !isAdmin.value ? 'mine' : 'catalog' }
    }
  }
  return {
    path: `/admin/library/${canonicalTab.value}`,
    query: safeReturnTo.value ? { returnTo: safeReturnTo.value } : {}
  }
})

const loading = ref(false)
const saving = ref(false)
const loadError = ref('')
const nameError = ref('')
const hasAttemptedValidation = ref(false)
const activeIndex = ref(-1)
const nameInputRef = ref(null)
const initialSnapshot = ref('')

const defaultSoloConfig = () => ({
  enabled: false,
  leaderboardEnabled: true,
  useQuestionTimers: true,
  showCorrectAnswer: true,
  shuffleQuestions: false
})

const normalizeSoloConfig = (raw) => ({
  ...(raw && typeof raw === 'object' ? raw : {}),
  enabled: Boolean(raw?.enabled),
  leaderboardEnabled: raw?.leaderboardEnabled !== false,
  useQuestionTimers: raw?.useQuestionTimers !== false,
  showCorrectAnswer: raw?.showCorrectAnswer !== false,
  shuffleQuestions: Boolean(raw?.shuffleQuestions)
})

const form = reactive({
  id: '',
  name: '',
  description: '',
  moduleType: tabConfig.value.moduleType,
  visibility: isAdmin.value ? 'public' : 'private',
  questions: [],
  timeline: [],
  allowReveal: false,
  audioOutput: 'projector',
  autoPlayAudio: false,
  autoAdvance: false,
  aiJudgeEnabled: false,
  aiJudgeMode: 'decision',
  soloConfig: defaultSoloConfig()
})

const selectTemplateAiJudgeMode = (mode, event) => {
  form.aiJudgeMode = mode === 'gemini' ? 'gemini' : 'decision'
  if (event?.target) event.target.checked = true
}

const effectiveModuleType = computed(() => form.moduleType || tabConfig.value.moduleType)
const isPlayableGameType = computed(() => (
  effectiveModuleType.value === 'quiz' || effectiveModuleType.value === 'wrong_pictures'
))

const pageTitle = computed(() => {
  if (isEditMode.value) return t('template_editor.edit_title')
  if (effectiveModuleType.value === 'simple_quiz') return t('template_editor.new_simple_quiz_title')
  if (effectiveModuleType.value === 'form') return t('template_editor.new_form_title')
  if (effectiveModuleType.value === 'wrong_pictures') return t('template_editor.new_wrong_pictures_title')
  return t('template_editor.new_quiz_title')
})

const breadcrumbs = computed(() => {
  const leaf = isEditMode.value
    ? (form.name.trim() || t('template_editor.untitled'))
    : t('template_editor.new_breadcrumb')
  if (isGamesContext.value) {
    return [
      { label: t('admin_shell.games'), to: '/games' },
      { label: leaf }
    ]
  }
  return [
    { label: t('admin_shell.library'), to: '/admin/library/quizzes' },
    { label: tabLabel.value, to: libraryTabLocation.value },
    { label: leaf }
  ]
})

const currentSnapshot = computed(() => JSON.stringify({
  name: form.name,
  description: form.description,
  moduleType: effectiveModuleType.value,
  visibility: form.visibility,
  questions: form.questions,
  timeline: form.timeline,
  allowReveal: effectiveModuleType.value === 'simple_quiz' ? form.allowReveal : undefined,
  audioOutput: effectiveModuleType.value === 'simple_quiz' ? form.audioOutput : undefined,
  autoPlayAudio: effectiveModuleType.value === 'simple_quiz' ? form.autoPlayAudio : undefined,
  autoAdvance: effectiveModuleType.value === 'simple_quiz' ? form.autoAdvance : undefined,
  aiJudgeEnabled: effectiveModuleType.value === 'simple_quiz' ? form.aiJudgeEnabled : undefined,
  aiJudgeMode: effectiveModuleType.value === 'simple_quiz' ? form.aiJudgeMode : undefined,
  soloConfig: (isAdmin.value && isPlayableGameType.value)
    ? form.soloConfig
    : null
}))

const isDirty = computed(() => (
  !loading.value &&
  !loadError.value &&
  !unsupportedTab.value &&
  initialSnapshot.value !== '' &&
  currentSnapshot.value !== initialSnapshot.value
))

const { confirmLeave } = useUnsavedChanges(isDirty)

onBeforeRouteUpdate(async () => confirmLeave())

const activeValidationErrors = computed(() => {
  if (!hasAttemptedValidation.value) return []
  const type = effectiveModuleType.value
  if (type === 'quiz' && form.questions.length > 0) {
    return validateQuizQuestions(form.questions, { mode: 'quiz' })
  }
  if (type === 'simple_quiz' && form.questions.length > 0) {
    return validateQuizQuestions(form.questions, { mode: 'simple_quiz' })
  }
  if (type === 'wrong_pictures' && form.questions.length > 0) {
    return validateWrongPicturesRounds(form.questions)
  }
  return []
})

const errorsByIndex = computed(() => groupErrorsByIndex(activeValidationErrors.value))

const validationBannerText = computed(() => {
  const count = activeValidationErrors.value.length
  if (!count) return ''
  return t('template_editor.validation_summary', { count }, count)
})

const resetBlankForm = () => {
  form.id = ''
  form.name = ''
  form.description = ''
  form.moduleType = tabConfig.value.moduleType
  form.visibility = isAdmin.value && !isGamesContext.value ? 'public' : 'private'
  form.questions = []
  form.timeline = []
  form.allowReveal = false
  form.audioOutput = 'projector'
  form.autoPlayAudio = false
  form.autoAdvance = false
  form.aiJudgeEnabled = false
  form.aiJudgeMode = 'decision'
  form.soloConfig = defaultSoloConfig()
  nameError.value = ''
  loadError.value = ''
  hasAttemptedValidation.value = false
  activeIndex.value = -1
  initialSnapshot.value = currentSnapshot.value
}

const loadTemplate = async () => {
  if (unsupportedTab.value) {
    loading.value = false
    loadError.value = ''
    return
  }

  if (!isEditMode.value) {
    loading.value = false
    resetBlankForm()
    return
  }

  loading.value = true
  loadError.value = ''
  nameError.value = ''
  hasAttemptedValidation.value = false
  activeIndex.value = -1

  try {
    const response = await fetch(`${API_BASE_URL}/templates`, {
      headers: getAuthHeaders()
    })
    if (!response.ok) {
      loadError.value = t('template_editor.load_failed')
      return
    }

    const list = normalizeTemplates(await response.json())
    const match = list.find(item => String(item.id) === templateId.value)
    if (!match) {
      loadError.value = t('template_editor.not_found')
      return
    }

    const inferredType = match.moduleType || (match.data?.questions ? 'quiz' : 'form')
    form.id = String(match.id)
    form.name = match.name || ''
    form.description = match.description || ''
    form.moduleType = inferredType
    form.visibility = match.visibility || (isAdmin.value ? 'public' : 'private')
    form.questions = (inferredType === 'quiz' || inferredType === 'simple_quiz' || inferredType === 'wrong_pictures')
      ? sanitizeTemplateQuestions(inferredType, match.data?.questions || [])
      : []
    form.timeline = inferredType === 'form'
      ? JSON.parse(JSON.stringify(match.data?.timeline || []))
      : []
    form.allowReveal = inferredType === 'simple_quiz' ? Boolean(match.data?.allowReveal) : false
    form.audioOutput = inferredType === 'simple_quiz' ? (match.data?.audioOutput || 'projector') : 'projector'
    form.autoPlayAudio = inferredType === 'simple_quiz' ? Boolean(match.data?.autoPlayAudio) : false
    form.autoAdvance = inferredType === 'simple_quiz' ? Boolean(match.data?.autoAdvance) : false
    form.aiJudgeEnabled = inferredType === 'simple_quiz' ? Boolean(match.data?.aiJudgeEnabled) : false
    form.aiJudgeMode = inferredType === 'simple_quiz' && match.data?.aiJudgeMode === 'gemini' ? 'gemini' : 'decision'
    form.soloConfig = (inferredType === 'quiz' || inferredType === 'wrong_pictures')
      ? normalizeSoloConfig(match.soloConfig)
      : defaultSoloConfig()
    initialSnapshot.value = currentSnapshot.value
  } catch (err) {
    console.error(err)
    loadError.value = t('template_editor.load_failed')
  } finally {
    loading.value = false
  }
}

watch(
  [() => route?.params?.tab, () => route?.params?.templateId],
  () => {
    loadTemplate()
  },
  { immediate: true }
)

const handleUpdateQuestion = (index, updatedQ) => {
  form.questions = form.questions.map((item, idx) => (idx === index ? updatedQ : item))
}

const handleRemoveQuestion = async (index) => {
  const confirmed = await confirmDialog({
    title: t('template_editor.remove_question_title'),
    message: t('template_editor.remove_question_confirm'),
    confirmLabel: t('admin.delete_btn'),
    cancelLabel: t('common.cancel'),
    destructive: true
  })
  if (!confirmed) return
  form.questions = form.questions.filter((_, idx) => idx !== index)
}

const handleAddQuestion = (type = 'classic') => {
  const isWrongPictures = effectiveModuleType.value === 'wrong_pictures'
  const isSimpleQuiz = effectiveModuleType.value === 'simple_quiz'
  const finalType = isWrongPictures ? 'wrong_pictures' : (isSimpleQuiz ? 'simple_text' : type)

  const newQuestion = {
    id: newUUID(),
    type: finalType,
    text: '',
    answers: (finalType === 'wrong_pictures' || finalType === 'correct_picture' || finalType === 'simple_text')
      ? []
      : ['', '', '', ''],
    correctIndex: 0,
    timeLimit: finalType === 'wrong_pictures' ? 45 : (finalType === 'simple_text' ? 0 : 20),
    explainTime: finalType === 'simple_text' ? 0 : 5
  }

  if (finalType === 'range') {
    newQuestion.rangeConfig = { minValue: 0, maxValue: 100, step: 1, unit: '', decimalPlaces: 0 }
    newQuestion.scoringConfig = { mode: 'symmetric', maxPoints: 100, tolerance: 10, partialPercent: 0 }
    newQuestion.correctValue = 0
  } else if (finalType === 'number') {
    newQuestion.correctNumber = 0
    newQuestion.scoringConfig = { mode: 'symmetric', maxPoints: 50, tolerance: 0, partialPercent: 0 }
  } else if (finalType === 'correct_picture') {
    newQuestion.imageOptions = [
      { id: newUUID(), imageId: '', label: '' },
      { id: newUUID(), imageId: '', label: '' }
    ]
    newQuestion.scoringConfig = { mode: 'symmetric', maxPoints: 50, tolerance: 0, partialPercent: 0 }
  } else if (finalType === 'wrong_pictures') {
    newQuestion.wrongPictureConfig = { targets: [], tolerancePercent: 5, maxPoints: 50, showTargetCount: false }
  } else if (finalType === 'true_false') {
    newQuestion.answers = [t('quiz.player.true'), t('quiz.player.false'), '', '']
    newQuestion.scoringConfig = { mode: 'symmetric', maxPoints: 50, tolerance: 0, partialPercent: 0 }
  } else if (finalType === 'simple_text') {
    newQuestion.scoringConfig = { mode: 'symmetric', maxPoints: 50, tolerance: 0, partialPercent: 0 }
    newQuestion.judgeNotes = ''
    newQuestion.correctAnswerText = ''
    newQuestion.audioClips = []
  } else {
    newQuestion.scoringConfig = { mode: 'symmetric', maxPoints: 50, tolerance: 0, partialPercent: 0 }
  }

  form.questions = [...form.questions, newQuestion]
  activeIndex.value = form.questions.length - 1
}

const handleMoveQuestion = (index, direction) => {
  const newIndex = index + direction
  if (newIndex < 0 || newIndex >= form.questions.length) return
  const next = [...form.questions]
  const temp = next[index]
  next[index] = next[newIndex]
  next[newIndex] = temp
  form.questions = next
  activeIndex.value = newIndex
}

const handleUpdateTimeline = (newTimeline) => {
  form.timeline = Array.isArray(newTimeline) ? newTimeline : []
}

const saveAndHostTemplate = () => saveTemplate({ launchAfterSave: true })

const saveTemplate = async ({ launchAfterSave = false } = {}) => {
  const trimmedName = form.name.trim()
  if (!trimmedName) {
    nameError.value = t('template_editor.errors.name_required')
    await nextTick()
    nameInputRef.value?.focus?.()
    return
  }

  const type = effectiveModuleType.value
  const isQuizOrWrongPictures = type === 'quiz' || type === 'wrong_pictures'
  const hasQuestionsType = isQuizOrWrongPictures || type === 'simple_quiz'

  if (isQuizOrWrongPictures && form.soloConfig.enabled && form.questions.length === 0) {
    error(t('template_editor.solo_requires_questions'))
    return
  }

  if (launchAfterSave && isQuizOrWrongPictures && form.questions.length === 0) {
    error(t('template_editor.host_requires_questions'))
    return
  }

  if (hasQuestionsType && form.questions.length === 0) {
    const confirmed = await confirmDialog({
      title: t('template_editor.save_empty_title'),
      message: t('library.actions.save_empty_confirm'),
      confirmLabel: t('library.actions.save_btn'),
      cancelLabel: t('common.cancel')
    })
    if (!confirmed) return
  } else if (type === 'form' && form.timeline.length === 0) {
    const confirmed = await confirmDialog({
      title: t('template_editor.save_empty_title'),
      message: t('template_editor.save_empty_form_confirm'),
      confirmLabel: t('library.actions.save_btn'),
      cancelLabel: t('common.cancel')
    })
    if (!confirmed) return
  }

  if (hasQuestionsType && form.questions.length > 0) {
    hasAttemptedValidation.value = true
    const errors = activeValidationErrors.value
    if (errors.length > 0) {
      const firstIndex = errors.find(err => err.index >= 0)?.index ?? 0
      activeIndex.value = firstIndex
      error(t('template_editor.validation_summary', { count: errors.length }, errors.length))
      return
    }
  }

  if (isQuizOrWrongPictures && form.soloConfig.enabled) {
    const supportedSoloTypes = new Set([
      '',
      'classic',
      'true_false',
      'multi_select',
      'number',
      'range',
      'correct_picture',
      'wrong_pictures'
    ])
    const unsupportedIdx = form.questions.findIndex((q) => !supportedSoloTypes.has(q?.type || ''))
    if (unsupportedIdx !== -1) {
      activeIndex.value = unsupportedIdx
      error(t('template_editor.solo_unsupported_question_type'))
      return
    }
  }

  saving.value = true
  try {
    const payload = {
      name: trimmedName,
      description: form.description,
      moduleType: type,
      visibility: isAdmin.value ? form.visibility : 'private',
      data: type === 'simple_quiz'
        ? {
            questions: form.questions,
            allowReveal: Boolean(form.allowReveal),
            audioOutput: form.audioOutput || 'projector',
            autoPlayAudio: Boolean(form.autoPlayAudio),
            autoAdvance: Boolean(form.autoAdvance),
            aiJudgeEnabled: Boolean(form.aiJudgeEnabled),
            aiJudgeMode: form.aiJudgeMode === 'gemini' ? 'gemini' : 'decision'
          }
        : isQuizOrWrongPictures
          ? { questions: form.questions }
          : { timeline: form.timeline },
      ...(isAdmin.value && isQuizOrWrongPictures ? { soloConfig: { ...form.soloConfig } } : {})
    }

    const url = isEditMode.value
      ? `${API_BASE_URL}/templates/${encodeURIComponent(templateId.value)}`
      : `${API_BASE_URL}/templates`
    const method = isEditMode.value ? 'PUT' : 'POST'

    const response = await fetch(url, {
      method,
      headers: { 'Content-Type': 'application/json', ...getAuthHeaders() },
      body: JSON.stringify(payload)
    })

    if (!response.ok) {
      error(t('template_editor.save_failed'))
      return
    }

    const result = await response.json()
    const saved = method === 'POST'
      ? response.status === 201 && Boolean(result?.id)
      : result?.message === 'Template updated'
    if (!saved) {
      error(t('template_editor.save_failed'))
      return
    }

    const savedId = method === 'POST' ? result.id : templateId.value
    form.name = trimmedName
    initialSnapshot.value = currentSnapshot.value
    success(t('template_editor.saved'))

    if (launchAfterSave && isQuizOrWrongPictures && savedId) {
      try {
        const launched = await launchQuickGame(savedId)
        await router.push(launched.hostUrl || `/games/live/${launched.eventId}/${launched.moduleId}/host`)
        return
      } catch (err) {
        error(err?.code === 'service_busy' || err?.status === 503
          ? t('common.service_busy')
          : t('games_hub.launch_error'))
      }
    }

    await router.push(safeReturnTo.value || libraryTabLocation.value)
  } catch (err) {
    console.error(err)
    error(t('template_editor.save_failed'))
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.template-editor-screen {
  min-height: calc(100vh - 60px);
  min-height: calc(100dvh - 60px);
  background-color: var(--admin-bg, #121212);
  color: var(--admin-text, #ffffff);
}

.editor-topbar-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}

.unsaved-pill {
  display: inline-flex;
  align-items: center;
  padding: 4px 10px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 600;
  background: var(--admin-warning-soft, rgba(255, 159, 10, 0.16));
  color: var(--admin-warning, #ff9f0a);
}

.cancel-link {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 38px;
  padding: 6px 15px;
  border-radius: 999px;
  border: 1.5px solid var(--admin-border-strong, var(--app-border-strong));
  background: var(--admin-surface, var(--app-card));
  color: var(--admin-text, var(--app-ink));
  font-size: 13px;
  font-weight: 700;
  text-decoration: none;
  transition: background-color 0.15s, border-color 0.15s;
}

.cancel-link:hover {
  background: var(--admin-surface-hover, var(--app-surface-hover));
  border-color: var(--admin-primary-border, var(--app-accent-border));
}

.save-and-host-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-height: 38px;
  padding: 8px 16px;
  border-radius: 999px;
  border: 1.5px solid var(--admin-border-strong, var(--app-border-strong));
  background: var(--admin-surface, var(--app-card));
  color: var(--admin-text, var(--app-ink));
  font-size: 13px;
  font-weight: 700;
  cursor: pointer;
  transition: background-color 0.15s, border-color 0.15s, color 0.15s;
}

.save-and-host-btn:hover:not(:disabled) {
  background: var(--admin-primary-soft, var(--app-accent-soft));
  border-color: var(--admin-primary-border, var(--app-accent-border));
  color: var(--admin-primary, var(--app-accent-deep));
}

.save-and-host-btn:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.save-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 38px;
  padding: 8px 20px;
  border-radius: 999px;
  border: 1px solid var(--admin-primary-solid, var(--app-accent));
  background: var(--admin-primary-solid, var(--app-accent));
  color: #ffffff;
  font-size: 13px;
  font-weight: 700;
  cursor: pointer;
  box-shadow: var(--admin-btn-shadow, var(--app-shadow-btn));
  transition: background-color 0.15s, transform 0.14s;
}

.save-btn:hover:not(:disabled) {
  background: var(--admin-primary-hover, var(--app-accent-hover));
  transform: translateY(-1px);
}

.save-btn:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.template-editor-main {
  max-width: 1120px;
  margin: 0 auto;
  padding: 18px clamp(16px, 3vw, 32px) 64px;
  display: flex;
  flex-direction: column;
  gap: 14px;
  box-sizing: border-box;
}

.template-editor-header {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.editor-eyebrow {
  margin: 0;
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  color: var(--admin-text-dim, #8e8e93);
}

.editor-title {
  margin: 0;
  font-size: clamp(1.25rem, 1.05rem + 1vw, 1.6rem);
  font-weight: 700;
  color: var(--admin-text, #ffffff);
}

.template-meta-card {
  background: var(--admin-surface, var(--app-card));
  border: 1px solid var(--admin-border, var(--app-border));
  border-radius: 10px;
  padding: 16px 20px;
  display: grid;
  gap: 12px 16px;
  box-shadow: var(--admin-shadow, var(--app-shadow-soft));
}

.template-meta-grid {
  grid-template-columns: minmax(0, 1fr) minmax(280px, 390px);
}

.template-meta-grid--single {
  grid-template-columns: minmax(0, 1fr);
}

.field-group--full {
  grid-column: 1 / -1;
}

.solo-mode-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.solo-mode-title {
  margin: 0 0 4px;
  font-size: 15px;
  font-weight: 700;
  color: var(--admin-text, #ffffff);
}

.solo-mode-desc {
  margin: 0;
  font-size: 13px;
  color: var(--admin-text-muted, #c5c5ca);
}

.solo-toggle-label,
.solo-option-item {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  min-height: 36px;
  font-size: 13.5px;
  font-weight: 600;
  color: var(--admin-text, #ffffff);
  cursor: pointer;
}

.solo-checkbox {
  width: 17px;
  height: 17px;
  accent-color: var(--admin-primary-solid, #0969da);
  cursor: pointer;
}

.solo-options-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(210px, 1fr));
  gap: 10px 16px;
  padding-top: 12px;
  border-top: 1px solid var(--admin-border, #333333);
}

.field-group {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-inline-size: 0;
}

.field-label {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 12.5px;
  font-weight: 700;
  color: var(--admin-text-muted, #c5c5ca);
}

.field-label--required::after {
  content: '*';
  color: var(--admin-danger, #ff453a);
}

.field-input {
  width: 100%;
  box-sizing: border-box;
  padding: 10px 13px;
  border-radius: 8px;
  border: 1.5px solid var(--admin-border-strong, #4b4b50);
  background: var(--admin-surface-subtle, #121212);
  color: var(--admin-text, #ffffff);
  font: inherit;
  font-size: 15px;
  font-weight: 600;
  line-height: 1.4;
}

.field-input::placeholder {
  font-weight: 400;
  color: var(--admin-text-muted, #9ca3af);
}

.field-input:focus,
.cancel-link:focus-visible,
.save-and-host-btn:focus-visible,
.save-btn:focus-visible,
.retry-btn:focus-visible,
.state-action-link:focus-visible {
  outline: 2px solid var(--admin-focus, #0a84ff);
  outline-offset: 1px;
}

.field-textarea {
  resize: vertical;
  min-height: 68px;
}

.has-field-error {
  border-color: var(--admin-danger, #ff453a) !important;
}

.field-error {
  margin: 2px 0 0;
  font-size: 13px;
  font-weight: 600;
  color: var(--admin-danger, #ff453a);
}

.validation-banner {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 16px;
  border-radius: 10px;
  border: 1px solid var(--admin-danger, #ff453a);
  background: var(--admin-danger-soft, rgba(255, 69, 58, 0.14));
  color: var(--admin-danger, #ff453a);
  font-size: 14px;
  font-weight: 600;
}

.template-body-editor {
  min-inline-size: 0;
}

.state-card {
  background: var(--admin-surface, #1e1e1e);
  border: 1px solid var(--admin-border, #333333);
  border-radius: 12px;
  padding: 32px 24px;
  text-align: center;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 14px;
}

.state-message {
  margin: 0;
  font-size: 15px;
  color: var(--admin-text-muted, #c5c5ca);
}

.state-error {
  color: var(--admin-danger, #ff453a);
  font-weight: 600;
}

.state-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.retry-btn,
.state-action-link {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 40px;
  padding: 8px 16px;
  border-radius: 8px;
  border: 1px solid var(--admin-border-strong, #4b4b50);
  background: var(--admin-surface-subtle, #252528);
  color: var(--admin-text, #ffffff);
  font-size: 14px;
  font-weight: 600;
  text-decoration: none;
  cursor: pointer;
}

@media (max-width: 768px) {
  .template-editor-main {
    padding: 16px max(14px, env(safe-area-inset-right, 0px)) 96px max(14px, env(safe-area-inset-left, 0px));
  }

  .template-meta-grid {
    grid-template-columns: minmax(0, 1fr);
  }

  .editor-topbar-actions {
    width: 100%;
    justify-content: flex-end;
    flex-wrap: wrap;
    gap: 8px;
  }

  .unsaved-pill {
    order: -1;
    margin-right: auto;
  }

  .cancel-link {
    min-width: 44px;
    padding: 0;
    justify-content: center;
  }

  .cancel-link-text {
    display: none;
  }

  .save-and-host-btn {
    padding: 0 12px;
  }

  .save-btn {
    margin-left: auto;
  }

  .cancel-link,
  .save-and-host-btn,
  .save-btn,
  .retry-btn,
  .state-action-link,
  .solo-toggle-label,
  .solo-option-item {
    min-height: 44px;
  }

  .field-input:not(.field-textarea) {
    min-height: 44px;
  }

  .field-input {
    font-size: 16px;
  }
}

.simple-quiz-settings {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.simple-quiz-audio-output {
  max-width: 320px;
}

.field-help {
  margin: 0;
  font-size: 0.875rem;
  color: var(--admin-text-muted, #475467);
}

.ai-judge-models {
  margin: 2px 0 6px 24px;
  padding: 10px 14px;
  border-left: 2px solid var(--admin-border-strong, #cbd5e1);
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.ai-judge-model-help {
  margin-left: 24px;
}

@media (pointer: coarse) {
  .cancel-link,
  .save-and-host-btn,
  .save-btn,
  .retry-btn,
  .state-action-link,
  .solo-toggle-label,
  .solo-option-item,
  .field-input:not(.field-textarea) {
    min-block-size: 44px;
  }
}
</style>
