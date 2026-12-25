import test from 'node:test'
import assert from 'node:assert/strict'
import { computeTimerMetrics, formatTimerClock, formatTimerElapsed } from '../src/utils/eventTimer.js'

test('formatTimerClock and formatTimerElapsed format MM:SS and HH:MM:SS', () => {
  assert.equal(formatTimerClock(5 * 60 * 1000), '05:00')
  assert.equal(formatTimerClock(3723 * 1000), '01:02:03')
  assert.equal(formatTimerElapsed(12900), '00:12')
  assert.equal(formatTimerElapsed(3661500), '01:01:01')
})

test('computeTimerMetrics handles countdown running, low pulse, finished, and paused', () => {
  const base = Date.parse('2026-12-25T17:00:00Z')
  const timer = {
    mode: 'countdown',
    status: 'running',
    initialDurationMs: 100_000,
    endsAt: new Date(base + 100_000).toISOString(),
    pulseEnabled: true,
    pulseThresholdSec: 15
  }

  const running = computeTimerMetrics(timer, base + 40_000)
  assert.equal(running.effectiveStatus, 'running')
  assert.equal(running.displayText, '01:00')
  assert.equal(running.isLow, false)
  assert.equal(running.isLocked, true)
  assert.ok(Math.abs(running.progress - 0.6) < 0.001)

  const low = computeTimerMetrics(timer, base + 90_000)
  assert.equal(low.isLow, true)
  assert.equal(low.isLocked, true)
  assert.equal(low.displayText, '00:10')

  const finished = computeTimerMetrics(timer, base + 105_000)
  assert.equal(finished.effectiveStatus, 'finished')
  assert.equal(finished.isFinished, true)
  assert.equal(finished.isLocked, false)
  assert.equal(finished.displayText, '00:00')

  const paused = computeTimerMetrics({ ...timer, status: 'paused', pausedMs: 42_000 }, base + 200_000)
  assert.equal(paused.effectiveStatus, 'paused')
  assert.equal(paused.isPaused, true)
  assert.equal(paused.isLocked, true)
  assert.equal(paused.displayText, '00:42')
})

test('computeTimerMetrics handles stopwatch without progress, pulse, or finish', () => {
  const base = Date.parse('2026-12-25T17:00:00Z')
  const sw = {
    mode: 'stopwatch',
    status: 'running',
    startedAt: new Date(base).toISOString(),
    pulseEnabled: false
  }
  const m = computeTimerMetrics(sw, base + 5000 * 1000)
  assert.equal(m.effectiveStatus, 'running')
  assert.equal(m.progress, null)
  assert.equal(m.isLow, false)
  assert.equal(m.isFinished, false)
  assert.equal(m.isLocked, true)
  assert.equal(m.isLong, true)
  assert.equal(m.displayText, '01:23:20')
})
