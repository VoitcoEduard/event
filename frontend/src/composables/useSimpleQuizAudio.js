import { ref, unref, watch, onUnmounted, getCurrentInstance } from 'vue'
import { getMediaUrl } from '../services/media'

const DEFAULT_GAP_MS = 45
const DEFAULT_FADE_IN_MS = 35
const DEFAULT_FADE_OUT_MS = 50
const DEFAULT_STOP_FADE_MS = 25
const START_LOOKAHEAD_SEC = 0.005
const RESUME_TIMEOUT_MS = 150
const MAX_CACHED_BUFFERS = 24

function getAudioContextCtor() {
  if (typeof globalThis === 'undefined') return null
  return globalThis.AudioContext || globalThis.webkitAudioContext || null
}

function setBoundedCache(map, key, value, max = MAX_CACHED_BUFFERS) {
  if (map.has(key)) map.delete(key)
  map.set(key, value)
  while (map.size > max) {
    const oldest = map.keys().next().value
    map.delete(oldest)
  }
}

function scheduleClipEnvelope(gainParam, startTime, duration, fadeInSec, fadeOutSec) {
  const safeDur = Math.max(0, Number.isFinite(duration) ? duration : 0)
  const maxEdge = safeDur * 0.4
  const actualFadeIn = Math.min(Math.max(0, fadeInSec), maxEdge)
  const actualFadeOut = Math.min(Math.max(0, fadeOutSec), maxEdge)
  const endTime = startTime + safeDur

  gainParam.setValueAtTime(0, startTime)
  if (actualFadeIn > 0) {
    gainParam.linearRampToValueAtTime(1, startTime + actualFadeIn)
  } else {
    gainParam.setValueAtTime(1, startTime)
  }

  if (actualFadeOut > 0 && safeDur > 0) {
    const fadeOutStart = Math.max(startTime + actualFadeIn, endTime - actualFadeOut)
    gainParam.setValueAtTime(1, fadeOutStart)
    gainParam.linearRampToValueAtTime(0, endTime)
  }
}

export function useSimpleQuizAudio({
  clips,
  shouldPlay,
  gapMs = DEFAULT_GAP_MS,
  fadeInMs = DEFAULT_FADE_IN_MS,
  fadeOutMs = DEFAULT_FADE_OUT_MS,
  stopFadeMs = DEFAULT_STOP_FADE_MS
}) {
  const isPlaying = ref(false)
  const isPaused = ref(false)
  const activeClipIndex = ref(-1)
  const sequenceMode = ref(false)
  const autoplayBlocked = ref(false)

  let audioEl = null
  let audioCtx = null
  let activeSource = null
  let activeGain = null
  let clipStartCtxTime = 0
  let clipStartOffsetSec = 0
  let pendingWebAudioStart = null
  let gapTimer = null
  let playbackToken = 0

  const rawBytesCache = new Map()
  const rawBytesInFlight = new Map()
  const decodedCache = new Map()
  const decodedInFlight = new Map()

  function clearGapTimer() {
    if (gapTimer) {
      clearTimeout(gapTimer)
      gapTimer = null
    }
  }

  function isWebAudioAvailable() {
    return Boolean(getAudioContextCtor()) && typeof fetch === 'function'
  }

  function ensureAudioContext() {
    if (audioCtx && audioCtx.state === 'closed') {
      audioCtx = null
    }
    if (!audioCtx) {
      const Ctor = getAudioContextCtor()
      if (!Ctor) return null
      try {
        audioCtx = new Ctor()
      } catch {
        return null
      }
    }
    return audioCtx
  }

  function ensureAudioElement() {
    if (typeof Audio === 'undefined') return null
    if (!audioEl) {
      audioEl = new Audio()
    }
    return audioEl
  }

  function stopActiveWebAudio(fadeSec = stopFadeMs / 1000) {
    const node = activeSource
    const gain = activeGain
    activeSource = null
    activeGain = null
    if (!node) return

    node.onended = null
    try {
      if (audioCtx && gain && audioCtx.state === 'running' && fadeSec > 0) {
        const now = audioCtx.currentTime
        if (typeof gain.gain.cancelAndHoldAtTime === 'function') {
          gain.gain.cancelAndHoldAtTime(now)
        } else {
          const currentGain = Math.max(0, Math.min(1, Number(gain.gain.value) || 0))
          gain.gain.cancelScheduledValues(now)
          gain.gain.setValueAtTime(currentGain, now)
        }
        gain.gain.linearRampToValueAtTime(0, now + fadeSec)
        node.onended = () => {
          try { node.disconnect() } catch { }
          try { gain.disconnect() } catch { }
        }
        node.stop(now + fadeSec + 0.005)
        return
      }
      node.stop()
    } catch { }
    try { node.disconnect() } catch { }
    try { gain?.disconnect() } catch { }
  }

  function resetAudioElement() {
    clearGapTimer()
    if (audioEl) {
      audioEl.onended = null
      audioEl.onerror = null
      try {
        audioEl.pause()
        audioEl.currentTime = 0
      } catch { }
    }
  }

  function fetchClipBytes(url) {
    if (rawBytesCache.has(url)) {
      return Promise.resolve(rawBytesCache.get(url))
    }
    if (rawBytesInFlight.has(url)) {
      return rawBytesInFlight.get(url)
    }
    const req = fetch(url)
      .then((res) => {
        if (!res.ok) throw new Error(`HTTP ${res.status}`)
        return res.arrayBuffer()
      })
      .then((buf) => {
        setBoundedCache(rawBytesCache, url, buf)
        return buf
      })
      .finally(() => {
        rawBytesInFlight.delete(url)
      })
    rawBytesInFlight.set(url, req)
    return req
  }

  function loadDecodedBuffer(ctx, url) {
    if (decodedCache.has(url)) {
      return Promise.resolve(decodedCache.get(url))
    }
    if (decodedInFlight.has(url)) {
      return decodedInFlight.get(url)
    }
    const req = fetchClipBytes(url)
      .then((bytes) => ctx.decodeAudioData(bytes.slice(0)))
      .then((audioBuffer) => {
        setBoundedCache(decodedCache, url, audioBuffer)
        rawBytesCache.delete(url)
        return audioBuffer
      })
      .finally(() => {
        decodedInFlight.delete(url)
      })
    decodedInFlight.set(url, req)
    return req
  }

  function preloadRemaining(list, startIndex, ctx) {
    if (!isWebAudioAvailable() || !unref(shouldPlay)) return
    for (let i = startIndex; i < list.length; i++) {
      const url = list[i]?.mediaId ? getMediaUrl(list[i].mediaId) : null
      if (!url || decodedCache.has(url)) continue
      if (ctx) {
        loadDecodedBuffer(ctx, url).catch(() => {})
      } else {
        fetchClipBytes(url).catch(() => {})
      }
    }
  }

  function resumeAudioContextWithTimeout(ctx) {
    if (!ctx) return Promise.resolve(false)
    if (ctx.state === 'running') return Promise.resolve(true)
    return new Promise((resolve) => {
      let settled = false
      const done = (ok) => {
        if (settled) return
        settled = true
        clearTimeout(timer)
        resolve(ok)
      }
      const timer = setTimeout(() => {
        done(ctx.state === 'running')
      }, RESUME_TIMEOUT_MS)
      try {
        const p = ctx.resume()
        if (p && typeof p.then === 'function') {
          p.then(() => done(ctx.state === 'running')).catch(() => done(false))
        } else {
          done(ctx.state === 'running')
        }
      } catch {
        done(false)
      }
    })
  }

  function stop() {
    playbackToken++
    clearGapTimer()
    pendingWebAudioStart = null
    stopActiveWebAudio()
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
    playbackToken++
    if (activeSource && audioCtx) {
      const elapsed = Math.max(0, audioCtx.currentTime - clipStartCtxTime)
      const nextOffset = clipStartOffsetSec + elapsed
      pendingWebAudioStart = {
        index: activeClipIndex.value,
        isSeq: sequenceMode.value,
        offsetSec: nextOffset
      }
      stopActiveWebAudio()
    } else if (audioEl) {
      try {
        audioEl.pause()
      } catch { }
    }
    isPlaying.value = false
    isPaused.value = true
  }

  function scheduleNextClipInSequence(index, token) {
    const list = unref(clips) || []
    if (sequenceMode.value && index + 1 < list.length) {
      clearGapTimer()
      const delay = Math.max(0, gapMs)
      if (delay === 0) {
        startClip(index + 1, true)
      } else {
        gapTimer = setTimeout(() => {
          if (token !== playbackToken) return
          startClip(index + 1, true)
        }, delay)
      }
    } else {
      stop()
    }
  }

  function startHtmlAudioClip(index, isSeq, token, url) {
    const el = ensureAudioElement()
    if (!el) {
      stop()
      return
    }

    el.src = url
    el.onended = () => {
      if (token !== playbackToken) return
      scheduleNextClipInSequence(index, token)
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

  function playDecodedBuffer(ctx, buffer, index, token, offsetSec) {
    if (token !== playbackToken) return
    const safeOffset = Math.max(0, Math.min(offsetSec || 0, Math.max(0, buffer.duration)))
    const remainingDuration = Math.max(0, buffer.duration - safeOffset)
    if (remainingDuration <= 0) {
      scheduleNextClipInSequence(index, token)
      return
    }

    const source = ctx.createBufferSource()
    const gainNode = ctx.createGain()
    source.buffer = buffer
    source.connect(gainNode)
    gainNode.connect(ctx.destination)

    const startTime = ctx.currentTime + START_LOOKAHEAD_SEC
    scheduleClipEnvelope(
      gainNode.gain,
      startTime,
      remainingDuration,
      fadeInMs / 1000,
      fadeOutMs / 1000
    )

    activeSource = source
    activeGain = gainNode
    clipStartCtxTime = startTime
    clipStartOffsetSec = safeOffset
    pendingWebAudioStart = null
    autoplayBlocked.value = false
    isPlaying.value = true
    isPaused.value = false

    source.onended = () => {
      if (activeSource === source) {
        activeSource = null
        activeGain = null
      }
      try { source.disconnect() } catch { }
      try { gainNode.disconnect() } catch { }
      if (token !== playbackToken) return
      scheduleNextClipInSequence(index, token)
    }

    source.start(startTime, safeOffset)
  }

  function startWebAudioClip(index, isSeq, token, url, list, offsetSec = 0) {
    const ctx = ensureAudioContext()
    if (!ctx) {
      startHtmlAudioClip(index, isSeq, token, url)
      return
    }

    if (isSeq) {
      preloadRemaining(list, index + 1, ctx)
    }

    // Fast synchronous path when AudioContext is already running and buffer is cached.
    if (ctx.state === 'running' && decodedCache.has(url)) {
      playDecodedBuffer(ctx, decodedCache.get(url), index, token, offsetSec)
      return
    }

    isPlaying.value = true
    isPaused.value = false

    const resumePromise = resumeAudioContextWithTimeout(ctx)
    const bufferPromise = loadDecodedBuffer(ctx, url)
    bufferPromise.catch(() => {})

    resumePromise.then((running) => {
      if (token !== playbackToken) return
      if (!running) {
        pendingWebAudioStart = { index, isSeq, offsetSec }
        autoplayBlocked.value = true
        isPlaying.value = false
        isPaused.value = true
        return
      }
      bufferPromise
        .then((buffer) => {
          if (token !== playbackToken) return
          playDecodedBuffer(ctx, buffer, index, token, offsetSec)
        })
        .catch(() => {
          if (token !== playbackToken) return
          startHtmlAudioClip(index, isSeq, token, url)
        })
    })
  }

  function startClip(index, isSeq, offsetSec = 0) {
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

    const token = ++playbackToken
    clearGapTimer()
    pendingWebAudioStart = null
    stopActiveWebAudio()
    resetAudioElement()
    activeClipIndex.value = index
    sequenceMode.value = isSeq
    autoplayBlocked.value = false

    if (isWebAudioAvailable()) {
      startWebAudioClip(index, isSeq, token, url, list, offsetSec)
      return
    }

    startHtmlAudioClip(index, isSeq, token, url)
  }

  function playClip(index = 0) {
    startClip(index, false)
  }

  function playAll(startIndex = 0) {
    startClip(startIndex, true)
  }

  function primeAudio() {
    if (!unref(shouldPlay)) return
    if (isWebAudioAvailable()) {
      const ctx = ensureAudioContext()
      if (ctx && ctx.state === 'suspended' && typeof ctx.resume === 'function') {
        try {
          const p = ctx.resume()
          if (p && typeof p.catch === 'function') p.catch(() => {})
        } catch { }
      }
    }
  }

  function unlockAudio() {
    if (!unref(shouldPlay)) {
      autoplayBlocked.value = false
      return
    }

    if (pendingWebAudioStart && audioCtx) {
      const token = playbackToken
      const req = pendingWebAudioStart
      const ctx = audioCtx
      const resumePromise = ctx.resume()
      if (resumePromise && typeof resumePromise.then === 'function') {
        resumePromise
          .then(() => {
            if (token !== playbackToken || !unref(shouldPlay)) return
            if (ctx.state !== 'running') {
              autoplayBlocked.value = true
              return
            }
            autoplayBlocked.value = false
            startClip(req.index, req.isSeq, req.offsetSec || 0)
          })
          .catch(() => {
            if (token !== playbackToken) return
            autoplayBlocked.value = true
          })
      } else {
        if (token !== playbackToken || !unref(shouldPlay)) return
        autoplayBlocked.value = false
        startClip(req.index, req.isSeq, req.offsetSec || 0)
      }
      return
    }

    if (!audioEl) {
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
    watch(
      () => (unref(shouldPlay) ? (unref(clips) || []).map((c) => c?.mediaId || '').join('|') : ''),
      (key) => {
        if (!key) return
        preloadRemaining(unref(clips) || [], 0, audioCtx)
      },
      { immediate: true }
    )
    onUnmounted(() => {
      stop()
      audioEl = null
      rawBytesCache.clear()
      rawBytesInFlight.clear()
      decodedCache.clear()
      decodedInFlight.clear()
      if (audioCtx) {
        const ctx = audioCtx
        audioCtx = null
        try {
          const p = ctx.close()
          if (p && typeof p.catch === 'function') p.catch(() => {})
        } catch { }
      }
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
    primeAudio,
    unlockAudio,
    applyRemoteCommand
  }
}
