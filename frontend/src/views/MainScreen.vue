<template>
  <div class="main-screen">
    <div class="hero-sky" aria-hidden="true"></div>

    <header class="main-topbar">
      <div class="main-topbar-inner">
        <div class="topbar-brand">
          <img src="/brand-mark.svg" alt="" width="30" height="30" class="brand-mark-img" />
          <span class="topbar-brand-name">{{ $t('main.title') }}</span>
        </div>

        <div class="topbar-actions">
          <button class="admin-link" type="button" @click="goToAdmin" :aria-label="$t('main.admin_link')">
            <AppIcon name="settings" :size="15" class="admin-link-icon" aria-hidden="true" />
            <span class="admin-link-full">{{ $t('main.admin_link') }}</span>
            <span class="admin-link-short" aria-hidden="true">{{ $t('main.admin_link_short') }}</span>
          </button>

          <AdminThemeToggle variant="inline" />

          <div class="language-switcher">
            <select :value="$i18n.locale" :aria-label="$t('library.language_label')" @change="changeLanguage">
              <option value="en">English</option>
              <option value="ru">Русский</option>
              <option value="ro">Română</option>
            </select>
            <AppIcon name="chevronDown" :size="14" class="language-chevron" aria-hidden="true" />
          </div>
        </div>
      </div>
    </header>

    <main class="content">
      <div class="brand">
        <h1 class="title">{{ $t('main.subtitle') }}</h1>
      </div>

      <div class="card">
        <div class="card-head">
          <h2 class="card-title">{{ $t('main.connect_title') }}</h2>
          <div v-if="pin.length > 0" class="input-hint" :class="{ 'input-hint--ready': pin.length === 6 }">{{ pin.length }}/6</div>
        </div>
        <p class="card-text">{{ $t('main.connect_desc') }}</p>

        <div class="pin-row">
          <div class="input-wrapper">
            <input
              v-model="pin"
              type="text"
              inputmode="numeric"
              pattern="[0-9]*"
              :placeholder="$t('main.pin_placeholder')"
              maxlength="6"
              class="input"
              @input="handlePinInput"
              @keydown.enter="handleConnect"
            />
          </div>

          <button
            class="connect-button"
            type="button"
            @click="handleConnect"
            :disabled="loading"
            :class="{ 'is-loading': loading, 'is-ready': pin.length === 6 }"
          >
            <span v-if="loading" class="loading-spinner"></span>
            <span v-else class="btn-label">{{ $t('main.connect_btn') }} <AppIcon name="arrowRight" :size="17" /></span>
          </button>
        </div>

        <p v-if="error" class="error-text">
          <AppIcon class="error-icon" name="alert" :size="16" /> {{ error }}
        </p>

        <div class="restore-divider">
          <button
            type="button"
            class="restore-toggle-btn"
            :aria-expanded="restoreOpen ? 'true' : 'false'"
            @click="toggleRestorePanel"
          >
            {{ $t('main.restore_toggle') }}
          </button>
        </div>

        <form v-if="restoreOpen" class="restore-panel" @submit.prevent="handleRestoreCode">
          <p class="restore-desc">{{ $t('main.restore_desc') }}</p>
          <div class="restore-row">
            <input
              v-model="restoreCode"
              type="text"
              autocomplete="one-time-code"
              autocapitalize="characters"
              spellcheck="false"
              maxlength="12"
              :placeholder="$t('main.restore_placeholder')"
              class="restore-input"
              @input="handleRestoreInput"
            />
            <button
              type="submit"
              class="restore-submit-btn"
              :disabled="restoring || restoreCode.replace(/[^A-Z0-9]/gi, '').length !== 6"
            >
              {{ restoring ? $t('main.restoring_btn') : $t('main.restore_btn') }}
            </button>
          </div>
          <p v-if="restoreError" class="error-text">
            <AppIcon class="error-icon" name="alert" :size="16" /> {{ restoreError }}
          </p>
        </form>
      </div>

      <div class="portal-cta-grid">
        <RouterLink to="/games" class="host-cta">
          <span class="host-cta-icon" aria-hidden="true">
            <AppIcon name="play" :size="20" />
          </span>
          <span class="solo-cta-text">
            <span class="solo-cta-title">{{ $t('main.host_cta') }}</span>
            <span class="solo-cta-desc">{{ $t('main.host_desc') }}</span>
          </span>
          <AppIcon class="host-cta-arrow" name="arrowRight" :size="17" aria-hidden="true" />
        </RouterLink>

        <RouterLink to="/play" class="solo-cta">
          <span class="solo-cta-icon" aria-hidden="true">
            <AppIcon name="quiz" :size="20" />
          </span>
          <span class="solo-cta-text">
            <span class="solo-cta-title">{{ $t('main.solo_cta') }}</span>
            <span class="solo-cta-desc">{{ $t('main.solo_desc') }}</span>
          </span>
          <AppIcon class="solo-cta-arrow" name="arrowRight" :size="17" aria-hidden="true" />
        </RouterLink>
      </div>
    </main>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { setLocale } from '../locale.js'

const { t, locale } = useI18n()
const router = useRouter()
const pin = ref('')
const loading = ref(false)
const error = ref('')
const restoreOpen = ref(false)
const restoreCode = ref('')
const restoring = ref(false)
const restoreError = ref('')

import * as appUtils from '../utils'
import { API_BASE_URL } from '../utils'
import { redeemParticipantRecovery } from '../services/participantRecovery'
import AppIcon from '../components/AppIcon.vue'
import AdminThemeToggle from '../components/AdminThemeToggle.vue'

const storeCurrentEvent = (event) => {
  try { sessionStorage.setItem('currentEvent', JSON.stringify(event)) } catch { }
  try {
    if (event?.id) localStorage.setItem('lastEvent', JSON.stringify({ id: event.id, name: event.name || '' }))
  } catch { }
}

const completeRecovery = (result) => {
  const event = result?.event
  const participant = result?.participant
  if (!event?.id || !participant?.id) {
    throw new Error(t('main.errors.restore_failed'))
  }
  storeCurrentEvent(event)
  if (typeof appUtils.applyRestoredIdentity === 'function') {
    appUtils.applyRestoredIdentity({
      eventId: event.id,
      userId: participant.id,
      joinSecret: participant.joinSecret || '',
      displayName: participant.displayName || '',
    })
  } else {
    if (typeof appUtils.setUserId === 'function') appUtils.setUserId(participant.id)
    if (participant.joinSecret && typeof appUtils.setParticipantSecret === 'function') {
      appUtils.setParticipantSecret(event.id, participant.joinSecret)
    }
    if (participant.displayName && typeof appUtils.setUserName === 'function') {
      appUtils.setUserName(participant.displayName)
    }
  }
  router.push({ path: '/event', query: { eventId: event.id, restored: '1' } })
}

const redeemTokenOnMount = async (token) => {
  loading.value = true
  error.value = ''
  try {
    const result = await redeemParticipantRecovery({ token })
    completeRecovery(result)
  } catch (err) {
    error.value = err?.status === 404 ? t('main.errors.restore_invalid') : t('main.errors.restore_failed')
  } finally {
    loading.value = false
  }
}

const toggleRestorePanel = () => {
  restoreOpen.value = !restoreOpen.value
  restoreError.value = ''
}

const handleRestoreInput = (e) => {
  restoreCode.value = e.target.value.toUpperCase().replace(/[^A-Z0-9-]/g, '')
  restoreError.value = ''
}

const handleRestoreCode = async () => {
  restoreError.value = ''
  const cleaned = restoreCode.value.replace(/[^A-Z0-9]/gi, '').toUpperCase()
  if (cleaned.length !== 6) {
    restoreError.value = t('main.errors.restore_invalid')
    return
  }
  restoring.value = true
  try {
    const result = await redeemParticipantRecovery({ code: cleaned })
    completeRecovery(result)
  } catch (err) {
    restoreError.value = err?.status === 404 ? t('main.errors.restore_invalid') : t('main.errors.restore_failed')
  } finally {
    restoring.value = false
  }
}

onMounted(() => {
  const params = new URLSearchParams(window.location.search)
  const restoreParam = params.get('restore')
  if (restoreParam) {
    params.delete('restore')
    const nextSearch = params.toString()
    const cleanUrl = `${window.location.pathname}${nextSearch ? `?${nextSearch}` : ''}${window.location.hash || ''}`
    try { window.history.replaceState({}, '', cleanUrl) } catch { }
    void redeemTokenOnMount(restoreParam)
    return
  }
  const pinParam = params.get('pin')
  if (pinParam) {
    pin.value = pinParam
    if (pin.value.length === 6) {
      handleConnect()
    }
  }
})

const handlePinInput = (e) => {
  pin.value = e.target.value.replace(/[^0-9]/g, '')
  error.value = ''
}

const changeLanguage = (event) => {
  setLocale(event?.target?.value || locale.value)
}

const registerQuickGameParticipant = async (eventId) => {
  if (typeof appUtils.getUserId !== 'function' || typeof appUtils.getParticipantSecret !== 'function') return
  const existingSecret = appUtils.getParticipantSecret(eventId)
  const displayName = typeof appUtils.getUserName === 'function' ? appUtils.getUserName() : ''
  const join = (id, secret) => fetch(`${API_BASE_URL}/events/${encodeURIComponent(eventId)}/participants/join`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ userId: id, displayName, joinSecret: secret })
  })
  try {
    let uid = appUtils.getUserId()
    let res = await join(uid, existingSecret)
    if (res.status === 409 && typeof appUtils.newUUID === 'function') {
      uid = appUtils.newUUID()
      res = await join(uid, '')
      if (res.ok && typeof appUtils.setUserId === 'function') {
        appUtils.setUserId(uid)
      }
    }
    if (res.ok) {
      const participant = await res.json()
      if (participant?.joinSecret && typeof appUtils.setParticipantSecret === 'function') {
        appUtils.setParticipantSecret(eventId, participant.joinSecret)
      }
    }
  } catch {
    // QuizPlayerScreen will retry participant registration if needed.
  }
}

const handleConnect = async () => {
  error.value = ''
  if (!pin.value || pin.value.length !== 6) {
    error.value = t('main.errors.invalid_pin')
    return
  }

  loading.value = true
  try {
    const response = await fetch(`${API_BASE_URL}/events/connect`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ pin: pin.value })
    })

    if (response.ok) {
      const event = await response.json()
      storeCurrentEvent(event)

      if (event?.kind === 'quick_game' && Array.isArray(event.modules)) {
        const gameMod = event.modules.find(m => m.isActive && (m.type === 'quiz' || m.type === 'wrong_pictures')) || event.modules[0]
        if (gameMod?.id) {
          await registerQuickGameParticipant(event.id)
          const routePrefix = gameMod.type === 'wrong_pictures' ? 'wrong-pictures' : 'quiz'
          router.push({ path: `/${routePrefix}/${event.id}/${gameMod.id}/player`, query: { quick: '1' } })
          return
        }
      }

      router.push('/event')
    } else {
      if (response.status === 404) {
        error.value = t('main.errors.not_found')
      } else if (response.status === 403) {
        error.value = t('main.errors.not_active')
      } else {
        error.value = t('main.errors.failed')
      }
    }
  } catch (err) {
    console.error('Connection error:', err)
    error.value = t('main.errors.network')
  } finally {
    loading.value = false
  }
}

const goToAdmin = () => {
  router.push('/admin/events')
}
</script>

<style scoped>
.main-screen {
  min-height: 100vh;
  min-height: 100dvh;
  background: var(--app-bg);
  color: var(--app-ink);
  display: flex;
  flex-direction: column;
  position: relative;
  isolation: isolate;
  overflow-x: clip;
}

.hero-sky {
  position: absolute;
  inset: 0;
  z-index: -1;
  background: var(--app-hero-bg);
  pointer-events: none;
}

.main-topbar {
  width: 100%;
  padding-top: env(safe-area-inset-top, 0px);
}

.main-topbar-inner {
  width: min(1040px, 100%);
  margin: 0 auto;
  padding: 16px clamp(16px, 4vw, 32px);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.topbar-brand {
  display: inline-flex;
  align-items: center;
  gap: 10px;
}

.brand-mark-img {
  width: 30px;
  height: 30px;
  border-radius: 8px;
  display: block;
}

.topbar-brand-name {
  font-size: 19px;
  font-weight: 800;
  letter-spacing: -0.04em;
  color: var(--app-ink);
}

.topbar-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.admin-link {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  height: 36px;
  padding: 0 12px;
  background: var(--app-card);
  border: 1px solid var(--app-border-strong);
  border-radius: 10px;
  color: var(--app-ink);
  font-size: 13px;
  font-weight: 700;
  white-space: nowrap;
  cursor: pointer;
  transition: background-color 0.16s var(--app-ease), border-color 0.16s var(--app-ease);
}

.admin-link-short {
  display: none;
}

.admin-link:hover {
  background: var(--app-surface);
  border-color: var(--app-accent-border);
}

.admin-link:focus-visible {
  outline: 2px solid var(--app-accent);
  outline-offset: 2px;
}

.topbar-actions :deep(.admin-theme-control) {
  height: 36px;
  padding: 3px;
  border-radius: 10px;
  border-color: var(--app-border-strong);
}

.topbar-actions :deep(.admin-theme-option) {
  height: 28px;
  min-height: 0;
  padding: 0 10px;
  border-radius: 7px;
  font-size: 13px;
}

.language-switcher {
  position: relative;
  display: inline-flex;
  align-items: center;
}

.language-switcher select {
  appearance: none;
  -webkit-appearance: none;
  height: 36px;
  padding: 0 30px 0 12px;
  border-radius: 10px;
  border: 1px solid var(--app-border-strong);
  background: var(--app-card);
  color: var(--app-ink);
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  outline: none;
  transition: border-color 0.16s var(--app-ease), background-color 0.16s var(--app-ease);
}

.language-chevron {
  position: absolute;
  right: 10px;
  color: var(--app-muted);
  pointer-events: none;
}

.language-switcher select:hover,
.language-switcher select:focus-visible {
  border-color: var(--app-accent);
}

.content {
  position: relative;
  z-index: 1;
  width: min(636px, 100%);
  margin: clamp(20px, 6vh, 64px) auto auto;
  padding: clamp(16px, 3vh, 32px) clamp(16px, 4vw, 24px) clamp(32px, 6vh, 56px);
  display: flex;
  flex-direction: column;
  align-items: center;
}

.brand {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  margin-bottom: 24px;
}

.title {
  font-size: clamp(26px, 4.4vw, 40px);
  font-weight: 800;
  color: var(--app-ink);
  line-height: 1.1;
  letter-spacing: -0.035em;
  text-wrap: balance;
}

.card {
  background: var(--app-card);
  padding: 24px 24px 22px;
  border-radius: var(--app-radius-md);
  width: 100%;
  border: 1px solid var(--app-border-strong);
  box-shadow: var(--app-shadow-lift);
  display: flex;
  flex-direction: column;
  margin-bottom: 16px;
}

.card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 4px;
}

.card-title {
  font-size: 18px;
  font-weight: 800;
  letter-spacing: -0.025em;
  color: var(--app-ink);
}

.input-hint {
  font-size: 12px;
  font-weight: 700;
  color: var(--app-accent-deep);
  background: var(--app-accent-soft);
  border: 1px solid var(--app-accent-border);
  padding: 2px 10px;
  border-radius: 999px;
}

.input-hint--ready {
  color: var(--app-mint-ink);
  background: var(--app-mint-bg);
  border-color: color-mix(in srgb, var(--app-mint-ink) 35%, transparent);
}

.card-text {
  font-size: 13.5px;
  color: var(--app-muted);
  margin-bottom: 16px;
  line-height: 1.5;
}

.pin-row {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
}

.input-wrapper {
  position: relative;
  flex: 1;
  min-width: 0;
}

.input {
  width: 100%;
  height: 52px;
  background: var(--app-surface);
  border-radius: 10px;
  padding: 0 16px;
  font-size: 24px;
  font-weight: 800;
  text-align: center;
  letter-spacing: 0.28em;
  text-indent: 0.28em;
  color: var(--app-ink);
  border: 1.5px solid var(--app-border-strong);
  outline: none;
  transition: border-color 0.16s var(--app-ease), background-color 0.16s var(--app-ease), box-shadow 0.16s var(--app-ease);
  caret-color: var(--app-accent);
}

.input:focus {
  background: var(--app-input-focus);
  border-color: var(--app-accent);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--app-accent) 18%, transparent);
}

.input::placeholder {
  color: var(--app-placeholder);
  letter-spacing: 0.28em;
}

.connect-button {
  background: var(--app-accent);
  height: 52px;
  padding: 0 26px;
  border-radius: 10px;
  color: #ffffff;
  font-size: 15px;
  font-weight: 700;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  white-space: nowrap;
  border: none;
  cursor: pointer;
  transition: background-color 0.16s var(--app-ease), transform 0.16s var(--app-ease), opacity 0.16s, box-shadow 0.16s var(--app-ease);
  box-shadow: var(--app-shadow-soft);
}

.connect-button.is-ready {
  box-shadow: var(--app-shadow-btn);
}

.connect-button:hover:not(:disabled) {
  background: var(--app-accent-hover);
  transform: translateY(-1px);
}

.connect-button:active:not(:disabled) {
  transform: translateY(0);
}

.connect-button:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.btn-label {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.error-text {
  color: var(--app-rose-ink);
  font-size: 13px;
  margin-top: 12px;
  font-weight: 600;
  display: flex;
  align-items: center;
  gap: 6px;
}

.portal-cta-grid {
  width: 100%;
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.host-cta,
.solo-cta {
  width: 100%;
  min-height: 68px;
  padding: 15px 16px;
  border-radius: var(--app-radius-md);
  background: var(--app-card);
  border: 1px solid var(--app-border);
  box-shadow: var(--app-shadow-soft);
  color: var(--app-ink);
  text-decoration: none;
  display: flex;
  align-items: center;
  gap: 13px;
  cursor: pointer;
  transition: transform 0.16s var(--app-ease), border-color 0.16s var(--app-ease), box-shadow 0.16s var(--app-ease), background-color 0.16s var(--app-ease);
}

.host-cta:hover,
.solo-cta:hover {
  border-color: var(--app-accent-border);
  transform: translateY(-2px);
  box-shadow: var(--app-shadow-lift);
}

.host-cta:focus-visible,
.solo-cta:focus-visible {
  outline: 2px solid var(--app-accent);
  outline-offset: 2px;
}

.host-cta-icon,
.solo-cta-icon {
  width: 42px;
  height: 42px;
  border-radius: var(--app-radius-sm);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.host-cta-icon {
  background: var(--app-accent-soft);
  color: var(--app-accent-deep);
}

.solo-cta-icon {
  background: var(--app-violet-bg);
  color: var(--app-violet-ink);
}

.solo-cta-text {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  min-width: 0;
  flex: 1;
}

.solo-cta-title {
  font-size: 14.5px;
  font-weight: 800;
  letter-spacing: -0.02em;
  color: var(--app-ink);
  line-height: 1.3;
}

.solo-cta-desc {
  font-size: 12.5px;
  color: var(--app-muted);
  line-height: 1.4;
  margin-top: 2px;
}

.host-cta-arrow,
.solo-cta-arrow {
  color: var(--app-muted);
  flex-shrink: 0;
}

.loading-spinner {
  width: 20px;
  height: 20px;
  border: 2.5px solid rgba(255, 255, 255, 0.3);
  border-top-color: #ffffff;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

@media (max-width: 640px) {
  .main-topbar-inner {
    padding: 12px 16px;
    flex-wrap: nowrap;
    gap: 8px;
  }

  .topbar-brand-name {
    font-size: 17px;
  }

  .topbar-actions {
    gap: 6px;
    flex-shrink: 0;
  }

  .admin-link {
    padding: 0 10px;
    font-size: 12.5px;
  }

  .admin-link-full {
    display: none;
  }

  .admin-link-short {
    display: inline;
  }

  .topbar-actions :deep(.admin-theme-option) {
    min-height: 0;
    height: 28px;
    padding: 0 8px;
  }

  .topbar-actions :deep(.admin-theme-option span) {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip: rect(0 0 0 0);
    white-space: nowrap;
  }

  .language-switcher select {
    padding: 0 24px 0 10px;
    font-size: 12.5px;
  }

  .language-chevron {
    right: 8px;
  }

  .content {
    margin-top: 12px;
  }

  .card {
    padding: 18px 16px;
  }

  .pin-row {
    flex-direction: column;
    align-items: stretch;
  }

  .connect-button {
    width: 100%;
    height: 52px;
  }

  .portal-cta-grid {
    grid-template-columns: 1fr;
  }
}

.restore-divider {
  margin-top: 14px;
  padding-top: 12px;
  border-top: 1px solid var(--app-border);
  display: flex;
  justify-content: center;
}

.restore-toggle-btn {
  border: 0;
  background: transparent;
  color: var(--app-accent);
  font-size: 13.5px;
  font-weight: 700;
  cursor: pointer;
  padding: 4px 8px;
  border-radius: 8px;
}

.restore-toggle-btn:hover {
  background: var(--app-accent-soft);
}

.restore-panel {
  margin-top: 10px;
  padding: 14px;
  border-radius: var(--app-radius-sm, 12px);
  background: var(--app-surface);
  border: 1px solid var(--app-border);
}

.restore-desc {
  margin: 0 0 10px;
  font-size: 13px;
  color: var(--app-muted);
  line-height: 1.45;
}

.restore-row {
  display: flex;
  gap: 8px;
  align-items: stretch;
}

.restore-input {
  flex: 1;
  min-width: 0;
  height: 44px;
  padding: 0 14px;
  border-radius: 10px;
  border: 1px solid var(--app-border-strong);
  background: var(--app-card);
  color: var(--app-ink);
  font-size: 16px;
  font-weight: 700;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  text-align: center;
}

.restore-submit-btn {
  height: 44px;
  padding: 0 16px;
  border: 0;
  border-radius: 10px;
  background: var(--app-accent);
  color: #ffffff;
  font-size: 14px;
  font-weight: 700;
  cursor: pointer;
  white-space: nowrap;
}

.restore-submit-btn:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

@media (max-width: 640px) {
  .restore-row {
    flex-direction: column;
  }
}
</style>
