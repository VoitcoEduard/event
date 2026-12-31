import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import SupplyHuntPlayerScreen from '../src/views/SupplyHuntPlayerScreen.vue'
import { questionCache } from '../src/utils/questionCache'

const { wsHandlers, mockQuizWS, mockSignalQueue, rightsControl } = vi.hoisted(() => {
  const wsHandlers = new Map()
  const mockQuizWS = {
    on: vi.fn((type, fn) => {
      if (!wsHandlers.has(type)) wsHandlers.set(type, [])
      wsHandlers.get(type).push(fn)
    }),
    emit(type, payload) {
      ;(wsHandlers.get(type) || []).slice().forEach(fn => fn(payload))
    },
    send: vi.fn(),
    connect: vi.fn(),
    disconnect: vi.fn(),
    clearHandlers: vi.fn(() => wsHandlers.clear()),
  }
  const mockSignalQueue = { enqueue: vi.fn(), clear: vi.fn(), settle: vi.fn() }
  // scanner=true mounts the screen as a verse scanner for a team,
  // scanner=false mounts it as the (solo) quiz responder.
  const rightsControl = { scanner: false }
  return { wsHandlers, mockQuizWS, mockSignalQueue, rightsControl }
})

vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { eventId: 'e1', moduleId: 'm1' } }),
  useRouter: () => ({ push: vi.fn() }),
}))

vi.mock('../src/services/websocket', () => ({ quizWS: mockQuizWS }))
vi.mock('../src/utils/signalQueue', () => ({ signalQueue: mockSignalQueue }))
vi.mock('../src/utils', () => ({
  API_BASE_URL: 'http://api.test',
  getUserId: () => 'u1',
  getUserName: () => 'Alice',
  setUserName: vi.fn(),
  newUUID: () => '00000000-0000-4000-8000-000000000001',
}))

vi.mock('../src/composables/useTeamModeRights.js', async () => {
  const { ref } = await import('vue')
  return {
    useTeamModeRights: () => {
      const scanner = rightsControl.scanner
      return {
      hasTeam: ref(scanner),
      teamId: ref(scanner ? 't1' : ''),
      teamName: ref(scanner ? 'Team 1' : ''),
      teamColor: ref(''),
      myName: ref('Alice'),
      isResponder: ref(!scanner),
      responderName: ref(''),
      claiming: ref(false),
      rightsLoaded: ref(true),
      actionError: ref(''),
      claim: vi.fn(async () => true),
      release: vi.fn(async () => true),
      refresh: vi.fn(async () => true),
      applyServerContext: vi.fn(),
      }
    },
  }
})

let scanPostImpl = null

function mockFetch() {
  global.fetch = vi.fn(async (url, opts = {}) => {
    const u = String(url)
    if (u.includes('/supply-hunt/player-scan')) {
      if (scanPostImpl) return scanPostImpl(opts)
      return {
        ok: true,
        status: 200,
        json: async () => ({
          scan: { code: '23K', category: 'true', reference: 'Иов 1:1', text: 'text' },
          scans: [],
          summary: { totalCards: 1, validCount: 1, distortedCount: 0, quoteCount: 0, score: 5 },
        }),
      }
    }
    if (u.includes('/supply-hunt/player-scans')) {
      return {
        ok: true,
        status: 200,
        json: async () => ({
          scans: [],
          summary: { totalCards: 0, validCount: 0, distortedCount: 0, quoteCount: 0, score: 0 },
        }),
      }
    }
    // /supply-hunt/state — no team source module: solo responder mode
    return { ok: true, status: 200, json: async () => ({}) }
  })
}

const mountOpts = {
  global: {
    mocks: { $t: (key) => key, $i18n: { locale: 'en' } },
    stubs: { AppIcon: true },
  },
}

let wrapper = null

beforeEach(() => {
  questionCache.clear()
  wsHandlers.clear()
  scanPostImpl = null
  rightsControl.scanner = false
  mockQuizWS.connect.mockClear()
  mockQuizWS.disconnect.mockClear()
  mockQuizWS.send.mockClear()
  mockSignalQueue.enqueue.mockClear()
  mockFetch()
})

afterEach(() => {
  wrapper?.unmount()
  wrapper = null
  questionCache.clear()
  vi.restoreAllMocks()
})

describe('SupplyHuntPlayerScreen quiz responder', () => {
  it('shows answer buttons for the current question and submits the chosen answer', async () => {
    wrapper = mount(SupplyHuntPlayerScreen, mountOpts)
    await flushPromises()

    mockQuizWS.emit('cmd:state', { state: 'question-active', currentIndex: 0, runId: 'run-1', timeLimit: 15 })
    mockQuizWS.emit('data:batch', {
      batchIndex: 0,
      totalBatches: 1,
      startIndex: 0,
      runId: 'run-1',
      questions: [{ id: 'q1', type: 'classic', text: 'Какой стих верный?', answers: ['Ответ А', 'Ответ Б'] }],
    })
    await flushPromises()

    const buttons = wrapper.findAll('.shp-ans-btn')
    expect(buttons.length).toBe(2)
    expect(buttons[0].attributes('disabled')).toBeUndefined()
    expect(wrapper.text()).toContain('Какой стих верный?')

    await buttons[1].trigger('click')
    expect(mockSignalQueue.enqueue).toHaveBeenCalledTimes(1)
    expect(mockSignalQueue.enqueue.mock.calls[0][0]).toMatchObject({ questionIndex: 0, answerIndex: 1 })
  })
})

describe('SupplyHuntPlayerScreen role strip', () => {
  it('shows the neutral strip in the lobby and the role bar only while a restricted question is live', async () => {
    wrapper = mount(SupplyHuntPlayerScreen, mountOpts)
    await flushPromises()

    // No role distribution yet (lobby): neutral strip, no basin claim.
    expect(wrapper.text()).toContain('Вперёд за стихами!')
    expect(wrapper.text()).not.toContain('К ТАЗИКУ БЕГУТ')
    expect(wrapper.text()).not.toContain('Все должности')

    // A concrete-roles schedule rule arrives, but the quiz has not started:
    // still neutral, the restriction is not announced ahead of the question.
    mockQuizWS.emit('supply_hunt:state', {
      roleSchedule: [{ id: 'r1', fromQuestion: 1, toQuestion: 6, roles: ['Плотник', 'Певчий'] }],
    })
    await flushPromises()
    expect(wrapper.text()).toContain('Вперёд за стихами!')
    expect(wrapper.text()).not.toContain('К ТАЗИКУ БЕГУТ')

    // The restricted question goes live: the role bar appears.
    mockQuizWS.emit('cmd:state', { state: 'question-active', currentIndex: 0, runId: 'run-1', timeLimit: 15 })
    mockQuizWS.emit('data:batch', {
      batchIndex: 0,
      totalBatches: 1,
      startIndex: 0,
      runId: 'run-1',
      questions: [{ id: 'q1', type: 'classic', text: 'Вопрос', answers: ['А', 'Б'] }],
    })
    await flushPromises()
    expect(wrapper.text()).toContain('К ТАЗИКУ БЕГУТ:')
    expect(wrapper.text()).toContain('Плотник и Певчий')
    expect(wrapper.text()).not.toContain('Вперёд за стихами!')
  })

  it('shows the neutral strip during a live question when the rule allows all roles', async () => {
    wrapper = mount(SupplyHuntPlayerScreen, mountOpts)
    await flushPromises()

    mockQuizWS.emit('supply_hunt:state', {
      roleSchedule: [{ id: 'r11', fromQuestion: 1, toQuestion: 0, roles: ['Все должности'], label: 'Все должности' }],
    })
    mockQuizWS.emit('cmd:state', { state: 'question-active', currentIndex: 0, runId: 'run-1', timeLimit: 15 })
    mockQuizWS.emit('data:batch', {
      batchIndex: 0,
      totalBatches: 1,
      startIndex: 0,
      runId: 'run-1',
      questions: [{ id: 'q1', type: 'classic', text: 'Вопрос', answers: ['А', 'Б'] }],
    })
    await flushPromises()
    expect(wrapper.findAll('.shp-ans-btn').length).toBe(2)
    expect(wrapper.text()).toContain('Вперёд за стихами!')
    expect(wrapper.text()).not.toContain('К ТАЗИКУ БЕГУТ')
  })
})

describe('SupplyHuntPlayerScreen verse scanner input', () => {
  it('keeps the code input enabled and focused while a scan request is in flight', async () => {
    rightsControl.scanner = true
    let resolveScan
    scanPostImpl = () => new Promise((resolve) => { resolveScan = resolve })

    wrapper = mount(SupplyHuntPlayerScreen, mountOpts)
    await flushPromises()

    const input = wrapper.find('#shp-code-input')
    expect(input.exists()).toBe(true)

    await input.setValue('23k')
    await flushPromises()

    // The auto-submit fired for the normalized code, but the input itself
    // must stay enabled: disabling the focused input dismisses the mobile
    // keyboard and programmatic refocus cannot reopen it.
    const scanCalls = global.fetch.mock.calls.filter(([u]) => String(u).includes('/player-scan'))
    expect(scanCalls.length).toBeGreaterThan(0)
    expect(JSON.parse(scanCalls.at(-1)[1].body)).toEqual({ code: '23K' })
    expect(input.element.disabled).toBe(false)

    resolveScan({
      ok: true,
      status: 200,
      json: async () => ({
        scan: { code: '23K', category: 'true', reference: 'Иов 1:1', text: 'text' },
        scans: [],
        summary: { totalCards: 1, validCount: 1, distortedCount: 0, quoteCount: 0, score: 5 },
      }),
    })
    await flushPromises()
  })

  it('renders the scoring formula with a zero quote penalty as plain 0, not −0', async () => {
    rightsControl.scanner = true
    wrapper = mount(SupplyHuntPlayerScreen, mountOpts)
    await flushPromises()

    mockQuizWS.emit('supply_hunt:state', {
      scoring: { validPoints: 20, distortedPenalty: 1, quotePenalty: 0, allowNegative: false },
    })
    await flushPromises()

    expect(wrapper.text()).toContain('Верный: +20')
    expect(wrapper.text()).toContain('Искажённый: −1')
    expect(wrapper.text()).toContain('Цитата: 0')
    expect(wrapper.text()).not.toContain('−0')
  })

  it('does not rewrite the input value or auto-submit while IME composition is active', async () => {
    rightsControl.scanner = true
    wrapper = mount(SupplyHuntPlayerScreen, mountOpts)
    await flushPromises()

    const input = wrapper.find('#shp-code-input')
    await input.trigger('compositionstart')
    await input.setValue('23k')
    await flushPromises()

    // Mid-composition the raw value stays untouched so mobile keyboards
    // (iOS Safari, Firefox) do not lose the IME session.
    expect(input.element.value).toBe('23k')
    const scanCallsBefore = global.fetch.mock.calls.filter(([u]) => String(u).includes('/player-scan'))
    expect(scanCallsBefore.length).toBe(0)

    await input.trigger('compositionend')
    await flushPromises()
    const scanCalls = global.fetch.mock.calls.filter(([u]) => String(u).includes('/player-scan'))
    expect(scanCalls.length).toBe(1)
    expect(JSON.parse(scanCalls[0][1].body)).toEqual({ code: '23K' })
  })
})
