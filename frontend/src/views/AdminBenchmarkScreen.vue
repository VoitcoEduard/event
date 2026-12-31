<template>
  <AdminLayout :breadcrumbs="breadcrumbs">
    <template #actions>
      <button
        type="button"
        class="bench-btn bench-btn--ghost"
        @click="toggleTelemetryPolling"
      >
        <AppIcon :name="telemetryPaused ? 'play' : 'stop'" :size="15" aria-hidden="true" />
        <span>{{ telemetryPaused ? $t('benchmark.resume_metrics') : $t('benchmark.pause_metrics') }}</span>
      </button>
      <button
        v-if="!sandbox"
        type="button"
        class="bench-btn bench-btn--primary"
        :disabled="sandboxBusy"
        @click="createSandbox"
      >
        <AppIcon name="plus" :size="16" aria-hidden="true" />
        <span>{{ sandboxBusy ? $t('common.loading') : $t('benchmark.create_sandbox_btn') }}</span>
      </button>
    </template>

    <div class="benchmark-page">
      <div class="benchmark-container">
        <header class="bench-hero">
          <div>
            <h1 class="bench-title">{{ $t('benchmark.title') }}</h1>
            <p class="bench-subtitle">{{ $t('benchmark.subtitle') }}</p>
          </div>
          <div v-if="metrics" class="bench-env-pill">
            <span>{{ metrics.goVersion }}</span>
            <span>·</span>
            <span>{{ metrics.goos }}/{{ metrics.goarch }}</span>
            <span>·</span>
            <span>{{ metrics.numCPU }} CPU</span>
          </div>
        </header>

        <div v-if="errorMsg" class="bench-alert bench-alert--error" role="alert">
          <AppIcon name="alert" :size="18" aria-hidden="true" />
          <span>{{ errorMsg }}</span>
          <button type="button" class="bench-alert-close" @click="errorMsg = ''">
            <AppIcon name="close" :size="15" aria-hidden="true" />
          </button>
        </div>

        <div v-if="toastMsg" class="bench-alert bench-alert--success" role="status">
          <AppIcon name="check" :size="18" aria-hidden="true" />
          <span>{{ toastMsg }}</span>
        </div>

        <!-- 1. LIVE NAS TELEMETRY -->
        <section class="bench-card">
          <div class="bench-card-head">
            <div>
              <h2 class="bench-section-title">{{ $t('benchmark.telemetry_title') }}</h2>
              <p class="bench-section-hint">{{ $t('benchmark.telemetry_hint') }}</p>
            </div>
            <div v-if="metrics" class="bench-status-row">
              <span
                v-if="telemetryStale"
                class="bench-badge bench-badge--warn"
              >
                STALE
              </span>
              <span
                class="bench-badge"
                :class="metrics.loadGuard?.busy ? 'bench-badge--danger' : 'bench-badge--ok'"
              >
                {{ metrics.loadGuard?.busy ? `BUSY: ${metrics.loadGuard.reason}` : $t('benchmark.loadguard_ok') }}
              </span>
              <span class="bench-meta-dim">{{ formatUptime(metrics.uptimeSec) }}</span>
            </div>
          </div>

          <div v-if="metrics" class="telemetry-grid">
            <div class="metric-tile">
              <span class="metric-label">{{ $t('benchmark.metric_ws') }}</span>
              <strong class="metric-value">{{ metrics.loadGuard?.wsClients ?? 0 }}</strong>
              <span class="metric-sub">
                {{ $t('benchmark.metric_sessions', { count: metrics.loadGuard?.activeSessions ?? 0 }) }}
                · HTTP: {{ metrics.loadGuard?.inFlightRequests ?? 0 }}
              </span>
            </div>

            <div class="metric-tile">
              <span class="metric-label">{{ $t('benchmark.metric_db') }}</span>
              <strong class="metric-value">
                {{ metrics.db?.acquiredConns ?? 0 }} / {{ metrics.db?.maxConns ?? 0 }}
                <small>({{ metrics.db?.poolUtilPct ?? 0 }}%)</small>
              </strong>
              <span class="metric-sub">
                Idle: {{ metrics.db?.idleConns ?? 0 }} / Total: {{ metrics.db?.totalConns ?? 0 }}
                · Wait: {{ metrics.db?.emptyAcquireCount ?? 0 }} ({{ formatMs(metrics.db?.emptyAcquireWaitMs) }})
              </span>
            </div>

            <div class="metric-tile">
              <span class="metric-label">{{ $t('benchmark.metric_cpu') }}</span>
              <strong class="metric-value">
                {{ metrics.system?.processCpuPct != null ? `${metrics.system.processCpuPct.toFixed(1)}%` : '—' }}
              </strong>
              <span class="metric-sub">
                <template v-if="metrics.system?.loadAvg1m != null">
                  Load 1m: {{ metrics.system.loadAvg1m.toFixed(2) }} ·
                </template>
                GOMAXPROCS: {{ metrics.gomaxprocs }}
              </span>
            </div>

            <div class="metric-tile">
              <span class="metric-label">{{ $t('benchmark.metric_memory') }}</span>
              <strong class="metric-value">
                {{ formatBytes(metrics.system?.containerMemoryBytes ?? metrics.heapAllocBytes) }}
              </strong>
              <span class="metric-sub">
                Heap: {{ formatBytes(metrics.heapAllocBytes) }}
                · Goroutines: {{ metrics.goroutines }}
                · GC: {{ formatMs(metrics.lastGcPauseMs) }}
              </span>
            </div>
          </div>
          <p v-else class="bench-empty">{{ $t('common.loading') }}</p>
        </section>

        <!-- 2. SANDBOX SETUP & CONTROLS -->
        <section class="bench-card">
          <div class="bench-card-head">
            <div>
              <h2 class="bench-section-title">{{ $t('benchmark.sandbox_title') }}</h2>
              <p class="bench-section-hint">{{ $t('benchmark.sandbox_hint') }}</p>
            </div>
            <span v-if="sandbox?.quiz" class="bench-badge" :class="quizStateBadgeClass">
              {{ sandbox.quiz.state }}
            </span>
          </div>

          <div v-if="!sandbox" class="sandbox-create-panel">
            <div class="sandbox-options-row">
              <label class="bench-field">
                <span>{{ $t('benchmark.questions_count') }}</span>
                <input
                  v-model.number="createConfig.questionCount"
                  type="number"
                  min="3"
                  max="25"
                  class="bench-input bench-input--sm"
                />
              </label>

              <label class="bench-checkbox">
                <input v-model="createConfig.includeMedia" type="checkbox" />
                <span>{{ $t('benchmark.include_media_checkbox') }}</span>
              </label>
            </div>

            <button
              type="button"
              class="bench-btn bench-btn--primary"
              :disabled="sandboxBusy"
              @click="createSandbox"
            >
              <AppIcon name="play" :size="16" aria-hidden="true" />
              <span>{{ sandboxBusy ? $t('common.loading') : $t('benchmark.create_sandbox_btn') }}</span>
            </button>
          </div>

          <div v-else class="sandbox-active-panel">
            <div class="sandbox-info-grid">
              <div>
                <span class="info-label">{{ $t('benchmark.sandbox_event') }}</span>
                <p class="info-value">{{ sandbox.eventName }}</p>
              </div>
              <div>
                <span class="info-label">{{ $t('benchmark.sandbox_question') }}</span>
                <p class="info-value">
                  Q{{ (sandbox.quiz?.currentIndex ?? 0) + 1 }} / {{ sandbox.quiz?.totalQuestions ?? 0 }}
                  <span v-if="sandbox.quiz?.windowRemainingSec" class="bench-meta-dim">
                    ({{ Math.floor(sandbox.quiz.windowRemainingSec / 60) }}m {{ sandbox.quiz.windowRemainingSec % 60 }}s)
                  </span>
                </p>
              </div>
              <div>
                <span class="info-label">{{ $t('benchmark.sandbox_participants') }}</span>
                <p class="info-value">
                  {{ sandbox.quiz?.playerCount ?? 0 }} {{ $t('benchmark.players_unit') }}
                  · {{ sandbox.quiz?.answeredCount ?? 0 }} {{ $t('benchmark.answered_unit') }}
                </p>
              </div>
              <div>
                <span class="info-label">{{ $t('benchmark.sandbox_media') }}</span>
                <p class="info-value">
                  {{ sandbox.mediaId ? $t('benchmark.media_ready') : $t('benchmark.media_none') }}
                </p>
              </div>
            </div>

            <div class="sandbox-actions-bar">
              <button
                type="button"
                class="bench-btn bench-btn--secondary"
                :disabled="sandboxBusy || browserRunning"
                @click="runSandboxAction('next')"
              >
                <AppIcon name="arrowRight" :size="15" aria-hidden="true" />
                <span>{{ $t('benchmark.action_next_question') }}</span>
              </button>

              <button
                type="button"
                class="bench-btn bench-btn--secondary"
                :disabled="sandboxBusy || browserRunning"
                @click="runSandboxAction('reset_restart')"
              >
                <AppIcon name="play" :size="15" aria-hidden="true" />
                <span>{{ $t('benchmark.action_reset_restart') }}</span>
              </button>

              <button
                type="button"
                class="bench-btn bench-btn--secondary"
                :disabled="sandboxBusy || browserRunning"
                @click="runSandboxAction('finish')"
              >
                <AppIcon name="check" :size="15" aria-hidden="true" />
                <span>{{ $t('benchmark.action_finish_save') }}</span>
              </button>

              <button
                type="button"
                class="bench-btn bench-btn--danger"
                :disabled="sandboxBusy || browserRunning"
                @click="deleteSandbox"
              >
                <AppIcon name="trash" :size="15" aria-hidden="true" />
                <span>{{ $t('benchmark.action_delete_sandbox') }}</span>
              </button>
            </div>
          </div>
        </section>

        <!-- 3. BENCHMARK CONFIG + SINGLE COPYABLE LINK -->
        <section v-if="sandbox" class="bench-card">
          <div class="bench-card-head">
            <div>
              <h2 class="bench-section-title">{{ $t('benchmark.link_title') }}</h2>
              <p class="bench-section-hint">{{ $t('benchmark.link_hint') }}</p>
            </div>
          </div>

          <div class="preset-controls">
            <div class="control-group">
              <span class="control-label">{{ $t('benchmark.players_label') }}</span>
              <div class="pill-row">
                <button
                  v-for="count in playerPresets"
                  :key="count"
                  type="button"
                  class="pill-btn"
                  :class="{ active: runConfig.players === count }"
                  :disabled="browserRunning"
                  @click="runConfig.players = count"
                >
                  {{ count }}
                </button>
                <input
                  v-model.number="runConfig.players"
                  type="number"
                  min="1"
                  max="1000"
                  class="bench-input bench-input--xs"
                  :disabled="browserRunning"
                  :aria-label="$t('benchmark.players_label')"
                />
              </div>
            </div>

            <div class="control-grid-3">
              <label class="bench-field">
                <span>{{ $t('benchmark.mode_label') }}</span>
                <select v-model="runConfig.mode" class="bench-input" :disabled="browserRunning">
                  <option value="burst">{{ $t('benchmark.mode_burst') }}</option>
                  <option value="idle">{{ $t('benchmark.mode_idle') }}</option>
                </select>
              </label>

              <label class="bench-field">
                <span>{{ $t('benchmark.spread_label') }}</span>
                <select v-model="runConfig.spread" class="bench-input" :disabled="browserRunning">
                  <option value="0s">{{ $t('benchmark.spread_storm') }}</option>
                  <option value="15s">15s</option>
                  <option value="30s">30s</option>
                </select>
              </label>

              <label class="bench-field">
                <span>{{ $t('benchmark.hold_label') }}</span>
                <select v-model="runConfig.hold" class="bench-input" :disabled="browserRunning">
                  <option value="10s">10s</option>
                  <option value="20s">20s</option>
                  <option value="60s">60s</option>
                  <option value="30m">30m (soak)</option>
                </select>
              </label>
            </div>

            <div class="toggle-row">
              <label class="bench-checkbox">
                <input v-model="runConfig.enablePoll" type="checkbox" :disabled="browserRunning" />
                <span>{{ $t('benchmark.toggle_poll') }}</span>
              </label>
              <label class="bench-checkbox" :class="{ disabled: !sandbox.mediaId }">
                <input
                  v-model="runConfig.enableMedia"
                  type="checkbox"
                  :disabled="browserRunning || !sandbox.mediaId"
                />
                <span>{{ $t('benchmark.toggle_media') }}</span>
              </label>
            </div>
          </div>

          <!-- SINGLE BENCHMARK LINK BOX -->
          <div class="copy-block">
            <div class="copy-block-head">
              <span class="control-label">{{ $t('benchmark.single_link_label') }}</span>
              <button
                type="button"
                class="bench-btn bench-btn--primary bench-btn--sm"
                @click="copyText(benchmarkLink, $t('benchmark.copied_link'))"
              >
                <AppIcon name="copy" :size="14" aria-hidden="true" />
                <span>{{ $t('benchmark.copy_link_btn') }}</span>
              </button>
            </div>
            <code class="code-box">{{ benchmarkLink }}</code>
          </div>

          <div class="copy-block">
            <div class="copy-block-head">
              <span class="control-label">{{ $t('benchmark.cli_cmd_label') }}</span>
              <button
                type="button"
                class="bench-btn bench-btn--secondary bench-btn--sm"
                @click="copyText(cliCommand, $t('benchmark.copied_cmd'))"
              >
                <AppIcon name="copy" :size="14" aria-hidden="true" />
                <span>{{ $t('benchmark.copy_cmd_btn') }}</span>
              </button>
            </div>
            <code class="code-box">{{ cliCommand }}</code>
            <p class="bench-section-hint">{{ $t('benchmark.cli_interactive_hint') }}</p>
          </div>
        </section>

        <!-- 4. BUILT-IN BROWSER RUNNER -->
        <section v-if="sandbox" class="bench-card">
          <div class="bench-card-head">
            <div>
              <h2 class="bench-section-title">{{ $t('benchmark.browser_runner_title') }}</h2>
              <p class="bench-section-hint">{{ $t('benchmark.browser_runner_hint') }}</p>
            </div>
            <div class="runner-buttons">
              <button
                v-if="!browserRunning"
                type="button"
                class="bench-btn bench-btn--primary"
                :disabled="runConfig.players > 200 || sandboxBusy"
                @click="startBrowserBenchmark"
              >
                <AppIcon name="play" :size="16" aria-hidden="true" />
                <span>{{ $t('benchmark.run_in_browser_btn', { count: runConfig.players }) }}</span>
              </button>
              <button
                v-else
                type="button"
                class="bench-btn bench-btn--danger"
                @click="stopBrowserBenchmark"
              >
                <AppIcon name="stop" :size="16" aria-hidden="true" />
                <span>{{ $t('benchmark.stop_btn') }}</span>
              </button>
            </div>
          </div>

          <div v-if="runConfig.players > 200" class="bench-alert bench-alert--warn">
            <AppIcon name="info" :size="17" aria-hidden="true" />
            <span>{{ $t('benchmark.browser_limit_warn') }}</span>
          </div>

          <div v-if="browserRunning && browserProgress" class="progress-panel">
            <div class="progress-head">
              <strong>{{ browserProgress.detail || browserProgress.phase }}</strong>
              <span class="bench-meta-dim">
                {{ $t('benchmark.progress_counts', {
                  joined: browserProgress.joined,
                  players: browserProgress.players,
                  acked: browserProgress.acked,
                  observed: browserProgress.observed
                }) }}
              </span>
            </div>
            <div class="progress-bar">
              <div
                class="progress-bar-fill"
                :style="{ width: `${Math.min(100, Math.round((browserProgress.joined / Math.max(1, browserProgress.players)) * 100))}%` }"
              ></div>
            </div>
          </div>

          <!-- RUN HISTORY TABLE -->
          <div v-if="runHistory.length > 0" class="history-section">
            <h3 class="history-title">{{ $t('benchmark.results_title') }}</h3>
            <div class="results-list">
              <article
                v-for="(item, idx) in runHistory"
                :key="item.id"
                class="result-card"
                :class="item.report.passed ? 'result-card--pass' : 'result-card--fail'"
              >
                <div class="result-card-head">
                  <div class="result-title-group">
                    <span class="bench-badge" :class="item.report.passed ? 'bench-badge--ok' : 'bench-badge--danger'">
                      {{ item.report.passed ? 'PASS' : 'FAIL' }}
                    </span>
                    <strong>
                      #{{ runHistory.length - idx }} · {{ item.report.players }} {{ $t('benchmark.players_unit') }}
                      ({{ item.report.mode }}, Q{{ item.report.questionIndex + 1 }})
                    </strong>
                  </div>
                  <span class="bench-meta-dim">{{ (item.report.elapsedMs / 1000).toFixed(1) }}s</span>
                </div>

                <div class="result-metrics-grid">
                  <div class="result-stat">
                    <span>Join p95 / max</span>
                    <strong>{{ formatMs(item.report.joins.p95Ms) }} / {{ formatMs(item.report.joins.maxMs) }}</strong>
                    <small>{{ item.report.joined }}/{{ item.report.players }} OK</small>
                  </div>
                  <div v-if="item.report.mode === 'burst'" class="result-stat">
                    <span>Answer ACK p95 / max</span>
                    <strong>{{ formatMs(item.report.acks.p95Ms) }} / {{ formatMs(item.report.acks.maxMs) }}</strong>
                    <small>{{ item.report.acked }}/{{ item.report.players }} ACK</small>
                  </div>
                  <div v-if="item.report.mode === 'burst'" class="result-stat">
                    <span>Observer Burst</span>
                    <strong>{{ formatMs(item.report.burstMs) }}</strong>
                    <small>{{ item.report.observed }}/{{ item.report.players }} seen</small>
                  </div>
                  <div v-if="item.report.polls.count > 0 || item.report.polls.failures > 0" class="result-stat">
                    <span>Poll p95 / max</span>
                    <strong>{{ formatMs(item.report.polls.p95Ms) }} / {{ formatMs(item.report.polls.maxMs) }}</strong>
                    <small>{{ item.report.polls.count }} OK / {{ item.report.polls.failures }} fail</small>
                  </div>
                  <div v-if="item.report.media.count > 0 || item.report.media.failures > 0" class="result-stat">
                    <span>Media p95 / max</span>
                    <strong>{{ formatMs(item.report.media.p95Ms) }} / {{ formatMs(item.report.media.maxMs) }}</strong>
                    <small>{{ item.report.media.count }} OK / {{ item.report.media.failures }} fail</small>
                  </div>
                  <div class="result-stat">
                    <span>{{ $t('benchmark.peak_server_label') }}</span>
                    <strong>
                      WS {{ item.peak.wsClients }} · DB {{ item.peak.dbPoolUtilPct }}%
                    </strong>
                    <small>
                      CPU {{ item.peak.cpuPct != null ? `${item.peak.cpuPct.toFixed(0)}%` : '—' }}
                      · RAM {{ formatBytes(item.peak.memoryBytes) }}
                    </small>
                  </div>
                </div>

                <ul v-if="item.report.problems.length > 0" class="problem-list">
                  <li v-for="(p, pIdx) in item.report.problems" :key="pIdx">{{ p }}</li>
                </ul>
              </article>
            </div>
          </div>
        </section>
      </div>
    </div>
  </AdminLayout>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import AdminLayout from '../components/AdminLayout.vue'
import AppIcon from '../components/AppIcon.vue'
import { session } from '../session.js'
import { copyTextToClipboard } from '../utils/clipboard.js'
import {
  buildBenchmarkLink,
  buildCliCommand,
  parseDurationMs,
  runBrowserLoadTest
} from '../utils/browserLoadTest.js'

const { t } = useI18n()
const route = useRoute()

const breadcrumbs = computed(() => [
  { label: t('admin_shell.events'), to: '/admin/events' },
  { label: t('benchmark.title') }
])

const playerPresets = [25, 50, 100, 150, 200, 250, 300]

const metrics = ref(null)
const sandbox = ref(null)
const sandboxBusy = ref(false)
const telemetryPaused = ref(false)
const telemetryStale = ref(false)
const errorMsg = ref('')
const toastMsg = ref('')
let toastTimer = null
let metricsInFlight = false
let sandboxInFlight = false

const createConfig = reactive({
  questionCount: 10,
  includeMedia: true
})

const runConfig = reactive({
  players: 100,
  mode: 'burst',
  enablePoll: true,
  enableMedia: true,
  hold: '20s',
  spread: '0s'
})

const browserRunning = ref(false)
const browserProgress = ref(null)
const runHistory = ref([])
let abortController = null
let activePeak = null

let metricsTimer = null
let sandboxTimer = null

const effectiveOrigin = computed(() => {
  if (sandbox.value?.publicOrigin) return sandbox.value.publicOrigin
  if (typeof window !== 'undefined' && window.location?.origin) return window.location.origin
  return ''
})

const benchmarkLink = computed(() => {
  if (!sandbox.value) return ''
  return buildBenchmarkLink({
    origin: effectiveOrigin.value,
    eventId: sandbox.value.eventId,
    moduleId: sandbox.value.moduleId,
    mediaId: sandbox.value.mediaId || '',
    players: runConfig.players,
    mode: runConfig.mode,
    poll: runConfig.enablePoll,
    includeMedia: runConfig.enableMedia,
    hold: runConfig.hold,
    spread: runConfig.spread
  })
})

const cliCommand = computed(() => buildCliCommand(benchmarkLink.value))

const quizStateBadgeClass = computed(() => {
  const st = sandbox.value?.quiz?.state
  if (st === 'question-active') return 'bench-badge--ok'
  if (st === 'finished') return 'bench-badge--info'
  return 'bench-badge--warn'
})

function showToast(msg) {
  toastMsg.value = msg
  if (toastTimer) clearTimeout(toastTimer)
  toastTimer = setTimeout(() => {
    toastMsg.value = ''
  }, 2600)
}

async function copyText(value, successMessage) {
  if (!value) return
  const ok = await copyTextToClipboard(value)
  if (ok) {
    showToast(successMessage)
  } else {
    errorMsg.value = t('benchmark.copy_failed')
  }
}

async function fetchMetrics() {
  if (telemetryPaused.value || metricsInFlight) return
  metricsInFlight = true
  try {
    const res = await fetch('/benchmark/metrics', { credentials: 'same-origin', cache: 'no-store' })
    if (res.status === 401 || res.status === 403) {
      telemetryStale.value = true
      telemetryPaused.value = true
      errorMsg.value = `Telemetry stopped (HTTP ${res.status} — please sign in again)`
      return
    }
    if (!res.ok) {
      telemetryStale.value = true
      return
    }
    const data = await res.json()
    metrics.value = data
    telemetryStale.value = false
    if (activePeak) {
      activePeak.wsClients = Math.max(activePeak.wsClients, data.loadGuard?.wsClients ?? 0)
      activePeak.dbPoolUtilPct = Math.max(activePeak.dbPoolUtilPct, data.db?.poolUtilPct ?? 0)
      const mem = data.system?.containerMemoryBytes ?? data.heapAllocBytes ?? 0
      activePeak.memoryBytes = Math.max(activePeak.memoryBytes, mem)
      if (data.system?.processCpuPct != null) {
        activePeak.cpuPct = activePeak.cpuPct == null
          ? data.system.processCpuPct
          : Math.max(activePeak.cpuPct, data.system.processCpuPct)
      }
    }
  } catch {
    telemetryStale.value = true
  } finally {
    metricsInFlight = false
  }
}

async function fetchSandbox() {
  if (sandboxInFlight) return
  sandboxInFlight = true
  try {
    const knownEventId = sandbox.value?.eventId || (typeof route.query.event === 'string' ? route.query.event : '')
    const url = knownEventId
      ? `/benchmark/sandbox?eventId=${encodeURIComponent(knownEventId)}`
      : '/benchmark/sandbox'
    const res = await fetch(url, { credentials: 'same-origin', cache: 'no-store' })
    if (!res.ok) return
    const data = await res.json()
    sandbox.value = data?.sandbox || null
  } catch {
    // ignore transient poll failures
  } finally {
    sandboxInFlight = false
  }
}

async function createSandbox() {
  sandboxBusy.value = true
  errorMsg.value = ''
  try {
    const res = await fetch('/benchmark/sandbox', {
      method: 'POST',
      credentials: 'same-origin',
      headers: {
        'Content-Type': 'application/json',
        'X-CSRF-Token': session.csrfToken
      },
      body: JSON.stringify({
        questionCount: createConfig.questionCount,
        includeMedia: createConfig.includeMedia
      })
    })
    if (!res.ok) {
      throw new Error((await res.text()) || `HTTP ${res.status}`)
    }
    const data = await res.json()
    sandbox.value = data.sandbox
    showToast(t('benchmark.sandbox_created_toast'))
  } catch (err) {
    errorMsg.value = err?.message || t('benchmark.sandbox_create_failed')
  } finally {
    sandboxBusy.value = false
  }
}

async function runSandboxAction(action) {
  if (!sandbox.value) return
  sandboxBusy.value = true
  errorMsg.value = ''
  try {
    const res = await fetch(`/benchmark/sandbox/${encodeURIComponent(sandbox.value.eventId)}/action`, {
      method: 'POST',
      credentials: 'same-origin',
      headers: {
        'Content-Type': 'application/json',
        'X-CSRF-Token': session.csrfToken
      },
      body: JSON.stringify({ action })
    })
    if (!res.ok) {
      throw new Error((await res.text()) || `HTTP ${res.status}`)
    }
    const data = await res.json()
    sandbox.value = data.sandbox
    showToast(t('benchmark.action_done_toast'))
  } catch (err) {
    errorMsg.value = err?.message || t('benchmark.action_failed')
  } finally {
    sandboxBusy.value = false
  }
}

async function deleteSandbox() {
  if (!sandbox.value) return
  sandboxBusy.value = true
  errorMsg.value = ''
  try {
    const res = await fetch(`/benchmark/sandbox/${encodeURIComponent(sandbox.value.eventId)}`, {
      method: 'DELETE',
      credentials: 'same-origin',
      headers: {
        'X-CSRF-Token': session.csrfToken
      }
    })
    if (!res.ok) {
      throw new Error((await res.text()) || `HTTP ${res.status}`)
    }
    sandbox.value = null
    showToast(t('benchmark.sandbox_deleted_toast'))
  } catch (err) {
    errorMsg.value = err?.message || t('benchmark.sandbox_delete_failed')
  } finally {
    sandboxBusy.value = false
  }
}

async function startBrowserBenchmark() {
  if (!sandbox.value || browserRunning.value) return
  errorMsg.value = ''
  browserRunning.value = true
  browserProgress.value = { phase: 'starting', detail: t('benchmark.starting_detail'), players: runConfig.players, joined: 0, acked: 0, observed: 0 }
  abortController = new AbortController()
  activePeak = {
    wsClients: metrics.value?.loadGuard?.wsClients ?? 0,
    dbPoolUtilPct: metrics.value?.db?.poolUtilPct ?? 0,
    memoryBytes: metrics.value?.system?.containerMemoryBytes ?? metrics.value?.heapAllocBytes ?? 0,
    cpuPct: metrics.value?.system?.processCpuPct ?? null
  }

  try {
    const targetOrigin = typeof window !== 'undefined' && window.location?.origin
      ? window.location.origin
      : effectiveOrigin.value
    const report = await runBrowserLoadTest(
      {
        origin: targetOrigin,
        eventId: sandbox.value.eventId,
        moduleId: sandbox.value.moduleId,
        mediaId: sandbox.value.mediaId || '',
        players: runConfig.players,
        mode: runConfig.mode,
        enablePoll: runConfig.enablePoll,
        enableMedia: runConfig.enableMedia && Boolean(sandbox.value.mediaId),
        holdMs: parseDurationMs(runConfig.hold, 20000),
        joinSpreadMs: parseDurationMs(runConfig.spread, 0)
      },
      (progress) => {
        browserProgress.value = progress
      },
      abortController.signal
    )

    runHistory.value.unshift({
      id: `${Date.now()}-${Math.random()}`,
      report,
      peak: { ...activePeak }
    })
    await fetchSandbox()
    await fetchMetrics()
  } finally {
    browserRunning.value = false
    activePeak = null
    abortController = null
  }
}

function stopBrowserBenchmark() {
  abortController?.abort()
}

function toggleTelemetryPolling() {
  telemetryPaused.value = !telemetryPaused.value
  if (!telemetryPaused.value) {
    fetchMetrics()
  }
}

function formatBytes(bytes) {
  const n = Number(bytes) || 0
  if (n < 1024) return `${n} B`
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`
  if (n < 1024 * 1024 * 1024) return `${(n / (1024 * 1024)).toFixed(1)} MB`
  return `${(n / (1024 * 1024 * 1024)).toFixed(2)} GB`
}

function formatMs(ms) {
  const n = Number(ms)
  if (!Number.isFinite(n)) return '—'
  if (n < 1000) return `${n.toFixed(1)} ms`
  return `${(n / 1000).toFixed(2)} s`
}

function formatUptime(sec) {
  const s = Number(sec) || 0
  const h = Math.floor(s / 3600)
  const m = Math.floor((s % 3600) / 60)
  if (h > 0) return `Up ${h}h ${m}m`
  if (m > 0) return `Up ${m}m ${s % 60}s`
  return `Up ${s}s`
}

function applyQueryDefaults() {
  const q = route.query
  const p = Number(q.players)
  if (Number.isInteger(p) && p >= 1 && p <= 1000) runConfig.players = p
  if (q.mode === 'burst' || q.mode === 'idle') runConfig.mode = q.mode
  if (q.poll === '0' || q.poll === 'false') runConfig.enablePoll = false
  if (typeof q.hold === 'string' && ['10s', '20s', '60s', '30m'].includes(q.hold)) runConfig.hold = q.hold
  if (typeof q.spread === 'string' && ['0s', '15s', '30s'].includes(q.spread)) runConfig.spread = q.spread
}

onMounted(async () => {
  applyQueryDefaults()
  await Promise.all([fetchMetrics(), fetchSandbox()])
  metricsTimer = setInterval(fetchMetrics, 1500)
  sandboxTimer = setInterval(fetchSandbox, 3000)
})

onBeforeUnmount(() => {
  abortController?.abort()
  if (metricsTimer) clearInterval(metricsTimer)
  if (sandboxTimer) clearInterval(sandboxTimer)
  if (toastTimer) clearTimeout(toastTimer)
})
</script>

<style scoped>
.benchmark-page {
  padding: 24px 16px 56px;
}

.benchmark-container {
  width: min(100%, 1040px);
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.bench-hero {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.bench-title {
  margin: 0;
  font-size: 1.55rem;
  font-weight: 800;
  color: var(--admin-text);
}

.bench-subtitle {
  margin: 4px 0 0;
  font-size: 0.94rem;
  color: var(--admin-text-muted);
}

.bench-env-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 12px;
  border-radius: 999px;
  background: var(--admin-surface);
  border: 1px solid var(--admin-border);
  font-size: 0.8rem;
  font-weight: 600;
  color: var(--admin-text-muted);
}

.bench-card {
  background: var(--admin-surface);
  border: 1px solid var(--admin-border);
  border-radius: var(--admin-radius-lg);
  box-shadow: var(--admin-shadow);
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.bench-card-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.bench-section-title {
  margin: 0;
  font-size: 1.08rem;
  font-weight: 700;
  color: var(--admin-text);
}

.bench-section-hint {
  margin: 4px 0 0;
  font-size: 0.86rem;
  color: var(--admin-text-muted);
}

.bench-status-row {
  display: flex;
  align-items: center;
  gap: 10px;
}

.bench-meta-dim {
  font-size: 0.82rem;
  color: var(--admin-text-dim);
}

.bench-badge {
  display: inline-flex;
  align-items: center;
  padding: 4px 10px;
  border-radius: 999px;
  font-size: 0.76rem;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.03em;
}

.bench-badge--ok {
  background: var(--admin-success-soft);
  color: var(--admin-success);
}

.bench-badge--danger {
  background: var(--admin-danger-soft);
  color: var(--admin-danger);
}

.bench-badge--warn {
  background: var(--admin-warning-soft);
  color: var(--admin-warning);
}

.bench-badge--info {
  background: var(--admin-primary-soft);
  color: var(--admin-primary);
}

.bench-alert {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 14px;
  border-radius: var(--admin-radius-md);
  font-size: 0.88rem;
  font-weight: 500;
}

.bench-alert--error {
  background: var(--admin-danger-soft);
  color: var(--admin-danger);
}

.bench-alert--success {
  background: var(--admin-success-soft);
  color: var(--admin-success);
}

.bench-alert--warn {
  background: var(--admin-warning-soft);
  color: var(--admin-warning);
}

.bench-alert-close {
  margin-left: auto;
  background: transparent;
  border: none;
  color: inherit;
  cursor: pointer;
  padding: 2px;
}

.telemetry-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(210px, 1fr));
  gap: 12px;
}

.metric-tile {
  background: var(--admin-surface-subtle);
  border: 1px solid var(--admin-border);
  border-radius: var(--admin-radius-md);
  padding: 14px;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.metric-label {
  font-size: 0.78rem;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--admin-text-dim);
}

.metric-value {
  font-size: 1.32rem;
  font-weight: 800;
  color: var(--admin-text);
}

.metric-value small {
  font-size: 0.82rem;
  font-weight: 600;
  color: var(--admin-text-muted);
}

.metric-sub {
  font-size: 0.78rem;
  color: var(--admin-text-muted);
}

.sandbox-create-panel {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.sandbox-options-row {
  display: flex;
  align-items: center;
  gap: 18px;
  flex-wrap: wrap;
}

.sandbox-info-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
  gap: 12px;
  padding: 12px 14px;
  border-radius: var(--admin-radius-md);
  background: var(--admin-surface-subtle);
  border: 1px solid var(--admin-border);
}

.info-label {
  display: block;
  font-size: 0.75rem;
  font-weight: 700;
  text-transform: uppercase;
  color: var(--admin-text-dim);
}

.info-value {
  margin: 4px 0 0;
  font-size: 0.92rem;
  font-weight: 700;
  color: var(--admin-text);
}

.sandbox-actions-bar {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
  margin-top: 12px;
}

.preset-controls {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.control-group {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.control-label {
  font-size: 0.82rem;
  font-weight: 700;
  color: var(--admin-text);
}

.pill-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.pill-btn {
  padding: 7px 14px;
  border-radius: 999px;
  border: 1px solid var(--admin-border-strong);
  background: var(--admin-surface);
  color: var(--admin-text);
  font-size: 0.86rem;
  font-weight: 700;
  cursor: pointer;
}

.pill-btn.active {
  background: var(--admin-primary-solid);
  border-color: var(--admin-primary-solid);
  color: #ffffff;
}

.control-grid-3 {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
  gap: 12px;
}

.bench-field {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 0.82rem;
  font-weight: 700;
  color: var(--admin-text);
}

.bench-input {
  padding: 8px 10px;
  border-radius: var(--admin-radius-sm);
  border: 1px solid var(--admin-border-strong);
  background: var(--admin-input-focus);
  color: var(--admin-text);
  font-size: 0.88rem;
}

.bench-input--sm {
  width: 96px;
}

.bench-input--xs {
  width: 78px;
}

.toggle-row {
  display: flex;
  align-items: center;
  gap: 20px;
  flex-wrap: wrap;
}

.bench-checkbox {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: 0.88rem;
  font-weight: 600;
  color: var(--admin-text);
  cursor: pointer;
}

.bench-checkbox.disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.copy-block {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.copy-block-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.code-box {
  display: block;
  padding: 10px 12px;
  border-radius: var(--admin-radius-sm);
  background: var(--admin-surface-subtle);
  border: 1px solid var(--admin-border);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 0.82rem;
  color: var(--admin-text);
  word-break: break-all;
  user-select: all;
}

.bench-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 7px;
  padding: 9px 14px;
  border-radius: var(--admin-radius-sm);
  border: 1px solid transparent;
  font-size: 0.88rem;
  font-weight: 700;
  cursor: pointer;
  transition: background 0.15s ease, opacity 0.15s ease;
}

.bench-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.bench-btn--sm {
  padding: 6px 11px;
  font-size: 0.8rem;
}

.bench-btn--primary {
  background: var(--admin-primary-solid);
  color: #ffffff;
}

.bench-btn--primary:hover:not(:disabled) {
  background: var(--admin-primary-hover);
}

.bench-btn--secondary {
  background: var(--admin-surface-subtle);
  border-color: var(--admin-border-strong);
  color: var(--admin-text);
}

.bench-btn--secondary:hover:not(:disabled) {
  background: var(--admin-surface-hover);
}

.bench-btn--ghost {
  background: transparent;
  border-color: var(--admin-border);
  color: var(--admin-text);
}

.bench-btn--danger {
  background: var(--admin-danger-soft);
  border-color: rgba(185, 28, 28, 0.25);
  color: var(--admin-danger);
}

.progress-panel {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 12px 14px;
  border-radius: var(--admin-radius-md);
  background: var(--admin-primary-soft);
  border: 1px solid var(--admin-primary-border);
}

.progress-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
  font-size: 0.88rem;
  color: var(--admin-text);
}

.progress-bar {
  height: 8px;
  border-radius: 999px;
  background: var(--admin-surface);
  overflow: hidden;
}

.progress-bar-fill {
  height: 100%;
  background: var(--admin-primary-solid);
  transition: width 0.2s ease;
}

.history-section {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.history-title {
  margin: 0;
  font-size: 0.96rem;
  font-weight: 700;
  color: var(--admin-text);
}

.results-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.result-card {
  border-radius: var(--admin-radius-md);
  border: 1px solid var(--admin-border);
  background: var(--admin-surface-subtle);
  padding: 14px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.result-card--pass {
  border-left: 4px solid var(--admin-success-solid);
}

.result-card--fail {
  border-left: 4px solid var(--admin-danger-solid);
}

.result-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
}

.result-title-group {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
  font-size: 0.92rem;
  color: var(--admin-text);
}

.result-metrics-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(155px, 1fr));
  gap: 10px;
}

.result-stat {
  background: var(--admin-surface);
  border: 1px solid var(--admin-border);
  border-radius: var(--admin-radius-sm);
  padding: 10px;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.result-stat span {
  font-size: 0.74rem;
  color: var(--admin-text-dim);
  font-weight: 700;
}

.result-stat strong {
  font-size: 0.94rem;
  color: var(--admin-text);
}

.result-stat small {
  font-size: 0.74rem;
  color: var(--admin-text-muted);
}

.problem-list {
  margin: 0;
  padding-left: 18px;
  color: var(--admin-danger);
  font-size: 0.84rem;
  font-weight: 600;
}

.bench-empty {
  margin: 0;
  color: var(--admin-text-muted);
  font-size: 0.9rem;
}
</style>
