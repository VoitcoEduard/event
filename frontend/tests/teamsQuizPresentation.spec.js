import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { ref, nextTick } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import en from '../src/locales/en.json'
import ru from '../src/locales/ru.json'
import {
  extractQuizPresentation,
  formatPresentationCorrectAnswer
} from '../src/utils/teamsActivity'
import QuizPresentationSlide from '../src/components/QuizPresentationSlide.vue'
import TeamsProjector from '../src/components/TeamsProjector.vue'
import TeamsActivityAdmin from '../src/components/TeamsActivityAdmin.vue'
import { useTeamsActivity } from '../src/composables/useTeamsActivity'
import { defineComponent } from 'vue'

const harness = vi.hoisted(() => ({
  data: null,
  action: vi.fn(),
  setVisibility: vi.fn()
}))

vi.mock('../src/composables/useTeamsActivity', async (importOriginal) => {
  const actual = await importOriginal()
  return {
    ...actual,
    useTeamsActivity: (...args) => harness.data ?? actual.useTeamsActivity(...args)
  }
})

vi.mock('../src/services/teamsActivity', () => ({
  teamsBase: (e, m) => `/api/events/${e}/modules/${m}/teams`,
  teamsActivity: {
    state: vi.fn().mockResolvedValue({ initialized: true, revision: 1, teams: [], awards: [] }),
    projector: vi.fn().mockResolvedValue({ initialized: true, revision: 1, teams: [], awards: [] }),
    admin: vi.fn().mockResolvedValue({ activity: { revision: 1 } }),
    setVisibility: (...args) => harness.setVisibility(...args),
    action: (...args) => harness.action(...args)
  }
}))

function makeI18n(locale = 'en') {
  return createI18n({ legacy: false, locale, messages: { en, ru } })
}

describe('extractQuizPresentation', () => {
  it('imports only presentation fields from a full quiz template', () => {
    const template = {
      id: 'tpl-42',
      name: 'Youth Bible Quiz',
      moduleType: 'quiz',
      data: {
        backgroundMusicId: 'track-1',
        autoAdvance: true,
        questions: [
          {
            id: 'q1',
            type: 'classic',
            text: 'Who built the ark?',
            answers: ['Noah', 'Moses', 'David', 'Paul'],
            correctIndex: 0,
            timeLimit: 20,
            explainTime: 5,
            scoringConfig: { mode: 'standard', maxPoints: 1000 },
            imageId: 'img-1',
            imageAlt: 'Ark'
          },
          {
            id: 'q2',
            type: 'number',
            text: 'How many disciples?',
            correctNumber: 12,
            timeLimit: 15,
            scoringConfig: { maxPoints: 500 }
          }
        ]
      }
    }

    const extracted = extractQuizPresentation(template)
    expect(extracted).toEqual({
      templateId: 'tpl-42',
      title: 'Youth Bible Quiz',
      questions: [
        {
          id: 'q1',
          type: 'classic',
          text: 'Who built the ark?',
          imageId: 'img-1',
          imageAlt: 'Ark',
          answers: ['Noah', 'Moses', 'David', 'Paul'],
          correctIndex: 0
        },
        {
          id: 'q2',
          type: 'number',
          text: 'How many disciples?',
          correctNumber: 12
        }
      ]
    })
    expect(extracted.questions[0].timeLimit).toBeUndefined()
    expect(extracted.questions[0].scoringConfig).toBeUndefined()
    expect(extracted.backgroundMusicId).toBeUndefined()
  })

  it('returns null for empty templates', () => {
    expect(extractQuizPresentation({ id: 'empty', name: 'Empty', data: { questions: [] } })).toBeNull()
  })

  it('sanitizes fractional correctNumber and out-of-bounds indices', () => {
    const extracted = extractQuizPresentation({
      id: 'tpl-edge',
      name: 'Edge Cases',
      data: {
        questions: [
          { id: 'q1', type: 'classic', text: 'Classic', answers: ['A', 'B'], correctIndex: 99 },
          { id: 'q2', type: 'multi_select', text: 'Multi', answers: ['A', 'B'], correctIndices: [0, 5, -1] },
          { id: 'q3', type: 'number', text: 'Num', correctNumber: 42.9 }
        ]
      }
    })
    expect(extracted.questions[0].correctIndex).toBe(0)
    expect(extracted.questions[1].correctIndices).toEqual([0])
    expect(extracted.questions[2].correctNumber).toBe(42)
  })

  it('formats host answer hints across question types', () => {
    const i18n = makeI18n('en')
    const t = i18n.global.t
    expect(formatPresentationCorrectAnswer({ type: 'classic', answers: ['A', 'B'], correctIndex: 1 }, t)).toBe('B')
    expect(formatPresentationCorrectAnswer({ type: 'true_false', correctIndex: 0 }, t)).toBe(t('quiz.player.true'))
    expect(formatPresentationCorrectAnswer({ type: 'multi_select', answers: ['X', 'Y', 'Z'], correctIndices: [0, 2] }, t)).toBe('X, Z')
    expect(formatPresentationCorrectAnswer({ type: 'number', correctNumber: 66 }, t)).toBe('66')
    expect(formatPresentationCorrectAnswer({ type: 'range', correctValue: 40, rangeConfig: { unit: 'days' } }, t)).toBe('40 days')
    expect(formatPresentationCorrectAnswer({
      type: 'wrong_pictures',
      wrongPictureConfig: { targets: [{ id: 't1', label: 'Missing hat' }, { id: 't2', label: 'Extra hand' }] }
    }, t)).toBe('Missing hat, Extra hand')
  })
})

describe('QuizPresentationSlide wrong_pictures & media safety', () => {
  it('renders wrong_pictures targets only on reveal and rejects protocol-relative image URLs', async () => {
    const wrapper = mount(QuizPresentationSlide, {
      props: {
        title: 'Spot Errors',
        questionIndex: 0,
        totalQuestions: 1,
        showAnswer: false,
        slide: {
          id: 'wp1',
          type: 'wrong_pictures',
          text: 'Find the two mistakes',
          imageId: 'media-123'
        }
      },
      global: { plugins: [makeI18n('en')] }
    })

    expect(wrapper.find('.wrong-picture-layout').exists()).toBe(true)
    expect(wrapper.find('.wp-big-img').attributes('src')).toContain('/media/media-123/file')
    expect(wrapper.findAll('.presentation-wp-target')).toHaveLength(0)

    await wrapper.setProps({
      showAnswer: true,
      slide: {
        id: 'wp1',
        type: 'wrong_pictures',
        text: 'Find the two mistakes',
        imageId: 'media-123',
        wrongPictureConfig: {
          targets: [
            { id: 't1', label: 'Crown', xPercent: 25, yPercent: 40, radius: 6 },
            { id: 't2', label: 'Shoe', xPercent: 70, yPercent: 80, radius: 5 }
          ]
        }
      }
    })
    expect(wrapper.findAll('.presentation-wp-target')).toHaveLength(2)
    expect(wrapper.text()).toContain('Crown')
    expect(wrapper.text()).toContain('Shoe')

    await wrapper.setProps({
      slide: {
        id: 'wp1',
        type: 'wrong_pictures',
        text: 'Unsafe URL',
        imageId: '//evil.example/x.png'
      }
    })
    expect(wrapper.find('.wp-big-img').exists()).toBe(false)
    wrapper.unmount()
  })
})

describe('QuizPresentationSlide & TeamsProjector', () => {
  let wrapper
  beforeEach(() => {
    vi.clearAllMocks()
    harness.data = {
      state: ref(null),
      loading: ref(false),
      disconnected: ref(false),
      error: ref(''),
      load: vi.fn().mockResolvedValue(undefined)
    }
  })
  afterEach(() => {
    wrapper?.unmount()
    wrapper = null
  })

  it('shows question cleanly without stats and highlights only the correct answer on reveal', async () => {
    wrapper = mount(QuizPresentationSlide, {
      props: {
        title: 'Sunday Quiz',
        questionIndex: 0,
        totalQuestions: 3,
        showAnswer: false,
        slide: {
          id: 'q1',
          type: 'classic',
          text: 'First book of the Bible?',
          answers: ['Genesis', 'Exodus', 'Psalms', 'Matthew']
        }
      },
      global: { plugins: [makeI18n('en')] }
    })

    expect(wrapper.text()).toContain('First book of the Bible?')
    expect(wrapper.text()).toContain('1 / 3')
    expect(wrapper.find('.distribution-overlay-container').exists()).toBe(false)
    expect(wrapper.find('.answer-counter-widget').exists()).toBe(false)
    expect(wrapper.findAll('.result-correct')).toHaveLength(0)

    await wrapper.setProps({
      showAnswer: true,
      slide: {
        id: 'q1',
        type: 'classic',
        text: 'First book of the Bible?',
        answers: ['Genesis', 'Exodus', 'Psalms', 'Matthew'],
        correctIndex: 0
      }
    })

    expect(wrapper.findAll('.result-correct')).toHaveLength(1)
    expect(wrapper.find('.result-correct').text()).toContain('Genesis')
    expect(wrapper.findAll('.result-wrong')).toHaveLength(3)
    expect(wrapper.find('.distribution-overlay-container').exists()).toBe(false)
  })

  it('switches TeamsProjector between team scoreboard and quiz presentation slide', async () => {
    harness.data.state.value = {
      initialized: true,
      name: 'Team Night',
      status: 'live',
      entrantCount: 2,
      teams: [{ id: 'blue', name: 'Blue', color: '#3B82F6', score: 10, rank: 1, members: [] }],
      awards: [],
      presentation: {
        title: 'Trivia',
        view: 'teams',
        questionIndex: 0,
        totalQuestions: 2
      }
    }

    wrapper = mount(TeamsProjector, {
      props: { eventId: 'e1', moduleId: 'm1' },
      global: { plugins: [makeI18n('en')] }
    })
    expect(wrapper.find('.teams-projector').exists()).toBe(true)
    expect(wrapper.find('.presentation-slide-root').exists()).toBe(false)

    harness.data.state.value = {
      ...harness.data.state.value,
      presentation: {
        title: 'Trivia',
        view: 'question',
        questionIndex: 0,
        totalQuestions: 2,
        slide: {
          id: 'q1',
          type: 'classic',
          text: 'Question One',
          answers: ['Alpha', 'Beta']
        }
      }
    }
    await nextTick()

    expect(wrapper.find('.teams-projector').exists()).toBe(false)
    expect(wrapper.find('.presentation-slide-root').exists()).toBe(true)
    expect(wrapper.text()).toContain('Question One')
  })

  it('shows a big join screen with QR before the activity is initialized', async () => {
    harness.data.state.value = {
      initialized: false,
      name: 'Game One. Part One',
      teams: [],
      awards: []
    }

    wrapper = mount(TeamsProjector, {
      props: { eventId: 'e1', moduleId: 'm1' },
      global: { plugins: [makeI18n('en')] }
    })

    expect(wrapper.find('.projector-join-hero').exists()).toBe(true)
    expect(wrapper.text()).toContain('Starting now')
    expect(wrapper.text()).toContain('Game One. Part One')
    expect(wrapper.text()).toContain('Join the game')
    expect(wrapper.find('.projector-join-qr').exists()).toBe(true)
    expect(wrapper.find('.projector-team-grid article').exists()).toBe(false)
  })

  it('shows the join screen during setup and hides it once live', async () => {
    harness.data.state.value = {
      initialized: true,
      name: 'Game One. Part Two',
      status: 'setup',
      entrantCount: 3,
      teams: [{ id: 'blue', name: 'Blue', color: '#3B82F6', score: 0, rank: 1, members: [{ name: 'Anna' }] }],
      awards: []
    }

    wrapper = mount(TeamsProjector, {
      props: { eventId: 'e1', moduleId: 'm1' },
      global: { plugins: [makeI18n('en')] }
    })
    expect(wrapper.find('.projector-join-hero').exists()).toBe(true)
    expect(wrapper.find('.projector-team-grid').exists()).toBe(true)

    harness.data.state.value = { ...harness.data.state.value, status: 'live' }
    await nextTick()
    expect(wrapper.find('.projector-join-hero').exists()).toBe(false)
  })

  it('lets admin control presentation slides right alongside team scoring', async () => {
    const mod = { id: 'm1', name: 'Team Night', type: 'teams', isActive: true, data: {} }
    harness.action.mockResolvedValue({})
    harness.data.state.value = {
      module: mod,
      participants: [],
      quizPresentation: {
        templateId: 'tpl-1',
        title: 'Trivia',
        questions: [
          { id: 'q1', type: 'classic', text: 'First question?', answers: ['Yes', 'No'], correctIndex: 0 },
          { id: 'q2', type: 'classic', text: 'Second question?', answers: ['One', 'Two'], correctIndex: 1 }
        ]
      },
      activity: {
        id: 'act-1',
        status: 'live',
        config: { method: 'choice', sourceModuleId: '', teamCount: 0, targetSize: 0, capacity: 0, presets: [1] },
        teams: [{ id: 'blue', name: 'Blue', color: '#3B82F6', capacity: 0 }],
        entrants: [{ participantId: 'p1', name: 'Anna', teamId: 'blue' }],
        awards: [],
        sourceMembers: [],
        presentation: { view: 'teams', questionIndex: 0 }
      }
    }

    wrapper = mount(TeamsActivityAdmin, {
      props: { eventId: 'e1', module: mod, modules: [mod] },
      global: { plugins: [makeI18n('en')] }
    })

    expect(wrapper.find('.teams-presentation-panel').exists()).toBe(true)
    expect(wrapper.text()).toContain('First question?')
    expect(wrapper.text()).toContain('Correct answer: Yes')

    const showQuestionBtn = wrapper.findAll('.presentation-controls button').find(b => b.text() === 'Show question')
    await showQuestionBtn.trigger('click')
    await flushPromises()
    expect(harness.action).toHaveBeenCalledWith('e1', 'm1', { action: 'presentation', view: 'question', questionIndex: 0 })

    const showAnswerBtn = wrapper.findAll('.presentation-controls button').find(b => b.text() === 'Show answer')
    await showAnswerBtn.trigger('click')
    await flushPromises()
    expect(harness.action).toHaveBeenCalledWith('e1', 'm1', { action: 'presentation', view: 'answer', questionIndex: 0 })

    const nextBtn = wrapper.findAll('.presentation-controls button').find(b => b.text().includes('Next'))
    await nextBtn.trigger('click')
    await flushPromises()
    expect(harness.action).toHaveBeenCalledWith('e1', 'm1', { action: 'presentation', view: 'question', questionIndex: 1 })
  })
})

describe('useTeamsActivity SSE presentation scope', () => {
  let instances
  beforeEach(() => {
    vi.clearAllMocks()
    harness.data = null
    instances = []
    vi.stubGlobal('EventSource', class MockEventSource {
      constructor(url) {
        this.url = url
        this.listeners = {}
        instances.push(this)
      }
      addEventListener(name, fn) { this.listeners[name] = fn }
      close() {}
    })
  })
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('ignores presentation-scoped SSE events for players but reloads for projector', async () => {
    const { teamsActivity } = await import('../src/services/teamsActivity')
    const PlayerHost = defineComponent({
      setup() { useTeamsActivity('e1', 'm1', 'player'); return () => null }
    })
    const ProjectorHost = defineComponent({
      setup() { useTeamsActivity('e1', 'm1', 'projector'); return () => null }
    })

    const wPlayer = mount(PlayerHost)
    const wProj = mount(ProjectorHost)
    await flushPromises()

    const playerCallsBefore = teamsActivity.state.mock.calls.length
    const projCallsBefore = teamsActivity.projector.mock.calls.length

    instances[0].onmessage({ data: JSON.stringify({ eventId: 'e1', moduleId: 'm1', revision: 2, scope: 'presentation' }) })
    instances[1].onmessage({ data: JSON.stringify({ eventId: 'e1', moduleId: 'm1', revision: 2, scope: 'presentation' }) })
    await flushPromises()

    expect(teamsActivity.state.mock.calls.length).toBe(playerCallsBefore)
    expect(teamsActivity.projector.mock.calls.length).toBe(projCallsBefore + 1)

    wPlayer.unmount()
    wProj.unmount()
  })
})
