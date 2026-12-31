export const DEFAULT_RESPONDER_ROLE_ID = 'team_responder'

export function teamAwardTracker() {
  const seen = new Set()
  let initialized = false
  return awards => {
    const newAwards = initialized ? awards.filter(award => !seen.has(award.id)) : []
    for (const award of awards) seen.add(award.id)
    initialized = true
    return newAwards
  }
}
export function activityTotals(activity) {
  const teams = new Map(), people = new Map()
  for (const award of activity?.awards || []) {
    teams.set(award.teamId, (teams.get(award.teamId) || 0) + award.points)
    for (const id of award.recipients || []) people.set(id, (people.get(id) || 0) + award.points)
  }
  return { teams, people }
}
export const defaultTeamsConfig = () => ({ sourceModuleId: '', method: 'random', teamCount: 0, targetSize: 0, capacity: 0, presets: [1, 5, 10], roles: [] })

function sanitizePresentationQuestion(raw, index = 0) {
  if (!raw || typeof raw !== 'object') return null
  const type = String(raw.type || 'classic')
  const question = {
    id: String(raw.id || `slide-${index + 1}`),
    type,
    text: String(raw.text || '')
  }

  if (raw.imageId) {
    question.imageId = String(raw.imageId)
    if (raw.imageAlt) question.imageAlt = String(raw.imageAlt)
  }

  if (type === 'true_false') {
    const rawAnswers = Array.isArray(raw.answers) ? raw.answers : []
    question.answers = [String(rawAnswers[0] || ''), String(rawAnswers[1] || '')]
    question.correctIndex = Number(raw.correctIndex) === 1 ? 1 : 0
  } else if (type === 'multi_select') {
    question.answers = Array.isArray(raw.answers) ? raw.answers.map(a => String(a ?? '')) : []
    question.correctIndices = Array.isArray(raw.correctIndices)
      ? raw.correctIndices
          .map(Number)
          .filter(n => Number.isInteger(n) && n >= 0 && n < question.answers.length)
      : []
  } else if (type === 'correct_picture') {
    question.imageOptions = Array.isArray(raw.imageOptions)
      ? raw.imageOptions.map((opt, optIdx) => ({
          id: String(opt?.id || `opt-${optIdx + 1}`),
          imageId: String(opt?.imageId || ''),
          label: String(opt?.label || '')
        }))
      : []
    const parsedIdx = Number(raw.correctIndex)
    question.correctIndex = Number.isInteger(parsedIdx) && parsedIdx >= 0 && parsedIdx < question.imageOptions.length
      ? parsedIdx
      : 0
  } else if (type === 'number') {
    const parsedNum = Number(raw.correctNumber)
    question.correctNumber = Number.isFinite(parsedNum) ? Math.trunc(parsedNum) : 0
  } else if (type === 'range') {
    const cfg = raw.rangeConfig || {}
    question.correctValue = Number.isFinite(Number(raw.correctValue)) ? Number(raw.correctValue) : 0
    question.rangeConfig = {
      minValue: Number.isFinite(Number(cfg.minValue)) ? Number(cfg.minValue) : 0,
      maxValue: Number.isFinite(Number(cfg.maxValue)) ? Number(cfg.maxValue) : 100,
      step: Number.isFinite(Number(cfg.step)) ? Number(cfg.step) : 1,
      decimalPlaces: Number.isInteger(Number(cfg.decimalPlaces)) ? Number(cfg.decimalPlaces) : 0,
      unit: String(cfg.unit || '')
    }
  } else if (type === 'wrong_pictures') {
    const cfg = raw.wrongPictureConfig || {}
    question.wrongPictureConfig = {
      targets: Array.isArray(cfg.targets)
        ? cfg.targets.map(target => ({
            id: String(target?.id || ''),
            label: String(target?.label || ''),
            xPercent: Number(target?.xPercent || 0),
            yPercent: Number(target?.yPercent || 0),
            radius: Number(target?.radius || 0)
          }))
        : []
    }
  } else if (type === 'simple_text') {
    if (raw.correctAnswerText) question.correctAnswerText = String(raw.correctAnswerText)
  } else {
    question.type = 'classic'
    question.answers = Array.isArray(raw.answers) ? raw.answers.map(a => String(a ?? '')) : []
    const parsedIdx = Number(raw.correctIndex)
    question.correctIndex = Number.isInteger(parsedIdx) && parsedIdx >= 0 && parsedIdx < question.answers.length
      ? parsedIdx
      : 0
  }

  return question
}

export function extractQuizPresentation(template) {
  if (!template || typeof template !== 'object') return null
  const rawQuestions = Array.isArray(template.data?.questions)
    ? template.data.questions
    : (Array.isArray(template.questions) ? template.questions : [])
  const questions = rawQuestions
    .map((q, idx) => sanitizePresentationQuestion(q, idx))
    .filter(Boolean)
  if (!questions.length) return null
  return {
    templateId: String(template.id || template.templateId || ''),
    title: String(template.name || template.title || '').trim(),
    questions
  }
}

export function normalizeQuizPresentation(raw) {
  if (!raw || typeof raw !== 'object') return null
  return extractQuizPresentation({
    id: raw.templateId || '',
    name: raw.title || '',
    questions: raw.questions
  })
}

export function formatPresentationCorrectAnswer(question, t) {
  if (!question || typeof question !== 'object') return ''
  const type = question.type || 'classic'
  if (type === 'true_false') {
    return question.correctIndex === 1 ? t('quiz.player.false') : t('quiz.player.true')
  }
  if (type === 'multi_select') {
    const answers = Array.isArray(question.answers) ? question.answers : []
    const indices = Array.isArray(question.correctIndices) ? question.correctIndices : []
    return indices.map(idx => answers[idx]).filter(Boolean).join(', ')
  }
  if (type === 'correct_picture') {
    const idx = Number(question.correctIndex ?? 0)
    const opt = Array.isArray(question.imageOptions) ? question.imageOptions[idx] : null
    return opt?.label ? `#${idx + 1} · ${opt.label}` : `#${idx + 1}`
  }
  if (type === 'number') {
    return String(question.correctNumber ?? '')
  }
  if (type === 'range') {
    const unit = question.rangeConfig?.unit ? ` ${question.rangeConfig.unit}` : ''
    return `${question.correctValue ?? ''}${unit}`.trim()
  }
  if (type === 'wrong_pictures') {
    const targets = Array.isArray(question.wrongPictureConfig?.targets) ? question.wrongPictureConfig.targets : []
    const labels = targets.map(item => String(item?.label || '').trim()).filter(Boolean)
    if (labels.length) return labels.join(', ')
    return targets.length ? String(targets.length) : ''
  }
  if (type === 'simple_text') {
    return String(question.correctAnswerText || '')
  }
  const answers = Array.isArray(question.answers) ? question.answers : []
  return String(answers[question.correctIndex] || '')
}
