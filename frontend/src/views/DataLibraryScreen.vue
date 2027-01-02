<template>
  <AdminLayout :breadcrumbs="breadcrumbs">
    <template #actions>
      <button
        type="button"
        class="data-refresh-btn"
        :disabled="busy || loading || dirty"
        @click="load"
      >
        {{ t('data_library.refresh_btn') }}
      </button>
    </template>

    <main class="data-page">
      <header class="data-page-header">
        <h1>{{ t('data_library.page_title', { name: event?.name || t('event_details.event_fallback') }) }}</h1>
      </header>
      <p class="scoring-note">{{ t('data_library.scoring_note') }}</p>
      <p v-if="error" role="alert" class="error">{{ error }}</p>
      <p v-if="notice" role="status" class="notice">{{ notice }}</p>
      <p v-if="loading">{{ t('data_library.loading') }}</p>
      <template v-else-if="event">
        <nav class="data-tabs" role="tablist" :aria-label="t('data_library.modules')">
          <button
            type="button"
            role="tab"
            :aria-selected="activeTab === 'unified' ? 'true' : 'false'"
            :class="{ active: activeTab === 'unified' }"
            :disabled="busy"
            @click="selectTab('unified')"
          >{{ t('data_library.all_points') }}</button>
          <button
            v-for="module in event.modules || []"
            :key="module.id"
            type="button"
            role="tab"
            :aria-selected="activeTab === module.id ? 'true' : 'false'"
            :disabled="busy"
            :class="{ active: activeTab === module.id }"
            @click="selectTab(module.id)"
          >{{ module.name }}</button>
        </nav>
        <section class="toolbar">
          <label>{{ t('data_library.show') }} <select v-model="target" :disabled="busy || dirty"><option value="players">{{ t('data_library.players') }}</option><option value="teams">{{ t('data_library.teams') }}</option></select></label>
          <label v-if="target === 'players' && canEditScores" class="search-control">
            <input
              v-model="playerSearch"
              type="search"
              class="player-search-input"
              :placeholder="t('data_library.recovery.search_placeholder')"
              :aria-label="t('data_library.recovery.search_placeholder')"
            />
          </label>
          <label v-if="target === 'players' && canEditScores && mergedCount > 0" class="merged-toggle">
            <input v-model="showMerged" type="checkbox" />
            <span>{{ t('data_library.recovery.show_merged', { count: mergedCount }) }}</span>
          </label>
          <label v-if="selectedModule && canEditScores">{{ t('data_library.manual_points_for') }}
            <select :value="manualTarget(selectedModule)" :disabled="busy || dirty" @change="saveTarget($event.target.value, $event)">
              <option value="players">{{ t('data_library.players') }}</option><option value="teams">{{ t('data_library.teams') }}</option><option value="both">{{ t('data_library.players_and_teams') }}</option>
            </select>
          </label>
          <span class="record-count">{{ t(target === 'players' ? 'data_library.players_count' : 'data_library.teams_count', { count: visibleRows.length }, visibleRows.length) }}</span>
        </section>
        <p class="sheet-hint" v-if="!selectedModule && canEditScores">{{ t('data_library.edit_hint') }}</p>
        <p class="sheet-hint" v-else-if="canEditScores && !allowsManual(selectedModule, target)">{{ t('data_library.manual_disabled', { target: target === 'players' ? t('data_library.players') : t('data_library.teams') }) }}</p>

        <template v-if="visibleRows.length">
          <div class="table-shell">
            <div class="table-wrap" role="region" :aria-label="t('data_library.spreadsheet')" tabindex="0">
              <table>
                <thead><tr><th class="row-number" scope="col">#</th><th class="name-cell" scope="col">{{ target === 'players' ? t('data_library.player') : t('data_library.team') }}</th>
                  <template v-for="module in visibleModules" :key="module.id">
                    <th v-if="target === 'players' && isGame(module)" scope="col" class="score-heading">{{ module.name }}<span>{{ t('data_library.latest_game') }}</span></th>
                    <th v-if="module.type === 'teams'" scope="col" class="score-heading">{{ module.name }}<span>{{ t(target === 'players' ? 'teams_module.earned' : 'teams_module.team_score') }}</span></th>
                    <th scope="col" class="score-heading">{{ module.name }}<span>{{ t('data_library.manual_adjustments') }}</span></th>
                  </template><th scope="col" class="total-cell">{{ t('data_library.total_points') }}</th><th v-if="canEditScores" scope="col" class="actions-cell">{{ t('data_library.actions') }}</th>
                </tr></thead>
                <tbody><tr v-for="(row, index) in visibleRows" :key="row.id" :class="{ edited: hasDraft(row), merged: row.status === 'merged' }">
                  <td class="row-number" data-label="#">{{ index + 1 }}</td>
                  <th scope="row" class="name-cell" :title="row.id">
                    <input v-if="canEditScores && target === 'players' && row.registered" maxlength="120" :aria-label="t('data_library.aria.player_name', { name: row.name })" :disabled="busy" :value="drafts[row.id]?.name ?? row.name" @input="setDraft(row, 'name', $event.target.value)" @keydown.enter.prevent="hasDraft(row) && saveRow(row)" @keydown.escape.prevent="cancelDraft(row)" />
                    <span v-else>{{ row.name }}</span>
                    <div v-if="target === 'players' && (row.teamName || row.status === 'merged')" class="player-meta-badges">
                      <span v-if="row.teamName" class="player-team-badge">
                        <i class="player-team-dot" :style="{ backgroundColor: row.teamColor || '#3B82F6' }" aria-hidden="true"></i>
                        <span>{{ row.teamName }}</span>
                      </span>
                      <span v-if="row.status === 'merged'" class="player-merged-badge">{{ t('data_library.recovery.merged_badge') }}</span>
                    </div>
                    <small>{{ row.id }}</small>
                  </th>
                  <template v-for="module in visibleModules" :key="module.id">
                    <td v-if="target === 'players' && isGame(module)" :data-label="`${module.name} · ${t('data_library.latest_game')}`">
                      <input v-if="canEditScores && selectedModule && isEditableGameScore(module) && row.game[module.id] !== undefined" :aria-label="t('data_library.aria.game_points', { name: row.name })" type="number" step="1" :disabled="busy" :value="draft(row, 'game')" @input="setDraft(row, 'game', $event.target.value)" @keydown.enter.prevent="hasDraft(row) && saveRow(row)" @keydown.escape.prevent="cancelDraft(row)" />
                      <span v-else>{{ row.game[module.id] ?? '—' }}</span>
                    </td>
                    <td v-if="module.type === 'teams'" :data-label="`${module.name} · ${t(target === 'players' ? 'teams_module.earned' : 'teams_module.team_score')}`">{{ row.awards[module.id] ?? 0 }}</td>
                    <td :data-label="`${module.name} · ${t('data_library.manual_adjustments')}`"><input v-if="canEditScores && selectedModule && row.registered && allowsManual(module, target)" :aria-label="t('data_library.aria.manual_points', { name: row.name })" type="number" step="any" :disabled="busy" :value="draft(row, 'manual')" @input="setDraft(row, 'manual', $event.target.value)" @keydown.enter.prevent="hasDraft(row) && saveRow(row)" @keydown.escape.prevent="cancelDraft(row)" /><span v-else>{{ row.manual[module.id] ?? 0 }}</span></td>
                  </template>
                  <td class="total-cell" :data-label="t('data_library.total_points')"><strong>{{ row.total }}</strong></td>
                  <td v-if="canEditScores" class="actions-cell" :data-label="t('data_library.actions')">
                    <template v-if="hasDraft(row)">
                      <button type="button" :disabled="busy" @click="saveRow(row)">{{ t('data_library.save') }}</button>
                      <button type="button" :disabled="busy" @click="cancelDraft(row)">{{ t('common.cancel') }}</button>
                    </template>
                    <div v-else-if="target === 'players' && row.registered && row.status !== 'merged'" class="row-recovery-actions">
                      <button
                        type="button"
                        class="recovery-action-btn"
                        :disabled="busy || dirty"
                        :title="t('data_library.recovery.restore_btn_title')"
                        @click="openRecoveryModal(row)"
                      >{{ t('data_library.recovery.restore_btn') }}</button>
                      <button
                        v-if="relinkCandidateCount > 1"
                        type="button"
                        class="recovery-action-btn"
                        :disabled="busy || dirty"
                        :title="t('data_library.recovery.relink_btn_title')"
                        @click="openRelinkModal(row)"
                      >{{ t('data_library.recovery.relink_btn') }}</button>
                    </div>
                    <span v-else class="actions-idle">—</span>
                  </td>
                </tr></tbody>
              </table>
            </div>
          </div>
          <div class="sheet-status"><span>{{ selectedModule?.name || t('data_library.all_points') }} · {{ target === 'players' ? t('data_library.player_scores') : t('data_library.team_scores') }}</span><span>{{ busy ? t('data_library.saving') : dirty ? t('data_library.unsaved') : t('data_library.up_to_date') }}</span></div>
        </template>
        <p v-else class="empty-rows-note">{{ t('data_library.no_rows', { target: target === 'players' ? t('data_library.players') : t('data_library.teams') }) }}</p>

        <section v-if="selectedModule?.type === 'teams'">
          <h2>{{ t('teams_module.standings') }}</h2>
          <p><router-link :to="`/admin/events/${encodeURIComponent(eventId)}/teams?moduleId=${encodeURIComponent(selectedModule.id)}`">{{ t('teams_module.manage_teams') }}</router-link></p>
          <article v-for="(result, resultIndex) in responses" :key="resultIndex">
            <p v-if="result.status">{{ t(`teams_module.${result.status}`) }}</p>
            <div class="table-shell">
              <div class="table-wrap"><table><thead><tr><th>{{ t('teams_module.rank') }}</th><th>{{ t('teams_module.team_name') }}</th><th>{{ t('teams_module.team_score') }}</th><th>{{ t('teams_module.members') }}</th></tr></thead><tbody><tr v-for="team in result.teams || []" :key="team.id"><td :data-label="t('teams_module.rank')">{{ team.rank ?? '—' }}</td><td :data-label="t('teams_module.team_name')">{{ team.name }}</td><td :data-label="t('teams_module.team_score')">{{ team.score ?? '—' }}</td><td :data-label="t('teams_module.members')">{{ team.members?.map(member => member.nickname).join(', ') }}</td></tr></tbody></table></div>
            </div>
            <h3>{{ t('teams_module.award_history') }}</h3><div v-for="award in result.awards || []" :key="award.id" class="result-award"><strong>{{ award.points > 0 ? '+' : '' }}{{ award.points }}</strong> · {{ result.teams?.find(team => team.id === award.teamId)?.name }} · {{ award.reason }} · {{ award.recipients.length }} {{ t('teams_module.members') }}</div>
          </article>
        </section>
        <section v-if="selectedModule?.type === 'form'">
          <h2>{{ t('data_library.form_responses') }}</h2>
          <p v-if="!responses.length">{{ t('data_library.no_responses') }}</p>
          <article v-for="response in responses" :key="response.id">
            <h3>{{ response.userId }}</h3>
            <label v-for="(value, key) in response.data" :key="key">{{ fieldLabel(key) }}
              <input v-if="canEditScores" :value="typeof value === 'object' ? JSON.stringify(value) : value" :disabled="busy || typeof value === 'object'" @change="saveResponse(response, key, $event.target.value)" />
              <span v-else>{{ typeof value === 'object' ? JSON.stringify(value) : value }}</span>
            </label>
          </article>
        </section>
      </template>

      <div
        v-if="recoveryModalRow"
        class="recovery-modal-overlay"
        @click.self="closeRecoveryModal"
      >
        <div
          class="recovery-modal"
          role="dialog"
          aria-modal="true"
          aria-labelledby="recovery-modal-title"
        >
          <div class="recovery-modal-header">
            <div>
              <h2 id="recovery-modal-title">{{ t('data_library.recovery.restore_modal_title') }}</h2>
              <p class="recovery-modal-subtitle">
                <strong>{{ recoveryModalRow.name }}</strong>
                <span v-if="recoveryModalRow.teamName"> · {{ recoveryModalRow.teamName }}</span>
                <span> · {{ recoveryModalRow.total }} {{ t('data_library.recovery.pts_short') }}</span>
              </p>
            </div>
            <button type="button" class="modal-close-btn" :aria-label="t('common.close')" @click="closeRecoveryModal">✕</button>
          </div>

          <p class="recovery-modal-desc">{{ t('data_library.recovery.restore_modal_desc') }}</p>

          <p v-if="recoveryLoading" class="recovery-modal-status">{{ t('data_library.recovery.generating') }}</p>
          <p v-else-if="recoveryError" class="error" role="alert">{{ recoveryError }}</p>
          <div v-else-if="recoveryTokenData" class="recovery-code-body">
            <div class="recovery-qr-box">
              <QRCodeVue :value="recoveryUrl" :size="184" level="M" />
            </div>
            <div class="recovery-code-details">
              <span class="recovery-code-label">{{ t('data_library.recovery.code_label') }}</span>
              <code class="recovery-code-value">{{ formattedRecoveryCode }}</code>
              <p class="recovery-expiry-hint">{{ t('data_library.recovery.expiry_hint') }}</p>
              <div class="recovery-copy-actions">
                <button type="button" @click="copyRecoveryCode">{{ t('data_library.recovery.copy_code') }}</button>
                <button type="button" @click="copyRecoveryLink">{{ t('data_library.recovery.copy_link') }}</button>
              </div>
              <p v-if="recoveryCopyNotice" class="recovery-copy-notice" role="status">{{ recoveryCopyNotice }}</p>
            </div>
          </div>

          <div class="recovery-modal-footer">
            <button type="button" :disabled="recoveryLoading" @click="generateRecoveryToken">{{ t('data_library.recovery.regenerate_btn') }}</button>
            <button type="button" class="modal-primary-btn" @click="closeRecoveryModal">{{ t('common.close') }}</button>
          </div>
        </div>
      </div>

      <div
        v-if="relinkSourceRow"
        class="recovery-modal-overlay"
        @click.self="closeRelinkModal"
      >
        <form
          class="recovery-modal recovery-modal--relink"
          role="dialog"
          aria-modal="true"
          aria-labelledby="relink-modal-title"
          @submit.prevent="confirmRelink"
        >
          <div class="recovery-modal-header">
            <div>
              <h2 id="relink-modal-title">{{ t('data_library.recovery.relink_modal_title') }}</h2>
              <p class="recovery-modal-subtitle">
                {{ t('data_library.recovery.relink_source_label', { name: relinkSourceRow.name }) }}
              </p>
            </div>
            <button type="button" class="modal-close-btn" :aria-label="t('common.close')" @click="closeRelinkModal">✕</button>
          </div>

          <p class="recovery-modal-desc">{{ t('data_library.recovery.relink_modal_desc') }}</p>

          <p v-if="relinkSourceRow.total !== 0" class="relink-warning" role="alert">
            {{ t('data_library.recovery.relink_nonzero_warning', { points: relinkSourceRow.total }) }}
          </p>

          <input
            v-model="relinkSearch"
            type="search"
            class="relink-search-input"
            :placeholder="t('data_library.recovery.relink_search_placeholder')"
            :aria-label="t('data_library.recovery.relink_search_placeholder')"
          />

          <div class="relink-candidate-list" role="radiogroup" :aria-label="t('data_library.recovery.relink_modal_title')">
            <p v-if="!relinkCandidates.length" class="recovery-modal-status">{{ t('data_library.recovery.no_candidates') }}</p>
            <label
              v-for="candidate in relinkCandidates"
              :key="candidate.id"
              class="relink-candidate-row"
              :class="{ selected: relinkTargetId === candidate.id }"
            >
              <input
                v-model="relinkTargetId"
                type="radio"
                name="relink-target"
                :value="candidate.id"
              />
              <span class="relink-candidate-main">
                <span class="relink-candidate-name">{{ candidate.name }}</span>
                <span class="relink-candidate-meta">
                  <span v-if="candidate.teamName" class="player-team-badge">
                    <i class="player-team-dot" :style="{ backgroundColor: candidate.teamColor || '#3B82F6' }" aria-hidden="true"></i>
                    <span>{{ candidate.teamName }}</span>
                  </span>
                  <span v-else class="relink-no-team">{{ t('data_library.recovery.no_team') }}</span>
                  <span>· {{ candidate.total }} {{ t('data_library.recovery.pts_short') }}</span>
                </span>
              </span>
            </label>
          </div>

          <p v-if="relinkError" class="error" role="alert">{{ relinkError }}</p>

          <div class="recovery-modal-footer">
            <button type="button" :disabled="relinkBusy" @click="closeRelinkModal">{{ t('common.cancel') }}</button>
            <button type="submit" class="modal-primary-btn" :disabled="relinkBusy || !relinkTargetId">
              {{ relinkBusy ? t('data_library.saving') : t('data_library.recovery.relink_confirm_btn') }}
            </button>
          </div>
        </form>
      </div>
    </main>
  </AdminLayout>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted, getCurrentInstance } from 'vue'
import { useRoute, onBeforeRouteUpdate } from 'vue-router'
import QRCodeVue from 'qrcode.vue'
import { API_BASE_URL, getAuthHeaders } from '../utils'
import { copyTextToClipboard } from '../utils/clipboard'
import { createParticipantRecovery, relinkParticipant, formatRecoveryCode } from '../services/participantRecovery'
import { session, isHostOrAbove, isAdminOrAbove } from '../session'
import AdminLayout from '../components/AdminLayout.vue'
import { extractLabel } from '../utils/labelExtractor'
import { isGame, isEditableGameScore, manualTarget, allowsManual, scoreRows, parsePoints } from '../utils/eventScores'
import { useUnsavedChanges } from '../composables/useUnsavedChanges'

const route = useRoute()
const instance = getCurrentInstance()
const t = (...args) => instance?.appContext.config.globalProperties.$t?.(...args) ?? args[0]

// Admins edit any event; hosts only edit events they own.
const canEditScores = computed(() => {
  if (isAdminOrAbove(session.user)) return true
  if (!isHostOrAbove(session.user) || !event.value) return false
  const ownerId = event.value.ownerUserId || event.value.ownerUserID || ''
  return Boolean(session.user?.id && ownerId && ownerId === session.user.id)
})

const eventId = computed(() => {
  const raw = route.params?.eventId ?? route.params?.id ?? route.query?.eventId
  if (Array.isArray(raw)) return raw[0] ? String(raw[0]) : ''
  return raw ? String(raw) : ''
})

const event = ref(null), participants = ref([]), teams = ref([]), scores = ref({}), responses = ref([])
const loading = ref(false), busy = ref(false), error = ref(''), notice = ref(''), activeTab = ref('unified'), target = ref('players'), drafts = ref({})
const playerSearch = ref(''), showMerged = ref(false)
const recoveryModalRow = ref(null), recoveryTokenData = ref(null), recoveryLoading = ref(false), recoveryError = ref(''), recoveryCopyNotice = ref('')
const relinkSourceRow = ref(null), relinkTargetId = ref(''), relinkSearch = ref(''), relinkBusy = ref(false), relinkError = ref('')
const selectedModule = computed(() => event.value?.modules?.find(m => m.id === activeTab.value))
const visibleModules = computed(() => selectedModule.value ? [selectedModule.value] : event.value?.modules || [])
const rows = computed(() => event.value ? scoreRows(event.value, participants.value, teams.value, scores.value, target.value, activeTab.value) : [])
const mergedCount = computed(() => target.value === 'players' ? rows.value.filter(r => r.status === 'merged' && r.total === 0).length : 0)
const visibleRows = computed(() => {
  if (target.value !== 'players') return rows.value
  const q = playerSearch.value.trim().toLowerCase()
  return rows.value.filter(row => {
    if (!showMerged.value && row.status === 'merged' && row.total === 0) return false
    if (!q) return true
    return (
      String(row.name || '').toLowerCase().includes(q) ||
      String(row.teamName || '').toLowerCase().includes(q) ||
      String(row.id || '').toLowerCase().includes(q)
    )
  })
})
const relinkCandidateCount = computed(() => rows.value.filter(r => r.registered && r.status !== 'merged').length)
const relinkCandidates = computed(() => {
  if (!relinkSourceRow.value) return []
  const q = relinkSearch.value.trim().toLowerCase()
  return rows.value
    .filter(r => r.registered && r.status !== 'merged' && r.id !== relinkSourceRow.value.id)
    .filter(r => !q || String(r.name || '').toLowerCase().includes(q) || String(r.teamName || '').toLowerCase().includes(q) || String(r.id || '').toLowerCase().includes(q))
    .sort((a, b) => {
      const aHasTeam = a.teamName ? 1 : 0
      const bHasTeam = b.teamName ? 1 : 0
      if (aHasTeam !== bHasTeam) return bHasTeam - aHasTeam
      if (a.total !== b.total) return b.total - a.total
      return a.name.localeCompare(b.name)
    })
})
const recoveryUrl = computed(() => {
  if (!recoveryTokenData.value?.token || typeof window === 'undefined') return ''
  const qs = new URLSearchParams()
  qs.set('restore', recoveryTokenData.value.token)
  return `${window.location.origin}/?${qs.toString()}`
})
const formattedRecoveryCode = computed(() => formatRecoveryCode(recoveryTokenData.value?.code || ''))
const dirty = computed(() => Object.keys(drafts.value).length > 0)

const breadcrumbs = computed(() => [
  { label: t('admin_shell.events'), to: '/admin/events' },
  {
    label: event.value?.name || t('event_details.event_fallback'),
    to: eventId.value ? `/admin/events/${encodeURIComponent(eventId.value)}` : '/admin/events'
  },
  { label: t('data_library.breadcrumb') }
])

let generation = 0
const path = suffix => `/events/${encodeURIComponent(eventId.value)}${suffix}`
const modulePath = () => path(`/modules/${encodeURIComponent(activeTab.value)}`)
async function request(url, method = 'GET', body) {
  const response = await fetch(`${API_BASE_URL}${url}`, { method, headers: { ...getAuthHeaders(), ...(body !== undefined ? { 'Content-Type': 'application/json' } : {}) }, ...(body !== undefined ? { body: JSON.stringify(body) } : {}) })
  if (!response.ok) throw new Error((await response.text()) || t('data_library.errors.request_failed', { status: response.status }))
  return response.status === 204 ? null : response.json()
}
async function load() {
  const current = ++generation
  loading.value = true; error.value = ''; drafts.value = {}; event.value = null
  try {
    if (!eventId.value) throw new Error(t('data_library.errors.open_from_event'))
    const [e, p, pt, s] = await Promise.all([request(path('')), request(path('/participants')), request(path('/teams')), request(path('/scores'))])
    if (current !== generation) return
    event.value = e; participants.value = p || []; teams.value = pt || []; scores.value = s
    if (!e.modules?.some(m => m.id === activeTab.value)) activeTab.value = 'unified'
    await loadResponses()
  } catch (err) { if (current === generation) error.value = err.message }
  finally { if (current === generation) loading.value = false }
}
async function loadResponses() {
  const tab = activeTab.value
  responses.value = []
  if (!['form', 'teams'].includes(selectedModule.value?.type)) return
  const result = await request(modulePath() + '/responses')
  if (activeTab.value === tab) responses.value = result.responses || []
}
async function selectTab(id) {
  if (Object.keys(drafts.value).length) { error.value = t('data_library.errors.save_or_cancel_tab'); return }
  activeTab.value = id; error.value = ''; notice.value = ''
  try { await loadResponses() } catch (err) { if (activeTab.value === id) error.value = err.message }
}
function draft(row, kind) {
  if (drafts.value[row.id]?.[kind] !== undefined) return drafts.value[row.id][kind]
  const raw = row[kind]?.[activeTab.value]
  return raw !== undefined ? raw : (kind === 'game' ? '' : 0)
}
function setDraft(row, kind, value) {
  const baseline = kind === 'name'
    ? String(row.name ?? '')
    : String(row[kind]?.[activeTab.value] ?? (kind === 'game' ? '' : 0))
  const nextRow = { ...drafts.value[row.id] }
  if (String(value) === baseline) {
    delete nextRow[kind]
  } else {
    nextRow[kind] = value
  }
  if (Object.keys(nextRow).length === 0) {
    const next = { ...drafts.value }
    delete next[row.id]
    drafts.value = next
  } else {
    drafts.value[row.id] = nextRow
  }
}
function cancelDraft(row) {
  if (!drafts.value[row.id]) return
  const next = { ...drafts.value }
  delete next[row.id]
  drafts.value = next
}
function hasDraft(row) { return !!drafts.value[row.id] }
async function refreshScores() {
  const [updatedScores, updatedParticipants] = await Promise.all([request(path('/scores')), request(path('/participants'))])
  scores.value = updatedScores
  participants.value = updatedParticipants || []
}
async function saveRow(row) {
  busy.value = true; error.value = ''; notice.value = ''
  try {
    const values = drafts.value[row.id]
    const game = values.game === undefined || !isEditableGameScore(selectedModule.value) ? undefined : parsePoints(values.game, true)
    const manual = values.manual === undefined ? undefined : parsePoints(values.manual)
    const name = values.name === undefined ? undefined : values.name.trim()
    if (name !== undefined && (!name || name.length > 120)) throw new Error(t('data_library.errors.invalid_player_name'))
    if (name !== undefined) {
      await request(path(`/participants/${encodeURIComponent(row.id)}/name`), 'POST', { displayName: name })
      delete values.name
    }
    if (game !== undefined) {
      await request(modulePath() + `/quiz-scores/${encodeURIComponent(row.id)}`, 'PUT', { score: game })
      delete values.game
    }
    if (manual !== undefined) {
      await request(modulePath() + `/manual-scores/${target.value}/${encodeURIComponent(row.id)}`, 'PUT', { points: manual })
      delete values.manual
    }
    delete drafts.value[row.id]
    await refreshScores()
    await loadResponses()
    notice.value = t('data_library.notices.row_saved', { name: name ?? row.name })
  } catch (err) {
    const code = err?.code
    const message = ['points_required', 'points_integer', 'points_invalid'].includes(code)
      ? t(`data_library.errors.${code}`)
      : err.message
    error.value = t('data_library.errors.save_failed', { message })
    try { await refreshScores() } catch {  }
  } finally { busy.value = false }
}
async function saveTarget(value, event) {
  busy.value = true; error.value = ''
  try {
    await request(modulePath() + '/manual-score-target', 'PUT', { target: value })
    selectedModule.value.data = { ...selectedModule.value.data, manualScoreTarget: value }; drafts.value = {}
    notice.value = t('data_library.notices.manual_target_saved')
  } catch (err) {
    error.value = err.message
    if (event?.target && selectedModule.value) {
      event.target.value = manualTarget(selectedModule.value)
    }
  } finally { busy.value = false }
}
function fieldLabel(key) {
  const field = selectedModule.value?.data?.timeline?.find(step => step.id === key)
  return field?.data?.label ? extractLabel(field.data.label) : key
}
async function saveResponse(response, key, value) {
  busy.value = true; error.value = ''
  try {
    const data = { ...response.data, [key]: value }
    if (key === 'step_welcome_name') {
      await request(path(`/participants/${encodeURIComponent(response.userId)}/name`), 'POST', { displayName: value })
      data[key] = value.trim()
      await refreshScores()
    }
    await request(modulePath() + `/responses/${encodeURIComponent(response.id)}`, 'PUT', { data })
    response.data = data; notice.value = t('data_library.notices.response_saved')
  } catch (err) { error.value = t('data_library.errors.response_save_failed', { message: err.message }); try { await loadResponses() } catch {  } }
  finally { busy.value = false }
}
const { confirmLeave } = useUnsavedChanges(computed(() => busy.value || dirty.value), {
  onConfirm: () => { drafts.value = {} }
})
onBeforeRouteUpdate(async () => confirmLeave())
watch(target, () => { drafts.value = {}; notice.value = '' })
watch(eventId, load, { immediate: true })

async function generateRecoveryToken() {
  if (!recoveryModalRow.value || !eventId.value) return
  recoveryLoading.value = true
  recoveryError.value = ''
  recoveryCopyNotice.value = ''
  try {
    recoveryTokenData.value = await createParticipantRecovery(eventId.value, recoveryModalRow.value.id)
  } catch (err) {
    recoveryError.value = err?.message || t('data_library.recovery.generate_failed')
  } finally {
    recoveryLoading.value = false
  }
}

function openRecoveryModal(row) {
  recoveryModalRow.value = row
  recoveryTokenData.value = null
  recoveryError.value = ''
  recoveryCopyNotice.value = ''
  void generateRecoveryToken()
}

function closeRecoveryModal() {
  recoveryModalRow.value = null
  recoveryTokenData.value = null
  recoveryError.value = ''
  recoveryCopyNotice.value = ''
}

async function copyRecoveryCode() {
  if (!formattedRecoveryCode.value) return
  const ok = await copyTextToClipboard(formattedRecoveryCode.value)
  recoveryCopyNotice.value = ok ? t('data_library.recovery.copied_code') : t('data_library.recovery.copy_failed')
}

async function copyRecoveryLink() {
  if (!recoveryUrl.value) return
  const ok = await copyTextToClipboard(recoveryUrl.value)
  recoveryCopyNotice.value = ok ? t('data_library.recovery.copied_link') : t('data_library.recovery.copy_failed')
}

function openRelinkModal(row) {
  relinkSourceRow.value = row
  relinkTargetId.value = ''
  relinkSearch.value = ''
  relinkError.value = ''
}

function closeRelinkModal() {
  relinkSourceRow.value = null
  relinkTargetId.value = ''
  relinkSearch.value = ''
  relinkError.value = ''
}

async function confirmRelink() {
  if (!relinkSourceRow.value || !relinkTargetId.value || relinkBusy.value) return
  relinkBusy.value = true
  relinkError.value = ''
  const sourceName = relinkSourceRow.value.name
  const targetRow = rows.value.find(r => r.id === relinkTargetId.value)
  try {
    await relinkParticipant(eventId.value, relinkSourceRow.value.id, relinkTargetId.value)
    closeRelinkModal()
    await refreshScores()
    notice.value = t('data_library.recovery.relink_success', {
      from: sourceName,
      to: targetRow?.name || relinkTargetId.value,
    })
  } catch (err) {
    relinkError.value = err?.message || t('data_library.recovery.relink_failed')
  } finally {
    relinkBusy.value = false
  }
}

function onModalKeydown(evt) {
  if (evt.key !== 'Escape') return
  if (recoveryModalRow.value) closeRecoveryModal()
  else if (relinkSourceRow.value) closeRelinkModal()
}

onMounted(() => {
  if (typeof window !== 'undefined') window.addEventListener('keydown', onModalKeydown)
})

onUnmounted(() => {
  if (typeof window !== 'undefined') window.removeEventListener('keydown', onModalKeydown)
})
</script>

<style scoped>
.data-refresh-btn {
  min-height: 38px;
  padding: 6px 14px;
  border: 1px solid var(--admin-border-strong, var(--app-border-strong));
  border-radius: var(--admin-radius-sm, 8px);
  background: var(--admin-surface, var(--app-card));
  color: var(--admin-text, var(--app-ink));
  font: inherit;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
}

.data-refresh-btn:hover:not(:disabled) {
  background: var(--admin-surface-hover, var(--app-surface-hover));
}

.data-refresh-btn:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.data-page {
  --page: var(--admin-bg, var(--app-bg));
  --sheet: var(--admin-surface, var(--app-card));
  --line: var(--admin-border, var(--app-border));
  --ink: var(--admin-text, var(--app-ink));
  --muted: var(--admin-text-muted, var(--app-muted));
  container: data-page / inline-size;
  box-sizing: border-box;
  width: 100%;
  min-height: 100%;
  scroll-padding-bottom: calc(84px + env(safe-area-inset-bottom, 0px));
  padding: 20px max(28px, env(safe-area-inset-right, 0px)) calc(64px + env(safe-area-inset-bottom, 0px)) max(28px, env(safe-area-inset-left, 0px));
  background: var(--page);
  color: var(--ink);
  font-size: 13px;
  line-height: 1.45;
}
.data-page *, .data-page *::before, .data-page *::after { box-sizing: border-box; }
.data-page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 12px;
  padding: 14px 18px;
  background: var(--sheet);
  border: 1px solid var(--line);
  border-radius: var(--admin-radius-md, 10px);
  box-shadow: var(--admin-shadow, var(--app-shadow-soft));
}
h1 {
  flex: 1;
  min-inline-size: 0;
  margin: 0;
  font-size: 22px;
  font-weight: 800;
  letter-spacing: -.02em;
  color: var(--ink);
  overflow-wrap: break-word;
  text-wrap: balance;
}
p { color: var(--muted); margin: 12px 0; text-wrap: pretty; overflow-wrap: break-word; }
.scoring-note { font-size: 12.5px; margin: 0 0 18px; max-width: 1000px; }
.empty-rows-note {
  padding: 18px 16px;
  border: 1px dashed var(--admin-border-strong, var(--app-border-strong));
  border-radius: var(--admin-radius-sm, 8px);
  background: var(--sheet);
  color: var(--muted);
  margin-top: 12px;
}
.data-page button, .data-page select, .data-page input {
  font: inherit;
  color: var(--ink);
  background: var(--admin-surface-subtle, var(--app-surface));
  border: 1px solid var(--admin-border-strong, var(--app-border-strong));
  border-radius: var(--admin-radius-sm, 8px);
  box-shadow: none;
  min-height: 32px;
  padding: 5px 10px;
  margin: 0;
}
.data-page button { cursor: pointer; white-space: nowrap; font-weight: 600; }
.data-page button:hover:not(:disabled) {
  background: var(--admin-surface-hover, var(--app-surface-hover));
  border-color: var(--admin-primary-border, var(--app-accent-border));
}
.data-page button:disabled {
  color: var(--admin-text-dim, var(--app-dim));
  background: transparent;
  border-color: var(--line);
  opacity: 0.55;
  cursor: not-allowed;
}
.data-page :is(button, select, input, .table-wrap):focus-visible {
  outline: 2px solid var(--admin-focus, var(--app-accent));
  outline-offset: 2px;
}
.data-tabs {
  display: flex;
  align-items: end;
  flex-wrap: nowrap;
  gap: 6px;
  overflow-x: auto;
  overscroll-behavior-x: contain;
  scrollbar-width: thin;
  padding: 6px 8px 0;
  border: 1px solid var(--line);
  border-radius: var(--admin-radius-md, 10px) var(--admin-radius-md, 10px) 0 0;
  background-color: var(--sheet);
  background-image:
    linear-gradient(to right, var(--sheet) 30%, transparent),
    linear-gradient(to left, var(--sheet) 30%, transparent),
    linear-gradient(to right, rgba(0, 0, 0, 0.08), transparent),
    linear-gradient(to left, rgba(0, 0, 0, 0.08), transparent);
  background-position: left center, right center, left center, right center;
  background-size: 28px 100%, 28px 100%, 14px 100%, 14px 100%;
  background-repeat: no-repeat;
  background-attachment: local, local, scroll, scroll;
}
.data-page .data-tabs button {
  flex: none;
  white-space: nowrap;
  min-block-size: 44px;
  background: transparent;
  border-color: transparent;
  border-radius: 6px 6px 0 0;
  padding: 9px 16px;
  color: var(--muted);
}
.data-page .data-tabs button.active {
  background: var(--admin-primary-soft, var(--app-accent-soft));
  color: var(--admin-primary, var(--app-accent));
  border-color: var(--admin-primary-border, var(--app-accent-border));
  border-bottom-color: transparent;
  box-shadow: inset 0 2px 0 var(--admin-primary, var(--app-accent));
  font-weight: 700;
}
:global(html[data-admin-appearance="true"] main.data-page nav button) {
  background: transparent !important;
  border-color: transparent !important;
  color: var(--admin-text-muted) !important;
}
:global(html[data-admin-appearance="true"] main.data-page nav button:hover:not(:disabled)) {
  background: var(--admin-surface-hover) !important;
  color: var(--admin-text) !important;
}
:global(html[data-admin-appearance="true"] main.data-page nav button.active) {
  background: var(--admin-primary-soft) !important;
  color: var(--admin-primary) !important;
  border: 1px solid color-mix(in srgb, var(--admin-primary) 45%, var(--admin-border)) !important;
  box-shadow: inset 0 2px 0 var(--admin-primary) !important;
  font-weight: 700;
}
.toolbar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px 24px;
  padding: 12px 14px;
  background: var(--admin-surface-subtle, var(--app-surface));
  border: 1px solid var(--line);
  border-top: 0;
  border-radius: 0 0 var(--admin-radius-md, 10px) var(--admin-radius-md, 10px);
}
label { display: inline-flex; align-items: center; gap: 9px; color: var(--muted); font-size: 12.5px; font-weight: 600; }
.data-page select { max-width: 100%; }
.record-count { margin-left: auto; color: var(--muted); font-size: 12px; font-variant-numeric: tabular-nums; }
.sheet-hint { font-size: 12px; margin: 10px 1px; }
.table-shell {
  container: data-table-shell / inline-size;
  margin-top: 12px;
}
.table-wrap {
  container: data-table / inline-size;
  overflow: auto;
  max-height: 65vh;
  background: var(--sheet);
  border: 1px solid var(--line);
  border-radius: var(--admin-radius-md, 10px) var(--admin-radius-md, 10px) 0 0;
  scrollbar-color: var(--admin-border-strong, var(--app-border-strong)) transparent;
}
table { border-collapse: separate; border-spacing: 0; width: 100%; table-layout: auto; font-variant-numeric: tabular-nums; }
th, td { height: 42px; padding: 5px 12px; border-right: 1px solid var(--line); border-bottom: 1px solid var(--line); text-align: right; background: var(--sheet); color: var(--ink); vertical-align: middle; }
th:last-child, td:last-child { border-right: 0; }
thead th { position: sticky; top: 0; z-index: 3; height: 52px; background: var(--admin-surface-subtle, var(--app-surface)); color: var(--ink); font-size: 12px; font-weight: 700; border-bottom-color: var(--admin-border-strong, var(--app-border-strong)); }
.score-heading { width: 166px; min-width: 166px; overflow-wrap: anywhere; }
.score-heading span { display: block; font-size: 11px; font-weight: 500; color: var(--muted); margin-top: 2px; }
.row-number { width: 42px; min-width: 42px; max-width: 42px; padding: 5px 8px; text-align: center; position: sticky; left: 0; z-index: 2; background: var(--admin-surface-subtle, var(--app-surface)); color: var(--muted); font-size: 11px; font-weight: 600; }
.name-cell { position: sticky; left: 42px; z-index: 2; width: 210px; min-width: 210px; max-width: 240px; text-align: left; border-right-color: var(--admin-border-strong, var(--app-border-strong)); font-weight: 600; }
.name-cell > span { display: block; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
.name-cell small { display: block; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; font-weight: 400; color: var(--muted); font-size: 10.5px; margin-top: 1px; }
thead .row-number, thead .name-cell { z-index: 4; background: var(--admin-surface-subtle, var(--app-surface)); }
.total-cell { width: 130px; min-width: 130px; background: var(--admin-surface-subtle, var(--app-surface)); font-weight: 700; }
.actions-cell { min-width: 176px; text-align: left; white-space: nowrap; }
.actions-idle { color: var(--admin-text-dim, var(--app-dim)); font-size: 13px; }
.data-page .actions-cell button { min-height: 28px; font-size: 12px; padding: 4px 10px; margin-right: 5px; }
tbody tr:nth-child(even) > td:not(.row-number):not(.total-cell), tbody tr:nth-child(even) > .name-cell { background: color-mix(in srgb, var(--admin-surface-subtle, var(--app-surface)) 55%, var(--sheet)); }
tbody tr:hover > td:not(.row-number), tbody tr:hover > .name-cell { background: var(--admin-surface-hover, var(--app-surface-hover)); }
tbody tr.edited > td:not(.row-number), tbody tr.edited > .name-cell { background: var(--admin-primary-soft, var(--app-accent-soft)); }
:global(html[data-admin-appearance="true"] main.data-page table tbody tr.edited > :is(td, th)) {
  background: color-mix(in srgb, var(--admin-primary) 12%, var(--admin-surface)) !important;
}
.data-page td input[type="number"] { width: 100%; min-width: 0; min-height: 28px; height: 28px; padding: 3px 5px; text-align: right; background: transparent; border: 1px solid transparent; border-radius: 4px; font-variant-numeric: tabular-nums; appearance: textfield; }
.data-page td input[type="number"]::-webkit-inner-spin-button, .data-page td input[type="number"]::-webkit-outer-spin-button { appearance: none; margin: 0; }
.data-page td input:hover:not(:disabled) { border-color: var(--admin-border-strong, var(--app-border-strong)); background: var(--admin-surface-hover, var(--app-surface-hover)); }
.data-page td input:focus { border-color: var(--admin-primary, var(--app-accent)); outline: 1px solid var(--admin-primary, var(--app-accent)); outline-offset: 0; background: var(--admin-input-focus, var(--app-input-focus)); }
.data-page td input:disabled { color: var(--muted); }
.data-page .name-cell input {
  width: 100%;
  min-width: 0;
  min-height: 28px;
  padding: 3px 6px;
  background: transparent;
  border: 1px solid transparent;
  border-radius: 4px;
  font-weight: 500;
}
.data-page .name-cell input:hover:not(:disabled) {
  border-color: var(--admin-border-strong, var(--app-border-strong));
  background: var(--admin-surface-hover, var(--app-surface-hover));
}
.data-page .name-cell input:focus {
  border-color: var(--admin-primary, var(--app-accent));
  background: var(--admin-input-focus, var(--app-input-focus));
  outline: 1px solid var(--admin-primary, var(--app-accent));
  outline-offset: 0;
}
.sheet-status {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  padding: 8px 12px;
  font-size: 11.5px;
  color: var(--muted);
  background: var(--admin-surface-subtle, var(--app-surface));
  border: 1px solid var(--line);
  border-top: 0;
  border-radius: 0 0 var(--admin-radius-md, 10px) var(--admin-radius-md, 10px);
}
.error, .notice { padding: 9px 12px; border: 1px solid; border-radius: var(--admin-radius-sm, 8px); font-size: 12.5px; font-weight: 600; overflow-wrap: break-word; }
.error {
  color: var(--admin-danger, var(--app-rose-ink));
  background: var(--admin-danger-soft, var(--app-rose-bg));
  border-color: color-mix(in srgb, var(--admin-danger, var(--app-rose-ink)) 35%, transparent);
}
.notice {
  color: var(--admin-success, var(--app-mint-ink));
  background: var(--admin-success-soft, var(--app-mint-bg));
  border-color: color-mix(in srgb, var(--admin-success, var(--app-mint-ink)) 35%, transparent);
}
:global(html[data-admin-appearance="true"] main.data-page > section:not(.toolbar)) {
  background: transparent !important;
  border: none !important;
  box-shadow: none !important;
  margin-top: 24px;
  padding: 0;
}
.result-award { padding: 8px 0; border-bottom: 1px solid var(--line); overflow-wrap: break-word; }
a, :global(html[data-admin-appearance="true"] main.data-page a) { color: var(--admin-primary, var(--app-accent)); }
h2 { font-size: 16px; font-weight: 700; margin-top: 24px; color: var(--ink); text-wrap: balance; }
h3 { font-size: 13.5px; font-weight: 700; margin: 0 0 10px; color: var(--ink); overflow-wrap: anywhere; }
article { min-inline-size: 0; padding: 14px; border: 1px solid var(--line); border-radius: var(--admin-radius-md, 10px); background: var(--sheet); box-shadow: var(--admin-shadow, var(--app-shadow-soft)); margin-top: 12px; }
article h3:not(:first-child) { margin-top: 18px; }
article label { margin: 4px 16px 4px 0; }
.data-page article input { width: 240px; max-width: 100%; min-inline-size: 0; }

@media (max-width: 768px) {
  .data-refresh-btn {
    width: 100%;
    min-block-size: 44px;
  }

  .data-page {
    padding: 14px max(12px, env(safe-area-inset-right, 0px)) calc(64px + env(safe-area-inset-bottom, 0px)) max(12px, env(safe-area-inset-left, 0px));
  }

  .data-tabs {
    flex-wrap: wrap;
    overflow-x: visible;
    padding: 8px;
    gap: 6px;
    background-image: none;
    border-radius: var(--admin-radius-sm, 8px);
    border: 1px solid var(--line);
  }

  .data-page .data-tabs button {
    border-radius: var(--admin-radius-sm, 8px);
    border: 1px solid var(--line);
  }

  :global(html[data-admin-appearance="true"] main.data-page nav button) {
    border-color: var(--admin-border) !important;
  }

  :global(html[data-admin-appearance="true"] main.data-page nav button.active) {
    box-shadow: none !important;
  }

  .toolbar {
    margin-top: 8px;
    border-top: 1px solid var(--line) !important;
    border-radius: var(--admin-radius-sm, 8px) !important;
  }

  .data-page .name-cell input {
    border-color: var(--line);
    background: var(--sheet);
  }

  .data-page button,
  .data-page select,
  .data-page input,
  .data-page .actions-cell button,
  .data-page td input[type="number"],
  .data-page .name-cell input {
    min-block-size: 44px;
    min-height: 44px;
  }

  .data-page a {
    display: inline-flex;
    align-items: center;
    min-block-size: 44px;
  }
}

@container data-page (inline-size <= 700px) {
  .data-page-header {
    gap: 10px;
    flex-wrap: wrap;
    padding: 12px;
  }
  h1 {
    font-size: clamp(18px, 4.8vw, 22px);
  }
  .name-cell { width: 155px; min-width: 155px; max-width: 185px; }
  .score-heading { width: 135px; min-width: 135px; }
  .sheet-status { flex-wrap: wrap; }
  article label {
    display: grid;
    gap: 6px;
    margin: 10px 0;
  }
  .data-page article input {
    width: 100%;
    min-block-size: 44px;
    font-size: 16px;
  }
}

@container data-page (inline-size <= 640px) {
  .toolbar {
    flex-direction: column;
    align-items: stretch;
    gap: 10px;
  }
  .toolbar label {
    display: flex;
    flex-direction: column;
    align-items: stretch;
    gap: 6px;
    width: 100%;
  }
  .toolbar select {
    width: 100%;
    min-block-size: 44px;
    font-size: 16px;
  }
  .record-count { margin-left: 0; }
  .sheet-status {
    border-top: 1px solid var(--line);
    border-radius: var(--admin-radius-sm, 8px);
    margin-top: 4px;
  }
}

@container data-table-shell (inline-size < 640px) {
  .table-wrap,
  :global(html[data-admin-appearance="true"] main.data-page .table-shell .table-wrap) {
    max-height: none;
    min-height: 0;
    overflow: visible;
    border: none;
    background: transparent !important;
    box-shadow: none !important;
  }
}

@container data-table (inline-size < 640px) {
  table, tbody, tr, th, td {
    display: block;
    width: 100%;
  }
  table,
  :global(html[data-admin-appearance="true"] main.data-page .table-wrap table) {
    background: transparent !important;
  }
  thead { display: none; }
  tbody tr {
    margin-block-end: 14px;
    border: 1px solid var(--line);
    border-radius: var(--admin-radius-md, 10px);
    overflow: hidden;
    background: var(--sheet);
  }
  tbody tr:last-child { margin-block-end: 0; }
  th, td {
    position: static;
    left: auto;
    width: 100%;
    min-width: 0;
    max-width: none;
    height: auto;
    border-right: 0;
    border-bottom: 1px solid var(--line);
  }
  td {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 12px;
    min-height: 44px;
    padding: 10px 14px;
    text-align: right;
    overflow-wrap: break-word;
    background: transparent;
  }
  td::before {
    content: attr(data-label);
    font-size: 12px;
    font-weight: 600;
    color: var(--muted);
    text-align: left;
    flex: 1 1 auto;
    overflow-wrap: break-word;
  }
  tbody tr > td:last-child { border-bottom: 0; }
  tbody tr:nth-child(even) > td:not(.row-number):not(.total-cell),
  tbody tr:hover > td:not(.row-number) {
    background: transparent;
  }
  :global(html[data-admin-appearance="true"] main.data-page .table-wrap table tbody tr > td),
  :global(html[data-admin-appearance="true"] main.data-page .table-wrap tbody tr:nth-child(even) > td),
  :global(html[data-admin-appearance="true"] main.data-page .table-wrap tbody tr:hover > td) {
    background: transparent !important;
  }
  .row-number {
    position: static;
    left: auto;
    z-index: auto;
    width: 100%;
    min-width: 0;
    max-width: none;
    justify-content: flex-start;
    gap: 2px;
    min-height: 0;
    padding: 10px 14px 2px;
    border-bottom: 0;
    text-align: left;
    font-size: 11px;
    font-weight: 600;
    color: var(--muted);
    background: var(--admin-surface-subtle, var(--app-surface));
  }
  td.row-number::before {
    flex: 0 0 auto;
    font-size: 11px;
  }
  .name-cell {
    position: static;
    left: auto;
    z-index: auto;
    width: 100%;
    min-width: 0;
    max-width: none;
    padding: 4px 14px 12px;
    text-align: left;
    background: var(--admin-surface-subtle, var(--app-surface));
  }
  .name-cell > span {
    white-space: normal;
    overflow-wrap: break-word;
    font-size: 15px;
    font-weight: 600;
  }
  .name-cell small {
    white-space: normal;
    overflow-wrap: anywhere;
    margin-top: 3px;
  }
  .data-page .name-cell input {
    width: 100%;
    min-height: 44px;
    font-size: 16px;
    padding: 8px 10px;
    background: var(--sheet);
    border-color: var(--admin-border-strong, var(--app-border-strong));
  }
  :global(html[data-admin-appearance="true"] main.data-page .table-wrap tbody tr > td.row-number),
  :global(html[data-admin-appearance="true"] main.data-page .table-wrap tbody tr > th.name-cell),
  :global(html[data-admin-appearance="true"] main.data-page .table-wrap tbody tr:nth-child(even) > td.row-number),
  :global(html[data-admin-appearance="true"] main.data-page .table-wrap tbody tr:nth-child(even) > th.name-cell),
  :global(html[data-admin-appearance="true"] main.data-page .table-wrap tbody tr:hover > td.row-number),
  :global(html[data-admin-appearance="true"] main.data-page .table-wrap tbody tr:hover > th.name-cell) {
    background: var(--admin-surface-subtle) !important;
  }
  .total-cell {
    width: 100%;
    min-width: 0;
    max-width: none;
    background: var(--admin-surface-subtle, var(--app-surface));
  }
  :global(html[data-admin-appearance="true"] main.data-page .table-wrap tbody tr > td.total-cell),
  :global(html[data-admin-appearance="true"] main.data-page .table-wrap tbody tr:nth-child(even) > td.total-cell),
  :global(html[data-admin-appearance="true"] main.data-page .table-wrap tbody tr:hover > td.total-cell) {
    background: var(--admin-surface-subtle) !important;
  }
  tbody tr.edited,
  :global(html[data-admin-appearance="true"] main.data-page .table-wrap tbody tr.edited) {
    border-color: var(--admin-primary, var(--app-accent)) !important;
    background: color-mix(in srgb, var(--admin-primary, var(--app-accent)) 8%, var(--sheet)) !important;
  }
  :global(html[data-admin-appearance="true"] main.data-page .table-wrap tbody tr.edited > td.row-number),
  :global(html[data-admin-appearance="true"] main.data-page .table-wrap tbody tr.edited > th.name-cell),
  :global(html[data-admin-appearance="true"] main.data-page .table-wrap tbody tr.edited > td.total-cell) {
    background: color-mix(in srgb, var(--admin-primary) 16%, var(--admin-surface-subtle)) !important;
  }
  .data-page td input[type="number"] {
    width: min(140px, 45%);
    height: auto;
    min-height: 44px;
    font-size: 16px;
    padding: 6px 10px;
    border-color: var(--admin-border-strong, var(--app-border-strong));
    background: var(--admin-surface-subtle, var(--app-surface));
  }
  .actions-cell {
    width: 100%;
    min-width: 0;
    max-width: none;
    white-space: normal;
    flex-wrap: wrap;
    justify-content: flex-end;
    gap: 8px;
  }
  .data-page .actions-cell button {
    min-block-size: 44px;
    min-height: 44px;
    font-size: 13px;
    padding: 6px 14px;
    margin-right: 0;
  }
}

@media (pointer: coarse) {
  .data-page button,
  .data-page select,
  .data-page input,
  .data-page .actions-cell button,
  .data-page td input[type="number"],
  .data-page .name-cell input {
    min-block-size: 44px;
    min-inline-size: 44px;
  }
  .data-page td input[type="number"] {
    min-height: 44px;
    height: auto;
  }
  .data-page a {
    display: inline-flex;
    align-items: center;
    min-block-size: 44px;
  }
}

.player-search-input {
  width: 220px;
  max-width: 100%;
}

.merged-toggle {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  cursor: pointer;
}

.merged-toggle input[type="checkbox"] {
  min-height: auto;
  min-inline-size: auto;
  padding: 0;
}

.player-meta-badges {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 3px;
}

.player-team-badge {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 11px;
  font-weight: 600;
  color: var(--ink);
  background: var(--admin-surface-subtle, var(--app-surface));
  border: 1px solid var(--line);
  border-radius: 999px;
  padding: 1px 7px;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.player-team-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex: none;
}

.player-merged-badge {
  font-size: 10.5px;
  font-weight: 700;
  color: var(--muted);
  background: var(--admin-surface-subtle, var(--app-surface));
  border: 1px dashed var(--admin-border-strong, var(--app-border-strong));
  border-radius: 999px;
  padding: 1px 7px;
}

tbody tr.merged > td:not(.row-number),
tbody tr.merged > .name-cell {
  opacity: 0.65;
}

.row-recovery-actions {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.recovery-modal-overlay {
  position: fixed;
  inset: 0;
  z-index: 60;
  background: rgba(15, 23, 42, 0.56);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
}

.recovery-modal {
  width: min(520px, 100%);
  max-height: min(88vh, 720px);
  overflow-y: auto;
  background: var(--sheet);
  color: var(--ink);
  border: 1px solid var(--admin-border-strong, var(--app-border-strong));
  border-radius: var(--admin-radius-md, 12px);
  box-shadow: 0 20px 50px rgba(0, 0, 0, 0.25);
  padding: 20px;
}

.recovery-modal-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}

.recovery-modal-header h2 {
  margin: 0;
  font-size: 18px;
}

.recovery-modal-subtitle {
  margin: 4px 0 0;
  font-size: 13px;
  color: var(--muted);
}

.recovery-modal-desc {
  margin: 12px 0 14px;
  font-size: 13px;
  color: var(--muted);
}

.recovery-modal-status {
  margin: 16px 0;
  text-align: center;
  color: var(--muted);
}

.modal-close-btn {
  min-width: 32px;
  padding: 4px 8px;
}

.recovery-code-body {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 18px;
  padding: 14px;
  border-radius: var(--admin-radius-sm, 10px);
  background: var(--admin-surface-subtle, var(--app-surface));
  border: 1px solid var(--line);
}

.recovery-qr-box {
  background: #ffffff;
  padding: 10px;
  border-radius: 10px;
  border: 1px solid var(--line);
  display: flex;
  align-items: center;
  justify-content: center;
}

.recovery-code-details {
  flex: 1;
  min-width: 190px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.recovery-code-label {
  font-size: 11.5px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--muted);
}

.recovery-code-value {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 28px;
  font-weight: 800;
  letter-spacing: 0.1em;
  color: var(--ink);
}

.recovery-expiry-hint {
  margin: 0;
  font-size: 12px;
  color: var(--muted);
}

.recovery-copy-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 4px;
}

.recovery-copy-notice {
  margin: 2px 0 0;
  font-size: 12px;
  font-weight: 600;
  color: var(--admin-success, var(--app-mint-ink));
}

.relink-warning {
  margin: 0 0 12px;
  padding: 9px 12px;
  border-radius: var(--admin-radius-sm, 8px);
  background: var(--app-amber-bg, #fef3c7);
  color: var(--app-amber-ink, #92400e);
  font-size: 12.5px;
  font-weight: 600;
}

.relink-search-input {
  width: 100%;
  margin-bottom: 10px !important;
}

.relink-candidate-list {
  max-height: 280px;
  overflow-y: auto;
  border: 1px solid var(--line);
  border-radius: var(--admin-radius-sm, 8px);
  background: var(--admin-surface-subtle, var(--app-surface));
  display: flex;
  flex-direction: column;
}

.relink-candidate-row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  border-bottom: 1px solid var(--line);
  cursor: pointer;
  margin: 0;
  width: 100%;
}

.relink-candidate-row:last-child {
  border-bottom: 0;
}

.relink-candidate-row:hover {
  background: var(--admin-surface-hover, var(--app-surface-hover));
}

.relink-candidate-row.selected {
  background: var(--admin-primary-soft, var(--app-accent-soft));
}

.relink-candidate-row input[type="radio"] {
  min-height: auto;
  min-inline-size: auto;
  padding: 0;
}

.relink-candidate-main {
  display: flex;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
  flex: 1;
}

.relink-candidate-name {
  font-weight: 700;
  color: var(--ink);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.relink-candidate-meta {
  display: inline-flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  font-size: 12px;
  color: var(--muted);
}

.relink-no-team {
  font-style: italic;
}

.recovery-modal-footer {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}

.data-page .modal-primary-btn {
  background: var(--admin-primary, var(--app-accent));
  border-color: var(--admin-primary, var(--app-accent));
  color: #ffffff;
}

.data-page .modal-primary-btn:hover:not(:disabled) {
  opacity: 0.92;
  background: var(--admin-primary, var(--app-accent));
}
</style>
