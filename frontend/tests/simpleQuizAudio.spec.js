import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { ref } from 'vue'
import { validateQuizQuestion } from '../src/utils/quizValidation'
import { useSimpleQuizAudio } from '../src/composables/useSimpleQuizAudio'

describe('Simple Quiz Audio validation', () => {
  it('accepts an audio-only simple_text question', () => {
    const errors = validateQuizQuestion(
      {
        type: 'simple_text',
        text: '',
        imageId: null,
        audioClips: [{ id: 'c1', mediaId: 'media-1', label: 'Intro' }],
        scoringConfig: { maxPoints: 100 }
      },
      0,
      { mode: 'simple_quiz' }
    )
    expect(errors).toEqual([])
  })

  it('rejects a simple_text question with no text, image, or audio', () => {
    const errors = validateQuizQuestion(
      {
        type: 'simple_text',
        text: '   ',
        imageId: null,
        audioClips: [],
        scoringConfig: { maxPoints: 100 }
      },
      0,
      { mode: 'simple_quiz' }
    )
    expect(errors.some((e) => e.field === 'text')).toBe(true)
  })
})

describe('useSimpleQuizAudio', () => {
  let instances = []
  let playImpl = null
  const OrigAudio = globalThis.Audio

  beforeEach(() => {
    vi.useFakeTimers()
    instances = []
    playImpl = () => Promise.resolve(undefined)
    globalThis.Audio = vi.fn().mockImplementation(function (src = '') {
      const el = {
        src,
        currentTime: 0,
        onended: null,
        onerror: null,
        play: vi.fn(() => playImpl(el)),
        pause: vi.fn()
      }
      instances.push(el)
      return el
    })
  })

  afterEach(() => {
    vi.useRealTimers()
    globalThis.Audio = OrigAudio
  })

  it('reuses one audio element to play clips sequentially with a gap and stops cleanly', () => {
    const clips = ref([
      { id: 'c1', mediaId: 'm1', label: 'Clip 1' },
      { id: 'c2', mediaId: 'm2', label: 'Clip 2' }
    ])
    const shouldPlay = ref(true)
    const audio = useSimpleQuizAudio({ clips, shouldPlay, gapMs: 1000 })

    audio.playAll(0)
    expect(audio.isPlaying.value).toBe(true)
    expect(audio.activeClipIndex.value).toBe(0)
    expect(instances).toHaveLength(1)
    expect(instances[0].src).toContain('/media/m1/file')

    instances[0].onended()
    vi.advanceTimersByTime(999)
    expect(audio.activeClipIndex.value).toBe(0)

    vi.advanceTimersByTime(1)
    expect(instances).toHaveLength(1)
    expect(audio.activeClipIndex.value).toBe(1)
    expect(instances[0].src).toContain('/media/m2/file')

    instances[0].onended()
    expect(audio.isPlaying.value).toBe(false)
    expect(audio.activeClipIndex.value).toBe(-1)
  })

  it('cancels pending sequence gap when stop() is called mid-gap', () => {
    const clips = ref([
      { id: 'c1', mediaId: 'm1' },
      { id: 'c2', mediaId: 'm2' }
    ])
    const audio = useSimpleQuizAudio({ clips, shouldPlay: ref(true), gapMs: 1000 })

    audio.playAll(0)
    instances[0].onended()
    audio.stop()
    vi.advanceTimersByTime(2000)

    expect(audio.isPlaying.value).toBe(false)
    expect(audio.activeClipIndex.value).toBe(-1)
    expect(instances[0].play).toHaveBeenCalledTimes(1)
  })

  it('does not get stuck in isPlaying=true when shouldPlay is false', () => {
    const clips = ref([{ id: 'c1', mediaId: 'm1' }])
    const audio = useSimpleQuizAudio({ clips, shouldPlay: ref(false) })

    audio.playAll(0)
    expect(audio.isPlaying.value).toBe(false)
    expect(audio.activeClipIndex.value).toBe(-1)
    expect(instances).toHaveLength(0)
  })

  it('handles autoplay rejection, unlockAudio, and ignores stale unlock after stop()', async () => {
    const clips = ref([{ id: 'c1', mediaId: 'm1' }])
    const err = new Error('blocked')
    err.name = 'NotAllowedError'
    playImpl = () => Promise.reject(err)

    const audio = useSimpleQuizAudio({ clips, shouldPlay: ref(true) })
    audio.playClip(0)
    await Promise.resolve()
    await Promise.resolve()

    expect(audio.autoplayBlocked.value).toBe(true)
    expect(audio.isPlaying.value).toBe(false)

    // Unlock resolves after stop() -> must stay stopped
    let resolveUnlock
    playImpl = () => new Promise((resolve) => { resolveUnlock = resolve })
    audio.unlockAudio()
    audio.stop()
    resolveUnlock()
    await Promise.resolve()

    expect(audio.isPlaying.value).toBe(false)
    expect(audio.autoplayBlocked.value).toBe(false)
  })

  it('responds to remote play and stop commands', () => {
    const clips = ref([
      { id: 'c1', mediaId: 'm1' },
      { id: 'c2', mediaId: 'm2' }
    ])
    const shouldPlay = ref(true)
    const audio = useSimpleQuizAudio({ clips, shouldPlay })

    audio.applyRemoteCommand({ action: 'play', clipIndex: 1 })
    expect(audio.isPlaying.value).toBe(true)
    expect(audio.activeClipIndex.value).toBe(1)
    expect(instances[0].src).toContain('/media/m2/file')

    audio.applyRemoteCommand({ action: 'stop' })
    expect(audio.isPlaying.value).toBe(false)
    expect(audio.activeClipIndex.value).toBe(-1)
    expect(instances[0].pause).toHaveBeenCalled()
  })

  it('uses a short 45ms default gap between sequential clips', () => {
    const clips = ref([
      { id: 'c1', mediaId: 'm1' },
      { id: 'c2', mediaId: 'm2' },
      { id: 'c3', mediaId: 'm3' }
    ])
    const audio = useSimpleQuizAudio({ clips, shouldPlay: ref(true) })

    audio.playAll(0)
    expect(audio.activeClipIndex.value).toBe(0)

    instances[0].onended()
    vi.advanceTimersByTime(44)
    expect(audio.activeClipIndex.value).toBe(0)

    vi.advanceTimersByTime(1)
    expect(audio.activeClipIndex.value).toBe(1)
    expect(instances[0].src).toContain('/media/m2/file')

    instances[0].onended()
    vi.advanceTimersByTime(45)
    expect(audio.activeClipIndex.value).toBe(2)
    expect(instances[0].src).toContain('/media/m3/file')

    instances[0].onended()
    expect(audio.isPlaying.value).toBe(false)
    expect(audio.activeClipIndex.value).toBe(-1)
  })
})

describe('useSimpleQuizAudio (Web Audio micro-fades & sequencing)', () => {
  const OrigAudio = globalThis.Audio
  const OrigAudioContext = globalThis.AudioContext
  const OrigFetch = globalThis.fetch

  let htmlAudioInstances = []
  let createdSources = []
  let createdGains = []
  let mockCtx = null
  let fetchMock = null
  let durationsByUrl = {}

  function createMockAudioContext(initialState = 'running') {
    const ctx = {
      state: initialState,
      currentTime: 1.0,
      destination: { kind: 'destination' },
      resume: vi.fn(() => {
        ctx.state = 'running'
        return Promise.resolve()
      }),
      close: vi.fn(() => Promise.resolve()),
      decodeAudioData: vi.fn((ab) => {
        const view = new Uint8Array(ab)
        const duration = view.length > 0 ? view[0] / 10 : 1.0
        return Promise.resolve({ duration })
      }),
      createBufferSource: vi.fn(() => {
        const source = {
          buffer: null,
          onended: null,
          connect: vi.fn(),
          disconnect: vi.fn(),
          start: vi.fn(),
          stop: vi.fn()
        }
        createdSources.push(source)
        return source
      }),
      createGain: vi.fn(() => {
        const gainNode = {
          gain: {
            value: 1,
            setValueAtTime: vi.fn(),
            linearRampToValueAtTime: vi.fn(),
            cancelScheduledValues: vi.fn(),
            cancelAndHoldAtTime: vi.fn()
          },
          connect: vi.fn(),
          disconnect: vi.fn()
        }
        createdGains.push(gainNode)
        return gainNode
      })
    }
    return ctx
  }

  async function flushMicrotasks(turns = 20) {
    for (let i = 0; i < turns; i++) {
      await Promise.resolve()
    }
  }

  beforeEach(() => {
    vi.useFakeTimers()
    htmlAudioInstances = []
    createdSources = []
    createdGains = []
    durationsByUrl = {
      m1: 10, // 1.0s
      m2: 15, // 1.5s
      m3: 20  // 2.0s
    }
    mockCtx = createMockAudioContext('running')

    globalThis.AudioContext = vi.fn().mockImplementation(function () {
      return mockCtx
    })

    globalThis.Audio = vi.fn().mockImplementation(function (src = '') {
      const el = {
        src,
        currentTime: 0,
        onended: null,
        onerror: null,
        play: vi.fn(() => Promise.resolve()),
        pause: vi.fn()
      }
      htmlAudioInstances.push(el)
      return el
    })

    fetchMock = vi.fn((url) => {
      const match = Object.keys(durationsByUrl).find((k) => url.includes(`/media/${k}/file`))
      const durDeci = match ? durationsByUrl[match] : 10
      const bytes = new Uint8Array([durDeci])
      return Promise.resolve({
        ok: true,
        status: 200,
        arrayBuffer: () => Promise.resolve(bytes.buffer)
      })
    })
    globalThis.fetch = fetchMock
  })

  afterEach(() => {
    vi.useRealTimers()
    globalThis.Audio = OrigAudio
    globalThis.AudioContext = OrigAudioContext
    globalThis.fetch = OrigFetch
  })

  it('schedules subtle fade-in (35ms) and fade-out (50ms) around every clip', async () => {
    const clips = ref([{ id: 'c1', mediaId: 'm1' }])
    const audio = useSimpleQuizAudio({ clips, shouldPlay: ref(true) })

    audio.playClip(0)
    await flushMicrotasks()

    expect(createdSources).toHaveLength(1)
    expect(createdGains).toHaveLength(1)
    expect(createdSources[0].start).toHaveBeenCalledTimes(1)

    const [startTime, offset] = createdSources[0].start.mock.calls[0]
    expect(startTime).toBeCloseTo(1.005, 5)
    expect(offset).toBe(0)

    const gain = createdGains[0].gain
    expect(gain.setValueAtTime.mock.calls[0][0]).toBe(0)
    expect(gain.setValueAtTime.mock.calls[0][1]).toBeCloseTo(1.005, 5)

    expect(gain.linearRampToValueAtTime.mock.calls[0][0]).toBe(1)
    expect(gain.linearRampToValueAtTime.mock.calls[0][1]).toBeCloseTo(1.04, 5)

    expect(gain.setValueAtTime.mock.calls[1][0]).toBe(1)
    expect(gain.setValueAtTime.mock.calls[1][1]).toBeCloseTo(1.955, 5)

    expect(gain.linearRampToValueAtTime.mock.calls[1][0]).toBe(0)
    expect(gain.linearRampToValueAtTime.mock.calls[1][1]).toBeCloseTo(2.005, 5)
  })

  it('clamps micro-fades proportionally on very short clips so ramps never overlap', async () => {
    mockCtx.decodeAudioData.mockImplementationOnce(() => Promise.resolve({ duration: 0.06 }))
    const clips = ref([{ id: 'c1', mediaId: 'm1' }])
    const audio = useSimpleQuizAudio({ clips, shouldPlay: ref(true) })

    audio.playClip(0)
    await flushMicrotasks()

    const gain = createdGains[0].gain
    // 40% of 0.06s = 0.024s each
    expect(gain.linearRampToValueAtTime.mock.calls[0][1]).toBeCloseTo(1.005 + 0.024, 5)
    expect(gain.setValueAtTime.mock.calls[1][1]).toBeCloseTo(1.005 + 0.06 - 0.024, 5)
    expect(gain.linearRampToValueAtTime.mock.calls[1][1]).toBeCloseTo(1.005 + 0.06, 5)
  })

  it('fades out smoothly on stop() and plays 3 clips with a 45ms gap plus instant cached replay', async () => {
    const clips = ref([
      { id: 'c1', mediaId: 'm1' },
      { id: 'c2', mediaId: 'm2' },
      { id: 'c3', mediaId: 'm3' }
    ])
    const audio = useSimpleQuizAudio({ clips, shouldPlay: ref(true) })

    audio.playAll(0)
    await flushMicrotasks()

    expect(audio.activeClipIndex.value).toBe(0)
    expect(createdSources).toHaveLength(1)
    // Preloaded remaining clips in sequence
    expect(fetchMock).toHaveBeenCalledTimes(3)

    // Clip 1 ends -> 45ms gap -> Clip 2 starts synchronously from decoded cache
    createdSources[0].onended()
    vi.advanceTimersByTime(44)
    expect(createdSources).toHaveLength(1)

    vi.advanceTimersByTime(1)
    expect(audio.activeClipIndex.value).toBe(1)
    expect(createdSources).toHaveLength(2)

    // Clip 2 ends -> 45ms gap -> Clip 3 starts
    createdSources[1].onended()
    vi.advanceTimersByTime(45)
    expect(audio.activeClipIndex.value).toBe(2)
    expect(createdSources).toHaveLength(3)

    // Interrupt Clip 3 to repeat Clip 2 -> old clip fades out over 25ms, Clip 2 replays from cache without re-fetching
    mockCtx.currentTime = 4.2
    audio.playClip(1)
    expect(createdGains[2].gain.cancelAndHoldAtTime).toHaveBeenCalledWith(4.2)
    const lastRampCall = createdGains[2].gain.linearRampToValueAtTime.mock.calls.at(-1)
    expect(lastRampCall[0]).toBe(0)
    expect(lastRampCall[1]).toBeCloseTo(4.225, 5)
    expect(createdSources[2].stop.mock.calls[0][0]).toBeCloseTo(4.23, 5)

    expect(audio.activeClipIndex.value).toBe(1)
    expect(audio.sequenceMode.value).toBe(false)
    expect(createdSources).toHaveLength(4)
    expect(fetchMock).toHaveBeenCalledTimes(3)
  })

  it('handles suspended AudioContext autoplay block and resumes on unlockAudio()', async () => {
    mockCtx = createMockAudioContext('suspended')
    mockCtx.resume = vi.fn(() => new Promise(() => {})) // simulates browser hanging resume without user gesture

    const clips = ref([{ id: 'c1', mediaId: 'm1' }])
    const audio = useSimpleQuizAudio({ clips, shouldPlay: ref(true) })

    audio.playClip(0)
    vi.advanceTimersByTime(160)
    await flushMicrotasks()

    expect(audio.autoplayBlocked.value).toBe(true)
    expect(audio.isPlaying.value).toBe(false)
    expect(createdSources).toHaveLength(0)

    // User clicks "Enable sound"
    mockCtx.resume = vi.fn(() => {
      mockCtx.state = 'running'
      return Promise.resolve()
    })
    audio.unlockAudio()
    await flushMicrotasks()

    expect(audio.autoplayBlocked.value).toBe(false)
    expect(audio.isPlaying.value).toBe(true)
    expect(createdSources).toHaveLength(1)
  })

  it('falls back to HTMLAudioElement if fetch or decodeAudioData fails', async () => {
    fetchMock.mockRejectedValueOnce(new Error('network error'))
    const clips = ref([{ id: 'c1', mediaId: 'm1' }])
    const audio = useSimpleQuizAudio({ clips, shouldPlay: ref(true) })

    audio.playClip(0)
    await flushMicrotasks()

    expect(createdSources).toHaveLength(0)
    expect(htmlAudioInstances).toHaveLength(1)
    expect(htmlAudioInstances[0].play).toHaveBeenCalledTimes(1)
  })
})
