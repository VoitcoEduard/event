import { newUUID } from './index.js'
import i18n from '../i18n.js'

const trueFalseAnswers = () => [
  i18n.global.t('quiz.player.true'),
  i18n.global.t('quiz.player.false'),
  '',
  ''
]

export const IMPORTABLE_TEMPLATE_TYPES = new Set(['quiz', 'simple_quiz', 'wrong_pictures', 'form'])

export function resolveTemplateModuleType(tpl) {
  if (!tpl || typeof tpl !== 'object') return ''
  if (tpl.moduleType) return tpl.moduleType
  if (Array.isArray(tpl.data?.questions)) return 'quiz'
  if (Array.isArray(tpl.data?.timeline)) return 'form'
  return ''
}

export function isImportableTemplate(tpl) {
  return IMPORTABLE_TEMPLATE_TYPES.has(resolveTemplateModuleType(tpl))
}

export function getTemplateTypeIcon(moduleType) {
  if (moduleType === 'simple_quiz') return 'message'
  if (moduleType === 'wrong_pictures') return 'image'
  if (moduleType === 'form') return 'form'
  return 'quiz'
}

export function getTemplateItemCount(tpl) {
  const type = resolveTemplateModuleType(tpl)
  if (type === 'form') {
    return Array.isArray(tpl?.data?.timeline) ? tpl.data.timeline.length : 0
  }
  return Array.isArray(tpl?.data?.questions) ? tpl.data.questions.length : 0
}

export function formatTemplateCountLabel(tpl, t) {
  const type = resolveTemplateModuleType(tpl)
  const count = getTemplateItemCount(tpl)
  if (type === 'form') {
    return t('add_module.items_count_steps', { count }, count)
  }
  if (type === 'wrong_pictures') {
    return t('add_module.items_count_rounds', { count }, count)
  }
  return t('add_module.items_count_questions', { count }, count)
}

export function normalizeWrongPictureRound(rawRound = {}) {
  const cfg = rawRound?.wrongPictureConfig || {}
  const maxPoints = cfg.maxPoints !== undefined
    ? cfg.maxPoints
    : (rawRound?.scoringConfig?.maxPoints !== undefined ? rawRound.scoringConfig.maxPoints : 50)

  const rawTimeLimit = rawRound?.timeLimit
  const parsedTimeLimit = rawTimeLimit === '' || rawTimeLimit === null || rawTimeLimit === undefined
    ? 60
    : Number(rawTimeLimit)

  return {
    ...rawRound,
    id: rawRound?.id || newUUID(),
    type: 'wrong_pictures',
    text: rawRound?.text || '',
    timeLimit: Number.isInteger(parsedTimeLimit) && parsedTimeLimit >= 0 ? parsedTimeLimit : 60,
    explainTime: rawRound?.explainTime !== undefined ? rawRound.explainTime : 5,
    imageId: rawRound?.imageId || null,
    imageAlt: rawRound?.imageAlt || '',
    wrongPictureConfig: {
      targets: Array.isArray(cfg.targets) ? cfg.targets.map(target => ({ ...target })) : [],
      maxPoints,
      tolerancePercent: cfg.tolerancePercent !== undefined ? cfg.tolerancePercent : 5,
      showTargetCount: Boolean(cfg.showTargetCount)
    }
  }
}

export function sanitizeTemplateQuestions(moduleType, rawQuestions = []) {
  const list = Array.isArray(rawQuestions) ? JSON.parse(JSON.stringify(rawQuestions)) : []

  if (moduleType === 'wrong_pictures') {
    return list.map(item => normalizeWrongPictureRound(item))
  }

  if (moduleType === 'simple_quiz') {
    return list.map((q) => {
      const { points: legacyPoints, ...rest } = q && typeof q === 'object' ? q : {}
      const rawTimeLimit = rest.timeLimit
      const parsedTimeLimit = rawTimeLimit === '' || rawTimeLimit === null || rawTimeLimit === undefined
        ? 0
        : Number(rawTimeLimit)
      const audioClips = Array.isArray(rest.audioClips)
        ? rest.audioClips
          .filter(clip => clip && typeof clip === 'object' && String(clip.mediaId || '').trim())
          .map(clip => ({
            id: clip.id || newUUID(),
            mediaId: String(clip.mediaId).trim(),
            label: typeof clip.label === 'string' ? clip.label : ''
          }))
        : []
      const rawPoints = rest.scoringConfig?.maxPoints !== undefined
        ? rest.scoringConfig.maxPoints
        : (legacyPoints !== undefined ? legacyPoints : 50)
      const points = Number(rawPoints)
      return {
        ...rest,
        id: rest.id || newUUID(),
        type: 'simple_text',
        text: rest.text || '',
        answers: [],
        timeLimit: Number.isInteger(parsedTimeLimit) && parsedTimeLimit >= 0 ? parsedTimeLimit : 0,
        judgeNotes: typeof rest.judgeNotes === 'string' ? rest.judgeNotes : '',
        correctAnswerText: typeof rest.correctAnswerText === 'string' ? rest.correctAnswerText : '',
        audioClips,
        scoringConfig: {
          mode: 'symmetric',
          maxPoints: Number.isFinite(points) ? points : 50,
          tolerance: 0,
          partialPercent: 0
        }
      }
    })
  }

  return list.map((q) => {
    const item = {
      ...q,
      id: q?.id || newUUID(),
      type: q?.type || 'classic'
    }

    if (item.type === 'wrong_pictures') {
      return normalizeWrongPictureRound(item)
    }

    if (item.type === 'range') {
      if (!item.rangeConfig) {
        item.rangeConfig = { minValue: 0, maxValue: 100, step: 1, unit: '', decimalPlaces: 0 }
      }
      if (!item.scoringConfig) {
        item.scoringConfig = { mode: 'symmetric', maxPoints: item.points ?? 100, tolerance: 10, partialPercent: 0 }
      }
    } else if (!item.scoringConfig && item.points !== undefined) {
      item.scoringConfig = { mode: 'symmetric', maxPoints: item.points, tolerance: 0, partialPercent: 0 }
    }

    if (item.type === 'true_false') {
      if (!Array.isArray(item.answers) || item.answers.length < 2 || !String(item.answers[0] || '').trim() || !String(item.answers[1] || '').trim()) {
        item.answers = trueFalseAnswers()
      }
      if (item.correctIndex > 1) item.correctIndex = 0
    }

    if (item.type === 'correct_picture' && !Array.isArray(item.imageOptions)) {
      item.imageOptions = [
        { id: newUUID(), imageId: '', label: '' },
        { id: newUUID(), imageId: '', label: '' }
      ]
    }

    return item
  })
}
