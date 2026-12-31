import test from 'node:test'
import assert from 'node:assert/strict'
import {
  buildBenchmarkLink,
  buildCliCommand,
  computeMetric,
  parseDurationMs
} from '../src/utils/browserLoadTest.js'

test('computeMetric computes percentiles and failures accurately', () => {
  const samples = Array.from({ length: 100 }, (_, i) => i + 1)
  assert.deepEqual(computeMetric(samples, 2), {
    count: 100,
    failures: 2,
    p50Ms: 50,
    p95Ms: 95,
    p99Ms: 99,
    maxMs: 100
  })
  assert.deepEqual(computeMetric([], 3), {
    count: 0,
    failures: 3,
    p50Ms: 0,
    p95Ms: 0,
    p99Ms: 0,
    maxMs: 0
  })
})

test('buildBenchmarkLink and buildCliCommand format a single benchmark link', () => {
  const link = buildBenchmarkLink({
    origin: 'https://quiz.example.com/',
    eventId: 'evt-1',
    moduleId: 'mod-1',
    mediaId: 'med-1',
    players: 150,
    mode: 'burst',
    poll: true,
    includeMedia: true,
    hold: '60s',
    spread: '15s'
  })
  assert.equal(
    link,
    'https://quiz.example.com/admin/benchmark?event=evt-1&module=mod-1&media=med-1&players=150&hold=60s&spread=15s'
  )
  assert.equal(buildCliCommand(link), `./scripts/benchmark.sh '${link}'`)
})

test('buildBenchmarkLink omits media and sets poll=0 when disabled', () => {
  const link = buildBenchmarkLink({
    origin: 'https://quiz.example.com',
    eventId: 'evt-2',
    moduleId: 'mod-2',
    mediaId: 'med-2',
    players: 50,
    mode: 'idle',
    poll: false,
    includeMedia: false,
    hold: '20s',
    spread: '0s'
  })
  assert.equal(
    link,
    'https://quiz.example.com/admin/benchmark?event=evt-2&module=mod-2&players=50&mode=idle&poll=0'
  )
})

test('parseDurationMs parses duration strings into milliseconds', () => {
  assert.equal(parseDurationMs('0s'), 0)
  assert.equal(parseDurationMs('20s'), 20000)
  assert.equal(parseDurationMs('500ms'), 500)
  assert.equal(parseDurationMs('30m'), 1800000)
  assert.equal(parseDurationMs('invalid', 1234), 1234)
})
