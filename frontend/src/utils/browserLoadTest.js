export function computeMetric(samples, failures = 0) {
  const count = samples.length
  if (count === 0) {
    return { count: 0, failures, p50Ms: 0, p95Ms: 0, p99Ms: 0, maxMs: 0 }
  }
  const sorted = [...samples].sort((a, b) => a - b)
  const pct = (q) => sorted[Math.max(0, Math.ceil(q * sorted.length) - 1)]
  return {
    count,
    failures,
    p50Ms: round1(pct(0.5)),
    p95Ms: round1(pct(0.95)),
    p99Ms: round1(pct(0.99)),
    maxMs: round1(pct(1))
  }
}

function round1(value) {
  return Math.round(value * 10) / 10
}

export function buildBenchmarkLink({
  origin,
  eventId,
  moduleId,
  mediaId = '',
  players = 100,
  mode = 'burst',
  poll = true,
  includeMedia = true,
  hold = '20s',
  spread = '0s'
}) {
  if (!origin || !eventId || !moduleId) return ''
  const cleanOrigin = String(origin).replace(/\/+$/, '')
  const params = new URLSearchParams()
  params.set('event', eventId)
  params.set('module', moduleId)
  if (includeMedia && mediaId) {
    params.set('media', mediaId)
  }
  if (players > 0) {
    params.set('players', String(players))
  }
  if (mode && mode !== 'burst') {
    params.set('mode', mode)
  }
  if (!poll) {
    params.set('poll', '0')
  }
  if (hold && hold !== '20s') {
    params.set('hold', hold)
  }
  if (spread && spread !== '0s') {
    params.set('spread', spread)
  }
  return `${cleanOrigin}/admin/benchmark?${params.toString()}`
}

export function buildCliCommand(benchmarkUrl) {
  if (!benchmarkUrl) return ''
  const safe = String(benchmarkUrl).replace(/'/g, "'\\''")
  return `./scripts/benchmark.sh '${safe}'`
}

export function parseDurationMs(value, fallbackMs = 20000) {
  if (typeof value === 'number' && Number.isFinite(value) && value >= 0) return value
  const raw = String(value || '').trim().toLowerCase()
  const match = raw.match(/^(\d+(?:\.\d+)?)(ms|s|m|h)$/)
  if (!match) return fallbackMs
  const n = Number(match[1])
  switch (match[2]) {
    case 'ms': return Math.round(n)
    case 's': return Math.round(n * 1000)
    case 'm': return Math.round(n * 60 * 1000)
    case 'h': return Math.round(n * 3600 * 1000)
    default: return fallbackMs
  }
}

function makeUUID() {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID()
  }
  return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, (c) => {
    const r = (Math.random() * 16) | 0
    const v = c === 'x' ? r : (r & 0x3) | 0x8
    return v.toString(16)
  })
}

function sleep(ms, signal) {
  if (ms <= 0) return Promise.resolve()
  return new Promise((resolve) => {
    if (signal?.aborted) {
      resolve()
      return
    }
    const timer = setTimeout(() => {
      signal?.removeEventListener('abort', onAbort)
      resolve()
    }, ms)
    const onAbort = () => {
      clearTimeout(timer)
      resolve()
    }
    signal?.addEventListener('abort', onAbort, { once: true })
  })
}

function toWsUrl(origin) {
  const u = new URL(origin)
  u.protocol = u.protocol === 'https:' ? 'wss:' : 'ws:'
  u.pathname = '/ws'
  u.search = ''
  u.hash = ''
  return u.toString()
}

function createSocketClient(wsUrl, timeoutMs, signal) {
  return new Promise((resolve, reject) => {
    if (signal?.aborted) {
      reject(new Error('Aborted'))
      return
    }
    let settled = false
    const listeners = new Set()
    const buffered = []
    let closed = false

    const ws = new WebSocket(wsUrl)
    const timer = setTimeout(() => {
      if (!settled) {
        settled = true
        try { ws.close() } catch { /* ignore */ }
        reject(new Error('WebSocket connect timed out'))
      }
    }, timeoutMs)

    const onAbort = () => {
      if (!settled) {
        settled = true
        clearTimeout(timer)
        try { ws.close() } catch { /* ignore */ }
        reject(new Error('Aborted'))
      }
    }
    signal?.addEventListener('abort', onAbort, { once: true })

    ws.addEventListener('open', () => {
      if (settled) return
      settled = true
      clearTimeout(timer)
      signal?.removeEventListener('abort', onAbort)
      resolve({
        ws,
        isClosed: () => closed,
        send(type, payload) {
          if (closed || ws.readyState !== WebSocket.OPEN) {
            throw new Error('WebSocket not open')
          }
          ws.send(JSON.stringify({ type, payload }))
        },
        waitFor(predicate, waitMs) {
          return new Promise((res, rej) => {
            for (let i = 0; i < buffered.length; i++) {
              if (predicate(buffered[i])) {
                const hit = buffered.splice(i, 1)[0]
                res(hit)
                return
              }
            }
            if (closed) {
              rej(new Error('WebSocket closed'))
              return
            }
            const t = setTimeout(() => {
              listeners.delete(handler)
              rej(new Error('Timed out waiting for WebSocket message'))
            }, waitMs)
            const handler = (msg, isClose) => {
              if (isClose) {
                clearTimeout(t)
                listeners.delete(handler)
                rej(new Error('WebSocket closed'))
                return
              }
              if (predicate(msg)) {
                clearTimeout(t)
                listeners.delete(handler)
                res(msg)
              }
            }
            listeners.add(handler)
          })
        },
        onMessage(cb) {
          listeners.add(cb)
          return () => listeners.delete(cb)
        },
        close() {
          if (closed) return
          closed = true
          try { ws.close(1000, 'benchmark finished') } catch { /* ignore */ }
        }
      })
    })

    ws.addEventListener('message', (event) => {
      const raw = typeof event.data === 'string' ? event.data : ''
      for (const line of raw.split('\n')) {
        const trimmed = line.trim()
        if (!trimmed) continue
        try {
          const msg = JSON.parse(trimmed)
          let consumed = false
          for (const listener of Array.from(listeners)) {
            listener(msg, false)
            consumed = true
          }
          if (!consumed && buffered.length < 64) {
            buffered.push(msg)
          }
        } catch {
          // ignore malformed frames
        }
      }
    })

    ws.addEventListener('error', () => {
      if (!settled) {
        settled = true
        clearTimeout(timer)
        signal?.removeEventListener('abort', onAbort)
        reject(new Error('WebSocket connection error'))
      }
    })

    ws.addEventListener('close', () => {
      closed = true
      for (const listener of Array.from(listeners)) {
        listener(null, true)
      }
      listeners.clear()
    })
  })
}

async function fetchSample(url, { checkParticipantStatus = false, timeoutMs = 15000, signal } = {}) {
  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), timeoutMs)
  const onAbort = () => controller.abort()
  signal?.addEventListener('abort', onAbort, { once: true })
  const started = performance.now()
  try {
    const res = await fetch(url, {
      method: 'GET',
      credentials: 'omit',
      cache: 'no-store',
      signal: controller.signal
    })
    if (!res.ok) {
      return { ok: false, ms: 0 }
    }
    const contentType = res.headers.get('content-type') || ''
    if (!contentType || contentType.includes('text/html')) {
      return { ok: false, ms: 0 }
    }
    if (checkParticipantStatus) {
      const body = await res.json()
      if (!body || !body.participantStatus) {
        return { ok: false, ms: 0 }
      }
    } else {
      await res.arrayBuffer()
    }
    return { ok: true, ms: performance.now() - started }
  } catch {
    return { ok: false, ms: 0 }
  } finally {
    clearTimeout(timer)
    signal?.removeEventListener('abort', onAbort)
  }
}

async function registerParticipant(registerUrl, name, timeoutMs, signal) {
  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), timeoutMs)
  const onAbort = () => controller.abort()
  signal?.addEventListener('abort', onAbort, { once: true })
  try {
    const res = await fetch(registerUrl, {
      method: 'POST',
      credentials: 'omit',
      cache: 'no-store',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ joinKey: name, displayName: name }),
      signal: controller.signal
    })
    if (res.status !== 201) {
      throw new Error(`HTTP ${res.status}`)
    }
    const data = await res.json()
    if (!data?.id || !data?.joinSecret) {
      throw new Error('Missing participant ID or secret')
    }
    return { id: data.id, secret: data.joinSecret }
  } finally {
    clearTimeout(timer)
    signal?.removeEventListener('abort', onAbort)
  }
}

/**
 * Runs a real multi-client load benchmark directly from the browser against the
 * target server using real participant registration, WebSockets, event polling,
 * media fetches, and a simultaneous answer burst with answer:ack verification.
 */
export async function runBrowserLoadTest(config, onProgress = () => {}, abortSignal) {
  const {
    origin,
    eventId,
    moduleId,
    mediaId = '',
    players = 50,
    mode = 'burst',
    enablePoll = true,
    enableMedia = true,
    holdMs = 15000,
    joinSpreadMs = 0,
    pollIntervalMs = 3000,
    warmupMs = 1500,
    timeoutMs = 15000,
    maxBurstMs = 2000,
    maxAckP95Ms = 1000,
    maxJoinP95Ms = 5000,
    maxPollP95Ms = 1000
  } = config

  const startedAt = new Date().toISOString()
  const t0 = performance.now()
  const wsUrl = toWsUrl(origin)
  const cleanOrigin = String(origin).replace(/\/+$/, '')
  const registerUrl = `${cleanOrigin}/events/${encodeURIComponent(eventId)}/participants/join`
  const pollTemplate = enablePoll ? `${cleanOrigin}/events/${encodeURIComponent(eventId)}?userId={id}` : ''
  const mediaUrl = enableMedia && mediaId ? `${cleanOrigin}/media/${encodeURIComponent(mediaId)}/file` : ''

  const joinSamples = []
  let joinFailures = 0
  const ackSamples = []
  let ackFailures = 0
  const pollSamples = []
  let pollFailures = 0
  const mediaSamples = []
  let mediaFailures = 0
  const problems = []

  let observer = null
  const activeClients = []
  let pollTimers = []
  let observed = 0
  let sent = 0
  let acked = 0
  let burstMs = 0
  let questionIndex = 0
  let runId = ''

  const emitProgress = (phase, detail = '') => {
    onProgress({
      phase,
      detail,
      players,
      joined: activeClients.length,
      joinFailures,
      sent,
      acked,
      ackFailures,
      observed,
      pollsOk: pollSamples.length,
      pollsFail: pollFailures,
      mediaOk: mediaSamples.length,
      mediaFail: mediaFailures
    })
  }

  try {
    if (!Number.isInteger(players) || players < 1 || players > 200) {
      problems.push('Browser runner supports 1 to 200 players; use ./scripts/benchmark.sh for larger tests')
      return buildResult()
    }
    emitProgress('connecting_observer', 'Connecting projector observer')
    observer = await createSocketClient(wsUrl, timeoutMs, abortSignal)
    let observedRunId = ''
    const unsubObserverRunId = observer.onMessage((m, isClose) => {
      if (!isClose && m?.type === 'cmd:state' && m.payload?.runId) {
        observedRunId = m.payload.runId
      }
    })
    const snapshotPromise = observer.waitFor((m) => m.type === 'state:update', timeoutMs)
    observer.send('projector:join', { moduleId, eventId })
    const snapMsg = await snapshotPromise
    unsubObserverRunId()
    const snapshot = snapMsg?.payload || {}

    questionIndex = Number.isInteger(snapshot.currentIndex) ? snapshot.currentIndex : 0
    runId = snapshot.runId || observedRunId || ''

    if (mode === 'burst') {
      if (snapshot.state !== 'question-active') {
        problems.push(`Quiz must be in question-active state (currently "${snapshot.state || 'unknown'}")`)
      } else {
        const windows = Array.isArray(snapshot.questionWindows) ? snapshot.questionWindows : []
        const win = windows[questionIndex]
        const remainingMs = win ? win.endTime * 1000 - Date.now() : 0
        if (!win || remainingMs < timeoutMs + warmupMs + joinSpreadMs) {
          problems.push('Question scoring window is too short — click Reset & Restart first')
        }
        const signals = Array.isArray(snapshot.playerSignals) ? snapshot.playerSignals : []
        if ((snapshot.answeredCount || 0) > 0 || signals.some((s) => s.questionIndex === questionIndex)) {
          problems.push('Current question already has answers — click Next Question or Reset & Restart')
        }
      }
    }

    if (problems.length > 0) {
      return buildResult()
    }

    // Track observer answer count continuously
    observer.onMessage((msg, isClose) => {
      if (isClose || !msg) return
      if (msg.type === 'sync:minimal' && msg.payload) {
        const p = msg.payload
        if (p.questionIndex === questionIndex && typeof p.answeredCount === 'number' && p.answeredCount > observed) {
          observed = p.answeredCount
        }
      }
    })

    // Phase 1: Register + Join all virtual players
    emitProgress('joining', `Joining ${players} virtual players`)
    const runTag = `webbench-${Date.now()}`
    await Promise.all(
      Array.from({ length: players }, async (_, idx) => {
        if (joinSpreadMs > 0) {
          const delay = Math.floor((joinSpreadMs * idx) / players)
          await sleep(delay, abortSignal)
        }
        if (abortSignal?.aborted) return

        const name = `${runTag}-${String(idx).padStart(3, '0')}`
        const joinStart = performance.now()
        try {
          const { id, secret } = await registerParticipant(registerUrl, name, timeoutMs, abortSignal)
          const sock = await createSocketClient(wsUrl, timeoutMs, abortSignal)
          const stateWait = sock.waitFor((m) => m.type === 'cmd:state', timeoutMs)
          sock.send('player:join', {
            moduleId,
            eventId,
            nickname: name,
            userId: id,
            participantSecret: secret
          })
          const stateMsg = await stateWait
          if (!runId && stateMsg?.payload?.runId) {
            runId = stateMsg.payload.runId
          }
          activeClients.push({ id, sock })
          joinSamples.push(performance.now() - joinStart)
        } catch {
          joinFailures++
        }
        if ((activeClients.length + joinFailures) % 10 === 0 || activeClients.length + joinFailures === players) {
          emitProgress('joining')
        }
      })
    )

    if (abortSignal?.aborted) {
      problems.push('Benchmark stopped by user')
      return buildResult()
    }
    if (activeClients.length === 0) {
      problems.push('No players were able to join')
      return buildResult()
    }

    // Phase 2: Optional Media Storm + start Polling
    const mediaTasks = []
    if (mediaUrl) {
      emitProgress('media', `Downloading media across ${activeClients.length} players`)
      for (let i = 0; i < activeClients.length; i++) {
        mediaTasks.push(
          fetchSample(mediaUrl, { timeoutMs, signal: abortSignal }).then((res) => {
            if (res.ok) mediaSamples.push(res.ms)
            else if (!abortSignal?.aborted) mediaFailures++
          })
        )
      }
    }

    let pollingActive = true
    if (pollTemplate) {
      for (const client of activeClients) {
        const pollUrl = pollTemplate.replace('{id}', encodeURIComponent(client.id))
        const jitter = Math.floor(Math.random() * Math.min(1000, pollIntervalMs))
        const tick = async () => {
          if (!pollingActive || abortSignal?.aborted) return
          const res = await fetchSample(pollUrl, { checkParticipantStatus: true, timeoutMs, signal: abortSignal })
          if (!pollingActive || abortSignal?.aborted) return
          if (res.ok) pollSamples.push(res.ms)
          else pollFailures++
        }
        const startTimer = setTimeout(() => {
          tick()
          const interval = setInterval(tick, pollIntervalMs)
          pollTimers.push(interval)
        }, jitter)
        pollTimers.push(startTimer)
      }
    }

    if (mediaTasks.length > 0) {
      await Promise.all(mediaTasks)
      emitProgress('media')
    }

    if (abortSignal?.aborted) {
      pollingActive = false
      problems.push('Benchmark stopped by user')
      return buildResult()
    }

    await sleep(warmupMs, abortSignal)

    // Phase 3: Simultaneous Answer Burst
    if (mode === 'burst' && !abortSignal?.aborted) {
      emitProgress('burst', `Sending simultaneous answer burst (${activeClients.length} players)`)
      const burstStart = performance.now()
      const expected = activeClients.length

      const observerComplete = new Promise((resolve) => {
        if (observed >= expected) {
          resolve({ ok: true, ms: performance.now() - burstStart })
          return
        }
        const timer = setTimeout(() => {
          unsub()
          resolve({ ok: false, ms: performance.now() - burstStart })
        }, timeoutMs)
        const unsub = observer.onMessage((msg, isClose) => {
          if (isClose) {
            clearTimeout(timer)
            unsub()
            resolve({ ok: false, ms: performance.now() - burstStart })
            return
          }
          if (msg?.type === 'sync:minimal' && msg.payload?.questionIndex === questionIndex) {
            if (msg.payload.answeredCount >= expected) {
              observed = Math.max(observed, msg.payload.answeredCount)
              clearTimeout(timer)
              unsub()
              resolve({ ok: true, ms: performance.now() - burstStart })
            }
          }
        })
      })

      const ackPromises = activeClients.map(async (client) => {
        const submissionId = makeUUID()
        const payload = {
          questionIndex,
          answerIndex: 0,
          submissionId,
          timeSpent: 1000
        }
        if (runId) payload.runId = runId

        const ackWait = client.sock.waitFor(
          (m) =>
            m.type === 'cmd:error' ||
            (m.type === 'answer:ack' &&
              m.payload?.questionIndex === questionIndex &&
              (!m.payload?.submissionId || m.payload.submissionId === submissionId)),
          timeoutMs
        )
        // Prevent unhandled rejection if sock.send throws before awaiting ackWait
        ackWait.catch(() => {})

        const sendAt = performance.now()
        try {
          client.sock.send('player:signal', payload)
          sent++
        } catch {
          ackFailures++
          return
        }

        try {
          const msg = await ackWait
          if (msg.type === 'answer:ack' && msg.payload?.accepted) {
            ackSamples.push(performance.now() - sendAt)
            acked++
          } else {
            ackFailures++
          }
        } catch {
          ackFailures++
        }
      })

      const [obsResult] = await Promise.all([observerComplete, Promise.all(ackPromises)])
      burstMs = round1(obsResult.ms)
      emitProgress('burst')

      if (!obsResult.ok || sent !== expected || observed < expected) {
        problems.push(`Answer burst incomplete (sent ${sent}/${expected}, observed ${observed}/${expected})`)
      }
      if (obsResult.ms > maxBurstMs) {
        problems.push(`Observer burst delay (${burstMs}ms) exceeded ${maxBurstMs}ms limit`)
      }
    }

    // Phase 4: Hold connections & polling
    if (holdMs > 0 && !abortSignal?.aborted) {
      emitProgress('holding', `Holding connections and polling for ${Math.round(holdMs / 1000)}s`)
      const step = 1000
      let elapsedHold = 0
      while (elapsedHold < holdMs && !abortSignal?.aborted) {
        await sleep(Math.min(step, holdMs - elapsedHold), abortSignal)
        elapsedHold += step
        emitProgress('holding', `Holding (${Math.min(Math.round(elapsedHold / 1000), Math.round(holdMs / 1000))}s / ${Math.round(holdMs / 1000)}s)`)
      }
    }

    pollingActive = false
    if (abortSignal?.aborted) {
      problems.push('Benchmark stopped by user')
    }
    return buildResult()
  } catch (err) {
    problems.push(err?.message || 'Benchmark failed unexpectedly')
    return buildResult()
  } finally {
    for (const t of pollTimers) {
      clearTimeout(t)
      clearInterval(t)
    }
    pollTimers = []
    for (const client of activeClients) {
      client.sock.close()
    }
    if (observer) observer.close()
    emitProgress('done')
  }

  function buildResult() {
    let disconnects = 0
    for (const client of activeClients) {
      if (client.sock.isClosed()) disconnects++
    }
    if (observer && observer.isClosed()) disconnects++

    const joins = computeMetric(joinSamples, joinFailures)
    const acks = computeMetric(ackSamples, ackFailures)
    const polls = computeMetric(pollSamples, pollFailures)
    const media = computeMetric(mediaSamples, mediaFailures)

    if (activeClients.length !== players || joins.failures > 0) {
      if (!problems.some((p) => p.includes('join'))) {
        problems.push(`Not all players joined (${activeClients.length}/${players})`)
      }
    }
    if (joins.p95Ms > maxJoinP95Ms) {
      problems.push(`Join p95 (${joins.p95Ms}ms) exceeded ${maxJoinP95Ms}ms limit`)
    }
    if (mode === 'burst' && activeClients.length > 0) {
      if (acks.failures > 0 || acked !== players) {
        problems.push(`Not all players received accepted answer:ack (${acked}/${players})`)
      }
      if (acks.p95Ms > maxAckP95Ms) {
        problems.push(`Answer ACK p95 (${acks.p95Ms}ms) exceeded ${maxAckP95Ms}ms limit`)
      }
    }
    if (polls.failures > 0 || media.failures > 0) {
      problems.push(`HTTP failures detected (polls: ${polls.failures}, media: ${media.failures})`)
    }
    if (pollTemplate && activeClients.length > 0 && polls.count === 0 && !abortSignal?.aborted) {
      problems.push('No successful polling samples recorded')
    }
    if (polls.p95Ms > maxPollP95Ms) {
      problems.push(`Poll p95 (${polls.p95Ms}ms) exceeded ${maxPollP95Ms}ms limit`)
    }
    if (disconnects > 0) {
      problems.push(`${disconnects} WebSocket connection(s) dropped during test`)
    }

    return {
      startedAt,
      target: wsUrl,
      eventId,
      moduleId,
      questionIndex,
      runId,
      mode,
      players,
      joined: activeClients.length,
      sent,
      acked,
      observed,
      burstMs,
      elapsedMs: round1(performance.now() - t0),
      disconnects,
      joins,
      acks,
      polls,
      media,
      passed: problems.length === 0,
      problems
    }
  }
}
