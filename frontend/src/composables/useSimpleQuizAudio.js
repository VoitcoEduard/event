import { ref, unref, onUnmounted, getCurrentInstance } from 'vue'
import { getMediaUrl } from '../services/media'

const DEFAULT_GAP_MS = 1000

export function useSimpleQuizAudio({ clips, shouldPlay, gapMs = DEFAULT_GAP_MS }) {
  const isPlaying = ref(false)
  const isPaused = ref(false)
  const activeClipIndex = ref(-1)
  const sequenceMode = ref(false)
  const autoplayBlocked = ref(false)

  let audioEl = null
  let gapTimer = null
  let playbackToken = 0

  function clearGapTimer() {
    if (gapTimer) {
      clearTimeout(gapTimer)
      gapTimer = null
    }
  }

  function ensureAudioElement() {
    if (typeof Audio === 'undefined') return null
    if (!audioEl) {
      audioEl = new Audio()
    }
    return audioEl
  }

  function resetAudioElement() {
    clearGapTimer()
    if (audioEl) {
      audioEl.onended = null
      audioEl.onerror = null
      try {
        audioEl.pause()
        audioEl.currentTime = 0
      } catch {  }
    }
  }

  function stop() {
    playbackToken++
    resetAudioElement()
    isPlaying.value = false
    isPaused.value = false
    activeClipIndex.value = -1
    sequenceMode.value = false
    autoplayBlocked.value = false
  }

  function pause() {
    clearGapTimer()
    if (!isPlaying.value && !isPaused.value) return
    if (audioEl) {
      try {
        audioEl.pause()
      } catch {  }
    }
    isPlaying.value = false
    isPaused.value = true
  }

  function startClip(index, isSeq) {
    const list = unref(clips) || []
    if (index < 0 || index >= list.length) {
      stop()
      return
    }
    const clip = list[index]
    const url = clip?.mediaId ? getMediaUrl(clip.mediaId) : null
    if (!url) {
      stop()
      return
    }

    if (!unref(shouldPlay)) {
      stop()
      return
    }

    const el = ensureAudioElement()
    if (!el) {
      stop()
      return
    }

    const token = ++playbackToken
    resetAudioElement()
    activeClipIndex.value = index
    sequenceMode.value = isSeq
    autoplayBlocked.value = false

    el.src = url
    el.onended = () => {
      if (token !== playbackToken) return
      if (sequenceMode.value && index + 1 < (unref(clips) || []).length) {
        clearGapTimer()
        gapTimer = setTimeout(() => {
          if (token !== playbackToken) return
          startClip(index + 1, true)
        }, gapMs)
      } else {
        stop()
      }
    }
    el.onerror = () => {
      if (token !== playbackToken) return
      stop()
    }

    isPlaying.value = true
    isPaused.value = false

    const playPromise = el.play()
    if (playPromise && typeof playPromise.catch === 'function') {
      playPromise.catch((err) => {
        if (token !== playbackToken || el !== audioEl) return
        if (err && (err.name === 'NotAllowedError' || err.name === 'AbortError')) {
          autoplayBlocked.value = true
          isPlaying.value = false
          isPaused.value = true
        } else {
          stop()
        }
      })
    }
  }

  function playClip(index = 0) {
    startClip(index, false)
  }

  function playAll(startIndex = 0) {
    startClip(startIndex, true)
  }

  function unlockAudio() {
    if (!audioEl || !unref(shouldPlay)) {
      autoplayBlocked.value = false
      return
    }
    const token = playbackToken
    const el = audioEl
    const playPromise = el.play()
    if (playPromise && typeof playPromise.then === 'function') {
      playPromise
        .then(() => {
          if (token !== playbackToken || el !== audioEl) return
          autoplayBlocked.value = false
          isPlaying.value = true
          isPaused.value = false
        })
        .catch(() => {
          if (token !== playbackToken || el !== audioEl) return
          autoplayBlocked.value = true
        })
    } else {
      if (token !== playbackToken || el !== audioEl) return
      autoplayBlocked.value = false
      isPlaying.value = true
      isPaused.value = false
    }
  }

  function applyRemoteCommand(cmd) {
    if (!cmd || typeof cmd !== 'object') return
    switch (cmd.action) {
      case 'play':
        playClip(Number.isInteger(cmd.clipIndex) ? cmd.clipIndex : 0)
        break
      case 'play_all':
        playAll(Number.isInteger(cmd.clipIndex) ? cmd.clipIndex : 0)
        break
      case 'pause':
        pause()
        break
      case 'stop':
        stop()
        break
      default:
        break
    }
  }

  if (getCurrentInstance()) {
    onUnmounted(() => {
      stop()
      audioEl = null
    })
  }

  return {
    isPlaying,
    isPaused,
    activeClipIndex,
    sequenceMode,
    autoplayBlocked,
    playClip,
    playAll,
    pause,
    stop,
    unlockAudio,
    applyRemoteCommand
  }
}
