<template>
  <div class="judge-screen">
    <div class="judge-utility-strip">
      <AdminThemeToggle variant="inline" />
    </div>
    <div class="judge-header">
      <h1>{{ $t('simple_quiz.judge.title') }}</h1>
      <div class="judge-filters">
        <select v-model="questionFilter" class="judge-select">
          <option :value="-1">{{ $t('simple_quiz.judge.question_all', { total }) }}</option>
          <option v-for="i in total" :key="i" :value="i - 1">Q{{ i }}</option>
        </select>
        <select v-model="pendingFilter" class="judge-select">
          <option value="pending">{{ $t('simple_quiz.judge.pending') }}</option>
          <option value="all">{{ $t('simple_quiz.judge.all') }}</option>
        </select>
        <button type="button" class="judge-btn" @click="undo" :disabled="gradingBusy">{{ $t('simple_quiz.judge.undo') }}</button>
      </div>
    </div>

    <p v-if="error" class="judge-error" role="alert">{{ error }}</p>
    <p v-if="!token" class="judge-error" role="alert">{{ $t('simple_quiz.judge.missing_token') }}</p>

    <div class="judge-progress">
      <div v-for="p in progress" :key="p.questionIndex" class="prog-card" :class="{ active: p.questionIndex === currentIdx }">
        <strong>Q{{ p.questionIndex + 1 }}</strong>
        <span>{{ p.received }} {{ $t('simple_quiz.judge.received') }} · {{ p.graded }} {{ $t('simple_quiz.judge.graded') }} · {{ p.ungraded }} {{ $t('simple_quiz.judge.ungraded') }} · {{ p.reviewLater }} {{ $t('simple_quiz.judge.review') }}</span>
        <button type="button" class="link-btn" @click="questionFilter = p.questionIndex">{{ $t('common.open') }}</button>
      </div>
    </div>

    <div v-if="queue.length === 0" class="judge-empty">{{ $t('simple_quiz.judge.empty') }}</div>

    <div v-else class="judge-card">
      <div class="judge-qmeta">
        <span class="q-badge">Q{{ current.questionIndex + 1 }}</span>
        <span class="q-text">{{ questionText(current.questionIndex) }}</span>
      </div>
      <div v-if="questionImage(current.questionIndex)" class="judge-img-wrap">
        <img :src="questionImage(current.questionIndex)" alt="" class="judge-img" />
      </div>
      <div class="judge-notes" v-if="questionNotes(current.questionIndex)">
        <strong>{{ $t('simple_quiz.judge.notes') }}:</strong> {{ questionNotes(current.questionIndex) }}
      </div>
      <div class="judge-notes" v-if="questionCorrectAnswer(current.questionIndex)">
        <strong>{{ $t('simple_quiz.player.revealed_answer') }}:</strong> {{ questionCorrectAnswer(current.questionIndex) }}
      </div>
      <div class="judge-points">{{ $t('simple_quiz.judge.points_short', { points: questionPoints(current.questionIndex) }) }}</div>
      <p class="judge-answer">{{ current.text }}</p>
      <div class="judge-actions">
        <button type="button" class="grade-right" @click="grade('right')" :disabled="gradingBusy">{{ $t('simple_quiz.judge.right') }}</button>
        <button type="button" class="grade-wrong" @click="grade('wrong')" :disabled="gradingBusy">{{ $t('simple_quiz.judge.wrong') }}</button>
        <button type="button" class="grade-later" @click="grade('review_later')" :disabled="gradingBusy">{{ $t('simple_quiz.judge.review_later') }}</button>
      </div>
      <div class="judge-nav">
        <button type="button" @click="step(-1)" :aria-label="$t('common.previous')"><AppIcon name="arrowLeft" :size="18" aria-hidden="true" /></button>
        <span>{{ queueIndex + 1 }} / {{ queue.length }}</span>
        <button type="button" @click="step(1)" :aria-label="$t('common.next')"><AppIcon name="arrowRight" :size="18" aria-hidden="true" /></button>
      </div>
      <p class="judge-hint">{{ $t('simple_quiz.judge.next_pending') }}</p>
    </div>

    <p class="publish-hint">{{ $t('simple_quiz.judge.publish_hint') }} <AppIcon v-if="gradingComplete" name="check" :size="16" aria-hidden="true" /></p>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { simpleQuizApi } from '../services/simpleQuiz'
import { getImageUrl } from '../services/media'
import { quizWS } from '../services/websocket'
import { newUUID } from '../utils'
import AppIcon from '../components/AppIcon.vue'
import AdminThemeToggle from '../components/AdminThemeToggle.vue'

const route = useRoute()
const eventId = route.params.eventId
const moduleId = route.params.moduleId
const token = ref(route.query.token || '')

const queue = ref([])
const progress = ref([])
const gradingComplete = ref(false)
const questions = ref([])
const total = ref(0)
const questionFilter = ref(-1)
const pendingFilter = ref('pending')
const queueIndex = ref(0)
const error = ref('')
const gradingBusy = ref(false)
let judgeKey = ''

const current = computed(() => queue.value[queueIndex.value] || null)
const currentIdx = computed(() => current.value?.questionIndex ?? questionFilter.value)

const questionText = (qi) => questions.value[qi]?.text || ''
const questionNotes = (qi) => questions.value[qi]?.judgeNotes || ''
const questionCorrectAnswer = (qi) => questions.value[qi]?.correctAnswerText || ''
const questionPoints = (qi) => questions.value[qi]?.points || 0
const questionImage = (qi) => {
  const id = questions.value[qi]?.imageId
  return id ? getImageUrl(id) : ''
}

let queueReqSeq = 0

const loadState = async () => {
  try {
    const s = await simpleQuizApi.state(eventId, moduleId, { view: 'projector' })
    total.value = s.total || 0
    questions.value = s.questions || []
  } catch (e) {
    error.value = e.message
  }
}

const loadQueue = async ({ preserveAnswerId = true } = {}) => {
  if (!token.value) return
  const reqSeq = ++queueReqSeq
  const activeAnswerId = preserveAnswerId ? current.value?.answerId || '' : ''
  try {
    error.value = ''
    const allAnswers = []
    let cursor = ''
    let latestRes = null
    for (let page = 0; page < 20; page++) {
      const res = await simpleQuizApi.queue(eventId, moduleId, token.value, {
        questionIndex: questionFilter.value,
        filter: pendingFilter.value,
        limit: 100,
        cursor
      })
      if (stopped || reqSeq !== queueReqSeq) return
      latestRes = res
      const batch = res.answers || []
      allAnswers.push(...batch)
      if (!res.nextCursor || batch.length === 0) break
      cursor = res.nextCursor
    }
    if (!latestRes || stopped || reqSeq !== queueReqSeq) return
    queue.value = allAnswers
    progress.value = latestRes.progress || []
    gradingComplete.value = !!latestRes.gradingComplete
    if (Array.isArray(latestRes.questions) && latestRes.questions.length) {
      questions.value = latestRes.questions
      total.value = latestRes.total || latestRes.questions.length
    }
    if (activeAnswerId) {
      const keptIdx = allAnswers.findIndex((item) => item.answerId === activeAnswerId)
      if (keptIdx >= 0) {
        queueIndex.value = keptIdx
        return
      }
    }
    if (queueIndex.value >= allAnswers.length) {
      queueIndex.value = Math.max(0, allAnswers.length - 1)
    }
  } catch (e) {
    if (!stopped && reqSeq === queueReqSeq) error.value = e.message
  }
}

const grade = async (verdict) => {
  if (!current.value || gradingBusy.value) return
  gradingBusy.value = true
  const answerId = current.value.answerId
  try {
    if (!judgeKey) judgeKey = newUUID()
    await simpleQuizApi.grade(eventId, moduleId, { answerId, verdict, judgeToken: token.value, judgeKey })
    await loadQueue({ preserveAnswerId: false })
  } catch (e) {
    error.value = e.message
  } finally {
    gradingBusy.value = false
  }
}

const undo = async () => {
  if (gradingBusy.value) return
  gradingBusy.value = true
  try {
    if (!judgeKey) judgeKey = newUUID()
    await simpleQuizApi.undo(eventId, moduleId, { judgeToken: token.value, judgeKey })
    await loadQueue({ preserveAnswerId: false })
  } catch (e) {
    if (e.status === 409) await loadQueue({ preserveAnswerId: true })
    error.value = e.message
  } finally {
    gradingBusy.value = false
  }
}

const step = (d) => {
  if (!queue.value.length) return
  queueIndex.value = (queueIndex.value + d + queue.value.length) % queue.value.length
}

watch([questionFilter, pendingFilter], () => {
  queueIndex.value = 0
  loadQueue({ preserveAnswerId: false })
})

let poll = null
let stopped = false
onMounted(async () => {
  if (token.value) {
    await loadQueue({ preserveAnswerId: false })
  } else {
    await loadState()
  }
  if (stopped) return
  quizWS.on('simple:state', () => {
    if (token.value) {
      loadQueue({ preserveAnswerId: true })
    } else {
      loadState()
    }
  })
  if (token.value) quizWS.connect(moduleId, '', false, false, eventId, { type: 'simple:judge_join', payload: { moduleId, judgeToken: token.value } })
  poll = setInterval(() => loadQueue({ preserveAnswerId: true }), 5000)
})
onUnmounted(() => {
  stopped = true
  if (poll) clearInterval(poll)
  quizWS.disconnect()
  quizWS.clearHandlers()
})
</script>

<style scoped>
.judge-screen {
  container: judge-screen / inline-size;
  background: var(--admin-bg, var(--app-bg, #f3f6fb));
  color: var(--admin-text, var(--app-ink, #14213d));
  min-height: 100vh;
  min-height: 100dvh;
  box-sizing: border-box;
  font-family: var(--app-font, ui-sans-serif, system-ui, sans-serif);
  padding: max(16px, env(safe-area-inset-top, 0px)) max(16px, env(safe-area-inset-right, 0px)) calc(84px + env(safe-area-inset-bottom, 0px)) max(16px, env(safe-area-inset-left, 0px));
  max-width: 760px;
  margin: 0 auto;
}
.judge-utility-strip {
  display: flex;
  justify-content: flex-end;
  align-items: center;
  gap: 8px;
  margin-bottom: 12px;
}
.judge-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
  padding: 12px 16px;
  border: 1px solid var(--admin-border, var(--app-border));
  border-radius: var(--admin-radius-md, 10px);
  background: var(--admin-surface, var(--app-card));
}
.judge-filters { display: flex; gap: 8px; align-items: center; }
.judge-select { background: var(--admin-surface-subtle, var(--app-surface)); color: var(--admin-text, var(--app-ink)); border: 1px solid var(--admin-border-strong, var(--app-border-strong)); border-radius: var(--admin-radius-sm, 8px); padding: 8px 10px; font-weight: 600; }
.judge-btn { background: var(--admin-surface, var(--app-card)); color: var(--admin-text, var(--app-ink)); border: 1px solid var(--admin-border-strong, var(--app-border-strong)); border-radius: 999px; padding: 8px 14px; font-weight: 700; cursor: pointer; }
.judge-error { margin: 12px 0 0; color: var(--admin-danger, var(--app-rose-ink)); background: var(--admin-danger-soft, var(--app-rose-bg)); border: 1px solid color-mix(in srgb, var(--admin-danger, #b91c1c) 30%, transparent); padding: 10px 14px; border-radius: var(--admin-radius-sm, 8px); font-weight: 600; }
.judge-progress { display: flex; flex-direction: column; gap: 8px; margin: 16px 0; }
.prog-card { background: var(--admin-surface, var(--app-card)); border: 1px solid var(--admin-border, var(--app-border)); border-radius: var(--admin-radius-md, 10px); padding: 10px 14px; display: flex; gap: 10px; align-items: center; font-size: 13px; box-shadow: var(--admin-shadow, var(--app-shadow-soft)); }
.prog-card.active { border-color: var(--admin-primary-solid, var(--app-accent)); background: var(--admin-primary-soft, var(--app-accent-soft)); }
.link-btn { margin-left: auto; background: var(--admin-primary-soft, var(--app-accent-soft)); border: 1px solid var(--admin-primary-border, var(--app-accent-border)); color: var(--admin-primary, var(--app-accent-deep)); border-radius: 999px; padding: 6px 14px; min-height: 36px; font-weight: 700; cursor: pointer; }
.judge-empty { color: var(--admin-text-muted, var(--app-muted)); text-align: center; padding: 36px 20px; background: var(--admin-surface, var(--app-card)); border: 1px dashed var(--admin-border-strong, var(--app-border-strong)); border-radius: var(--admin-radius-lg, 12px); }
.judge-card { background: var(--admin-surface, var(--app-card)); border: 1.5px solid var(--admin-primary-border, var(--app-accent-border)); border-radius: var(--admin-radius-lg, 12px); padding: 18px; box-shadow: var(--admin-shadow, var(--app-shadow-soft)); }
.judge-qmeta { display: flex; gap: 10px; align-items: center; margin-bottom: 10px; }
.q-badge { background: var(--admin-primary-solid, var(--app-accent-solid, #2563eb)); color: #fff; border-radius: 999px; padding: 4px 11px; font-size: 12px; font-weight: 800; flex-shrink: 0; }
.q-text { font-weight: 800; color: var(--admin-text, var(--app-ink)); }
.judge-img-wrap { text-align: center; margin: 10px 0; }
.judge-img { max-width: 100%; max-height: 220px; border-radius: var(--admin-radius-sm, 8px); border: 1px solid var(--admin-border, var(--app-border)); }
.judge-notes { background: var(--admin-surface-subtle, var(--app-surface)); border: 1px solid var(--admin-border, var(--app-border)); border-radius: var(--admin-radius-sm, 8px); padding: 10px 12px; font-size: 13px; margin: 8px 0; color: var(--admin-text, var(--app-ink)); }
.judge-points { font-size: 12px; font-weight: 700; color: var(--admin-text-dim, var(--app-dim)); margin: 6px 0; }
.judge-answer { font-size: 16px; font-weight: 600; line-height: 1.5; background: var(--admin-surface-subtle, var(--app-surface)); border: 1px solid var(--admin-border, var(--app-border)); border-left: 3px solid var(--admin-primary-solid, var(--app-accent)); border-radius: var(--admin-radius-sm, 8px); padding: 14px; white-space: pre-wrap; word-break: break-word; color: var(--admin-text, var(--app-ink)); margin: 10px 0; }
.judge-actions { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 8px; margin-top: 14px; }
.grade-right,
.grade-wrong,
.grade-later {
  border-radius: var(--admin-radius-sm, 8px);
  padding: 12px 10px;
  font-weight: 800;
  cursor: pointer;
  transition: transform 0.12s, filter 0.15s;
}
.grade-right {
  background: var(--app-mint-bg, var(--admin-success-soft, #dcfce7));
  border: 1.5px solid color-mix(in srgb, var(--app-mint-ink, #15803d) 45%, transparent);
  color: var(--app-mint-ink, var(--admin-success, #15803d));
}
.grade-wrong {
  background: var(--app-rose-bg, var(--admin-danger-soft, #fee2e2));
  border: 1.5px solid color-mix(in srgb, var(--app-rose-ink, #b91c1c) 45%, transparent);
  color: var(--app-rose-ink, var(--admin-danger, #b91c1c));
}
.grade-later {
  background: var(--app-amber-bg, var(--admin-warning-soft, #fef3c7));
  border: 1.5px solid color-mix(in srgb, var(--app-amber-ink, #92400e) 45%, transparent);
  color: var(--app-amber-ink, var(--admin-warning, #92400e));
}
.judge-actions button:hover:not(:disabled) { filter: brightness(0.96); }
.judge-actions button:active:not(:disabled) { transform: scale(0.98); }
.judge-nav { display: flex; justify-content: space-between; align-items: center; margin-top: 14px; }
.judge-nav button { background: var(--admin-surface, var(--app-card)); color: var(--admin-text, var(--app-ink)); border: 1px solid var(--admin-border-strong, var(--app-border-strong)); border-radius: var(--admin-radius-sm, 8px); padding: 8px 14px; cursor: pointer; }
.judge-hint { color: var(--admin-text-dim, var(--app-dim)); font-size: 12px; margin-top: 8px; }
.publish-hint { color: var(--admin-text-muted, var(--app-muted)); font-size: 13px; margin-top: 16px; display: flex; align-items: center; gap: 6px; }

:global(html[data-admin-appearance="true"] .judge-screen .prog-card) {
  background: var(--admin-surface) !important;
  border: 1px solid var(--admin-border) !important;
  color: var(--admin-text) !important;
  box-shadow: var(--admin-shadow) !important;
}

:global(html[data-admin-appearance="true"] .judge-screen .prog-card.active) {
  border-color: var(--admin-primary-solid) !important;
  background: var(--admin-primary-soft) !important;
}

:global(html[data-admin-appearance="true"] .judge-screen .judge-notes),
:global(html[data-admin-appearance="true"] .judge-screen .judge-answer) {
  background: var(--admin-surface-subtle) !important;
  border-color: var(--admin-border) !important;
  color: var(--admin-text) !important;
}

:global(html[data-admin-appearance="true"] .judge-screen .judge-answer) {
  border-left: 3px solid var(--admin-primary-solid) !important;
}

:global(html[data-admin-appearance="true"] .judge-screen .judge-actions button.grade-right),
:global(html[data-admin-appearance="true"] .judge-screen .judge-actions button.grade-right:hover:not(:disabled)) {
  background: var(--admin-success-soft) !important;
  border-color: color-mix(in srgb, var(--admin-success) 48%, transparent) !important;
  color: var(--admin-success) !important;
}

:global(html[data-admin-appearance="true"] .judge-screen .judge-actions button.grade-wrong),
:global(html[data-admin-appearance="true"] .judge-screen .judge-actions button.grade-wrong:hover:not(:disabled)) {
  background: var(--admin-danger-soft) !important;
  border-color: color-mix(in srgb, var(--admin-danger) 48%, transparent) !important;
  color: var(--admin-danger) !important;
}

:global(html[data-admin-appearance="true"] .judge-screen .judge-actions button.grade-later),
:global(html[data-admin-appearance="true"] .judge-screen .judge-actions button.grade-later:hover:not(:disabled)) {
  background: var(--admin-warning-soft) !important;
  border-color: color-mix(in srgb, var(--admin-warning) 48%, transparent) !important;
  color: var(--admin-warning) !important;
}

:global(html[data-admin-appearance="true"] .judge-screen .judge-actions button:hover:not(:disabled)) {
  filter: brightness(0.95);
}

:global(html[data-admin-appearance="true"] .judge-screen .judge-points),
:global(html[data-admin-appearance="true"] .judge-screen .judge-hint),
:global(html[data-admin-appearance="true"] .judge-screen .publish-hint),
:global(html[data-admin-appearance="true"] .judge-screen .judge-empty),
:global(html[data-admin-appearance="true"] .judge-screen .prog-card span) {
  color: var(--admin-text-muted) !important;
}

:global(html[data-admin-appearance="true"] .judge-screen .link-btn) {
  background: var(--admin-primary-soft) !important;
  border-color: color-mix(in srgb, var(--admin-primary) 35%, var(--admin-border)) !important;
  color: var(--admin-primary) !important;
}

:global(html[data-admin-appearance="true"] .judge-screen .judge-nav button) {
  background: var(--admin-surface) !important;
  border-color: var(--admin-border-strong) !important;
  color: var(--admin-text) !important;
}

:global(html[data-admin-appearance="true"] .judge-screen .judge-error) {
  background: var(--admin-danger-soft) !important;
  color: var(--admin-danger) !important;
}

:global(html[data-admin-appearance="true"] .judge-screen .q-badge) {
  background: var(--admin-primary-solid) !important;
  color: #fff !important;
}

@container judge-screen (inline-size <= 540px) {
  .judge-header {
    flex-direction: column;
    align-items: stretch;
    gap: 10px;
  }

  .judge-filters {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 8px;
  }

  .judge-select {
    width: 100%;
    min-block-size: 44px;
    font-size: 16px;
    box-sizing: border-box;
  }

  .judge-btn {
    grid-column: 1 / -1;
    min-block-size: 44px;
    font-size: 16px;
  }

  .prog-card {
    flex-wrap: wrap;
    gap: 8px;
  }

  .prog-card span {
    order: 3;
    flex: 1 0 100%;
  }

  .judge-actions {
    grid-template-columns: 1fr;
    gap: 8px;
  }

  .grade-right,
  .grade-wrong,
  .grade-later {
    min-block-size: 48px;
    white-space: normal;
    line-height: 1.2;
  }

  .judge-nav button {
    min-block-size: 44px;
    min-inline-size: 44px;
  }
}

@media (max-width: 768px), (pointer: coarse) {
  .judge-select,
  .judge-btn,
  .link-btn,
  .judge-actions button,
  .judge-nav button,
  .judge-utility-strip :deep(.admin-theme-option) {
    min-block-size: 44px;
  }

  .judge-nav button {
    min-inline-size: 44px;
  }
}
</style>
