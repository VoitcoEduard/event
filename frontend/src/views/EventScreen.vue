<template>
  <div class="event-screen" :style="teamStyle">
    <div class="responsive-wrapper">
      <div v-if="!currentEvent" class="error-container">
        <div class="error-topbar">
          <label class="lang-control">
            <AppIcon name="globe" :size="15" aria-hidden="true" />
            <select :value="$i18n.locale" :aria-label="$t('event.language_label')" @change="changeLanguage">
              <option value="en">English</option>
              <option value="ru">Русский</option>
              <option value="ro">Română</option>
            </select>
            <AppIcon name="chevronDown" :size="14" aria-hidden="true" />
          </label>
        </div>
        <div class="error-body">
          <p class="error-text">{{ $t('event.no_data') }}</p>
          <button type="button" class="primary-btn" @click="goToMain">{{ $t('event.go_back') }}</button>
        </div>
      </div>

      <div v-else-if="selectedModule" class="module-view">
        <div class="module-header">
          <button type="button" class="back-link" @click="closeSelectedModule">
            <AppIcon name="arrowLeft" :size="18" aria-hidden="true" />
            <span>{{ $t('event.back_to_event') }}</span>
          </button>
          <label class="lang-control">
            <AppIcon name="globe" :size="15" aria-hidden="true" />
            <select :value="$i18n.locale" :aria-label="$t('event.language_label')" @change="changeLanguage">
              <option value="en">English</option>
              <option value="ru">Русский</option>
              <option value="ro">Română</option>
            </select>
            <AppIcon name="chevronDown" :size="14" aria-hidden="true" />
          </label>
        </div>
        <FormModule
          v-if="selectedModule.type === 'form'"
          :key="`${selectedModule.id}:${userId}`"
          :module="selectedModule"
          :event-id="currentEvent.id"
          :user-id="userId"
          :is-onboarding="Boolean(selectedModule?.data?.mandatoryOnEntry && selectedModule?.name === 'Welcome')"
          @complete="handleModuleComplete"
        />
      </div>

      <main v-else class="content">
        <header class="event-topbar">
          <p class="eyebrow">{{ $t('event.eyebrow') }}</p>
          <div class="topbar-controls">
            <label class="lang-control">
              <AppIcon name="globe" :size="15" aria-hidden="true" />
              <select :value="$i18n.locale" :aria-label="$t('event.language_label')" @change="changeLanguage">
                <option value="en">English</option>
                <option value="ru">Русский</option>
                <option value="ro">Română</option>
              </select>
              <AppIcon name="chevronDown" :size="14" aria-hidden="true" />
            </label>
            <button
              ref="leaveBtnRef"
              type="button"
              class="leave-icon-btn"
              :aria-label="$t('event.leave_btn')"
              :title="$t('event.leave_btn')"
              @click="openLeaveSheet"
            >
              <AppIcon name="logOut" :size="18" aria-hidden="true" />
            </button>
          </div>
        </header>

        <h1 class="event-title">{{ currentEvent.name }}</h1>
        <p class="connection-line">
          <span class="live-dot" aria-hidden="true"></span>
          <span>{{ $t('event.connected_status') }} · <b>{{ userName || $t('event.guest') }}</b></span>
          <button type="button" class="restore-inline-btn" @click="openRestoreSheet">
            {{ $t('event.restore_session_btn') }}
          </button>
        </p>

        <p v-if="recoveryNotice" class="recovery-notice" role="status">{{ recoveryNotice }}</p>
        <p v-if="registrationNotice" class="registration-notice" role="status">{{ registrationNotice }}</p>

        <section
          v-if="participantStatus"
          class="scoreboard"
          :class="{ 'scoreboard--solo': !team }"
        >
          <div class="score-cell score-cell--me">
            <div class="score-stack">
              <span class="score-label">{{ $t('event.your_points') }}</span>
              <span class="score-caption">{{ $t('event.for_whole_event') }}</span>
            </div>
            <span class="score-value">{{ formatPoints(participantStatus.totalPoints || 0) }}</span>
          </div>

          <button
            v-if="team"
            type="button"
            class="score-cell score-cell--team"
            :aria-current="activeTab === 'team' ? 'true' : undefined"
            :aria-label="$t('event.team_cell_aria', { name: team.name, score: formatPoints(team.score || 0) })"
            @click="openTeamTab"
          >
            <span class="score-label">
              <i class="team-swatch" aria-hidden="true"></i>
              <span class="score-label-text">{{ $t('event.team_prefix') }} · {{ team.name }}</span>
            </span>
            <span class="score-value">{{ formatPoints(team.score || 0) }}</span>
            <span class="score-caption score-caption--link">
              <span>{{ $t('event.my_team') }}</span>
              <AppIcon name="chevronRight" :size="14" aria-hidden="true" />
            </span>
          </button>
        </section>

        <div
          v-if="team"
          class="segmented-tabs"
          role="tablist"
          :aria-label="$t('event.tabs_label')"
          @keydown="onTabsKeydown"
        >
          <button
            id="event-tab-activities"
            ref="activitiesTabRef"
            type="button"
            role="tab"
            aria-controls="event-panel-activities"
            :aria-selected="activeTab === 'activities' ? 'true' : 'false'"
            :tabindex="activeTab === 'activities' ? 0 : -1"
            @click="activeTab = 'activities'"
          >
            <span>{{ $t('event.activities_tab') }}</span>
            <span class="tab-count" :class="{ 'is-zero': activeModules.length === 0 }">{{ activeModules.length }}</span>
          </button>
          <button
            id="event-tab-team"
            ref="teamTabRef"
            type="button"
            role="tab"
            aria-controls="event-panel-team"
            :aria-selected="activeTab === 'team' ? 'true' : 'false'"
            :tabindex="activeTab === 'team' ? 0 : -1"
            @click="activeTab = 'team'"
          >
            <i class="team-swatch team-swatch--round" aria-hidden="true"></i>
            <span>{{ $t('event.my_team') }}</span>
          </button>
        </div>
        <div v-else class="solo-head">
          <h2>{{ $t('event.activities_tab') }}</h2>
          <span class="tab-count" :class="{ 'is-zero': activeModules.length === 0 }">{{ activeModules.length }}</span>
        </div>

        <section
          v-show="!team || activeTab === 'activities'"
          id="event-panel-activities"
          class="panel"
          :role="team ? 'tabpanel' : undefined"
          :aria-labelledby="team ? 'event-tab-activities' : undefined"
        >
          <template v-if="activeModules.length > 0">
            <p class="section-label">{{ $t('event.active_activities') }}</p>
            <ul class="activity-rows">
              <li v-for="(module, index) in activeModules" :key="module.id">
                <button
                  type="button"
                  class="module-card activity-row"
                  @click="selectModule(module)"
                >
                  <span class="module-icon-box" :class="`tone-${moduleTone(module.type)}`">
                    <AppIcon :name="moduleIcon(module.type)" :size="20" aria-hidden="true" />
                  </span>
                  <span class="module-main">
                    <span class="module-kicker">
                      <span class="row-live">{{ $t('event.live_now') }}</span>
                      <span class="kicker-sep" aria-hidden="true">·</span>
                      <span class="kicker-type">{{ moduleKicker(module) }}</span>
                    </span>
                    <span class="module-name">{{ module.name }}</span>
                  </span>
                  <span class="activity-cue" :class="index === 0 ? 'activity-cue--primary' : 'activity-cue--quiet'">
                    <span>{{ index === 0 ? $t('event.start_btn') : $t('event.open_btn') }}</span>
                    <AppIcon v-if="index === 0" name="arrowRight" :size="15" aria-hidden="true" />
                  </span>
                </button>
              </li>
            </ul>
          </template>

          <div v-else class="waiting-state">
            <span class="pulse" aria-hidden="true"><span class="pulse-core"></span></span>
            <h3 class="wait-title">{{ $t('event.waiting_msg') }}</h3>
            <p class="wait-sub">{{ $t('event.waiting_submsg') }}</p>
          </div>
        </section>

        <section
          v-if="team"
          v-show="activeTab === 'team'"
          id="event-panel-team"
          class="panel"
          role="tabpanel"
          aria-labelledby="event-tab-team"
        >
          <header class="team-band">
            <div class="team-band-top">
              <p class="eyebrow">{{ $t('event.your_team') }}</p>
              <span class="status-pill" :class="team.moduleActive ? 'is-on' : 'is-off'">
                {{ team.moduleActive ? $t('event.team_module_active') : $t('event.team_module_completed') }}
              </span>
            </div>
            <div class="team-band-main">
              <div class="team-band-info">
                <h2 class="team-name">{{ team.name }}</h2>
                <p v-if="team.moduleName" class="team-source">
                  <AppIcon name="clipboard" :size="14" aria-hidden="true" />
                  <span>{{ $t('event.from_module') }} <b>{{ team.moduleName }}</b></span>
                </p>
              </div>
              <div class="team-band-score">
                <span class="score-value">{{ formatPoints(team.score || 0) }}</span>
                <span class="team-score-caption">{{ $t('event.team_event_points') }}</span>
              </div>
            </div>
          </header>

          <div class="roster-wrap">
            <p class="section-label">
              <span>{{ $t('event.roster') }}</span>
              <span class="section-aside">{{ $t('event.members_count', { count: teamMembers.length }) }}</span>
            </p>
            <ol class="team-roster">
              <li
                v-for="(memberName, index) in teamMembers"
                :key="`${index}-${memberName}`"
                :class="{ 'is-me': index === team.myMemberIndex }"
              >
                <span class="member-avatar" aria-hidden="true">{{ memberInitial(memberName) }}</span>
                <span class="member-name">{{ memberName }}</span>
                <span class="member-badges">
                  <span v-if="team.memberRoles?.[index]" class="member-role-badge">{{ team.memberRoles[index] }}</span>
                  <span v-if="index === team.myMemberIndex" class="you-badge">{{ $t('event.you_badge') }}</span>
                </span>
              </li>
            </ol>
          </div>

          <button
            v-if="team.moduleActive"
            type="button"
            class="primary-btn open-team-btn"
            @click="openTeamModule"
          >
            <span>{{ $t('event.open_team_activity') }}</span>
            <AppIcon name="arrowRight" :size="18" aria-hidden="true" />
          </button>
          <p v-else class="team-done-note">
            <AppIcon name="info" :size="16" aria-hidden="true" />
            <span>{{ $t('event.team_completed_note', { module: team.moduleName }) }}</span>
          </p>
        </section>
      </main>

      <div
        v-if="currentEvent"
        class="restore-scrim"
        :class="{ 'is-open': restoreSheetOpen }"
        :aria-hidden="restoreSheetOpen ? 'false' : 'true'"
        @click="onRestoreScrimClick"
      >
        <form
          v-if="restoreSheetOpen"
          class="restore-sheet"
          role="dialog"
          aria-modal="true"
          aria-labelledby="event-restore-title"
          @submit.prevent="submitEventRestoreCode"
        >
          <div class="sheet-grab" aria-hidden="true"></div>
          <h3 id="event-restore-title">{{ $t('event.restore_sheet_title') }}</h3>
          <p>{{ $t('event.restore_sheet_desc') }}</p>
          <input
            ref="restoreInputRef"
            v-model="restoreCodeInput"
            type="text"
            autocomplete="one-time-code"
            autocapitalize="characters"
            spellcheck="false"
            maxlength="12"
            :placeholder="$t('main.restore_placeholder')"
            class="restore-sheet-input"
            @input="restoreCodeInput = $event.target.value.toUpperCase().replace(/[^A-Z0-9-]/g, ''); restoreSheetError = ''"
          />
          <p v-if="restoreSheetError" class="restore-sheet-error" role="alert">{{ restoreSheetError }}</p>
          <div class="sheet-actions">
            <button type="button" class="sheet-btn-ghost" :disabled="restoreBusy" @click="closeRestoreSheet">
              {{ $t('common.cancel') }}
            </button>
            <button
              type="submit"
              class="sheet-btn-primary"
              :disabled="restoreBusy || restoreCodeInput.replace(/[^A-Z0-9]/gi, '').length !== 6"
            >
              {{ restoreBusy ? $t('main.restoring_btn') : $t('main.restore_btn') }}
            </button>
          </div>
        </form>
      </div>

      <div
        v-if="currentEvent"
        class="leave-scrim"
        :class="{ 'is-open': leaveSheetOpen }"
        :aria-hidden="leaveSheetOpen ? 'false' : 'true'"
        @click="onScrimClick"
      >
        <div
          v-if="leaveSheetOpen"
          class="leave-sheet"
          role="dialog"
          aria-modal="true"
          aria-labelledby="event-leave-title"
          @keydown="onSheetKeydown"
        >
          <div class="sheet-grab" aria-hidden="true"></div>
          <h3 id="event-leave-title">{{ $t('event.leave_confirm_title') }}</h3>
          <p>{{ $t('event.leave_confirm_desc') }}</p>
          <div class="sheet-actions">
            <button ref="cancelLeaveRef" type="button" class="sheet-btn-ghost" @click="closeLeaveSheet">
              {{ $t('event.stay_btn') }}
            </button>
            <button ref="confirmLeaveRef" type="button" class="sheet-btn-danger" @click="confirmLeave">
              {{ $t('event.leave_btn') }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, nextTick, onMounted, onUnmounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { setLocale } from '../locale.js'
import FormModule from '../components/FormModule.vue'
import AppIcon from '../components/AppIcon.vue'
import { API_BASE_URL, getUserId, setUserId, newUUID, getUserName, setUserName, getParticipantSecret, setParticipantSecret, applyRestoredIdentity } from '../utils'
import { claimParticipantRelink, redeemParticipantRecovery } from '../services/participantRecovery'

const { locale, t } = useI18n()
const router = useRouter()
const route = useRoute()
const userId = ref(getUserId())
const userName = ref(getUserName())
const registrationNotice = ref('')
const recoveryNotice = ref('')
const activeTab = ref('activities')
const leaveSheetOpen = ref(false)
const restoreSheetOpen = ref(false)
const restoreCodeInput = ref('')
const restoreSheetError = ref('')
const restoreBusy = ref(false)
const restoreInputRef = ref(null)
const leaveBtnRef = ref(null)
const cancelLeaveRef = ref(null)
const confirmLeaveRef = ref(null)
const activitiesTabRef = ref(null)
const teamTabRef = ref(null)

const changeLanguage = (event) => {
  setLocale(event?.target?.value || locale.value)
}

const params = new URLSearchParams(window.location.search)
const queryEventId = params.get('id') || params.get('eventId')
const readStoredEvent = () => {
  if (queryEventId) return { id: queryEventId }
  try {
    const value = JSON.parse(sessionStorage.getItem('currentEvent') || 'null')
    if (value && typeof value.id === 'string' && value.id) return value
    sessionStorage.removeItem('currentEvent')
  } catch { try { sessionStorage.removeItem('currentEvent') } catch {  } }
  try {
    const fallback = JSON.parse(localStorage.getItem('lastEvent') || 'null')
    if (fallback && typeof fallback.id === 'string' && fallback.id) return fallback
  } catch { }
  return null
}
const currentEvent = ref(readStoredEvent())

const moduleIcon = (type) => ({
  form: 'form',
  quiz: 'quiz',
  supply_hunt: 'fire',
  wrong_pictures: 'image',
  simple_quiz: 'edit',
  teams: 'teams'
}[type] || 'chart')

const moduleTone = (type) => ({
  quiz: 'violet',
  supply_hunt: 'amber',
  simple_quiz: 'violet',
  wrong_pictures: 'amber',
  teams: 'peach',
  form: 'sky'
}[type] || 'sky')

const activeModules = ref([])
const participantStatus = ref(null)
const selectedModule = ref(null)

const team = computed(() => {
  const value = participantStatus.value?.team
  return value && value.name ? value : null
})

const teamColor = computed(() => {
  const color = team.value?.color
  return typeof color === 'string' && /^#[0-9a-fA-F]{6}$/.test(color) ? color : '#3B82F6'
})

const teamStyle = computed(() => ({
  '--team-color': teamColor.value
}))

const teamMembers = computed(() => (
  Array.isArray(team.value?.members) ? team.value.members : []
))

const formatPoints = (value) => {
  const num = Number(value)
  if (!Number.isFinite(num)) return '0'
  return Number.isInteger(num) ? String(num) : String(Number(num.toFixed(2)))
}

const memberInitial = (name) => {
  const trimmed = String(name || '').trim()
  if (!trimmed) return '?'
  const first = Array.from(trimmed)[0]
  return first ? first.toLocaleUpperCase() : '?'
}

const moduleKicker = (module) => {
  if (module.type === 'teams' && team.value && team.value.moduleId === module.id) {
    return t('event.team_kicker', { name: team.value.name })
  }
  const typeKey = ['quiz', 'supply_hunt', 'simple_quiz', 'wrong_pictures', 'teams', 'form'].includes(module.type)
    ? module.type
    : 'default'
  return t(`event.module_types.${typeKey}`)
}

watch(team, (value) => {
  if (!value && activeTab.value === 'team') {
    activeTab.value = 'activities'
  }
})

const openTeamTab = () => {
  if (!team.value) return
  activeTab.value = 'team'
  nextTick(() => {
    teamTabRef.value?.focus({ preventScroll: true })
  })
}

const onTabsKeydown = (event) => {
  if (event.key !== 'ArrowLeft' && event.key !== 'ArrowRight') return
  event.preventDefault()
  const next = activeTab.value === 'activities' ? 'team' : 'activities'
  activeTab.value = next
  nextTick(() => {
    ;(next === 'team' ? teamTabRef.value : activitiesTabRef.value)?.focus()
  })
}

const openLeaveSheet = () => {
  leaveSheetOpen.value = true
  nextTick(() => {
    cancelLeaveRef.value?.focus({ preventScroll: true })
  })
}

const closeLeaveSheet = (restoreFocus = true) => {
  if (!leaveSheetOpen.value) return
  leaveSheetOpen.value = false
  if (restoreFocus) {
    nextTick(() => {
      leaveBtnRef.value?.focus({ preventScroll: true })
    })
  }
}

const onSheetKeydown = (event) => {
  if (event.key !== 'Tab') return
  const first = cancelLeaveRef.value
  const last = confirmLeaveRef.value
  if (!first || !last) return
  if (event.shiftKey && document.activeElement === first) {
    event.preventDefault()
    last.focus()
  } else if (!event.shiftKey && document.activeElement === last) {
    event.preventDefault()
    first.focus()
  }
}

const onScrimClick = (event) => {
  if (event.target === event.currentTarget) {
    closeLeaveSheet()
  }
}

const confirmLeave = () => {
  closeLeaveSheet(false)
  goToMain()
}

const onGlobalKeydown = (event) => {
  if (event.key === 'Escape') {
    if (restoreSheetOpen.value) closeRestoreSheet()
    else if (leaveSheetOpen.value) closeLeaveSheet()
  }
}

const openRestoreSheet = () => {
  restoreCodeInput.value = ''
  restoreSheetError.value = ''
  restoreSheetOpen.value = true
  nextTick(() => {
    restoreInputRef.value?.focus({ preventScroll: true })
  })
}

const closeRestoreSheet = () => {
  if (!restoreSheetOpen.value) return
  restoreSheetOpen.value = false
  restoreSheetError.value = ''
}

const onRestoreScrimClick = (event) => {
  if (event.target === event.currentTarget) {
    closeRestoreSheet()
  }
}

const applyParticipantIdentityLocally = (eventId, participant) => {
  if (!participant?.id) return
  if (typeof applyRestoredIdentity === 'function') {
    applyRestoredIdentity({
      eventId,
      userId: participant.id,
      joinSecret: participant.joinSecret || '',
      displayName: participant.displayName || '',
    })
  } else {
    setUserId(participant.id)
    if (participant.joinSecret) setParticipantSecret(eventId, participant.joinSecret)
    if (participant.displayName) setUserName(participant.displayName)
  }
  userId.value = participant.id
  if (participant.displayName) userName.value = participant.displayName
  registrationNotice.value = ''
  recoveryNotice.value = t('event.recovery_restored_notice', { name: participant.displayName || userName.value || t('event.guest') })
}

const submitEventRestoreCode = async () => {
  if (!currentEvent.value?.id || restoreBusy.value) return
  const cleaned = restoreCodeInput.value.replace(/[^A-Z0-9]/gi, '').toUpperCase()
  if (cleaned.length !== 6) {
    restoreSheetError.value = t('main.errors.restore_invalid')
    return
  }
  restoreBusy.value = true
  restoreSheetError.value = ''
  try {
    const result = await redeemParticipantRecovery({ code: cleaned, eventId: currentEvent.value.id })
    if (!result?.participant?.id) throw new Error(t('main.errors.restore_failed'))
    applyParticipantIdentityLocally(currentEvent.value.id, result.participant)
    closeRestoreSheet()
    await fetchEvent()
  } catch (err) {
    restoreSheetError.value = err?.status === 404 ? t('main.errors.restore_invalid') : t('main.errors.restore_failed')
  } finally {
    restoreBusy.value = false
  }
}

let pollingTimer = null
let completionTimer = null
let activeRequest = null
let joinController = null
let stopped = false
let fetchGeneration = 0
let claimingRelink = false
const failedRelinkIds = new Set()

const handlePendingRelink = async (eventId, relink) => {
  if (claimingRelink || stopped || !relink?.relinkId) return false
  if (failedRelinkIds.has(relink.relinkId)) return false
  claimingRelink = true
  try {
    const result = await claimParticipantRelink(eventId, userId.value, getParticipantSecret(eventId), relink.relinkId)
    if (stopped || !result?.participant?.id) return false
    applyParticipantIdentityLocally(eventId, result.participant)
    return true
  } catch (err) {
    if (err?.status === 403 || err?.status === 404) {
      failedRelinkIds.add(relink.relinkId)
    }
    console.error('Relink claim failed:', err)
    return false
  } finally {
    claimingRelink = false
  }
}

const fetchEvent = async () => {
  if (stopped || !currentEvent.value?.id) return
  if (pollingTimer) clearTimeout(pollingTimer)
  if (activeRequest) activeRequest.abort()
  const controller = new AbortController()
  activeRequest = controller
  const generation = ++fetchGeneration
  const eventId = currentEvent.value.id
  let relinked = false

  try {
    const response = await fetch(`${API_BASE_URL}/events/${eventId}?userId=${userId.value}`, { signal: controller.signal })
    if (response.ok) {
      const data = await response.json()
      if (stopped || generation !== fetchGeneration || currentEvent.value?.id !== eventId) return
      currentEvent.value = data
      try { sessionStorage.setItem('currentEvent', JSON.stringify(data)) } catch { }
      try { localStorage.setItem('lastEvent', JSON.stringify({ id: data.id, name: data.name || '' })) } catch { }

      participantStatus.value = data.participantStatus || null

      if (participantStatus.value?.relink?.relinkId) {
        relinked = await handlePendingRelink(eventId, participantStatus.value.relink)
        if (relinked) return
      }

      if (participantStatus.value?.displayName && participantStatus.value.displayName !== userName.value) {
        setUserName(participantStatus.value.displayName)
        userName.value = participantStatus.value.displayName
      }

      if (data.modules) {
        const active = data.modules.filter(m => m.isActive)

        activeModules.value = active.filter(m => {
          if (m.data?.hideAfterCompletion) {
            try { return sessionStorage.getItem(`completed_module_${m.id}`) !== 'true' } catch { return true }
          }
          return true
        })

        const routeModuleId = route.params.moduleId
        if (routeModuleId && !selectedModule.value) {
          const moduleToSelect = data.modules.find(m => m.id === routeModuleId)
          if (moduleToSelect) {
            selectedModule.value = moduleToSelect
          }
        }

        if (!selectedModule.value && !routeModuleId) {
          const mandatoryModule = active.find(m => {
            if (!m.data?.mandatoryOnEntry) return false
            try { return sessionStorage.getItem(`completed_module_${m.id}`) !== 'true' } catch { return true }
          })
          if (mandatoryModule) {
            selectModule(mandatoryModule)
          }
        }
      }
    }
  } catch (error) {
    if (error?.name !== 'AbortError') console.error('Polling error:', error)
  } finally {
    if (activeRequest === controller) {
      activeRequest = null
      if (!stopped) {
        if (relinked) {
          void fetchEvent()
        } else {
          pollingTimer = setTimeout(fetchEvent, 3000)
        }
      }
    }
  }
}

onMounted(async () => {
  document.addEventListener('keydown', onGlobalKeydown)
  if (params.get('restored') === '1' || route.query?.restored === '1') {
    recoveryNotice.value = t('event.recovery_restored_notice', { name: userName.value || t('event.guest') })
  }
  if (currentEvent.value?.id) {
    joinController = new AbortController()
    try {
      const eventId = currentEvent.value.id
      const previousSecret = getParticipantSecret(eventId)
      const join = (id, secret) => fetch(`${API_BASE_URL}/events/${eventId}/participants/join`, {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ userId: id, displayName: userName.value, joinSecret: secret }),
        signal: joinController.signal,
      })
      let response = await join(userId.value, previousSecret)
      let replacementId = ''
      if (response.status === 409) {
        replacementId = newUUID()
        response = await join(replacementId, '')
      }
      if (!response.ok) throw new Error('Participant registration failed')
      const participant = await response.json()
      if (participant.joinSecret) setParticipantSecret(eventId, participant.joinSecret)
      if (replacementId && !stopped) {
        setUserId(replacementId)
        userId.value = replacementId
        registrationNotice.value = t('event.registration_notice')
      }
    } catch (error) { console.error('Participant registration failed:', error) }
    if (stopped) return
    fetchEvent()
  }
})

onUnmounted(() => {
  stopped = true
  fetchGeneration++
  document.removeEventListener('keydown', onGlobalKeydown)
  if (pollingTimer) clearTimeout(pollingTimer)
  if (completionTimer) clearTimeout(completionTimer)
  if (activeRequest) activeRequest.abort()
  if (joinController) joinController.abort()
})

const clearCompletionTimer = () => {
  if (completionTimer) {
    clearTimeout(completionTimer)
    completionTimer = null
  }
}

const closeSelectedModule = () => {
  clearCompletionTimer()
  selectedModule.value = null
}

const openTeamModule = () => {
  if (!currentEvent.value?.id || !team.value?.moduleId || !team.value?.moduleActive) return
  router.push(`/teams/${currentEvent.value.id}/${team.value.moduleId}/player`)
}

const selectModule = (module) => {
  clearCompletionTimer()
  if (module.type === 'teams') {
    router.push(`/teams/${currentEvent.value.id}/${module.id}/player`)
    return
  }
  if (module.type === 'quiz') {
    router.push(`/quiz/${currentEvent.value.id}/${module.id}/player`)
    return
  }
  if (module.type === 'supply_hunt') {
    router.push(`/supply-hunt/${currentEvent.value.id}/${module.id}/player`)
    return
  }
  if (module.type === 'wrong_pictures') {
    router.push(`/wrong-pictures/${currentEvent.value.id}/${module.id}/player`)
    return
  }
  if (module.type === 'simple_quiz') {
    router.push(`/simple-quiz/${currentEvent.value.id}/${module.id}/player`)
    return
  }
  selectedModule.value = module
}

const handleModuleComplete = async (data) => {
  if (selectedModule.value?.name === 'Welcome' && data) {
    const name = data['step_welcome_name']
    if (name) {
      try {
        const response = await fetch(`${API_BASE_URL}/events/${currentEvent.value.id}/participants/${userId.value}/name`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ displayName: name, joinSecret: getParticipantSecret(currentEvent.value.id) })
        })
        if (!response.ok) throw new Error((await response.text()).trim() || `HTTP ${response.status}`)
        setUserName(name)
        userName.value = name
      } catch (err) {
        window.alert(t('event.name_update_failed', { error: err.message }))
        return
      }
    }
  }
  if (selectedModule.value) {
    try { sessionStorage.setItem(`completed_module_${selectedModule.value.id}`, 'true') } catch {  }
  }
  const isWelcomeOnboarding = Boolean(selectedModule.value?.data?.mandatoryOnEntry && selectedModule.value?.name === 'Welcome')
  clearCompletionTimer()
  completionTimer = setTimeout(() => {
    completionTimer = null
    if (stopped) return
    selectedModule.value = null
    fetchEvent()
  }, isWelcomeOnboarding ? 600 : 2000)
}

const goToMain = () => {
  router.push('/')
}
</script>

<style scoped>
.event-screen,
.event-screen *,
.event-screen *::before,
.event-screen *::after {
  font-family: var(--app-font);
  box-sizing: border-box;
  -webkit-tap-highlight-color: transparent;
}

.event-screen {
  --team-color: var(--app-accent);
  --team-tint: color-mix(in srgb, var(--team-color) 11%, var(--app-card));
  --scrim: rgba(20, 33, 61, 0.36);

  height: 100vh;
  height: 100dvh;
  width: 100%;
  background: var(--app-bg);
  color: var(--app-ink);
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  overflow: hidden;
}

:global(html[data-app-theme="dark"]) .event-screen {
  --team-tint: color-mix(in srgb, var(--team-color) 15%, var(--app-card));
  --scrim: rgba(0, 0, 0, 0.56);
}

.responsive-wrapper {
  position: relative;
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  background: var(--app-bg);
  overflow: hidden;
}

@media (min-width: 500px) {
  .event-screen {
    padding: 20px 16px;
  }

  .responsive-wrapper {
    max-width: 480px;
    height: min(820px, calc(100dvh - 40px));
    max-height: calc(100dvh - 40px);
    border-radius: 28px;
    border: 1px solid var(--app-border-strong);
    box-shadow: var(--app-shadow-lift);
  }
}

@media (min-width: 768px) {
  .responsive-wrapper {
    max-width: 520px;
    height: min(860px, calc(100dvh - 40px));
  }
}

.content {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  padding: calc(16px + env(safe-area-inset-top, 0px)) 20px calc(28px + env(safe-area-inset-bottom, 0px));
}

.content::-webkit-scrollbar {
  width: 0;
}

/* ───────── Header ───────── */
.event-topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  min-height: 36px;
}

.eyebrow {
  margin: 0;
  font-size: 11.5px;
  font-weight: 700;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--app-dim);
}

.topbar-controls {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-shrink: 0;
}

.lang-control {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 34px;
  padding: 0 10px;
  border-radius: var(--app-radius-md);
  border: 1px solid var(--app-border);
  background: var(--app-card);
  color: var(--app-dim);
  cursor: pointer;
  transition: background-color 0.15s var(--app-ease), border-color 0.15s var(--app-ease);
}

.lang-control:hover {
  background: var(--app-surface);
  border-color: var(--app-border-strong);
}

.lang-control:focus-within {
  border-color: var(--app-accent-border);
  box-shadow: 0 0 0 3px var(--app-accent-soft);
}

.lang-control select {
  appearance: none;
  -webkit-appearance: none;
  border: 0;
  background: transparent;
  outline: none;
  font-weight: 600;
  font-size: 13px;
  color: var(--app-ink);
  padding: 0;
  cursor: pointer;
}

.lang-control select option {
  color: var(--app-ink);
  background: var(--app-card);
}

@media (pointer: coarse) {
  .lang-control select {
    font-size: 16px;
  }
}

.leave-icon-btn {
  width: 34px;
  height: 34px;
  border-radius: var(--app-radius-md);
  border: 1px solid var(--app-border);
  background: var(--app-card);
  color: var(--app-dim);
  display: inline-grid;
  place-items: center;
  cursor: pointer;
  transition: color 0.15s var(--app-ease), background-color 0.15s var(--app-ease), border-color 0.15s var(--app-ease);
}

.leave-icon-btn:hover,
.leave-icon-btn:focus-visible {
  color: var(--app-rose-ink);
  border-color: var(--app-border-strong);
  background: var(--app-surface);
  outline: none;
}

.leave-icon-btn:focus-visible {
  box-shadow: 0 0 0 3px var(--app-accent-soft);
}

.event-title {
  margin: 14px 0 0;
  color: var(--app-ink);
  font-size: clamp(28px, 7.5vw, 34px);
  line-height: 1.05;
  font-weight: 800;
  letter-spacing: -0.035em;
  text-wrap: balance;
}

.connection-line {
  margin: 10px 0 0;
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13.5px;
  font-weight: 500;
  color: var(--app-muted);
}

.connection-line b {
  color: var(--app-ink);
  font-weight: 700;
}

.live-dot {
  position: relative;
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--app-mint-ink);
  flex: none;
}

.live-dot::after {
  content: '';
  position: absolute;
  inset: -4px;
  border-radius: 50%;
  border: 1.5px solid var(--app-mint-ink);
  opacity: 0;
  animation: live-ping 2.4s ease-out infinite;
}

@keyframes live-ping {
  0% { transform: scale(0.5); opacity: 0.7; }
  80%, 100% { transform: scale(1.4); opacity: 0; }
}

.registration-notice {
  margin: 14px 0 0;
  padding: 12px 14px;
  border-radius: var(--app-radius-md);
  background: var(--app-amber-bg);
  color: var(--app-amber-ink);
  border: 1px solid color-mix(in srgb, var(--app-amber-ink) 28%, transparent);
  font-size: 13px;
  font-weight: 600;
  line-height: 1.45;
}

/* ───────── Scoreboard strip ───────── */
.scoreboard {
  margin: 22px -20px 0;
  display: grid;
  grid-template-columns: 1fr 1fr;
  border-top: 1px solid var(--app-border);
  border-bottom: 1px solid var(--app-border);
  background: var(--app-card);
}

.score-cell {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  padding: 14px 20px 16px;
  min-width: 0;
  text-align: left;
  background: transparent;
  color: var(--app-ink);
}

.score-cell + .score-cell {
  border-left: 1px solid var(--app-border);
}

.score-cell--me .score-stack {
  display: contents;
}

.score-cell--me .score-caption {
  order: 3;
}

.score-cell--me .score-value {
  order: 2;
}

.score-label {
  display: flex;
  align-items: center;
  gap: 7px;
  min-width: 0;
  max-width: 100%;
  font-size: 12.5px;
  font-weight: 600;
  color: var(--app-muted);
  white-space: nowrap;
}

.score-label-text {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
}

.team-swatch {
  width: 9px;
  height: 9px;
  border-radius: 2px;
  background: var(--team-color);
  box-shadow: inset 0 0 0 1px var(--app-border);
  flex: none;
}

.team-swatch--round {
  width: 8px;
  height: 8px;
  border-radius: 50%;
}

.score-value {
  font-variant-numeric: tabular-nums;
  font-feature-settings: 'tnum' 1, 'lnum' 1;
  font-weight: 800;
  letter-spacing: -0.04em;
  line-height: 1;
  color: var(--app-ink);
}

.score-cell .score-value {
  margin-top: 8px;
  font-size: 40px;
}

.score-caption {
  margin-top: 8px;
  font-size: 12px;
  font-weight: 600;
  color: var(--app-dim);
  display: inline-flex;
  align-items: center;
  gap: 3px;
}

.score-cell--team {
  border: 0;
  border-left: 1px solid var(--app-border);
  cursor: pointer;
  transition: background-color 0.15s var(--app-ease);
}

.score-cell--team:hover {
  background: var(--app-surface);
}

.score-cell--team:focus-visible {
  outline: 2px solid var(--app-accent);
  outline-offset: -2px;
}

.score-cell--team::after {
  content: '';
  position: absolute;
  left: 0;
  right: 0;
  bottom: -1px;
  height: 3px;
  background: var(--team-color);
}

.score-caption--link {
  color: var(--app-accent-deep);
}

.score-cell--team[aria-current='true'] .score-caption--link {
  color: var(--app-dim);
}

.scoreboard--solo {
  grid-template-columns: 1fr;
}

.scoreboard--solo .score-cell--me {
  flex-direction: row;
  align-items: center;
  justify-content: space-between;
  padding: 18px 20px;
}

.scoreboard--solo .score-cell--me .score-stack {
  display: flex;
  flex-direction: column;
}

.scoreboard--solo .score-cell--me .score-value {
  margin-top: 0;
  font-size: 48px;
}

.scoreboard--solo .score-cell--me .score-caption {
  margin-top: 5px;
}

/* ───────── Segmented control ───────── */
.segmented-tabs {
  margin-top: 20px;
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 2px;
  padding: 4px;
  border-radius: 13px;
  background: var(--app-surface);
  border: 1px solid var(--app-border);
}

.segmented-tabs button {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  height: 38px;
  border: 0;
  border-radius: 9px;
  background: transparent;
  cursor: pointer;
  font-size: 14px;
  font-weight: 700;
  color: var(--app-dim);
  white-space: nowrap;
  transition: background-color 0.15s var(--app-ease), color 0.15s var(--app-ease), box-shadow 0.15s var(--app-ease);
}

.segmented-tabs button:hover {
  color: var(--app-ink);
}

.segmented-tabs button[aria-selected='true'] {
  background: var(--app-seg-active);
  color: var(--app-ink);
  box-shadow: var(--app-seg-shadow);
}

.segmented-tabs button:focus-visible {
  outline: 2px solid var(--app-accent);
  outline-offset: 1px;
}

.tab-count {
  min-width: 20px;
  height: 20px;
  padding: 0 6px;
  border-radius: 999px;
  display: inline-grid;
  place-items: center;
  font-size: 11.5px;
  font-weight: 800;
  font-variant-numeric: tabular-nums;
  background: var(--app-accent-soft);
  color: var(--app-accent-deep);
}

.tab-count.is-zero {
  background: transparent;
  color: var(--app-dim);
  box-shadow: inset 0 0 0 1px var(--app-border);
}

.solo-head {
  margin-top: 24px;
  display: flex;
  align-items: center;
  gap: 8px;
}

.solo-head h2 {
  margin: 0;
  font-size: 18px;
  font-weight: 800;
  letter-spacing: -0.02em;
  color: var(--app-ink);
}

/* ───────── Panels ───────── */
.panel {
  margin-top: 18px;
  animation: panel-rise 0.2s var(--app-ease) both;
}

@keyframes panel-rise {
  from { opacity: 0; transform: translateY(4px); }
  to { opacity: 1; transform: none; }
}

.section-label {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  margin: 0 0 8px;
  font-size: 11.5px;
  font-weight: 700;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--app-dim);
}

.section-aside {
  letter-spacing: 0;
  text-transform: none;
  font-weight: 600;
  font-size: 12.5px;
  font-variant-numeric: tabular-nums;
}

/* Activities: hairline rows */
.activity-rows {
  list-style: none;
  margin: 0 -20px;
  padding: 0;
  border-top: 1px solid var(--app-border);
}

.activity-rows li {
  border-bottom: 1px solid var(--app-border);
}

.activity-row {
  width: 100%;
  display: grid;
  grid-template-columns: 40px 1fr auto;
  align-items: center;
  gap: 14px;
  padding: 14px 20px;
  border: 0;
  background: transparent;
  text-align: left;
  cursor: pointer;
  color: var(--app-ink);
  transition: background-color 0.15s var(--app-ease);
}

.activity-row:hover {
  background: var(--app-surface);
}

.activity-row:focus-visible {
  outline: 2px solid var(--app-accent);
  outline-offset: -2px;
}

.module-icon-box {
  width: 40px;
  height: 40px;
  border-radius: 11px;
  display: grid;
  place-items: center;
  flex-shrink: 0;
}

.module-icon-box.tone-violet {
  background: var(--app-violet-bg);
  color: var(--app-violet-ink);
}

.module-icon-box.tone-peach {
  background: var(--app-peach-bg);
  color: var(--app-peach-ink);
}

.module-icon-box.tone-amber {
  background: var(--app-amber-bg);
  color: var(--app-amber-ink);
}

.module-icon-box.tone-sky {
  background: var(--app-accent-soft);
  color: var(--app-accent-deep);
}

.module-main {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.module-kicker {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  font-weight: 600;
  color: var(--app-dim);
  white-space: nowrap;
  overflow: hidden;
}

.kicker-type {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
}

.row-live {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: var(--app-mint-ink);
  font-weight: 700;
  flex-shrink: 0;
}

.row-live::before {
  content: '';
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: currentColor;
}

.module-name {
  font-size: 16px;
  font-weight: 800;
  letter-spacing: -0.015em;
  line-height: 1.25;
  color: var(--app-ink);
  overflow: hidden;
  text-overflow: ellipsis;
}

.activity-cue {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 32px;
  padding: 0 12px;
  border-radius: 9px;
  font-size: 13.5px;
  font-weight: 700;
  white-space: nowrap;
  transition: background-color 0.15s var(--app-ease);
}

.activity-cue--primary {
  background: var(--app-accent-solid);
  color: #ffffff;
}

.activity-row:hover .activity-cue--primary {
  background: var(--app-accent-hover);
}

.activity-cue--quiet {
  color: var(--app-accent-deep);
  box-shadow: inset 0 0 0 1px var(--app-accent-border);
}

/* Waiting state */
.waiting-state {
  margin: 0 -20px;
  padding: 36px 28px 32px;
  text-align: center;
  border-top: 1px solid var(--app-border);
  border-bottom: 1px solid var(--app-border);
  display: flex;
  flex-direction: column;
  align-items: center;
}

.pulse {
  position: relative;
  width: 44px;
  height: 44px;
  display: grid;
  place-items: center;
}

.pulse::before,
.pulse::after {
  content: '';
  position: absolute;
  inset: 0;
  border-radius: 50%;
  border: 1.5px solid var(--app-accent);
  animation: waiting-wave 2.6s ease-out infinite;
}

.pulse::after {
  animation-delay: 1.3s;
}

.pulse-core {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background: var(--app-accent);
}

@keyframes waiting-wave {
  0% { transform: scale(0.35); opacity: 0.8; }
  100% { transform: scale(1.25); opacity: 0; }
}

.wait-title {
  margin: 18px 0 0;
  font-size: 17px;
  font-weight: 800;
  letter-spacing: -0.02em;
  color: var(--app-ink);
}

.wait-sub {
  margin: 6px 0 0;
  max-width: 280px;
  font-size: 13.5px;
  line-height: 1.5;
  color: var(--app-muted);
}

/* Team view */
.team-band {
  margin: 0 -20px;
  padding: 16px 20px 18px;
  background: var(--app-surface);
  background: var(--team-tint);
  border-top: 4px solid var(--team-color);
  border-bottom: 1px solid var(--app-border);
}

.team-band-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 10px;
}

.status-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 24px;
  padding: 0 9px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 700;
  white-space: nowrap;
}

.status-pill.is-on {
  background: var(--app-mint-bg);
  color: var(--app-mint-ink);
}

.status-pill.is-on::before {
  content: '';
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: currentColor;
}

.status-pill.is-off {
  background: var(--app-card);
  color: var(--app-dim);
  box-shadow: inset 0 0 0 1px var(--app-border);
}

.team-band-main {
  margin-top: 10px;
  display: flex;
  justify-content: space-between;
  align-items: flex-end;
  gap: 14px;
}

.team-band-info {
  min-width: 0;
}

.team-name {
  margin: 0;
  font-size: 28px;
  line-height: 1.05;
  font-weight: 800;
  letter-spacing: -0.035em;
  color: var(--app-ink);
  word-break: break-word;
}

.team-source {
  margin: 8px 0 0;
  font-size: 13px;
  font-weight: 600;
  color: var(--app-muted);
  display: flex;
  align-items: center;
  gap: 6px;
}

.team-source span {
  min-width: 0;
  overflow-wrap: anywhere;
}

.team-source b {
  color: var(--app-ink);
  font-weight: 700;
}

.team-band-score {
  text-align: right;
  flex: none;
}

.team-band-score .score-value {
  font-size: 38px;
}

.team-score-caption {
  display: block;
  margin-top: 6px;
  font-size: 12px;
  font-weight: 600;
  color: var(--app-dim);
  white-space: nowrap;
}

.roster-wrap {
  margin-top: 20px;
}

.team-roster {
  list-style: none;
  margin: 0 -20px;
  padding: 0;
  border-top: 1px solid var(--app-border);
  counter-reset: roster-idx;
}

.team-roster li {
  display: grid;
  grid-template-columns: 18px 34px 1fr auto;
  align-items: center;
  gap: 12px;
  padding: 10px 20px;
  border-bottom: 1px solid var(--app-border);
  min-height: 55px;
}

.team-roster li::before {
  counter-increment: roster-idx;
  content: counter(roster-idx);
  font-size: 12px;
  font-weight: 700;
  color: var(--app-dim);
  font-variant-numeric: tabular-nums;
  text-align: right;
}

.team-roster li.is-me {
  background: var(--app-card);
}

.member-avatar {
  width: 34px;
  height: 34px;
  border-radius: 50%;
  display: grid;
  place-items: center;
  background: var(--team-tint);
  color: var(--app-ink);
  font-size: 13px;
  font-weight: 800;
  box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--team-color) 36%, transparent);
}

.member-name {
  font-size: 15px;
  font-weight: 700;
  letter-spacing: -0.01em;
  color: var(--app-ink);
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.member-badges {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
  justify-content: flex-end;
}

.member-role-badge {
  height: 22px;
  padding: 0 8px;
  border-radius: 6px;
  display: inline-grid;
  place-items: center;
  font-size: 11.5px;
  font-weight: 700;
  background: var(--team-tint);
  color: var(--app-ink);
  box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--team-color) 36%, transparent);
}

.you-badge {
  height: 22px;
  padding: 0 8px;
  border-radius: 6px;
  display: inline-grid;
  place-items: center;
  font-size: 11.5px;
  font-weight: 800;
  background: var(--app-accent-soft);
  color: var(--app-accent-deep);
}

.primary-btn {
  width: 100%;
  height: 50px;
  border: 0;
  border-radius: 13px;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  background: var(--app-accent-solid);
  color: #ffffff;
  font-size: 15.5px;
  font-weight: 800;
  letter-spacing: -0.01em;
  transition: background-color 0.15s var(--app-ease);
}

.primary-btn:hover {
  background: var(--app-accent-hover);
}

.primary-btn:focus-visible {
  outline: 3px solid var(--app-accent-border);
  outline-offset: 2px;
}

.open-team-btn {
  margin-top: 20px;
}

.team-done-note {
  margin: 18px 0 0;
  display: flex;
  gap: 10px;
  align-items: flex-start;
  font-size: 13px;
  line-height: 1.5;
  color: var(--app-muted);
}

.team-done-note :deep(.app-icon) {
  margin-top: 2px;
  color: var(--app-dim);
}

/* ───────── Module / Error views ───────── */
.module-view {
  width: 100%;
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}

.module-header {
  padding: calc(12px + env(safe-area-inset-top, 0px)) 20px 12px;
  border-bottom: 1px solid var(--app-border);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-shrink: 0;
}

.back-link {
  background: none;
  border: none;
  color: var(--app-muted);
  font-size: 14.5px;
  font-weight: 700;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 6px 0;
}

.back-link:hover {
  color: var(--app-ink);
}

.error-container {
  flex: 1;
  display: flex;
  flex-direction: column;
  padding: calc(16px + env(safe-area-inset-top, 0px)) 20px 28px;
}

.error-topbar {
  display: flex;
  justify-content: flex-end;
}

.error-body {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 18px;
  text-align: center;
}

.error-text {
  color: var(--app-muted);
  font-size: 15px;
  font-weight: 600;
  margin: 0;
}

/* ───────── Leave confirmation sheet ───────── */
.leave-scrim,
.restore-scrim {
  position: fixed;
  inset: 0;
  background: var(--scrim);
  display: flex;
  align-items: flex-end;
  justify-content: center;
  opacity: 0;
  pointer-events: none;
  transition: opacity 0.2s var(--app-ease);
  z-index: 20;
}

.leave-scrim.is-open,
.restore-scrim.is-open {
  opacity: 1;
  pointer-events: auto;
}

.leave-sheet,
.restore-sheet {
  width: 100%;
  max-width: 520px;
  background: var(--app-card);
  border-radius: 22px 22px 0 0;
  padding: 10px 20px calc(26px + env(safe-area-inset-bottom, 0px));
  border-top: 1px solid var(--app-border);
}

.sheet-grab {
  width: 36px;
  height: 4px;
  border-radius: 2px;
  background: var(--app-border-strong);
  margin: 0 auto 18px;
}

.leave-sheet h3,
.restore-sheet h3 {
  margin: 0;
  font-size: 20px;
  font-weight: 800;
  letter-spacing: -0.02em;
  color: var(--app-ink);
}

.leave-sheet p,
.restore-sheet p {
  margin: 8px 0 0;
  font-size: 14px;
  line-height: 1.5;
  color: var(--app-muted);
}

.sheet-actions {
  margin-top: 20px;
  display: grid;
  grid-template-columns: 1fr 1.25fr;
  gap: 10px;
}

.sheet-actions button {
  height: 48px;
  border-radius: 12px;
  font-size: 15px;
  font-weight: 700;
  cursor: pointer;
  white-space: nowrap;
}

.sheet-btn-ghost {
  border: 1px solid var(--app-border-strong);
  background: var(--app-card);
  color: var(--app-ink);
}

.sheet-btn-ghost:hover {
  background: var(--app-surface);
}

.sheet-btn-danger {
  border: 0;
  background: var(--app-rose-ink);
  color: #ffffff;
}

.sheet-btn-primary {
  border: 0;
  background: var(--app-accent);
  color: #ffffff;
}

.sheet-btn-primary:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.restore-inline-btn {
  margin-left: auto;
  border: 1px solid var(--app-border-strong);
  background: var(--app-card);
  color: var(--app-accent);
  border-radius: 999px;
  padding: 4px 10px;
  font-size: 12px;
  font-weight: 700;
  cursor: pointer;
  white-space: nowrap;
}

.restore-inline-btn:hover {
  background: var(--app-accent-soft);
}

.recovery-notice {
  margin: 12px 0 0;
  padding: 10px 14px;
  border-radius: var(--app-radius-md);
  background: var(--app-mint-bg, #ecfdf5);
  color: var(--app-mint-ink, #065f46);
  border: 1px solid color-mix(in srgb, var(--app-mint-ink, #065f46) 28%, transparent);
  font-size: 13.5px;
  font-weight: 600;
}

.restore-sheet-input {
  margin-top: 14px;
  width: 100%;
  height: 48px;
  padding: 0 14px;
  border-radius: 12px;
  border: 1px solid var(--app-border-strong);
  background: var(--app-surface);
  color: var(--app-ink);
  font-size: 18px;
  font-weight: 700;
  letter-spacing: 0.14em;
  text-transform: uppercase;
  text-align: center;
}

.restore-sheet-error {
  margin: 8px 0 0;
  color: var(--app-rose-ink);
  font-size: 13px;
  font-weight: 600;
}

:global(html[data-app-theme="dark"]) .sheet-btn-danger {
  color: #2b1d1f;
}

@media (max-width: 360px) {
  .score-cell {
    padding: 12px 14px 14px;
  }

  .score-cell .score-value {
    font-size: 34px;
  }

  .activity-row {
    gap: 10px;
    padding: 12px 16px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .live-dot::after,
  .pulse::before,
  .pulse::after,
  .panel {
    animation: none;
  }
}
</style>
