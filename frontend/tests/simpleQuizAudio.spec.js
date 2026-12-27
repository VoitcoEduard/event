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
})
