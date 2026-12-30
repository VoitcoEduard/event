import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import enLocale from '../src/locales/en.json'
import QuizHostScreen from '../src/views/QuizHostScreen.vue'
import ProjectorView from '../src/views/ProjectorView.vue'
import QuizPlayerScreen from '../src/views/QuizPlayerScreen.vue'
import QuizQuestionEditor from '../src/components/QuizQuestionEditor.vue'
import { questionCache } from '../src/utils/questionCache'

function resolveEn(key, params) {
  let value = enLocale
  for (const part of String(key).split('.')) {
    value = value && typeof value === 'object' ? value[part] : undefined
  }
  if (typeof value !== 'string') return key
  if (params && typeof params === 'object') {
    return value.replace(/\{(\w+)\}/g, (_, k) => (params[k] !== undefined ? String(params[k]) : `{${k}}`))
  }
  return value
}

const { wsHandlers, mockQuizWS, mockSignalQueue, toastMock } = vi.hoisted(() => {
  const wsHandlers = new Map()
  const toastMock = { success: vi.fn(), error: vi.fn() }
  const mockQuizWS = {
    userId: 'p1',
    on: vi.fn((type, fn) => {
      if (!wsHandlers.has(type)) wsHandlers.set(type, [])
      wsHandlers.get(type).push(fn)
    }),
    off: vi.fn((type, fn) => {
      const list = wsHandlers.get(type)
      if (!list) return
      const idx = list.indexOf(fn)
      if (idx !== -1) list.splice(idx, 1)
    }),
    emit(type, payload) {
      ;(wsHandlers.get(type) || []).slice().forEach(fn => fn(payload))
    },
    send: vi.fn(),
    connect: vi.fn(),
    disconnect: vi.fn(),
    clearHandlers: vi.fn(() => wsHandlers.clear()),
  }
  const mockSignalQueue = {
    enqueue: vi.fn(),
    clear: vi.fn(),
    settle: vi.fn(),
  }
  return { wsHandlers, mockQuizWS, mockSignalQueue, toastMock }
})

vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { eventId: 'e1', moduleId: 'm1' } }),
  useRouter: () => ({ push: vi.fn() }),
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: resolveEn, locale: { value: 'en' } }),
}))

vi.mock('../src/services/websocket', () => ({ quizWS: mockQuizWS }))
vi.mock('../src/utils/signalQueue', () => ({ signalQueue: mockSignalQueue }))
vi.mock('../src/services/media', () => ({ getImageUrl: id => `/media/${id}` }))
vi.mock('../src/composables/useToast', () => ({ useToast: () => toastMock }))
vi.mock('../src/utils', () => ({
  API_BASE_URL: '',
  getUserName: () => 'Alice',
  newUUID: () => 'sub-auto-1',
}))
vi.mock('../src/utils/imagePreload', () => ({
  preloader: { preloadQuestions: vi.fn(), preloadQuestion: vi.fn(), clear: vi.fn() },
}))

let wrapper = null

beforeEach(() => {
  vi.useFakeTimers()
  wsHandlers.clear()
  questionCache.clear()
  mockQuizWS.send.mockClear()
  mockSignalQueue.enqueue.mockClear()
  vi.stubGlobal('fetch', vi.fn(() => Promise.resolve({
    ok: true,
    json: async () => ({
      id: 'e1',
      pin: '1234',
      modules: [{
        id: 'm1',
        type: 'quiz',
        isActive: true,
        data: {
          autoAdvance: true,
          questions: [
            { id: 'q1', type: 'classic', text: 'First auto Q', answers: ['Ai', 'Jericho', 'Bethel', 'Hebron'], correctIndex: 1, timeLimit: 15 },
            { id: 'q2', type: 'classic', text: 'Second auto Q', answers: ['3', '5', '7', '12'], correctIndex: 1, timeLimit: 15 },
          ],
        },
      }],
    }),
  })))
})

afterEach(() => {
  wrapper?.unmount()
  wrapper = null
  questionCache.clear()
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

describe('Auto-advance quiz UI and timer aids', () => {
  it('renders notched edge bar + ring on QuizHostScreen and defers results transition to backend in auto mode', async () => {
    wrapper = mount(QuizHostScreen, {
      global: {
        mocks: { $t: resolveEn },
        stubs: { AppIcon: true, AdminThemeToggle: true, QRCodeVue: true, WrongPictureTargetCrop: true },
      },
    })
    await flushPromises()

    const now = Date.now()
    mockQuizWS.emit('cmd:state', {
      state: 'question-active',
      currentIndex: 0,
      autoAdvance: true,
      timeLimit: 15,
      serverNow: now,
      deadline: now + 15000,
    })
    await flushPromises()

    expect(wrapper.find('.quiz-edge-timer').exists()).toBe(true)
    expect(wrapper.find('.quiz-timer-ring').exists()).toBe(true)
    expect(wrapper.find('.quiz-auto-chip').text()).toBe('Auto')
    expect(wrapper.find('.timer').text()).toBe('15')
    expect(wrapper.findAll('.answer-shape-chip')).toHaveLength(4)

    await vi.advanceTimersByTimeAsync(15500)
    await flushPromises()
    expect(mockQuizWS.send).not.toHaveBeenCalledWith('host:show_results', expect.anything())

    const rNow = Date.now()
    mockQuizWS.emit('cmd:state', {
      state: 'results',
      currentIndex: 0,
      autoAdvance: true,
      timeLimit: 3,
      serverNow: rNow,
      deadline: rNow + 3000,
    })
    await flushPromises()
    expect(wrapper.find('.quiz-next-inline').exists()).toBe(true)
    expect(wrapper.find('.quiz-edge-timer.phase-reveal').exists()).toBe(true)
  })

  it('renders notched edge bar + ring + Matte Charcoal shape chips on ProjectorView', async () => {
    wrapper = mount(ProjectorView, {
      global: {
        mocks: { $t: resolveEn, $i18n: { locale: 'en' } },
        stubs: { AppIcon: true, QRCodeVue: true, WrongPictureTargetCrop: true, SimpleQuizProjector: true, TeamsProjector: true },
      },
    })
    await flushPromises()

    const now = Date.now()
    mockQuizWS.emit('data:batch', {
      startIndex: 0,
      totalQuestions: 2,
      questions: [{ id: 'q1', type: 'classic', text: 'First auto Q', answers: ['Ai', 'Jericho', 'Bethel', 'Hebron'], timeLimit: 15 }],
    })
    mockQuizWS.emit('cmd:state', {
      state: 'question-active',
      currentIndex: 0,
      totalQuestions: 2,
      autoAdvance: true,
      timeLimit: 15,
      serverNow: now,
      deadline: now + 15000,
    })
    await flushPromises()

    expect(wrapper.find('.projector-edge-timer').exists()).toBe(true)
    expect(wrapper.find('.quiz-timer-ring').exists()).toBe(true)
    expect(wrapper.find('.proj-auto-chip').text()).toBe('Auto')
    expect(wrapper.findAll('.answer-shape-chip')).toHaveLength(4)
  })

  it('renders card rail + watermark on QuizPlayerScreen, keeps locked option visible during auto countdown, and shows next-question bar on results', async () => {
    wrapper = mount(QuizPlayerScreen, {
      global: {
        mocks: { $t: resolveEn, $i18n: { locale: 'en' } },
        stubs: { AppIcon: true, RangeComponent: true, HorizontalCarousel: true, MapCoordinatePicker: true, WrongPictureAnswerReview: true },
      },
    })
    await flushPromises()

    const now = Date.now()
    mockQuizWS.emit('data:batch', {
      batchIndex: 0,
      totalBatches: 1,
      totalQuestions: 2,
      startIndex: 0,
      runId: 'run-auto',
      questions: [{ id: 'q1', type: 'classic', text: 'Walls of Jericho?', answers: ['Ai', 'Jericho', 'Bethel', 'Hebron'], timeLimit: 15 }],
    })
    mockQuizWS.emit('cmd:state', {
      state: 'question-active',
      currentIndex: 0,
      totalQuestions: 2,
      runId: 'run-auto',
      autoAdvance: true,
      timeLimit: 15,
      serverNow: now,
      deadline: now + 15000,
    })
    await flushPromises()

    expect(wrapper.find('.prompt-timer-watermark').text()).toBe('15')
    expect(wrapper.find('.prompt-timer-rail').exists()).toBe(true)

    await wrapper.findAll('.answer-btn')[1].trigger('click')
    await flushPromises()
    expect(mockSignalQueue.enqueue).toHaveBeenCalledTimes(1)
    expect(wrapper.find('.answered-container').exists()).toBe(false)
    expect(wrapper.findAll('.answer-btn')[1].classes()).toContain('selected')
    expect(wrapper.find('.mob-locked-tag').text()).toBe('Locked')

    await vi.advanceTimersByTimeAsync(15200)
    await flushPromises()
    // Locked answer stays calm waiting for reveal instead of flashing to Time's up.
    expect(wrapper.find('.answered-container').exists()).toBe(false)

    mockQuizWS.emit('data:reveal', { questionIndex: 0, correctIndex: 1 })
    mockQuizWS.emit('answer:ack', {
      submissionId: 'sub-auto-1',
      questionIndex: 0,
      runId: 'run-auto',
      accepted: true,
      awarded: 80,
      total: 80,
      streak: 1,
    })
    const rNow = Date.now()
    mockQuizWS.emit('cmd:state', {
      state: 'results',
      currentIndex: 0,
      totalQuestions: 2,
      runId: 'run-auto',
      autoAdvance: true,
      timeLimit: 3,
      serverNow: rNow,
      deadline: rNow + 3000,
    })
    await flushPromises()

    expect(wrapper.find('.mob-correct-answer-card').text()).toContain('Jericho')
    expect(wrapper.find('.mob-next-banner').exists()).toBe(true)
  })

  it('includes 15s preset in QuizQuestionEditor time limit options', () => {
    wrapper = mount(QuizQuestionEditor, {
      props: {
        question: {
          id: 'q1',
          type: 'classic',
          text: 'Sample',
          answers: ['A', 'B', 'C', 'D'],
          correctIndex: 0,
          timeLimit: 15,
          explainTime: 5,
          scoringConfig: { mode: 'symmetric', maxPoints: 50, tolerance: 0, partialPercent: 0 },
        },
        index: 0,
      },
      global: {
        mocks: { $t: resolveEn },
        stubs: { AppIcon: true, ImageUploader: true, AudioClipsEditor: true, ImageOptionEditor: true, CoordinatePicker: true, RangeComponent: true },
      },
    })
    const options = wrapper.find('#q-0-time-limit').findAll('option').map(o => o.text())
    expect(options).toContain('15s')
  })
})
