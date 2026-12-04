<template>
  <div class="main-screen">
    <div class="bg-glow"></div>

    <div class="language-switcher">
      <select v-model="$i18n.locale" :aria-label="$t('library.language_label')" @change="changeLanguage">
        <option value="en">English</option>
        <option value="ru">Русский</option>
        <option value="ro">Română</option>
      </select>
    </div>

    <div class="content">
      <div class="brand">
        <div class="brand-icon"><img src="/brand-mark.svg" alt="" width="48" height="48" /></div>
        <h1 class="title">{{ $t('main.title') }}</h1>
        <p class="subtitle">{{ $t('main.subtitle') }}</p>
      </div>

      <div class="card">
        <h2 class="card-title">{{ $t('main.connect_title') }}</h2>
        <p class="card-text">{{ $t('main.connect_desc') }}</p>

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
          />
          <div class="input-hint">{{ pin.length }}/6</div>
        </div>

        <p v-if="error" class="error-text">
          <AppIcon class="error-icon" name="alert" :size="18" /> {{ error }}
        </p>

        <button
          class="connect-button"
          @click="handleConnect"
          :disabled="loading"
          :class="{ 'is-loading': loading }"
        >
          <span v-if="loading" class="loading-spinner"></span>
          <span v-else class="btn-label">{{ $t('main.connect_btn') }} <AppIcon name="arrowRight" :size="18" /></span>
        </button>
      </div>

      <RouterLink to="/games" class="host-cta">
        <span class="host-cta-icon" aria-hidden="true">
          <AppIcon name="play" :size="22" />
        </span>
        <span class="solo-cta-text">
          <span class="solo-cta-title">{{ $t('main.host_cta') }}</span>
          <span class="solo-cta-desc">{{ $t('main.host_desc') }}</span>
        </span>
        <AppIcon class="host-cta-arrow" name="arrowRight" :size="18" aria-hidden="true" />
      </RouterLink>

      <RouterLink to="/play" class="solo-cta">
        <span class="solo-cta-icon" aria-hidden="true">
          <AppIcon name="quiz" :size="22" />
        </span>
        <span class="solo-cta-text">
          <span class="solo-cta-title">{{ $t('main.solo_cta') }}</span>
          <span class="solo-cta-desc">{{ $t('main.solo_desc') }}</span>
        </span>
        <AppIcon class="solo-cta-arrow" name="arrowRight" :size="18" aria-hidden="true" />
      </RouterLink>

      <button class="admin-link" @click="goToAdmin">
        {{ $t('main.admin_link') }}
      </button>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'

const { t, locale } = useI18n()
const router = useRouter()
const pin = ref('')
const loading = ref(false)
const error = ref('')

import * as appUtils from '../utils'
import { API_BASE_URL } from '../utils'
import AppIcon from '../components/AppIcon.vue'

onMounted(() => {
  const params = new URLSearchParams(window.location.search)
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

const changeLanguage = () => {
  try { localStorage.setItem('userLanguage', locale.value) } catch {  }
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
    if (res.status === 409 && !existingSecret && typeof appUtils.newUUID === 'function') {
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
      try { sessionStorage.setItem('currentEvent', JSON.stringify(event)) } catch {  }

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
@import url('https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700;800;900&display=swap');

* { font-family: 'Inter', sans-serif; box-sizing: border-box; }

.main-screen {
  min-height: 100vh;
  background: #0d0d0f;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  position: relative;
  overflow: hidden;
}

.bg-glow {
  position: absolute;
  top: -200px;
  left: 50%;
  transform: translateX(-50%);
  width: 600px;
  height: 600px;
  background: radial-gradient(ellipse at center, rgba(99, 102, 241, 0.12) 0%, transparent 70%);
  pointer-events: none;
  z-index: 0;
}

.language-switcher {
  position: absolute;
  top: 20px;
  right: 20px;
  z-index: 10;
}

.language-switcher select {
  background-color: #1a1a1f;
  color: #e4e4e7;
  border: 1px solid #3f3f4e;
  padding: 7px 12px;
  border-radius: 8px;
  font-size: 13px;
  cursor: pointer;
  outline: none;
  transition: border-color 0.2s;
}

.language-switcher select:hover {
  border-color: #444;
  color: #fff;
}

.content {
  position: relative;
  z-index: 1;
  width: 92%;
  max-width: 400px;
  display: flex;
  flex-direction: column;
  align-items: center;
}

.brand {
  display: flex;
  flex-direction: column;
  align-items: center;
  margin-bottom: 36px;
}

.brand-icon {
  margin-bottom: 14px;
  filter: drop-shadow(0 0 16px rgba(20, 127, 245, 0.42));
  animation: pulse-glow 2.5s ease-in-out infinite;
}

@keyframes pulse-glow {
  0%, 100% { filter: drop-shadow(0 0 12px rgba(20, 127, 245, 0.35)); }
  50%       { filter: drop-shadow(0 0 22px rgba(20, 127, 245, 0.6)); }
}

.title {
  font-size: 34px;
  font-weight: 900;
  color: #fff;
  margin-bottom: 6px;
  letter-spacing: -1px;
  text-align: center;
}

.subtitle {
  font-size: 12px;
  color: #a1a1aa;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 2px;
  text-align: center;
}

.card {
  background: #161619;
  padding: 32px 28px;
  border-radius: 24px;
  width: 100%;
  border: 1px solid #2a2a35;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.5);
  display: flex;
  flex-direction: column;
  align-items: center;
  margin-bottom: 20px;
}

.card-title {
  font-size: 20px;
  font-weight: 800;
  color: #fff;
  margin-bottom: 6px;
  text-align: center;
}

.card-text {
  font-size: 14px;
  color: #b4b8c2;
  text-align: center;
  margin-bottom: 28px;
  line-height: 1.6;
}

.input-wrapper {
  position: relative;
  width: 100%;
  margin-bottom: 20px;
}

.input {
  width: 100%;
  background: #0d0d0f;
  border-radius: 14px;
  padding: 18px 16px;
  font-size: 28px;
  font-weight: 800;
  text-align: center;
  letter-spacing: 10px;
  color: #fff;
  border: 2px solid #2a2a35;
  outline: none;
  transition: border-color 0.2s, box-shadow 0.2s;
  caret-color: #147ff5;
}

.input:focus {
  border-color: #147ff5;
  box-shadow: 0 0 0 3px rgba(99, 102, 241, 0.15);
}

.input::placeholder {
  color: #8b8b96;
  letter-spacing: 4px;
  font-size: 20px;
}

.input-hint {
  position: absolute;
  bottom: -20px;
  right: 0;
  font-size: 11px;
  color: #9ca3af;
  font-weight: 600;
}

.error-text {
  color: #f87171;
  font-size: 13px;
  margin-top: 4px;
  margin-bottom: 16px;
  text-align: center;
  font-weight: 500;
  display: flex;
  align-items: center;
  gap: 5px;
}

.error-icon {
  font-style: normal;
}

.connect-button {
  background: linear-gradient(135deg, #2d8cff 0%, #0a6cf5 100%);
  padding: 17px;
  border-radius: 14px;
  width: 100%;
  color: white;
  font-size: 16px;
  font-weight: 700;
  display: flex;
  align-items: center;
  justify-content: center;
  border: none;
  cursor: pointer;
  transition: transform 0.15s, box-shadow 0.2s, opacity 0.2s;
  box-shadow: 0 4px 20px rgba(99, 102, 241, 0.35);
  margin-top: 8px;
}

.connect-button:hover:not(:disabled) {
  transform: translateY(-1px);
  box-shadow: 0 6px 28px rgba(99, 102, 241, 0.5);
}

.connect-button:active:not(:disabled) {
  transform: translateY(0);
}

.connect-button:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.btn-label {
  letter-spacing: 0.3px;
}

.admin-link {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 44px;
  padding: 12px 20px;
  background: none;
  border: none;
  border-radius: 8px;
  color: #b4b8c2;
  font-size: 14px;
  font-weight: 500;
  text-decoration: underline;
  text-underline-offset: 4px;
  cursor: pointer;
  transition: color 0.2s;
}

.admin-link:hover {
  color: #ffffff;
}

.admin-link:focus-visible {
  outline: 2px solid #75b7ff;
  outline-offset: 2px;
}

.host-cta {
  width: 100%;
  min-height: 56px;
  padding: 14px 18px;
  margin-bottom: 10px;
  border-radius: 18px;
  background: linear-gradient(135deg, rgba(20, 127, 245, 0.16) 0%, rgba(16, 185, 129, 0.1) 100%);
  border: 1px solid rgba(56, 152, 255, 0.45);
  color: #ffffff;
  text-decoration: none;
  display: flex;
  align-items: center;
  gap: 14px;
  cursor: pointer;
  transition: transform 0.15s, border-color 0.2s, background-color 0.2s, box-shadow 0.2s;
}

.host-cta:hover {
  border-color: #60a5fa;
  transform: translateY(-1px);
  box-shadow: 0 10px 28px rgba(20, 127, 245, 0.24);
}

.host-cta:focus-visible {
  outline: 2px solid #75b7ff;
  outline-offset: 2px;
}

.host-cta-icon {
  width: 42px;
  height: 42px;
  border-radius: 12px;
  background: rgba(20, 127, 245, 0.25);
  border: 1px solid rgba(96, 165, 250, 0.5);
  color: #bfdbfe;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.host-cta-arrow {
  color: #bfdbfe;
  flex-shrink: 0;
}

.solo-cta {
  width: 100%;
  min-height: 56px;
  padding: 14px 18px;
  margin-bottom: 14px;
  border-radius: 18px;
  background: #16161d;
  border: 1px solid #35354a;
  color: #ffffff;
  text-decoration: none;
  display: flex;
  align-items: center;
  gap: 14px;
  cursor: pointer;
  transition: transform 0.15s, border-color 0.2s, background-color 0.2s, box-shadow 0.2s;
}

.solo-cta:hover {
  background: #1d1d28;
  border-color: #6366f1;
  transform: translateY(-1px);
  box-shadow: 0 10px 28px rgba(99, 102, 241, 0.22);
}

.solo-cta:focus-visible {
  outline: 2px solid #75b7ff;
  outline-offset: 2px;
}

.solo-cta-icon {
  width: 42px;
  height: 42px;
  border-radius: 12px;
  background: rgba(99, 102, 241, 0.22);
  border: 1px solid rgba(129, 140, 248, 0.45);
  color: #c7d2fe;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.solo-cta-text {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  min-width: 0;
  flex: 1;
}

.solo-cta-title {
  font-size: 15px;
  font-weight: 700;
  color: #ffffff;
  line-height: 1.3;
}

.solo-cta-desc {
  font-size: 12.5px;
  color: #c4c7d4;
  line-height: 1.35;
  margin-top: 2px;
}

.solo-cta-arrow {
  color: #c7d2fe;
  flex-shrink: 0;
}

.loading-spinner {
  width: 22px;
  height: 22px;
  border: 2.5px solid rgba(255, 255, 255, 0.25);
  border-top-color: white;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}
</style>
