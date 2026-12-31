<template>
  <QuizPresentationSlide
    v-if="presentationSlide"
    :slide="presentationSlide"
    :show-answer="state?.presentation?.view === 'answer'"
    :question-index="state?.presentation?.questionIndex || 0"
    :total-questions="state?.presentation?.totalQuestions || 1"
    :title="state?.presentation?.title || state?.name || ''"
  />
  <section v-else class="teams-projector">
    <header v-if="!showJoinScreen"><div><p class="projector-kicker">{{ $t('teams_module.offline_activity') }}</p><h1>{{ state?.name || $t('teams_module.teams') }}</h1><p v-if="state?.status">{{ $t(`teams_module.${state.status}`) }} · {{ state.entrantCount }} {{ $t('teams_module.people') }}</p></div></header>
    <div v-if="showJoinScreen" class="projector-join-hero">
      <p class="projector-starting">{{ $t('teams_module.projector_starting') }}</p>
      <h1 class="projector-join-title">{{ state?.name || $t('teams_module.teams') }}</h1>
      <p class="projector-join-prompt">{{ $t('teams_module.projector_join_prompt') }}</p>
      <div class="projector-join-qr"><QRCodeVue :value="joinUrl" :size="256" level="H" /></div>
      <p v-if="!state?.initialized" class="projector-notice">{{ $t('teams_module.waiting_setup') }}</p>
      <p v-else-if="state?.entrantCount" class="projector-join-count">{{ state.entrantCount }} {{ $t('teams_module.people') }}</p>
    </div>
    <p v-if="disconnected" class="projector-notice">{{ $t('teams_module.disconnected') }}</p><p v-if="error" role="alert">{{ error }}</p>
    <div v-if="pageTeams.length" class="projector-team-grid"><article v-for="team in pageTeams" :key="team.id" :style="{ '--team-color': team.color }"><div class="projector-team-title"><span v-if="state.status !== 'setup'" class="rank">{{ team.rank }}</span><h2>{{ team.name }}</h2><strong>{{ team.score }}</strong></div><p class="projector-members" v-if="state.status === 'setup'">{{ team.members.slice(0, 12).map(person => person.name).join(' · ') }}<span v-if="team.members.length > 12"> · +{{ team.members.length - 12 }}</span></p><p v-else>{{ team.members.length }} {{ $t('teams_module.members') }}</p><div v-if="teamRoles(team).length" class="projector-roles"><span v-for="slot in teamRoles(team)" :key="slot.roleId" class="projector-role-chip">{{ slot.roleName }}: <b>{{ slot.holderName }}</b></span></div></article></div>
    <footer><span v-if="state?.unassigned?.length">{{ state.unassigned.length }} {{ $t('teams_module.waiting_assignment') }}</span><span v-if="pageCount > 1">{{ page + 1 }} / {{ pageCount }}</span></footer>
    <div v-if="celebration" class="projector-award" role="status"><strong>{{ celebration.points > 0 ? '+' : '' }}{{ celebration.points }}</strong><h2>{{ teamName(celebration.teamId) }}</h2><p>{{ celebration.reason || $t('teams_module.manual_award') }}</p></div>
  </section>
</template>
<script setup>
import { computed, ref, watch, onMounted, onUnmounted } from 'vue'
import QRCodeVue from 'qrcode.vue'
import QuizPresentationSlide from './QuizPresentationSlide.vue'
import { useTeamsActivity } from '../composables/useTeamsActivity'
import { teamAwardTracker } from '../utils/teamsActivity'
const props = defineProps({ eventId: String, moduleId: String })
const { state, loading, disconnected, error } = useTeamsActivity(props.eventId, props.moduleId, 'projector')
const page = ref(0), celebration = ref(null)
const showJoinScreen = computed(() => !state.value?.initialized || state.value?.status === 'setup')
const presentationSlide = computed(() => {
  const pres = state.value?.presentation
  if (!pres || !pres.slide) return null
  if (pres.view !== 'question' && pres.view !== 'answer') return null
  return pres.slide
})
const pageCount = computed(() => Math.max(1, Math.ceil((state.value?.teams?.length || 0) / 8)))
const pageTeams = computed(() => (state.value?.teams || []).slice(page.value * 8, page.value * 8 + 8))
const joinUrl = `${window.location.origin}/teams/${props.eventId}/${props.moduleId}/player`
const teamName = id => state.value?.teams?.find(team => team.id === id)?.name || ''
const roleNameById = computed(() => new Map((state.value?.roles || []).map(role => [role.id, role.name])))
const teamRoles = team => (team.roleSlots || []).filter(slot => slot.holderName && roleNameById.value.has(slot.roleId)).map(slot => ({ ...slot, roleName: roleNameById.value.get(slot.roleId) }))
const track = teamAwardTracker()
let cycle, timer
watch(state, value => {
  if (!value?.initialized) return
  if (page.value >= pageCount.value) page.value = 0
  const awards = track(value.awards || [])
  const inPresentation = value.presentation?.view === 'question' || value.presentation?.view === 'answer'
  if (inPresentation) {
    celebration.value = null
    clearTimeout(timer)
    return
  }
  if (awards.length) { celebration.value = awards[awards.length - 1]; clearTimeout(timer); timer = setTimeout(() => { celebration.value = null }, 4500) }
})
onMounted(() => { cycle = setInterval(() => { page.value = (page.value + 1) % pageCount.value }, 10000) })
onUnmounted(() => { clearInterval(cycle); clearTimeout(timer) })
</script>
<style scoped>
.teams-projector{min-height:100vh;padding:3vh 4vw;background:radial-gradient(ellipse at top,#1c2a42,#0f141e 65%);color:#f1f3f5;font-family:var(--app-font);box-sizing:border-box}.teams-projector header{display:flex;justify-content:space-between;gap:4vw;align-items:center;margin-bottom:3vh}.projector-kicker{text-transform:uppercase;letter-spacing:3px;font-size:clamp(14px,1.2vw,24px);color:#9db9fb;font-weight:700;margin:0}.teams-projector h1{font-size:clamp(32px,3.3vw,70px);font-weight:800;margin:10px 0;overflow-wrap:anywhere}.teams-projector header p{font-size:clamp(18px,1.5vw,30px);color:#c4c9d4}.teams-projector-qr{background:#ffffff;padding:14px;border-radius:14px;display:grid;gap:8px;text-align:center;color:#14213d;font-weight:700}.projector-team-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:1.7vh 2vw}.projector-team-grid article{border-left:10px solid var(--team-color);background:#1b2230;border-top:1px solid rgba(255,255,255,.08);border-right:1px solid rgba(255,255,255,.08);border-bottom:1px solid rgba(255,255,255,.08);border-radius:12px;padding:1.5vh 1.4vw;min-height:12vh;box-sizing:border-box}.projector-team-title{display:flex;gap:1vw;align-items:center}.projector-team-title h2{font-size:clamp(20px,2.2vw,44px);font-weight:800;flex:1;overflow-wrap:anywhere;margin:0;line-height:1.1}.projector-team-title strong{font-size:clamp(32px,3.4vw,65px);font-weight:800;font-variant-numeric:tabular-nums}.rank{font-size:clamp(22px,2vw,40px);color:#9db9fb;font-weight:700;min-width:1.5em}.projector-team-grid p{color:#b9bec7;font-size:clamp(14px,1.1vw,22px);margin:8px 0 0;overflow-wrap:anywhere}.projector-roles{display:flex;flex-wrap:wrap;gap:8px;margin-top:10px}.projector-role-chip{display:inline-flex;align-items:center;gap:4px;padding:4px 10px;border-radius:999px;background:rgba(157,185,251,.14);border:1px solid rgba(157,185,251,.32);color:#dbe7ff;font-size:clamp(12px,1vw,18px)}.projector-role-chip b{color:#ffffff}.teams-projector footer{display:flex;justify-content:space-between;color:#b9bec7;font-size:1.4vw;margin-top:2vh}.projector-award{position:fixed;inset:24% 25%;border:2px solid #9db9fb;background:rgba(37,99,235,.92);backdrop-filter:blur(12px);padding:30px;border-radius:20px;text-align:center;display:grid;align-content:center;box-shadow:0 15px 90px rgba(0,0,0,.6)}.projector-award strong{font-size:8vw}.projector-award h2{font-size:3vw;overflow-wrap:anywhere;margin:0}.projector-award p{font-size:1.6vw}.projector-notice{font-size:24px;color:#c4c9d4}
.projector-join-hero{display:grid;justify-items:center;text-align:center;gap:1.8vh;padding:5vh 2vw 3vh}
.projector-starting{margin:0;text-transform:uppercase;letter-spacing:4px;font-size:clamp(18px,1.6vw,34px);font-weight:700;color:#9db9fb}
.projector-join-title{margin:0;font-size:clamp(44px,6vw,120px);font-weight:800;line-height:1.05;overflow-wrap:anywhere;max-width:20ch}
.projector-join-prompt{margin:0;font-size:clamp(26px,2.6vw,54px);font-weight:700;color:#dbe7ff}
.projector-join-qr{background:#ffffff;padding:18px;border-radius:16px;line-height:0}
.projector-join-qr svg,.projector-join-qr canvas{width:min(38vw,300px);height:auto}
.projector-join-count{margin:0;font-size:clamp(18px,1.4vw,28px);color:#c4c9d4}
:global([data-projector-theme="light"]) .teams-projector{background:var(--app-hero-bg,radial-gradient(60% 55% at 12% 0%,#bfe3ff 0%,rgba(191,227,255,0) 70%),radial-gradient(55% 60% at 88% 4%,#dcd3ff 0%,rgba(220,211,255,0) 72%),linear-gradient(180deg,#e4eeff 0%,#f4f6fb 100%));color:#14213d}
:global([data-projector-theme="light"]) .teams-projector .projector-kicker{color:#2563eb}
:global([data-projector-theme="light"]) .teams-projector header p{color:#465472}
:global([data-projector-theme="light"]) .teams-projector .teams-projector-qr{border:1px solid rgba(20,33,61,.12);box-shadow:0 16px 36px -18px rgba(20,33,61,.22)}
:global([data-projector-theme="light"]) .teams-projector .projector-team-grid article{background:#ffffff;border-top-color:rgba(20,33,61,.14);border-right-color:rgba(20,33,61,.14);border-bottom-color:rgba(20,33,61,.14);box-shadow:0 2px 4px rgba(20,33,61,.05),0 14px 28px -18px rgba(37,52,120,.2)}
:global([data-projector-theme="light"]) .teams-projector .rank{color:#2563eb}
:global([data-projector-theme="light"]) .teams-projector .projector-team-grid p,
:global([data-projector-theme="light"]) .teams-projector footer,
:global([data-projector-theme="light"]) .teams-projector .projector-notice{color:#465472}
:global([data-projector-theme="light"]) .teams-projector .projector-award{color:#ffffff;border-color:#93c5fd;box-shadow:0 20px 60px rgba(37,99,235,.35)}
:global([data-projector-theme="light"]) .teams-projector .projector-starting{color:#2563eb}
:global([data-projector-theme="light"]) .teams-projector .projector-join-prompt{color:#14213d}
:global([data-projector-theme="light"]) .teams-projector .projector-join-count{color:#465472}
:global([data-projector-theme="light"]) .teams-projector .projector-join-qr{border:1px solid rgba(20,33,61,.12);box-shadow:0 16px 36px -18px rgba(20,33,61,.22)}
</style>
