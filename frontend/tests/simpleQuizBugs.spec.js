import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import SimpleQuizJudgeScreen from '../src/views/SimpleQuizJudgeScreen.vue'
import SimpleQuizPlayerScreen from '../src/views/SimpleQuizPlayerScreen.vue'
import SimpleQuizHostScreen from '../src/views/SimpleQuizHostScreen.vue'
import SimpleQuizProjector from '../src/components/SimpleQuizProjector.vue'

const { wsHandlers, mockQuizWS, mockSimpleQuizApi, mockTeamsActivity, mockUtils, mockToastSuccess, mockConfirm, mockRouter } = vi.hoisted(() => {
  const wsHandlers = new Map()
  const mockQuizWS = {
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
    connect: vi.fn(),
    disconnect: vi.fn(),
    send: vi.fn(),
    clearHandlers: vi.fn(() => wsHandlers.clear()),
  }
  const mockSimpleQuizApi = {
    state: vi.fn(),
    queue: vi.fn(),
    grade: vi.fn(),
    undo: vi.fn(),
    join: vi.fn(),
    submitAnswer: vi.fn(),
    results: vi.fn(),
    open: vi.fn(),
    lock: vi.fn(),
    next: vi.fn(),
    reveal: vi.fn(),
    endAnswering: vi.fn(),
    publish: vi.fn(),
    updatePublished: vi.fn(),
    complete: vi.fn(),
    resume: vi.fn(),
    launch: vi.fn(),
    linkParticipant: vi.fn(),
  }
  const mockTeamsActivity = {
    state: vi.fn(),
    claimRole: vi.fn(),
    releaseRole: vi.fn(),
    claimModuleResponder: vi.fn(),
    releaseModuleResponder: vi.fn(),
  }
  const mockUtils = {
    userId: 'u1',
    userName: '',
    participantSecret: '',
    setUserName: vi.fn((name) => { mockUtils.userName = name }),
  }
  const mockToastSuccess = vi.fn()
  const mockConfirm = vi.fn(() => Promise.resolve(true))
  const mockRouter = { push: vi.fn(() => Promise.resolve()), replace: vi.fn(() => Promise.resolve()) }
  return { wsHandlers, mockQuizWS, mockSimpleQuizApi, mockTeamsActivity, mockUtils, mockToastSuccess, mockConfirm, mockRouter }
})

vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { eventId: 'e1', moduleId: 'm1' }, query: { token: 'judge-tok' } }),
  useRouter: () => mockRouter,
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: k => k, locale: { value: 'en' } }),
}))

vi.mock('../src/services/websocket', () => ({ quizWS: mockQuizWS }))
vi.mock('../src/services/simpleQuiz', () => ({
  simpleQuizApi: mockSimpleQuizApi,
  loadDraft: () => '',
  saveDraft: vi.fn(),
  clearDraft: vi.fn(),
  newAnswerId: () => '11111111-1111-4111-8111-111111111111',
}))
vi.mock('../src/services/media', () => ({ getImageUrl: id => `/media/${id}`, getMediaUrl: id => `/media/${id}/file` }))
vi.mock('../src/services/teamsActivity', () => ({ teamsActivity: mockTeamsActivity }))
vi.mock('../src/composables/useToast', () => ({ useToast: () => ({ success: mockToastSuccess }) }))
vi.mock('../src/composables/useDialog', () => ({ useDialog: () => ({ confirm: mockConfirm }) }))
vi.mock('../src/utils', () => ({
  API_BASE_URL: '',
  getAuthHeaders: () => ({}),
  getUserId: () => mockUtils.userId,
  getUserName: () => mockUtils.userName,
  setUserName: (name) => mockUtils.setUserName(name),
  getParticipantSecret: () => mockUtils.participantSecret,
  newUUID: () => 'judge-1',
}))

let wrapper = null
const mountOpts = {
  global: {
    mocks: { $t: k => k, $i18n: { locale: 'en' } },
    stubs: { AppIcon: true },
  },
}

beforeEach(() => {
  vi.useFakeTimers()
  wsHandlers.clear()
  Object.values(mockSimpleQuizApi).forEach(fn => fn.mockReset())
  Object.values(mockTeamsActivity).forEach(fn => fn.mockReset())
  mockUtils.userId = 'u1'
  mockUtils.userName = ''
  mockUtils.participantSecret = ''
  mockUtils.setUserName.mockClear()
  mockQuizWS.on.mockClear()
  mockQuizWS.off.mockClear()
  mockQuizWS.connect.mockClear()
  mockQuizWS.disconnect.mockClear()
  mockQuizWS.clearHandlers.mockClear()
  mockConfirm.mockReset()
  mockConfirm.mockResolvedValue(true)
  mockRouter.push.mockClear()
  mockRouter.replace.mockClear()
  localStorage.clear()
  sessionStorage.clear()
})

afterEach(() => {
  wrapper?.unmount()
  wrapper = null
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

describe('SimpleQuiz bug and race fixes', () => {
  it('SimpleQuizJudgeScreen keeps judgeNotes across WS updates, paginates >1 page, and preserves active answer on refresh', async () => {
    const qMeta = [{ index: 0, text: 'Capital?', points: 50, judgeNotes: 'Accept Pariz', correctAnswerText: 'Paris' }]
    mockSimpleQuizApi.queue
      .mockResolvedValueOnce({
        answers: [{ answerId: 'a1', questionIndex: 0, text: 'First', verdict: 'pending' }],
        nextCursor: 'a1',
        progress: [],
        gradingComplete: false,
        questions: qMeta,
        total: 1,
      })
      .mockResolvedValueOnce({
        answers: [{ answerId: 'a2', questionIndex: 0, text: 'Second', verdict: 'pending' }],
        nextCursor: '',
        progress: [],
        gradingComplete: false,
        questions: qMeta,
        total: 1,
      })
      .mockResolvedValueOnce({
        answers: [{ answerId: 'a2', questionIndex: 0, text: 'Second', verdict: 'pending' }],
        nextCursor: '',
        progress: [],
        gradingComplete: false,
        questions: qMeta,
        total: 1,
      })

    wrapper = mount(SimpleQuizJudgeScreen, mountOpts)
    await flushPromises()

    expect(mockSimpleQuizApi.state).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('Accept Pariz')
    expect(wrapper.text()).toContain('Paris')
    expect(wrapper.text()).toContain('1 / 2')

    await wrapper.find('.judge-nav button:last-child').trigger('click')
    expect(wrapper.find('.judge-answer').text()).toBe('Second')

    mockQuizWS.emit('simple:state', {})
    await flushPromises()

    expect(mockSimpleQuizApi.state).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('Accept Pariz')
    expect(wrapper.find('.judge-answer').text()).toBe('Second')
  })

  it('SimpleQuizJudgeScreen displays AI model badge and reason when present on an answer', async () => {
    mockSimpleQuizApi.queue.mockResolvedValueOnce({
      answers: [{
        answerId: 'a-ai',
        questionIndex: 0,
        text: 'Maybe Pariz',
        verdict: 'review_later',
        updatedBy: 'ai:gemini',
        aiModel: 'gemini',
        aiConfidence: 0.58,
        aiReason: 'Borderline phrasing; human review needed.'
      }],
      nextCursor: '',
      progress: [],
      gradingComplete: false,
      questions: [{ index: 0, text: 'Capital?', points: 50, correctAnswerText: 'Paris' }],
      total: 1,
    })

    wrapper = mount(SimpleQuizJudgeScreen, mountOpts)
    await flushPromises()

    const aiNote = wrapper.find('[data-testid="judge-ai-note"]')
    expect(aiNote.exists()).toBe(true)
    expect(aiNote.text()).toContain('simple_quiz.judge.ai_badge_gemini')
    expect(aiNote.text()).toContain('58%')
    expect(aiNote.text()).toContain('Borderline phrasing; human review needed.')
    expect(wrapper.find('.judge-summary').exists()).toBe(false)
    expect(wrapper.find('.judge-progress').exists()).toBe(false)
  })

  it('SimpleQuizJudgeScreen hides AI badge when a human judge has overridden the grade', async () => {
    mockSimpleQuizApi.queue.mockResolvedValueOnce({
      answers: [{
        answerId: 'a-override',
        questionIndex: 0,
        text: 'Pariz',
        verdict: 'wrong',
        updatedBy: 'human-judge-key',
        aiModel: 'gemini',
        aiConfidence: 0.91,
        aiReason: 'Previously graded right by AI.'
      }],
      nextCursor: '',
      progress: [],
      gradingComplete: true,
      questions: [{ index: 0, text: 'Capital?', points: 50, correctAnswerText: 'Paris' }],
      total: 1,
    })

    wrapper = mount(SimpleQuizJudgeScreen, mountOpts)
    await flushPromises()

    expect(wrapper.find('[data-testid="judge-ai-note"]').exists()).toBe(false)
  })

  it('SimpleQuizJudgeScreen puts the answer to grade before per-question progress and totals pending from progress', async () => {
    const progress = [
      { questionIndex: 0, received: 0, graded: 0, ungraded: 0, reviewLater: 0 },
      { questionIndex: 1, received: 12, graded: 3, ungraded: 9, reviewLater: 1 },
      { questionIndex: 11, received: 2, graded: 1, ungraded: 1, reviewLater: 0 },
    ]
    mockSimpleQuizApi.queue.mockResolvedValue({
      answers: [{ answerId: 'a1', questionIndex: 1, text: 'Current answer', verdict: 'pending' }],
      nextCursor: '',
      progress,
      gradingComplete: false,
      questions: [{ index: 1, text: 'Second question?', points: 10 }],
      total: 17,
    })

    wrapper = mount(SimpleQuizJudgeScreen, mountOpts)
    await flushPromises()

    const html = wrapper.html()
    expect(html.indexOf('judge-card')).toBeGreaterThan(-1)
    expect(html.indexOf('judge-card')).toBeLessThan(html.indexOf('judge-progress'))

    const summary = wrapper.find('.judge-summary')
    expect(summary.exists()).toBe(true)
    expect(summary.text()).toContain('10')
    expect(summary.find('.summary-later').text()).toContain('1')

    const chips = wrapper.findAll('.prog-chip')
    expect(chips).toHaveLength(3)
    expect(chips[0].classes()).toContain('zero')
    expect(chips[1].classes()).toEqual(expect.arrayContaining(['has', 'active']))
    expect(chips[1].text()).toContain('9')
    expect(chips[2].classes()).toContain('has')

    const details = wrapper.find('.prog-details')
    expect(details.element.style.display).toBe('none')
    await wrapper.find('.progress-toggle').trigger('click')
    expect(details.element.style.display).not.toBe('none')
    expect(details.findAll('tbody tr')).toHaveLength(3)
    expect(details.text()).toContain('12')

    await chips[2].trigger('click')
    await flushPromises()
    expect(mockSimpleQuizApi.queue.mock.calls.at(-1)[3]).toMatchObject({ questionIndex: 11 })
  })

  it('SimpleQuizPlayerScreen preserves submitted state on currentIndex change and in-flight refresh', async () => {
    localStorage.setItem('sq-identity:e1:m1', JSON.stringify({ playerId: 'p1', secret: 'sec1', nickname: 'Ana' }))
    mockSimpleQuizApi.join.mockResolvedValue({ playerId: 'p1', secret: 'sec1', nickname: 'Ana', reconnected: true })

    mockSimpleQuizApi.state.mockResolvedValueOnce({
      status: 'question_open',
      currentIndex: 1,
      total: 3,
      question: { text: 'Q2', points: 50 },
      submitted: true,
    })

    wrapper = mount(SimpleQuizPlayerScreen, mountOpts)
    await flushPromises()

    expect(wrapper.find('.sq-locked').exists()).toBe(true)
    expect(wrapper.find('.sq-answer-box').exists()).toBe(false)

    mockSimpleQuizApi.state.mockResolvedValueOnce({
      status: 'question_open',
      currentIndex: 2,
      total: 3,
      question: { text: 'Q3', points: 50 },
      submitted: false,
    })
    mockQuizWS.emit('simple:state', {})
    await flushPromises()
    expect(wrapper.find('.sq-answer-box').exists()).toBe(true)

    let resolveStaleRefresh
    mockSimpleQuizApi.state.mockReturnValueOnce(new Promise(resolve => { resolveStaleRefresh = resolve }))
    mockQuizWS.emit('simple:state', {})

    mockSimpleQuizApi.submitAnswer.mockResolvedValueOnce({ answerId: 'ans-1' })
    await wrapper.find('.sq-textarea').setValue('My answer')
    await wrapper.find('.sq-submit').trigger('click')
    await flushPromises()
    expect(wrapper.find('.sq-locked').exists()).toBe(true)

    resolveStaleRefresh({ status: 'question_open', currentIndex: 2, total: 3, question: { text: 'Q3', points: 50 }, submitted: false })
    await flushPromises()
    expect(wrapper.find('.sq-locked').exists()).toBe(true)

    mockSimpleQuizApi.state.mockResolvedValueOnce({ status: 'inactive' })
    mockQuizWS.emit('simple:state', {})
    await flushPromises()
    // Session stopped by the host: leave to the player home, do not drop
    // the player back onto the nickname entry form.
    expect(mockRouter.push).toHaveBeenCalledWith({ path: '/event', query: { id: 'e1' } })
    expect(wrapper.find('.name-entry-container').exists()).toBe(false)
    expect(localStorage.getItem('sq-identity:e1:m1')).toBeNull()
  })

  it('SimpleQuizHostScreen restores judgeToken on mount, avoids double-fetching projector state, and guards double-clicks', async () => {
    vi.stubGlobal('fetch', vi.fn((url) => {
      if (url === '/events/e1') return Promise.resolve({ ok: true, json: async () => ({ pin: '9988' }) })
      if (url === '/events/e1/participants') return Promise.resolve({ ok: true, json: async () => ([]) })
      if (url === '/events/e1/modules/m1') return Promise.resolve({ ok: true, json: async () => ({ data: { judgeToken: 'restored-tok' } }) })
      return Promise.resolve({ ok: false })
    }))
    mockSimpleQuizApi.state.mockResolvedValue({
      status: 'lobby',
      currentIndex: 0,
      total: 1,
      players: 0,
      playerList: [],
      questions: [{ text: 'Q1' }],
      progress: [],
    })

    wrapper = mount(SimpleQuizHostScreen, mountOpts)
    await flushPromises()

    expect(mockSimpleQuizApi.state).toHaveBeenCalledTimes(1)
    expect(mockSimpleQuizApi.state).toHaveBeenCalledWith('e1', 'm1', { view: 'host' })
    expect(wrapper.text()).toContain('restored-tok')

    let resolveOpen
    mockSimpleQuizApi.open.mockReturnValueOnce(new Promise(resolve => { resolveOpen = resolve }))
    const openBtn = wrapper.find('.lobby-footer .start-btn')
    await openBtn.trigger('click')
    await openBtn.trigger('click')
    expect(mockSimpleQuizApi.open).toHaveBeenCalledTimes(1)
    resolveOpen({})
    await flushPromises()
  })

  it('SimpleQuizHostScreen shows one phase-aware primary step and opens next question in one click', async () => {
    vi.stubGlobal('fetch', vi.fn((url) => {
      if (url === '/events/e1') return Promise.resolve({ ok: true, json: async () => ({ pin: '9988' }) })
      if (url === '/events/e1/participants') return Promise.resolve({ ok: true, json: async () => ([]) })
      if (url === '/events/e1/modules/m1') return Promise.resolve({ ok: true, json: async () => ({ data: { judgeToken: 'jt-1' } }) })
      return Promise.resolve({ ok: false })
    }))

    // 1. question_open -> primary button locks answers, no secondary reveal button
    mockSimpleQuizApi.state.mockResolvedValue({
      status: 'question_open',
      currentIndex: 0,
      total: 3,
      players: 10,
      answeredCount: 8,
      playerList: [],
      allowReveal: true,
      questions: [
        { text: 'Q1', hasCorrectAnswer: true },
        { text: 'Q2', hasCorrectAnswer: false },
        { text: 'Q3', hasCorrectAnswer: false },
      ],
      progress: [{ questionIndex: 0, received: 8, graded: 0, ungraded: 8, reviewLater: 0 }],
      gradingComplete: false,
    })

    wrapper = mount(SimpleQuizHostScreen, mountOpts)
    await flushPromises()

    const primary = wrapper.find('[data-testid="primary-step-btn"]')
    expect(primary.text()).toContain('simple_quiz.host.lock')
    expect(wrapper.find('[data-testid="secondary-step-btn"]').exists()).toBe(false)

    await primary.trigger('click')
    expect(mockSimpleQuizApi.lock).toHaveBeenCalledWith('e1', 'm1')

    // 2. answers_locked (not last) -> primary button opens Q2 directly, secondary reveals answer
    mockSimpleQuizApi.state.mockResolvedValue({
      status: 'answers_locked',
      currentIndex: 0,
      total: 3,
      players: 10,
      answeredCount: 10,
      playerList: [],
      allowReveal: true,
      revealed: {},
      questions: [
        { text: 'Q1', hasCorrectAnswer: true },
        { text: 'Q2', hasCorrectAnswer: false },
        { text: 'Q3', hasCorrectAnswer: false },
      ],
      progress: [{ questionIndex: 0, received: 10, graded: 4, ungraded: 6, reviewLater: 0 }],
      gradingComplete: false,
    })
    mockQuizWS.emit('simple:state', {})
    await flushPromises()

    expect(wrapper.find('[data-testid="primary-step-btn"]').text()).toContain('simple_quiz.host.open_next_question')
    expect(wrapper.find('[data-testid="secondary-step-btn"]').text()).toContain('simple_quiz.host.reveal')

    await wrapper.find('[data-testid="primary-step-btn"]').trigger('click')
    expect(mockSimpleQuizApi.open).toHaveBeenCalledWith('e1', 'm1', 1)

    // 3. waiting_grading -> publish disabled until gradingComplete is true
    mockSimpleQuizApi.state.mockResolvedValue({
      status: 'waiting_grading',
      currentIndex: 2,
      total: 3,
      players: 10,
      answeredCount: 10,
      playerList: [],
      questions: [{ text: 'Q1' }, { text: 'Q2' }, { text: 'Q3' }],
      progress: [{ questionIndex: 2, received: 10, graded: 7, ungraded: 3, reviewLater: 1 }],
      gradingComplete: false,
    })
    mockQuizWS.emit('simple:state', {})
    await flushPromises()

    const publishBtn = wrapper.find('[data-testid="primary-step-btn"]')
    expect(publishBtn.text()).toContain('simple_quiz.host.publish')
    expect(publishBtn.attributes('disabled')).toBeDefined()

    // 4. gradingComplete -> publish unlocks
    mockSimpleQuizApi.state.mockResolvedValue({
      status: 'waiting_grading',
      currentIndex: 2,
      total: 3,
      players: 10,
      answeredCount: 10,
      playerList: [],
      questions: [{ text: 'Q1' }, { text: 'Q2' }, { text: 'Q3' }],
      progress: [{ questionIndex: 2, received: 10, graded: 10, ungraded: 0, reviewLater: 0 }],
      gradingComplete: true,
    })
    mockQuizWS.emit('simple:state', {})
    await flushPromises()

    expect(wrapper.find('[data-testid="primary-step-btn"]').attributes('disabled')).toBeUndefined()

    // 5. results_published with post-publish judge edit -> highlights update_published
    mockSimpleQuizApi.state.mockResolvedValue({
      status: 'results_published',
      currentIndex: 2,
      total: 3,
      players: 1,
      answeredCount: 1,
      playerList: [],
      questions: [{ text: 'Q1' }, { text: 'Q2' }, { text: 'Q3' }],
      progress: [{ questionIndex: 2, received: 1, graded: 1, ungraded: 0, reviewLater: 0 }],
      gradingComplete: true,
      publishedVersion: 1,
      published: { version: 1, players: [{ playerId: 'p1', nickname: 'Ada', totalScore: 10 }] },
      working: [{ playerId: 'p1', nickname: 'Ada', totalScore: 20 }],
    })
    mockQuizWS.emit('simple:state', {})
    await flushPromises()

    expect(wrapper.find('[data-testid="primary-step-btn"]').text()).toContain('simple_quiz.host.complete')
    const updateBtn = wrapper.find('[data-testid="secondary-step-btn"]')
    expect(updateBtn.text()).toContain('simple_quiz.host.update_published')
    expect(updateBtn.classes()).toContain('is-alert')
    // Act 3 leaderboard displays the published score (10) and marks the changed working score (20)
    const lbText = wrapper.find('[data-testid="results-leaderboard"]').text()
    expect(lbText).toContain('10')
    expect(wrapper.find('.sqh-lb-row.is-changed').exists()).toBe(true)
  })

  it('SimpleQuizHostScreen guards confirm double-clicks, closes overflow menu on phase change & Escape, and handles paused/between/last-question states', async () => {
    vi.stubGlobal('fetch', vi.fn((url) => {
      if (url === '/events/e1') return Promise.resolve({ ok: true, json: async () => ({ pin: '9988' }) })
      if (url === '/events/e1/participants') return Promise.resolve({ ok: true, json: async () => ([]) })
      if (url === '/events/e1/modules/m1') return Promise.resolve({ ok: true, json: async () => ({ data: { judgeToken: 'jt-1' } }) })
      return Promise.resolve({ ok: false })
    }))

    // 1. 1-question quiz in answers_locked with allowReveal=false -> primary ends answering, no reveal button, confirm guards double-click
    let resolveConfirm
    mockConfirm.mockReturnValueOnce(new Promise(resolve => { resolveConfirm = resolve }))
    mockSimpleQuizApi.state.mockResolvedValue({
      status: 'answers_locked',
      currentIndex: 0,
      total: 1,
      players: 5,
      answeredCount: 5,
      playerList: [],
      allowReveal: false,
      questions: [{ text: 'Only Q', hasCorrectAnswer: true }],
      progress: [{ questionIndex: 0, received: 5, graded: 5, ungraded: 0, reviewLater: 0 }],
      gradingComplete: true,
    })

    wrapper = mount(SimpleQuizHostScreen, { ...mountOpts, attachTo: document.body })
    await flushPromises()

    expect(wrapper.find('[data-testid="secondary-step-btn"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="primary-step-btn"]').text()).toContain('simple_quiz.host.to_grading')

    await wrapper.find('[data-testid="primary-step-btn"]').trigger('click')
    await wrapper.find('[data-testid="primary-step-btn"]').trigger('click')
    expect(mockConfirm).toHaveBeenCalledTimes(1)
    resolveConfirm(false)
    await flushPromises()
    expect(mockSimpleQuizApi.endAnswering).not.toHaveBeenCalled()

    // 2. Overflow menu closes on Escape and returns focus to trigger, and closes on WS phase change
    const moreBtn = wrapper.find('[data-testid="more-actions-btn"]')
    await moreBtn.trigger('click')
    expect(wrapper.find('[data-testid="more-actions-menu"]').exists()).toBe(true)
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await flushPromises()
    expect(wrapper.find('[data-testid="more-actions-menu"]').exists()).toBe(false)
    expect(document.activeElement).toBe(moreBtn.element)

    await moreBtn.trigger('click')
    expect(wrapper.find('[data-testid="more-actions-menu"]').exists()).toBe(true)

    // 3. Transition to paused -> menu closes automatically, primary calls resume
    mockSimpleQuizApi.state.mockResolvedValue({
      status: 'paused',
      currentIndex: 0,
      total: 2,
      players: 5,
      answeredCount: 2,
      playerList: [],
      questions: [{ text: 'Q1' }, { text: 'Q2' }],
      progress: [],
      gradingComplete: true,
    })
    mockQuizWS.emit('simple:state', {})
    await flushPromises()

    expect(wrapper.find('[data-testid="more-actions-menu"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="primary-step-btn"]').text()).toContain('simple_quiz.host.resume')
    await wrapper.find('[data-testid="primary-step-btn"]').trigger('click')
    expect(mockSimpleQuizApi.resume).toHaveBeenCalledWith('e1', 'm1')

    // 4. Transition to between_questions -> primary calls open() with no index
    mockSimpleQuizApi.state.mockResolvedValue({
      status: 'between_questions',
      currentIndex: 1,
      total: 2,
      players: 5,
      answeredCount: 0,
      playerList: [],
      questions: [{ text: 'Q1' }, { text: 'Q2' }],
      progress: [],
      gradingComplete: true,
    })
    mockQuizWS.emit('simple:state', {})
    await flushPromises()

    expect(wrapper.find('.sqh-cue-cell.is-next-hold').exists()).toBe(true)
    await wrapper.find('[data-testid="primary-step-btn"]').trigger('click')
    expect(mockSimpleQuizApi.open).toHaveBeenCalledWith('e1', 'm1')
  })

  it('SimpleQuizProjector unregisters WS listener on unmount, ignores stale responses, and renders paused state', async () => {
    let resolveFirst
    mockSimpleQuizApi.state
      .mockReturnValueOnce(new Promise(resolve => { resolveFirst = resolve }))
      .mockResolvedValueOnce({
        status: 'paused',
        currentIndex: 0,
        total: 2,
        players: 3,
        answeredCount: 1,
        questions: [{ text: 'Latest Q' }],
      })

    wrapper = mount(SimpleQuizProjector, {
      ...mountOpts,
      props: { eventId: 'e1', moduleId: 'm1', pin: '1234', visible: true },
    })

    mockQuizWS.emit('simple:state', {})
    await flushPromises()
    expect(wrapper.text()).toContain('simple_quiz.host.paused')

    resolveFirst({ status: 'lobby', currentIndex: 0, total: 2, players: 0, questions: [] })
    await flushPromises()
    expect(wrapper.text()).toContain('simple_quiz.host.paused')

    wrapper.unmount()
    wrapper = null
    expect(mockQuizWS.off).toHaveBeenCalledWith('simple:state', expect.any(Function))
    expect(wsHandlers.get('simple:state') || []).toHaveLength(0)
  })

  it('auto-plays audio once on question_open transition and ignores duplicate refresh, initial load, and resume from pause', async () => {
    vi.stubGlobal('fetch', vi.fn((url) => {
      if (url === '/events/e1') return Promise.resolve({ ok: true, json: async () => ({ pin: '9988' }) })
      if (url === '/events/e1/participants') return Promise.resolve({ ok: true, json: async () => ([]) })
      if (url === '/events/e1/modules/m1') return Promise.resolve({ ok: true, json: async () => ({ data: { judgeToken: 'jt-1' } }) })
      return Promise.resolve({ ok: false })
    }))
    mockQuizWS.send.mockClear()
    const baseState = {
      total: 2,
      players: 4,
      answeredCount: 0,
      playerList: [],
      audioOutput: 'projector',
      autoPlayAudio: true,
      questions: [
        { text: 'Q1', audioClips: [{ id: 'c1', mediaId: 'm1', label: 'Clip 1' }] },
        { text: 'Q2', audioClips: [{ id: 'c2', mediaId: 'm2', label: 'Clip 2' }] },
      ],
      progress: [],
      gradingComplete: false,
    }

    // Initial mid-question load must NOT fire auto-play
    mockSimpleQuizApi.state.mockResolvedValue({ ...baseState, status: 'question_open', currentIndex: 0 })
    wrapper = mount(SimpleQuizHostScreen, {
      global: { mocks: { $t: k => k }, stubs: { AppIcon: true, AdminThemeToggle: true } },
    })
    await flushPromises()
    expect(mockQuizWS.send).not.toHaveBeenCalledWith('simple:audio', expect.anything())

    // paused -> question_open must NOT replay
    mockSimpleQuizApi.state.mockResolvedValue({ ...baseState, status: 'paused', currentIndex: 0 })
    mockQuizWS.emit('simple:state', {})
    await flushPromises()
    mockSimpleQuizApi.state.mockResolvedValue({ ...baseState, status: 'question_open', currentIndex: 0 })
    mockQuizWS.emit('simple:state', {})
    await flushPromises()
    expect(mockQuizWS.send).not.toHaveBeenCalledWith('simple:audio', expect.anything())

    // Transition to Q2 fires play_all once
    mockSimpleQuizApi.state.mockResolvedValue({ ...baseState, status: 'question_open', currentIndex: 1 })
    mockQuizWS.emit('simple:state', {})
    await flushPromises()
    expect(mockQuizWS.send).toHaveBeenCalledTimes(1)
    expect(mockQuizWS.send).toHaveBeenCalledWith('simple:audio', {
      moduleId: 'm1',
      action: 'play_all',
      questionIndex: 1,
      clipIndex: 0,
    })

    // Duplicate refresh on same Q2 must NOT refire
    mockQuizWS.emit('simple:state', {})
    await flushPromises()
    expect(mockQuizWS.send).toHaveBeenCalledTimes(1)
  })

  it('SimpleQuizPlayerScreen auto-joins immediately when userName is already stored', async () => {
    mockUtils.userName = 'Иван'
    mockUtils.participantSecret = 'part-sec-1'
    mockSimpleQuizApi.join.mockResolvedValueOnce({ playerId: 'p1', secret: 'sec1', nickname: 'Иван' })
    mockSimpleQuizApi.state.mockResolvedValueOnce({ status: 'lobby', currentIndex: 0, total: 2 })

    wrapper = mount(SimpleQuizPlayerScreen, mountOpts)
    await flushPromises()

    expect(mockSimpleQuizApi.join).toHaveBeenCalledWith('e1', 'm1', 'Иван', '', {
      participantId: 'u1',
      participantSecret: 'part-sec-1',
    })
    expect(wrapper.find('.name-entry-container').exists()).toBe(false)
    expect(wrapper.find('.nickname-display').text()).toBe('Иван')
    expect(mockQuizWS.connect).toHaveBeenCalledWith(
      'm1', 'Иван', false, false, 'e1',
      { type: 'simple:player_join', payload: { moduleId: 'm1', playerId: 'p1', secret: 'sec1' } },
    )
  })

  it('SimpleQuizPlayerScreen auto-joins via participant proof when userName is empty and syncs resolved nickname', async () => {
    mockUtils.participantSecret = 'part-sec-1'
    mockSimpleQuizApi.join.mockResolvedValueOnce({ playerId: 'p2', secret: 'sec2', nickname: 'Мария' })
    mockSimpleQuizApi.state.mockResolvedValueOnce({ status: 'lobby', currentIndex: 0, total: 2 })

    wrapper = mount(SimpleQuizPlayerScreen, mountOpts)
    await flushPromises()

    expect(mockSimpleQuizApi.join).toHaveBeenCalledWith('e1', 'm1', '', '', {
      participantId: 'u1',
      participantSecret: 'part-sec-1',
    })
    expect(mockUtils.setUserName).toHaveBeenCalledWith('Мария')
    expect(wrapper.find('.name-entry-container').exists()).toBe(false)
    expect(wrapper.find('.nickname-display').text()).toBe('Мария')
  })

  it('SimpleQuizPlayerScreen auto-joins in team mode using Teams myName when sessionStorage has no name or secret', async () => {
    mockSimpleQuizApi.state
      .mockResolvedValueOnce({ status: 'lobby', teamSourceModuleId: 'teams-1', teamRoleId: 'team_responder' })
      .mockResolvedValueOnce({ status: 'lobby', currentIndex: 0, total: 2, teamSourceModuleId: 'teams-1', teamRoleId: 'team_responder' })
    mockTeamsActivity.state.mockResolvedValue({
      myTeamId: 'blue',
      myName: 'Анна',
      isDefaultResponder: true,
      teams: [{ id: 'blue', name: 'Blue', color: '#3B82F6', roleSlots: [] }],
    })
    mockSimpleQuizApi.join.mockResolvedValueOnce({ playerId: 'p3', secret: 'sec3', nickname: 'Анна' })

    wrapper = mount(SimpleQuizPlayerScreen, mountOpts)
    await flushPromises()

    expect(mockTeamsActivity.state).toHaveBeenCalledWith('e1', 'teams-1', '', { lite: true })
    expect(mockSimpleQuizApi.join).toHaveBeenCalledWith('e1', 'm1', 'Анна', '', {})
    expect(mockUtils.setUserName).toHaveBeenCalledWith('Анна')
    expect(wrapper.find('.name-entry-container').exists()).toBe(false)
    expect(wrapper.find('.nickname-display').text()).toBe('Анна')
  })

  it('SimpleQuizPlayerScreen falls back to prefilled nickname form with error on 409 conflict and cleanly shows form for new users', async () => {
    mockUtils.userName = 'Дубликат'
    const conflictErr = new Error('Nickname is already taken')
    conflictErr.status = 409
    mockSimpleQuizApi.join.mockRejectedValueOnce(conflictErr)

    wrapper = mount(SimpleQuizPlayerScreen, mountOpts)
    await flushPromises()

    expect(wrapper.find('.name-entry-container').exists()).toBe(true)
    expect(wrapper.find('.nickname-input').element.value).toBe('Дубликат')
    expect(wrapper.find('.error-text').text()).toContain('Nickname is already taken')
    wrapper.unmount()
    wrapper = null

    // Brand-new participant with no stored name, no secret, and no team mode sees a clean form without error.
    mockUtils.userName = ''
    mockSimpleQuizApi.join.mockReset()
    mockSimpleQuizApi.state.mockResolvedValueOnce({ status: 'lobby', teamSourceModuleId: '' })

    wrapper = mount(SimpleQuizPlayerScreen, mountOpts)
    await flushPromises()

    expect(mockSimpleQuizApi.join).not.toHaveBeenCalled()
    expect(wrapper.find('.name-entry-container').exists()).toBe(true)
    expect(wrapper.find('.error-text').exists()).toBe(false)

    mockSimpleQuizApi.join.mockResolvedValueOnce({ playerId: 'p4', secret: 'sec4', nickname: 'Новый' })
    mockSimpleQuizApi.state.mockResolvedValueOnce({ status: 'lobby', currentIndex: 0, total: 1 })
    await wrapper.find('.nickname-input').setValue('Новый')
    await wrapper.find('.join-btn').trigger('click')
    await flushPromises()

    expect(mockUtils.setUserName).toHaveBeenCalledWith('Новый')
    expect(wrapper.find('.nickname-display').text()).toBe('Новый')
  })

  it('SimpleQuizPlayerScreen shows team results as the actor and keeps per-question details collapsed until asked', async () => {
    localStorage.setItem('sq-identity:e1:m1', JSON.stringify({ playerId: 'p1', secret: 'sec1', nickname: 'Катя' }))
    mockSimpleQuizApi.join.mockResolvedValue({ playerId: 'p1', secret: 'sec1', nickname: 'Катя', reconnected: true })
    mockTeamsActivity.state.mockResolvedValue({
      myTeamId: 'blue',
      myName: 'Катя',
      isDefaultResponder: false,
      teams: [
        { id: 'blue', name: 'Blue Team', color: '#3B82F6', roleSlots: [] },
        { id: 'red', name: 'Red Team', color: '#EF4444', roleSlots: [] },
      ],
    })
    mockSimpleQuizApi.state.mockResolvedValue({
      status: 'results_published',
      currentIndex: 2,
      total: 3,
      teamSourceModuleId: 'teams-1',
      teamRoleId: '',
    })
    mockSimpleQuizApi.results.mockResolvedValue({
      teamMode: true,
      teams: [
        { teamId: 'blue', nickname: 'Blue Team', color: '#3B82F6', totalScore: 15, perQuestion: [
          { questionIndex: 0, verdict: 'right', pointsEarned: 10 },
          { questionIndex: 1, verdict: 'wrong', pointsEarned: 0 },
          { questionIndex: 2, verdict: 'missing', pointsEarned: 0 },
        ] },
        { teamId: 'red', nickname: 'Red Team', color: '#EF4444', totalScore: 7, perQuestion: [
          { questionIndex: 0, verdict: 'missing', pointsEarned: 0 },
          { questionIndex: 1, verdict: 'right', pointsEarned: 7 },
          { questionIndex: 2, verdict: 'missing', pointsEarned: 0 },
        ] },
      ],
      published: { players: [
        { playerId: 'p1', nickname: 'Катя', totalScore: 0, perQuestion: [{ questionIndex: 0, verdict: 'missing', pointsEarned: 0 }] },
        { playerId: 'p9', nickname: 'ResponderRex', totalScore: 15, perQuestion: [] },
      ] },
      me: { playerId: 'p1', nickname: 'Катя', totalScore: 0, perQuestion: [
        { questionIndex: 0, verdict: 'missing', pointsEarned: 0 },
        { questionIndex: 1, verdict: 'missing', pointsEarned: 0 },
        { questionIndex: 2, verdict: 'missing', pointsEarned: 0 },
      ] },
      revealedAnswers: [{ index: 0, text: 'Paris' }],
    })

    wrapper = mount(SimpleQuizPlayerScreen, mountOpts)
    await flushPromises()
    await flushPromises()

    // Headline + leaderboard speak for the team, not the individual phone.
    expect(wrapper.find('.sq-me-name').text()).toContain('Blue Team')
    expect(wrapper.find('.sq-me-score').text()).toContain('15')
    expect(wrapper.find('.sq-leaderboard').text()).toContain('Blue Team')
    expect(wrapper.find('.sq-leaderboard').text()).toContain('Red Team')
    expect(wrapper.find('.sq-leaderboard').text()).not.toContain('ResponderRex')
    // Per-question verdicts and revealed answers stay behind the details toggle.
    expect(wrapper.find('.sq-details').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('Paris')

    await wrapper.find('.sq-details-btn').trigger('click')
    const detailRows = wrapper.findAll('.sq-details .sq-row')
    expect(detailRows).toHaveLength(3)
    expect(detailRows[0].text()).toContain('simple_quiz.player.right')
    expect(detailRows[1].text()).toContain('simple_quiz.player.wrong')
    expect(detailRows[2].text()).toContain('simple_quiz.player.missing')
    expect(wrapper.find('.sq-revealed-list').text()).toContain('Paris')

    expect(wrapper.find('.sq-home-btn').exists()).toBe(true)
  })

  it('SimpleQuizPlayerScreen returns to the event home when the host stops the game instead of showing the entry form', async () => {
    localStorage.setItem('sq-identity:e1:m1', JSON.stringify({ playerId: 'p1', secret: 'sec1', nickname: 'Катя' }))
    mockSimpleQuizApi.join.mockResolvedValue({ playerId: 'p1', secret: 'sec1', nickname: 'Катя', reconnected: true })
    mockSimpleQuizApi.state.mockResolvedValueOnce({ status: 'question_open', currentIndex: 0, total: 2, question: { text: 'Q1', points: 10 } })

    wrapper = mount(SimpleQuizPlayerScreen, mountOpts)
    await flushPromises()
    expect(wrapper.find('.sq-answer-box').exists()).toBe(true)

    mockSimpleQuizApi.state.mockResolvedValueOnce({ status: 'inactive' })
    mockQuizWS.emit('simple:state', {})
    await flushPromises()

    expect(mockRouter.push).toHaveBeenCalledWith({ path: '/event', query: { id: 'e1' } })
    expect(wrapper.find('.name-entry-container').exists()).toBe(false)
    expect(localStorage.getItem('sq-identity:e1:m1')).toBeNull()
  })

  it('SimpleQuizPlayerScreen returns to the main screen from a quick game when the host stops the game', async () => {
    sessionStorage.setItem('currentEvent', JSON.stringify({ id: 'e1', kind: 'quick_game' }))
    localStorage.setItem('sq-identity:e1:m1', JSON.stringify({ playerId: 'p1', secret: 'sec1', nickname: 'Катя' }))
    mockSimpleQuizApi.join.mockResolvedValue({ playerId: 'p1', secret: 'sec1', nickname: 'Катя', reconnected: true })
    mockSimpleQuizApi.state.mockResolvedValueOnce({ status: 'lobby', currentIndex: 0, total: 2 })

    wrapper = mount(SimpleQuizPlayerScreen, mountOpts)
    await flushPromises()

    mockSimpleQuizApi.state.mockResolvedValueOnce({ status: 'inactive' })
    mockQuizWS.emit('simple:state', {})
    await flushPromises()

    expect(mockRouter.push).toHaveBeenCalledWith('/')
    expect(wrapper.find('.name-entry-container').exists()).toBe(false)
  })
})
