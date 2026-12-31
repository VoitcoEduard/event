<template>
  <main class="teams-module teams-admin">
    <header class="teams-header">
      <div class="teams-summary">
        <p class="teams-eyebrow">{{ $t('teams_module.offline_activity') }}</p>
        <div v-if="activity" class="teams-summary-counts">
          <span class="teams-status" :class="activity.status">{{ $t(`teams_module.${activity.status}`) }}</span>
          <span>{{ $t('teams_module.participant_count', activity.entrants.length) }}</span>
          <span>{{ $t('teams_module.unassigned_count', unassigned.length) }}</span>
        </div>
        <div class="teams-visibility">
          <button type="button" role="switch" :aria-checked="visibleToPlayers" :aria-label="$t('teams_module.player_visibility')" :disabled="busy || loading" @click="toggleVisibility">
            <span class="visibility-track" :class="{ visible: visibleToPlayers }" aria-hidden="true"><span></span></span>
            {{ $t(visibleToPlayers ? 'teams_module.visible_players' : 'teams_module.hidden_players') }}
          </button>
          <p class="teams-muted">{{ $t('teams_module.visibility_help') }}</p>
        </div>
        <button v-if="activity && activity.status !== 'completed'" type="button" :disabled="busy" @click="showParticipants">{{ $t('teams_module.add_participants') }}</button>
      </div>
      <div class="teams-actions">
        <button v-if="activity?.status === 'setup'" type="button" class="primary start-action" :disabled="busy" @click="act({ action: 'start' })">{{ $t('teams_module.start') }}</button>
        <button v-if="activity?.status === 'live'" type="button" class="primary" @click="manageScores">{{ $t('teams_module.manage_scores') }}</button>
        <button v-if="activity?.status === 'completed'" type="button" class="primary reopen-action" :disabled="busy" @click="reopen">{{ $t('teams_module.reopen') }}</button>
        <button type="button" class="projector-action" @click="showProjector">{{ $t('teams_module.projector') }}</button>
        <button v-if="activity?.status === 'live'" type="button" class="complete-action" :disabled="busy" @click="complete">{{ $t('teams_module.complete') }}</button>
      </div>
    </header>
    <p v-if="loading" class="teams-notice">{{ $t('teams_module.loading') }}</p>
    <p v-if="disconnected" class="teams-notice">{{ $t('teams_module.disconnected') }}</p>
    <p v-if="message || error" class="teams-error" role="alert">{{ message || error }}</p>
    <div v-if="!loading && !activity" class="teams-panel setup-panel">
      <h2>{{ $t('teams_module.initialize') }}</h2><p>{{ $t('teams_module.initialize_help') }}</p>
      <TeamsConfigFields v-model="config" :sources="sources" />
      <div class="teams-actions"><button type="button" class="primary" :disabled="busy" @click="act({ action: 'initialize', config })">{{ $t('teams_module.setup_new') }}</button></div>
    </div>
    <template v-if="activity">
      <section v-if="activity.status === 'setup'" class="teams-panel teams-prep">
        <div class="team-stepper">
          <span class="team-stepper-label">{{ $t('teams_module.teams_count_label') }}:</span>
          <button type="button" :disabled="busy || activity.teams.length <= 1" :aria-label="$t('teams_module.remove_team')" @click="removeLastTeam">−</button>
          <span class="team-stepper-count">{{ activity.teams.length }}</span>
          <button type="button" :disabled="busy" :aria-label="$t('teams_module.add_team')" @click="createTeamNow">+</button>
          <span class="teams-muted">{{ teamsHint }}</span>
        </div>
        <div class="teams-method-seg" role="group" :aria-label="$t('teams_module.formation')">
          <button v-for="m in METHODS" :key="m" type="button" :class="{ on: activity.config.method === m }" :aria-pressed="activity.config.method === m" :disabled="busy" @click="setMethod(m)">{{ $t(`teams_module.${m}`) }}</button>
        </div>
      </section>
      <details v-if="activity.status !== 'completed'" class="teams-panel">
        <summary>{{ $t('teams_module.roles_heading') }} <span v-if="roles.length" class="teams-muted">({{ roles.length }})</span></summary>
        <p class="teams-muted">{{ $t('teams_module.roles_config_help') }}</p>
        <div class="admin-roles-editor">
          <div v-for="(role, index) in editableRoles" :key="role.id || index" class="admin-role-editor-row">
            <div class="admin-role-editor-inputs">
              <input v-model="role.name" maxlength="80" :aria-label="$t('teams_module.role_name')" :placeholder="$t('teams_module.role_name_placeholder')" @input="editableRolesDirty = true" />
              <input v-model="role.description" maxlength="400" :aria-label="$t('teams_module.role_description')" :placeholder="$t('teams_module.role_description_placeholder')" @input="editableRolesDirty = true" />
            </div>
            <button type="button" :disabled="busy" @click="removeEditableRole(index)">{{ $t('teams_module.delete') }}</button>
          </div>
          <div class="teams-actions">
            <button type="button" :disabled="busy || editableRoles.length >= 20" @click="addEditableRole">+ {{ $t('teams_module.add_role') }}</button>
            <button type="button" class="primary" :disabled="busy" @click="saveRoles">{{ $t('teams_module.save_roles') }}</button>
          </div>
        </div>
      </details>
      <section v-if="quizPresentation && activity.status !== 'completed'" class="teams-panel teams-presentation-panel" :aria-label="$t('teams_module.presentation_heading')">
        <div class="presentation-panel-top">
          <div>
            <p class="teams-eyebrow">{{ $t('teams_module.presentation_heading') }}</p>
            <h2>{{ quizPresentation.title || $t('teams_module.presentation_heading') }}</h2>
          </div>
          <div class="presentation-panel-status">
            <span class="presentation-state-pill" :class="presentationView">
              {{ $t('teams_module.presentation_on_projector') }}: {{ $t(`teams_module.presentation_status_${presentationView}`) }}
            </span>
            <select
              class="presentation-slide-select"
              :value="presentationIndex"
              :disabled="busy"
              :aria-label="$t('teams_module.presentation_slide_label', { current: presentationIndex + 1, total: presentationQuestions.length })"
              @change="selectPresentationSlide(Number($event.target.value))"
            >
              <option v-for="(q, qIdx) in presentationQuestions" :key="q.id || qIdx" :value="qIdx">
                {{ qIdx + 1 }}. {{ (q.text || '').slice(0, 70) || $t('quiz_editor.untitled_question') }}
              </option>
            </select>
          </div>
        </div>

        <div v-if="currentPresentationQuestion" class="presentation-preview-card">
          <div class="presentation-preview-header">
            <span class="presentation-slide-counter">
              {{ $t('teams_module.presentation_slide_label', { current: presentationIndex + 1, total: presentationQuestions.length }) }}
            </span>
            <span v-if="currentPresentationAnswer" class="presentation-answer-hint">
              <strong>{{ $t('teams_module.presentation_host_answer') }}:</strong> {{ currentPresentationAnswer }}
            </span>
          </div>
          <p class="presentation-preview-text">{{ currentPresentationQuestion.text }}</p>
        </div>

        <div class="teams-actions presentation-controls">
          <button
            type="button"
            :disabled="busy || presentationIndex <= 0"
            @click="stepPresentation(-1)"
          >
            ← {{ $t('teams_module.presentation_prev') }}
          </button>
          <button
            type="button"
            :class="{ primary: presentationView === 'teams' }"
            :disabled="busy"
            @click="setPresentationView('teams')"
          >
            {{ $t('teams_module.presentation_view_teams') }}
          </button>
          <button
            type="button"
            :class="{ primary: presentationView === 'question' }"
            :disabled="busy"
            @click="setPresentationView('question')"
          >
            {{ $t('teams_module.presentation_view_question') }}
          </button>
          <button
            type="button"
            :class="{ primary: presentationView === 'answer' }"
            :disabled="busy"
            @click="setPresentationView('answer')"
          >
            {{ $t('teams_module.presentation_view_answer') }}
          </button>
          <button
            type="button"
            :disabled="busy || presentationIndex >= presentationQuestions.length - 1"
            @click="stepPresentation(1)"
          >
            {{ $t('teams_module.presentation_next') }} →
          </button>
        </div>
      </section>
      <section v-if="activity.status !== 'completed'" class="teams-panel teams-toolbar">
        <div><strong>{{ $t('teams_module.full_points_help') }}</strong><label>{{ $t('teams_module.reason') }}<input v-model="reason" maxlength="500" :placeholder="$t('teams_module.reason_placeholder')" /></label></div>
        <div class="teams-actions"><button v-if="roles.length || hasDefaultResponders" type="button" :disabled="busy || !hasRoleAssignments" @click="resetAllRoles">{{ $t('teams_module.reset_roles') }}</button><template v-if="activity.status === 'setup' && activity.config.method === 'random'"><button type="button" :disabled="busy" @click="act({ action: 'distribute', reshuffle: false })">{{ $t('teams_module.distribute') }}</button><button type="button" :disabled="busy" @click="reshuffle">{{ $t('teams_module.reshuffle') }}</button></template></div>
      </section>
      <div class="teams-admin-grid">
        <section ref="scoringPanel" tabindex="-1" class="teams-cards" :aria-label="$t('teams_module.teams')">
          <p v-if="!activity.teams.length" class="teams-notice">{{ $t('teams_module.no_teams') }}</p>
          <article v-for="team in orderedTeams" :key="team.id" class="teams-panel team-card" :class="{ 'team-card--off': team.disabled }" :style="{ '--team-color': team.color }">
            <header><div><button type="button" class="team-dot-btn" :style="{ background: team.color }" :aria-label="$t('teams_module.team_color', { name: team.name })" :aria-expanded="openPaletteId === team.id" :disabled="busy || activity.status === 'completed'" @click="togglePalette(team.id)"></button><h2>{{ team.name }}</h2><p>{{ $t('teams_module.member_count', members(team.id).length) }}</p></div><button v-if="activity.status === 'setup'" type="button" class="team-switch" role="switch" :aria-checked="!team.disabled" :aria-label="$t('teams_module.team_toggle', { name: team.name })" :disabled="busy" @click="toggleTeam(team)"><span class="visibility-track" :class="{ visible: !team.disabled }"><span></span></span></button><strong class="team-score">{{ totals.teams.get(team.id) || 0 }}</strong></header>
            <div v-if="openPaletteId === team.id" class="team-palette"><button v-for="color in TEAM_COLORS" :key="color" type="button" class="team-swatch" :class="{ sel: color === team.color }" :style="{ background: color }" :aria-label="$t('teams_module.team_color', { name: team.name })" :disabled="busy" @click="setTeamColor(team, color)"></button></div>
            <p v-if="team.disabled" class="teams-muted">{{ $t('teams_module.team_disabled') }}</p>
            <p v-if="!team.disabled && activity.status === 'live' && members(team.id).length">{{ $t('teams_module.recipients', members(team.id).length) }}</p>
            <div v-if="!team.disabled && activity.status === 'live' && members(team.id).length" class="award-buttons"><button v-for="points in activity.config.presets" :key="points" type="button" class="primary" :disabled="busy || !members(team.id).length" @click="award(team, points)">{{ points > 0 ? '+' : '' }}{{ points }}</button></div>
            <div v-if="!team.disabled && activity.status === 'live' && members(team.id).length" class="custom-award"><input v-model="customPoints[team.id]" type="number" step="1" min="-1000000" max="1000000" :aria-label="$t('teams_module.custom_points')" :placeholder="$t('teams_module.custom_points')" /><button type="button" :disabled="busy || !members(team.id).length" @click="award(team, Number(customPoints[team.id]))">{{ $t('teams_module.award') }}</button></div>
            <div v-if="!team.disabled && !members(team.id).length" class="team-empty">
              <p class="teams-muted">{{ $t('teams_module.empty_team') }}</p>
              <button v-if="activity.status !== 'completed'" type="button" :disabled="busy" @click="assignTeam = team; assignParticipantId = ''">{{ $t('teams_module.assign_participant') }}</button>
            </div>
            <ul v-else-if="!team.disabled" class="teams-roster"><li v-for="person in members(team.id)" :key="person.participantId"><span>{{ person.name }}</span><span v-if="activity.status === 'completed'">{{ totals.people.get(person.participantId) || 0 }} {{ $t('teams_module.points') }}</span><select v-else :value="person.teamId" :disabled="busy" :aria-label="$t('teams_module.assign_person', { name: person.name })" @change="act({ action: 'assign', participantId: person.participantId, teamId: $event.target.value })"><option value="">{{ $t('teams_module.unassigned') }}</option><option v-for="target in enabledTeams" :key="target.id" :value="target.id">{{ target.name }}</option></select></li></ul>
            <div v-if="!team.disabled && members(team.id).length" class="admin-team-roles admin-default-responder-box">
              <div class="admin-default-responder-row">
                <span class="admin-role-label">{{ $t('teams_module.default_responder_name') }}</span>
                <span v-if="activity.status === 'completed'" class="teams-muted">{{ defaultResponderName(team.id) || $t('teams_module.role_available') }}</span>
                <select
                  v-else
                  :value="defaultResponderId(team.id)"
                  :disabled="busy"
                  :aria-label="$t('teams_module.assign_role_label', { role: $t('teams_module.default_responder_name'), team: team.name })"
                  @change="act({ action: 'assign_role', teamId: team.id, roleId: DEFAULT_RESPONDER_ROLE_ID, participantId: $event.target.value })"
                >
                  <option value="">{{ $t('teams_module.role_available') }}</option>
                  <option v-for="person in members(team.id)" :key="person.participantId" :value="person.participantId">{{ person.name }}</option>
                </select>
              </div>
            </div>
            <div v-if="roles.length && members(team.id).length" class="admin-team-roles">
              <h3>{{ $t('teams_module.team_roles') }}</h3>
              <div v-for="role in roles" :key="role.id" class="admin-team-role-row">
                <span class="admin-role-label">{{ role.name }}</span>
                <span v-if="activity.status === 'completed'" class="teams-muted">{{ roleHolderName(team.id, role.id) || $t('teams_module.role_available') }}</span>
                <select
                  v-else
                  :value="roleHolderId(team.id, role.id)"
                  :disabled="busy"
                  :aria-label="$t('teams_module.assign_role_label', { role: role.name, team: team.name })"
                  @change="act({ action: 'assign_role', teamId: team.id, roleId: role.id, participantId: $event.target.value })"
                >
                  <option value="">{{ $t('teams_module.role_available') }}</option>
                  <option v-for="person in members(team.id)" :key="person.participantId" :value="person.participantId">{{ person.name }}</option>
                </select>
              </div>
            </div>
            <div v-if="activity.status !== 'completed'" class="teams-actions"><button type="button" :disabled="busy" @click="editTeam(team)">{{ $t('teams_module.edit') }}</button><button type="button" :disabled="busy || hasAwards(team.id)" @click="deleteTeam(team)">{{ $t('teams_module.delete') }}</button></div>
          </article>
        </section>
        <aside ref="participantPanel" tabindex="-1" class="teams-panel entrant-panel">
          <h2>{{ $t('teams_module.unassigned') }} · {{ unassigned.length }}</h2><p v-if="!unassigned.length" class="teams-muted">{{ $t('teams_module.all_assigned') }}</p>
          <div v-for="person in unassigned" :key="person.participantId" class="entrant-row"><span>{{ person.name }}</span><select v-if="activity.status !== 'completed'" :disabled="busy" :aria-label="$t('teams_module.assign_person', { name: person.name })" @change="act({ action: 'assign', participantId: person.participantId, teamId: $event.target.value })"><option value="">{{ $t('teams_module.assign') }}</option><option v-for="team in enabledTeams" :key="team.id" :value="team.id">{{ team.name }}</option></select></div>
          <template v-if="activity.status !== 'completed'">
            <h3>{{ $t('teams_module.invited') }} · {{ invited.length }}</h3><p class="teams-muted">{{ $t('teams_module.invited_help') }}</p><div v-for="person in invited" :key="person.participantId" class="entrant-row"><span>{{ person.name }}</span><button type="button" :disabled="busy" @click="act({ action: 'add_participant', participantId: person.participantId })">{{ $t('teams_module.add') }}</button></div>
            <h3>{{ $t('teams_module.add_participants') }}</h3><input ref="participantSearch" v-model="search" :placeholder="$t('teams_module.search')" :aria-label="$t('teams_module.search')" /><div class="participant-candidates"><div v-for="person in candidates" :key="person.participantId" class="entrant-row"><span>{{ person.name }}</span><button type="button" :disabled="busy" @click="act({ action: 'add_participant', participantId: person.participantId })">{{ $t('teams_module.add') }}</button></div></div>
          </template>
        </aside>
      </div>
      <section class="teams-panel award-history">
        <h2>{{ $t('teams_module.history') }} <span class="teams-muted">({{ history.length }})</span></h2>
        <p v-if="activity.status === 'completed' && history.length" class="teams-muted">{{ $t('teams_module.reopen_awards') }}</p>
        <p v-if="!history.length" class="teams-muted">{{ $t('teams_module.no_awards') }}</p>
        <ol>
          <li v-for="entry in visibleHistory" :key="entry.id">
            <div><strong>{{ entry.points > 0 ? '+' : '' }}{{ entry.points }} · {{ teamName(entry.teamId) }}</strong><p>{{ entry.reason || $t('teams_module.manual_award') }} · {{ $t('teams_module.member_count', entry.recipients.length) }}</p><small>{{ new Date(entry.createdAt).toLocaleString() }}</small></div>
            <span v-if="entry.reversesId || reversed.has(entry.id)">{{ $t('teams_module.reversed') }}</span>
            <button v-else-if="activity.status === 'live'" type="button" :disabled="busy" @click="act({ action: 'undo', awardId: entry.id })">{{ $t('teams_module.undo') }}</button>
          </li>
        </ol>
        <button v-if="history.length > 5" type="button" :aria-expanded="showAllHistory" @click="showAllHistory = !showAllHistory">{{ $t(showAllHistory ? 'teams_module.show_latest' : 'teams_module.show_all') }}</button>
      </section>
    </template>
    <div v-if="assignTeam" class="teams-overlay" @click.self="closeAssignDialog" @keydown.escape.stop.prevent="closeAssignDialog">
      <form ref="assignDialogRef" class="teams-panel team-editor" role="dialog" aria-modal="true" :aria-label="$t('teams_module.assign_to_team', { name: assignTeam.name })" tabindex="-1" @submit.prevent="assignToTeam">
        <h2>{{ $t('teams_module.assign_to_team', { name: assignTeam.name }) }}</h2>
        <label v-if="assignableParticipants.length">{{ $t('teams_module.participant') }}
          <select v-model="assignParticipantId" required :disabled="busy"><option value="" disabled>{{ $t('teams_module.select_participant') }}</option><option v-for="person in assignableParticipants" :key="person.participantId" :value="person.participantId">{{ person.name }}{{ person.teamId ? ` · ${teamName(person.teamId)}` : '' }}</option></select>
        </label>
        <p v-else class="teams-muted">{{ $t('teams_module.no_assignable_participants') }}</p>
        <p v-if="message" class="teams-error" role="alert">{{ message }}</p>
        <div class="teams-actions">
          <button v-if="assignableParticipants.length" class="primary" :disabled="busy || !assignParticipantId">{{ $t('teams_module.assign_participant') }}</button>
          <button v-else type="button" @click="closeAssignDialog({ restoreFocus: false }); showParticipants()">{{ $t('teams_module.add_participants') }}</button>
          <button type="button" :disabled="busy" @click="closeAssignDialog()">{{ $t('teams_module.cancel') }}</button>
        </div>
      </form>
    </div>
    <div v-if="teamForm" class="teams-overlay" @click.self="closeTeamDialog" @keydown.escape.stop.prevent="closeTeamDialog">
      <form ref="teamDialogRef" class="teams-panel team-editor" role="dialog" aria-modal="true" :aria-label="$t('teams_module.manage_teams')" tabindex="-1" @submit.prevent="saveTeam">
        <h2>{{ $t('teams_module.manage_teams') }}</h2>
        <label>{{ $t('teams_module.team_name') }}<input v-model="teamForm.name" required maxlength="120" /></label>
        <p v-if="message" class="teams-error" role="alert">{{ message }}</p>
        <div class="teams-actions">
          <button :disabled="busy" class="primary">{{ $t('teams_module.save') }}</button>
          <button type="button" @click="closeTeamDialog">{{ $t('teams_module.cancel') }}</button>
        </div>
      </form>
    </div>
  </main>
</template>
<script setup>
import { computed, nextTick, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useTeamsActivity } from '../composables/useTeamsActivity'
import { teamsActivity } from '../services/teamsActivity'
import { newUUID } from '../utils'
import {
  DEFAULT_RESPONDER_ROLE_ID,
  activityTotals,
  defaultTeamsConfig,
  formatPresentationCorrectAnswer,
  normalizeQuizPresentation
} from '../utils/teamsActivity'
import TeamsConfigFields from './TeamsConfigFields.vue'
import { useDialog } from '../composables/useDialog'
import '../styles/teams-activity.css'
const props = defineProps({ eventId: String, module: Object, modules: Array })
const { t } = useI18n()
const { confirm: confirmDialog } = useDialog()
const { state, loading, disconnected, error, load } = useTeamsActivity(props.eventId, props.module.id, 'admin')
const activity = computed(() => state.value?.activity)
const visibleToPlayers = computed(() => !!(state.value?.module || props.module).isActive)
const scoringPanel = ref(null), participantPanel = ref(null), participantSearch = ref(null)
const showAllHistory = ref(false), assignTeam = ref(null), assignParticipantId = ref('')
const assignDialogRef = ref(null), teamDialogRef = ref(null)
let previousFocus = null
let skipNextFocusRestore = false
function closeAssignDialog({ restoreFocus = true } = {}) {
  if (!restoreFocus) skipNextFocusRestore = true
  assignTeam.value = null
}
function closeTeamDialog() { teamForm.value = null }
function closeActiveDialog() {
  if (teamForm.value) teamForm.value = null
  if (assignTeam.value) assignTeam.value = null
}
function onWindowKeydown(event) {
  if (event.key !== 'Escape') return
  if (!assignTeam.value && !teamForm.value) return
  event.preventDefault()
  closeActiveDialog()
}
const assignableParticipants = computed(() => activity.value?.entrants.filter(person => person.teamId !== assignTeam.value?.id) || [])
const config = ref({ ...defaultTeamsConfig(), ...props.module.data?.teamsConfig })
const editableRoles = ref([])
const editableRolesDirty = ref(false)
let configLoaded = false
watch(activity, value => {
  if (!value) return
  if (!configLoaded) {
    config.value = { ...defaultTeamsConfig(), ...JSON.parse(JSON.stringify(value.config || {})) }
    configLoaded = true
  }
  if (!editableRolesDirty.value) {
    editableRoles.value = (value.config?.roles || []).map(role => ({ id: role.id || '', name: role.name || '', description: role.description || '' }))
  }
}, { immediate: true })
const roles = computed(() => activity.value?.config?.roles || [])
const quizPresentation = computed(() => normalizeQuizPresentation(state.value?.quizPresentation || state.value?.module?.data?.quizPresentation || props.module?.data?.quizPresentation))
const presentationQuestions = computed(() => quizPresentation.value?.questions || [])
const presentationView = computed(() => {
  const view = activity.value?.presentation?.view
  return view === 'question' || view === 'answer' ? view : 'teams'
})
const presentationIndex = computed(() => {
  const total = presentationQuestions.value.length
  if (!total) return 0
  const raw = Number(activity.value?.presentation?.questionIndex ?? 0)
  if (!Number.isInteger(raw) || raw < 0) return 0
  return Math.min(raw, total - 1)
})
const currentPresentationQuestion = computed(() => presentationQuestions.value[presentationIndex.value] || null)
const currentPresentationAnswer = computed(() => formatPresentationCorrectAnswer(currentPresentationQuestion.value, t))
function setPresentationView(view, questionIndex = presentationIndex.value) {
  return act({ action: 'presentation', view, questionIndex })
}
function selectPresentationSlide(nextIndex) {
  const targetView = presentationView.value === 'teams' ? 'teams' : 'question'
  return setPresentationView(targetView, nextIndex)
}
function stepPresentation(delta) {
  const total = presentationQuestions.value.length
  const nextIndex = Math.max(0, Math.min(total - 1, presentationIndex.value + delta))
  return setPresentationView('question', nextIndex)
}
const hasDefaultResponders = computed(() => Object.keys(activity.value?.defaultResponders || {}).length > 0)
const hasRoleAssignments = computed(() => (activity.value?.roleAssignments || []).length > 0 || hasDefaultResponders.value)
const defaultResponderId = (teamId) => activity.value?.defaultResponders?.[teamId] || ''
const defaultResponderName = (teamId) => {
  const participantId = defaultResponderId(teamId)
  return participantId ? activity.value?.entrants?.find(person => person.participantId === participantId)?.name || '' : ''
}
const roleHolderId = (teamId, roleId) => activity.value?.roleAssignments?.find(item => item.teamId === teamId && item.roleId === roleId)?.participantId || ''
const roleHolderName = (teamId, roleId) => {
  const participantId = roleHolderId(teamId, roleId)
  return participantId ? activity.value?.entrants?.find(person => person.participantId === participantId)?.name || '' : ''
}
function addEditableRole() {
  if (editableRoles.value.length >= 20) return
  editableRolesDirty.value = true
  editableRoles.value = [...editableRoles.value, { id: newUUID(), name: '', description: '' }]
}
function removeEditableRole(index) {
  editableRolesDirty.value = true
  editableRoles.value = editableRoles.value.filter((_, idx) => idx !== index)
}
async function saveRoles() {
  if (await act({ action: 'save_roles', roles: editableRoles.value.map(role => ({ id: role.id || '', name: role.name || '', description: role.description || '' })) })) {
    editableRolesDirty.value = false
  }
}
async function resetAllRoles() {
  const confirmed = await confirmDialog({
    title: t('teams_module.reset_roles'),
    message: t('teams_module.confirm_reset_roles'),
    confirmLabel: t('teams_module.reset_roles'),
    cancelLabel: t('teams_module.cancel')
  })
  if (confirmed) await act({ action: 'reset_roles' })
}
const sources = computed(() => props.modules.slice(0, props.modules.findIndex(module => module.id === props.module.id)).filter(module => module.type === 'teams'))
const busy = ref(false), message = ref(''), reason = ref(''), search = ref(''), teamForm = ref(null), customPoints = ref({})
const totals = computed(() => activityTotals(activity.value))
const TEAM_COLORS = ['#3B82F6', '#EF4444', '#22C55E', '#F59E0B', '#8B5CF6', '#EC4899', '#14B8A6', '#F97316']
const METHODS = ['random', 'choice', 'manual']
const openPaletteId = ref('')
const enabledTeams = computed(() => activity.value.teams.filter(team => !team.disabled))
const teamsHint = computed(() => {
  const enabled = enabledTeams.value.length
  if (!enabled) return t('teams_module.team_disabled')
  const per = Math.ceil(activity.value.entrants.length / enabled)
  return t('teams_module.teams_enabled_hint', { enabled, per })
})
const orderedTeams = computed(() => [...activity.value.teams].sort((a, b) => (totals.value.teams.get(b.id) || 0) - (totals.value.teams.get(a.id) || 0) || a.name.localeCompare(b.name)))
const unassigned = computed(() => activity.value.entrants.filter(person => !person.teamId))
const entrantIds = computed(() => new Set(activity.value.entrants.map(person => person.participantId)))
const invited = computed(() => activity.value.sourceMembers.filter(person => !entrantIds.value.has(person.participantId)))
const candidates = computed(() => (state.value.participants || []).filter(person => !entrantIds.value.has(person.participantId) && person.name.toLowerCase().includes(search.value.toLowerCase())))
const history = computed(() => [...activity.value.awards].reverse())
const visibleHistory = computed(() => showAllHistory.value ? history.value : history.value.slice(0, 5))
const reversed = computed(() => new Set(activity.value.awards.map(entry => entry.reversesId).filter(Boolean)))
const members = id => activity.value.entrants.filter(person => person.teamId === id)
const teamName = id => activity.value.teams.find(team => team.id === id)?.name || id
const hasAwards = id => activity.value.awards.some(entry => entry.teamId === id)
const pending = new Map()
async function act(payload) {
  if (busy.value) return false
  const key = JSON.stringify(payload)
  busy.value = true; message.value = ''
  try {
    if (['award', 'undo'].includes(payload.action)) {
      if (!pending.has(key)) pending.set(key, { ...payload, requestId: newUUID() })
      payload = pending.get(key)
    }
    await teamsActivity.action(props.eventId, props.module.id, payload); pending.delete(key); await load(); return true
  }
  catch (err) { message.value = err.message; return false }
  finally { busy.value = false }
}
function award(team, points) { return act({ action: 'award', teamId: team.id, points, reason: reason.value }) }
function editTeam(team) { teamForm.value = { ...team } }
function togglePalette(id) { openPaletteId.value = openPaletteId.value === id ? '' : id }
function setTeamColor(team, color) { openPaletteId.value = ''; return act({ action: 'save_team', team: { ...team, color } }) }
function toggleTeam(team) { return act({ action: 'save_team', team: { ...team, disabled: !team.disabled } }) }
async function createTeamNow() {
  let n = activity.value.teams.length + 1
  while (activity.value.teams.some(team => team.name === t('teams_module.team_auto_name', { n }))) n++
  await act({ action: 'save_team', team: { name: t('teams_module.team_auto_name', { n }) } })
}
async function removeLastTeam() {
  const last = activity.value.teams[activity.value.teams.length - 1]
  if (last) await deleteTeam(last)
}
async function setMethod(method) {
  if (activity.value.config.method === method) return
  const next = { ...activity.value.config, method }
  config.value = { ...config.value, method }
  await act({ action: 'configure', config: next })
}
async function saveTeam() { if (await act({ action: 'save_team', team: { ...teamForm.value } })) teamForm.value = null }
async function deleteTeam(team) {
  const confirmed = await confirmDialog({
    title: t('teams_module.delete'),
    message: t('teams_module.confirm_delete', { name: team.name }),
    confirmLabel: t('teams_module.delete'),
    cancelLabel: t('teams_module.cancel'),
    destructive: true
  })
  if (confirmed) await act({ action: 'delete_team', teamId: team.id })
}
async function reshuffle() {
  const confirmed = await confirmDialog({
    title: t('teams_module.reshuffle'),
    message: t('teams_module.confirm_reshuffle'),
    confirmLabel: t('teams_module.reshuffle'),
    cancelLabel: t('teams_module.cancel'),
    destructive: true
  })
  if (confirmed) await act({ action: 'distribute', reshuffle: true })
}
async function toggleVisibility() {
  if (busy.value || loading.value) return
  busy.value = true; message.value = ''
  try { await teamsActivity.setVisibility(props.eventId, props.module.id, !visibleToPlayers.value); await load() }
  catch (err) { message.value = err.message }
  finally { busy.value = false }
}
function focusPanel(panel) {
  panel?.scrollIntoView?.({ behavior: window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth', block: 'start' })
  panel?.focus?.({ preventScroll: true })
}
function manageScores() { focusPanel(scoringPanel.value) }
async function showParticipants() { await nextTick(); focusPanel(participantPanel.value); participantSearch.value?.focus({ preventScroll: true }) }
async function assignToTeam() {
  if (await act({ action: 'assign', participantId: assignParticipantId.value, teamId: assignTeam.value.id })) assignTeam.value = null
}
async function reopen() {
  const confirmed = await confirmDialog({
    title: t('teams_module.reopen'),
    message: t('teams_module.confirm_reopen'),
    confirmLabel: t('teams_module.reopen'),
    cancelLabel: t('teams_module.cancel')
  })
  if (confirmed) await act({ action: 'reopen' })
}
async function complete() {
  const confirmed = await confirmDialog({
    title: t('teams_module.complete'),
    message: t('teams_module.confirm_complete'),
    confirmLabel: t('teams_module.complete'),
    cancelLabel: t('teams_module.cancel'),
    destructive: true
  })
  if (confirmed) await act({ action: 'complete' })
}
function showProjector() { window.open(`/projector/${props.eventId}`, '_blank', 'noopener') }
watch(() => Boolean(assignTeam.value || teamForm.value), async (isOpen, wasOpen) => {
  if (typeof window !== 'undefined') {
    if (isOpen && !wasOpen) window.addEventListener('keydown', onWindowKeydown)
    else if (!isOpen && wasOpen) window.removeEventListener('keydown', onWindowKeydown)
  }
  if (isOpen && !wasOpen) {
    previousFocus = typeof document !== 'undefined' ? document.activeElement : null
    await nextTick()
    const dialog = assignTeam.value ? assignDialogRef.value : teamDialogRef.value
    const target = dialog?.querySelector?.('select, input, button') || dialog
    target?.focus?.({ preventScroll: true })
  } else if (!isOpen && wasOpen) {
    const shouldRestore = !skipNextFocusRestore
    skipNextFocusRestore = false
    await nextTick()
    if (shouldRestore && previousFocus && previousFocus.isConnected !== false && typeof previousFocus.focus === 'function') {
      previousFocus.focus({ preventScroll: true })
    }
    previousFocus = null
  }
})
onUnmounted(() => {
  if (typeof window !== 'undefined') window.removeEventListener('keydown', onWindowKeydown)
})
</script>
