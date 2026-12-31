import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import SimpleQuizProjector from '../src/components/SimpleQuizProjector.vue'

const { wsHandlers, mockQuizWS, mockSimpleQuizApi } = vi.hoisted(() => {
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
      ;(wsHandlers.get(type) || []).slice().forEach((fn) => fn(payload))
    }
  }
  const mockSimpleQuizApi = {
    state: vi.fn(),
    results: vi.fn()
  }
  return { wsHandlers, mockQuizWS, mockSimpleQuizApi }
})

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (k, params) => (params ? `${k}:${JSON.stringify(params)}` : k) })
}))
vi.mock('../src/services/websocket', () => ({ quizWS: mockQuizWS }))
vi.mock('../src/services/simpleQuiz', () => ({ simpleQuizApi: mockSimpleQuizApi }))
vi.mock('../src/services/media', () => ({
  getImageUrl: (id) => `/media/${id}/image`,
  getMediaUrl: (id) => `/media/${id}/file`
}))

let wrapper = null
const OrigAudio = globalThis.Audio

const mountOpts = {
  props: { eventId: 'e1', moduleId: 'm1', pin: '482910', visible: true },
  global: {
    mocks: { $t: (k, params) => (params ? `${k}:${JSON.stringify(params)}` : k) },
    stubs: { AppIcon: true, QRCodeVue: { template: '<div class="qr-stub" :data-value="value"></div>', props: ['value'] } }
  }
}

beforeEach(() => {
  vi.useFakeTimers()
  wsHandlers.clear()
  mockSimpleQuizApi.state.mockReset()
  mockSimpleQuizApi.results.mockReset()
  mockQuizWS.on.mockClear()
  mockQuizWS.off.mockClear()
  globalThis.Audio = vi.fn().mockImplementation(function () {
    return {
      src: '',
      currentTime: 0,
      onended: null,
      onerror: null,
      play: vi.fn(() => Promise.resolve()),
      pause: vi.fn()
    }
  })
})

afterEach(() => {
  wrapper?.unmount()
  wrapper = null
  vi.useRealTimers()
  globalThis.Audio = OrigAudio
})

describe('SimpleQuizProjector', () => {
  it('renders lobby slide with quiz title, PIN, players count, and QR code', async () => {
    mockSimpleQuizApi.state.mockResolvedValue({
      title: 'Audio Riddles',
      status: 'lobby',
      currentIndex: 0,
      total: 5,
      players: 12,
      answeredCount: 0,
      question: null
    })

    wrapper = mount(SimpleQuizProjector, mountOpts)
    await flushPromises()

    expect(wrapper.text()).toContain('Audio Riddles')
    expect(wrapper.text()).toContain('482910')
    expect(wrapper.text()).toContain('12')
    expect(wrapper.find('.qr-stub').attributes('data-value')).toContain('pin=482910')
  })

  it('renders numbered sound tiles (no equalizer) and highlights active + replayed sound in admin-only mode', async () => {
    mockSimpleQuizApi.state.mockResolvedValue({
      title: 'Guess the Sound',
      status: 'question_open',
      currentIndex: 1,
      total: 4,
      players: 10,
      answeredCount: 4,
      audioOutput: 'admin',
      deadlineUnix: 0,
      question: {
        text: 'Which three sounds did you hear?',
        points: 100,
        audioClips: [
          { id: 'c1', mediaId: 'm1', label: 'Intro' },
          { id: 'c2', mediaId: 'm2', label: '' },
          { id: 'c3', mediaId: 'm3', label: 'Finale' }
        ]
      }
    })

    wrapper = mount(SimpleQuizProjector, mountOpts)
    await flushPromises()

    expect(wrapper.text()).toContain('Guess the Sound')
    expect(wrapper.text()).toContain('Which three sounds did you hear?')
    expect(wrapper.text()).toContain('2 / 4')
    expect(wrapper.find('.sq-eq-bars').exists()).toBe(false)

    const tiles = wrapper.findAll('.sq-clip-tile')
    expect(tiles).toHaveLength(3)
    expect(tiles[0].find('.sq-clip-index').text()).toBe('1')
    expect(tiles[1].find('.sq-clip-index').text()).toBe('2')
    expect(tiles[2].find('.sq-clip-index').text()).toBe('3')
    expect(tiles[0].text()).toContain('Intro')
    expect(tiles[2].text()).toContain('Finale')

    // Admin plays sound 2 (index 1)
    mockQuizWS.emit('simple:audio', { action: 'play', questionIndex: 1, clipIndex: 1 })
    await flushPromises()

    let updatedTiles = wrapper.findAll('.sq-clip-tile')
    expect(updatedTiles[1].classes()).toContain('is-active')
    expect(updatedTiles[1].classes()).not.toContain('is-replay')
    expect(wrapper.find('.sq-side-audio-num').text()).toBe('2')

    // Admin stops
    mockQuizWS.emit('simple:audio', { action: 'stop', questionIndex: 1, clipIndex: 0 })
    await flushPromises()

    updatedTiles = wrapper.findAll('.sq-clip-tile')
    expect(updatedTiles[1].classes()).not.toContain('is-active')
    expect(updatedTiles[1].classes()).toContain('is-played')

    // Admin repeats sound 2 (index 1) -> replay state must be visible!
    mockQuizWS.emit('simple:audio', { action: 'play', questionIndex: 1, clipIndex: 1 })
    await flushPromises()

    updatedTiles = wrapper.findAll('.sq-clip-tile')
    expect(updatedTiles[1].classes()).toContain('is-active')
    expect(updatedTiles[1].classes()).toContain('is-replay')
    expect(wrapper.find('.sq-audio-panel').classes()).toContain('is-replay')
    expect(wrapper.text()).toContain('simple_quiz.projector.playing_replay_of')
  })

  it('tracks replay when projector plays audio directly', async () => {
    mockSimpleQuizApi.state.mockResolvedValue({
      title: 'Sound Quiz',
      status: 'question_open',
      currentIndex: 0,
      total: 2,
      players: 5,
      answeredCount: 1,
      audioOutput: 'projector',
      question: {
        text: '',
        points: 50,
        audioClips: [
          { id: 'c1', mediaId: 'm1', label: 'First' },
          { id: 'c2', mediaId: 'm2', label: 'Second' }
        ]
      }
    })

    wrapper = mount(SimpleQuizProjector, mountOpts)
    await flushPromises()

    mockQuizWS.emit('simple:audio', { action: 'play_all', questionIndex: 0, clipIndex: 0 })
    await flushPromises()
    expect(wrapper.findAll('.sq-clip-tile')[0].classes()).toContain('is-active')
    expect(wrapper.findAll('.sq-clip-tile')[0].classes()).not.toContain('is-replay')

    mockQuizWS.emit('simple:audio', { action: 'play', questionIndex: 0, clipIndex: 0 })
    await flushPromises()
    expect(wrapper.findAll('.sq-clip-tile')[0].classes()).toContain('is-replay')
  })

  it('renders grading slide with total progress and per-question pills', async () => {
    mockSimpleQuizApi.state.mockResolvedValue({
      title: 'Final Round',
      status: 'waiting_grading',
      currentIndex: 1,
      total: 2,
      players: 8,
      answeredCount: 8,
      progress: [
        { questionIndex: 0, received: 8, graded: 8, reviewLater: 0 },
        { questionIndex: 1, received: 8, graded: 5, reviewLater: 1 }
      ]
    })

    wrapper = mount(SimpleQuizProjector, mountOpts)
    await flushPromises()

    expect(wrapper.text()).toContain('simple_quiz.projector.phase_grading')
    expect(wrapper.text()).toContain('simple_quiz.projector.grading')
    expect(wrapper.text()).toContain('{"received":16,"graded":13}')
    const pills = wrapper.findAll('.sq-grading-pill')
    expect(pills).toHaveLength(2)
    expect(pills[0].classes()).toContain('is-done')
    expect(pills[1].classes()).not.toContain('is-done')
  })

  it('renders results podium for 3+ players and remaining rows', async () => {
    mockSimpleQuizApi.state.mockResolvedValue({
      title: 'Winners',
      status: 'results_published',
      currentIndex: 2,
      total: 3,
      players: 4
    })
    mockSimpleQuizApi.results.mockResolvedValue({
      published: {
        players: [
          { playerId: 'p1', nickname: 'Alice', totalScore: 300 },
          { playerId: 'p2', nickname: 'Bob', totalScore: 200 },
          { playerId: 'p3', nickname: 'Cara', totalScore: 150 },
          { playerId: 'p4', nickname: 'Dan', totalScore: 50 }
        ]
      }
    })

    wrapper = mount(SimpleQuizProjector, mountOpts)
    await flushPromises()

    expect(wrapper.find('.sq-podium-1').text()).toContain('Alice')
    expect(wrapper.find('.sq-podium-2').text()).toContain('Bob')
    expect(wrapper.find('.sq-podium-3').text()).toContain('Cara')
    const rows = wrapper.findAll('.sq-lb-row')
    expect(rows).toHaveLength(1)
    expect(rows[0].text()).toContain('Dan')
    expect(rows[0].text()).toContain('4')
  })

  it('shows teams instead of responders on the results podium in team mode', async () => {
    mockSimpleQuizApi.state.mockResolvedValue({
      title: 'Team Quiz',
      status: 'results_published',
      currentIndex: 2,
      total: 3,
      players: 4
    })
    mockSimpleQuizApi.results.mockResolvedValue({
      teamMode: true,
      teams: [
        { teamId: 'blue', nickname: 'Blue Team', totalScore: 300 },
        { teamId: 'red', nickname: 'Red Team', totalScore: 200 },
        { teamId: 'green', nickname: 'Green Team', totalScore: 150 }
      ],
      published: {
        players: [
          { playerId: 'p1', nickname: 'Alice (responder)', totalScore: 300 },
          { playerId: 'p2', nickname: 'Bob (responder)', totalScore: 200 }
        ]
      }
    })

    wrapper = mount(SimpleQuizProjector, mountOpts)
    await flushPromises()

    expect(wrapper.find('.sq-podium-1').text()).toContain('Blue Team')
    expect(wrapper.find('.sq-podium-2').text()).toContain('Red Team')
    expect(wrapper.find('.sq-podium-3').text()).toContain('Green Team')
    expect(wrapper.text()).not.toContain('(responder)')
  })

  it('advances admin-only play_all sequence, marks all replayed clips on repeat, and ignores stale pending commands on lock', async () => {
    mockSimpleQuizApi.state.mockResolvedValue({
      title: 'Admin Audio',
      status: 'question_open',
      currentIndex: 0,
      total: 2,
      players: 6,
      answeredCount: 2,
      audioOutput: 'admin',
      question: {
        text: 'Listen',
        points: 50,
        audioClips: [
          { id: 'c1', mediaId: 'm1', label: 'A' },
          { id: 'c2', mediaId: 'm2', label: 'B' }
        ]
      }
    })

    wrapper = mount(SimpleQuizProjector, mountOpts)
    await flushPromises()

    // First play_all: 0 -> 1 -> stop
    mockQuizWS.emit('simple:audio', { action: 'play_all', questionIndex: 0, clipIndex: 0 })
    await flushPromises()
    expect(wrapper.findAll('.sq-clip-tile')[0].classes()).toContain('is-active')
    expect(wrapper.findAll('.sq-clip-tile')[0].classes()).not.toContain('is-replay')

    mockQuizWS.emit('simple:audio', { action: 'play_all', questionIndex: 0, clipIndex: 1 })
    await flushPromises()
    expect(wrapper.findAll('.sq-clip-tile')[0].classes()).toContain('is-played')
    expect(wrapper.findAll('.sq-clip-tile')[1].classes()).toContain('is-active')
    expect(wrapper.findAll('.sq-clip-tile')[1].classes()).not.toContain('is-replay')

    mockQuizWS.emit('simple:audio', { action: 'stop', questionIndex: 0, clipIndex: 0 })
    await flushPromises()
    expect(wrapper.findAll('.sq-clip-tile')[1].classes()).toContain('is-played')

    // Second play_all: BOTH clip 0 and clip 1 must be labeled replay!
    mockQuizWS.emit('simple:audio', { action: 'play_all', questionIndex: 0, clipIndex: 0 })
    await flushPromises()
    expect(wrapper.findAll('.sq-clip-tile')[0].classes()).toContain('is-replay')

    mockQuizWS.emit('simple:audio', { action: 'play_all', questionIndex: 0, clipIndex: 1 })
    await flushPromises()
    expect(wrapper.findAll('.sq-clip-tile')[1].classes()).toContain('is-replay')

    // Out-of-range clipIndex is ignored
    mockQuizWS.emit('simple:audio', { action: 'play', questionIndex: 0, clipIndex: 99 })
    await flushPromises()
    expect(wrapper.find('.sq-side-audio-num').text()).toBe('2')

    // Pending command queued for Q1 must NOT resurrect when locking Q0
    mockQuizWS.emit('simple:audio', { action: 'play', questionIndex: 1, clipIndex: 0 })
    mockSimpleQuizApi.state.mockResolvedValue({
      title: 'Admin Audio',
      status: 'answers_locked',
      currentIndex: 0,
      total: 2,
      players: 6,
      answeredCount: 6,
      audioOutput: 'admin',
      question: { text: 'Listen', points: 50, audioClips: [{ id: 'c1', mediaId: 'm1' }, { id: 'c2', mediaId: 'm2' }] }
    })
    mockQuizWS.emit('simple:state', {})
    await flushPromises()
    expect(wrapper.find('.sq-side-audio-card').exists()).toBe(false)
  })

  it('auto-plays audio once on question_open transition and skips initial load, duplicate refresh, and resume from pause', async () => {
    const audioClips = [{ id: 'c1', mediaId: 'm1', label: 'Intro' }]
    mockSimpleQuizApi.state.mockResolvedValue({
      title: 'Auto Play',
      status: 'question_open',
      currentIndex: 0,
      total: 2,
      players: 3,
      answeredCount: 0,
      audioOutput: 'projector',
      autoPlayAudio: true,
      question: { text: 'Listen', points: 50, audioClips }
    })

    // Initial mid-question load must NOT auto-play
    wrapper = mount(SimpleQuizProjector, mountOpts)
    await flushPromises()
    expect(globalThis.Audio).toHaveBeenCalledTimes(0)

    // Transition to paused -> question_open must NOT auto-play
    mockSimpleQuizApi.state.mockResolvedValue({
      title: 'Auto Play',
      status: 'paused',
      currentIndex: 0,
      total: 2,
      players: 3,
      answeredCount: 0,
      audioOutput: 'projector',
      autoPlayAudio: true,
      question: null
    })
    mockQuizWS.emit('simple:state', {})
    await flushPromises()

    mockSimpleQuizApi.state.mockResolvedValue({
      title: 'Auto Play',
      status: 'question_open',
      currentIndex: 0,
      total: 2,
      players: 3,
      answeredCount: 0,
      audioOutput: 'projector',
      autoPlayAudio: true,
      question: { text: 'Listen', points: 50, audioClips }
    })
    mockQuizWS.emit('simple:state', {})
    await flushPromises()
    expect(globalThis.Audio).toHaveBeenCalledTimes(0)

    // Advancing to Q2 (new index) auto-plays once
    mockSimpleQuizApi.state.mockResolvedValue({
      title: 'Auto Play',
      status: 'question_open',
      currentIndex: 1,
      total: 2,
      players: 3,
      answeredCount: 0,
      audioOutput: 'projector',
      autoPlayAudio: true,
      question: { text: 'Listen 2', points: 50, audioClips }
    })
    mockQuizWS.emit('simple:state', {})
    await flushPromises()
    expect(globalThis.Audio).toHaveBeenCalledTimes(1)

    // Duplicate refresh on same open question must NOT re-trigger
    mockQuizWS.emit('simple:state', {})
    await flushPromises()
    expect(globalThis.Audio).toHaveBeenCalledTimes(1)

    // Matching host play_all right after self-autoplay is deduplicated (no double start or false replay)
    mockQuizWS.emit('simple:audio', { action: 'play_all', questionIndex: 1, clipIndex: 0 })
    await flushPromises()
    expect(wrapper.findAll('.sq-clip-tile')[0].classes()).not.toContain('is-replay')
  })
})
