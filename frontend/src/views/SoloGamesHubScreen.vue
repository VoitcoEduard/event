<template>
  <div class="solo-hub-screen">
    <header class="hub-header">
      <div class="hub-header-inner">
        <RouterLink to="/" class="hub-home-link">
          <AppIcon name="arrowLeft" :size="16" aria-hidden="true" />
          <span>{{ $t('solo.hub.home_link') }}</span>
        </RouterLink>

        <div class="hub-controls">
          <button
            type="button"
            class="nickname-pill"
            data-testid="solo-nickname-pill"
            :aria-label="player ? player.displayName : $t('solo.hub.set_nickname')"
            @click="nicknameModalOpen = true"
          >
            <AppIcon name="user" :size="15" aria-hidden="true" />
            <span class="nickname-label-full">{{ player ? player.displayName : $t('solo.hub.set_nickname') }}</span>
            <span class="nickname-label-short" aria-hidden="true">{{ player ? player.displayName : $t('solo.hub.nickname_short') }}</span>
          </button>

          <AdminThemeToggle variant="inline" />

          <div class="hub-lang-wrap">
            <select
              :value="$i18n.locale"
              class="hub-lang-select"
              :aria-label="$t('library.language_label')"
              @change="changeLanguage"
            >
              <option value="en">English</option>
              <option value="ru">Русский</option>
              <option value="ro">Română</option>
            </select>
            <AppIcon name="chevronDown" :size="14" class="hub-lang-chevron" aria-hidden="true" />
          </div>
        </div>
      </div>
    </header>

    <main class="hub-main">
      <section class="hub-hero">
        <div class="hub-hero-copy">
          <span class="hub-eyebrow">
            <AppIcon name="sun" :size="14" aria-hidden="true" />
            <span>{{ $t('solo.hub.eyebrow') }}</span>
          </span>
          <h1 class="hub-title">{{ $t('solo.hub.title') }}</h1>
          <p class="hub-subtitle">{{ $t('solo.hub.subtitle') }}</p>
        </div>

        <svg
          class="hub-hero-decor"
          viewBox="0 0 180 120"
          aria-hidden="true"
          focusable="false"
        >
          <circle cx="132" cy="48" r="34" fill="#F2BE68" opacity="0.34" />
          <circle cx="132" cy="48" r="22" fill="#E89D48" opacity="0.36" />
          <path
            d="M42 106 Q86 68 156 54"
            fill="none"
            stroke="#5E8C68"
            stroke-width="2.2"
            stroke-linecap="round"
            opacity="0.7"
          />
          <ellipse cx="78" cy="82" rx="12" ry="5.5" transform="rotate(-28 78 82)" fill="#6E9C77" opacity="0.75" />
          <ellipse cx="104" cy="79" rx="11" ry="5" transform="rotate(20 104 79)" fill="#84AE8C" opacity="0.75" />
          <ellipse cx="122" cy="61" rx="10" ry="4.5" transform="rotate(-32 122 61)" fill="#6E9C77" opacity="0.75" />
          <path d="M48 34l2 5 5 2-5 2-2 5-2-5-5-2 5-2z" fill="#D16840" opacity="0.6" />
        </svg>
      </section>

      <section class="builtin-section" :aria-label="$t('solo.hub.builtin_section')">
        <h2 class="section-heading">{{ $t('solo.hub.builtin_section') }}</h2>
        <div class="builtin-grid">
          <article
            v-for="card in builtinCards"
            :key="card.slug"
            class="builtin-game-card"
            :data-testid="card.cardTestId"
          >
            <div class="game-card-art">
              <SoloGameIllustration :variant="resolveSoloGameIllustration(card)" />
            </div>

            <div class="game-card-body">
              <div class="game-card-top">
                <span class="game-question-count">
                  <AppIcon :name="card.icon" :size="14" aria-hidden="true" />
                  <span>{{ card.countText }}</span>
                </span>

                <button
                  v-if="card.leaderboardEnabled !== false"
                  type="button"
                  class="leaderboard-btn"
                  :aria-label="$t('solo.hub.leaderboard_btn')"
                  :data-testid="`builtin-${card.slug}-leaderboard`"
                  @click.stop="openLeaderboard(card)"
                >
                  <AppIcon name="trophy" :size="14" aria-hidden="true" />
                  <span class="leaderboard-btn-label">{{ $t('solo.hub.leaderboard_btn') }}</span>
                </button>
              </div>

              <div class="game-title-row">
                <h3 class="game-title">
                  <RouterLink
                    :to="card.route"
                    class="game-card-link"
                    :data-testid="card.playTestId"
                  >
                    {{ card.displayTitle }}
                  </RouterLink>
                </h3>
                <AppIcon name="arrowRight" :size="15" class="game-card-arrow" aria-hidden="true" />
              </div>
              <p class="game-desc">{{ card.displayDesc }}</p>
            </div>
          </article>
        </div>
      </section>

      <section class="catalog-section" :aria-label="$t('solo.hub.catalog_section')">
        <h2 class="section-heading">{{ $t('solo.hub.catalog_section') }}</h2>

        <div class="hub-toolbar">
          <div class="filter-chips" role="group" :aria-label="$t('solo.hub.filter_label')">
            <button
              v-for="chip in filterOptions"
              :key="chip.id"
              type="button"
              class="filter-chip"
              :class="{ active: activeFilter === chip.id }"
              :aria-pressed="activeFilter === chip.id ? 'true' : 'false'"
              @click="activeFilter = chip.id"
            >
              {{ $t(chip.labelKey) }}
            </button>
          </div>

          <div class="search-box">
            <AppIcon name="search" :size="16" class="search-icon" aria-hidden="true" />
            <input
              v-model="searchQuery"
              type="search"
              class="search-input"
              :placeholder="$t('solo.hub.search_placeholder')"
              :aria-label="$t('solo.hub.search_placeholder')"
            />
          </div>
        </div>

        <div v-if="loading" class="hub-state-card">
          <p>{{ $t('common.loading') }}</p>
        </div>

        <div v-else-if="loadError" class="hub-state-card">
          <p class="state-error" role="alert">{{ loadError }}</p>
          <button type="button" class="retry-btn" @click="loadGames">
            {{ $t('solo.hub.retry') }}
          </button>
        </div>

        <div v-else-if="filteredGames.length === 0" class="hub-state-card">
          <AppIcon name="quiz" :size="36" class="empty-icon" aria-hidden="true" />
          <p>{{ catalogGames.length === 0 ? $t('solo.hub.empty') : $t('solo.hub.no_matches') }}</p>
        </div>

        <div v-else class="games-grid">
          <article
            v-for="game in filteredGames"
            :key="game.id"
            class="game-card"
          >
            <div class="game-card-art">
              <SoloGameIllustration
                :variant="resolveSoloGameIllustration(game)"
                :seed="game.slug || game.id"
              />
            </div>

            <div class="game-card-body">
              <div class="game-card-top">
                <div class="game-card-meta">
                  <span class="game-type-badge" :class="`type-${game.gameType}`">
                    {{ gameTypeLabel(game.gameType) }}
                  </span>
                  <span class="game-question-count">
                    {{ $t('solo.hub.questions_count', { count: game.questionCount || 0 }, game.questionCount || 0) }}
                  </span>
                </div>

                <button
                  v-if="game.leaderboardEnabled !== false"
                  type="button"
                  class="leaderboard-btn"
                  @click.stop="openLeaderboard(game)"
                >
                  <AppIcon name="trophy" :size="14" aria-hidden="true" />
                  <span>{{ $t('solo.hub.leaderboard_btn') }}</span>
                </button>
              </div>

              <h3 class="game-title">
                <RouterLink :to="`/play/${game.slug}`" class="game-card-link">
                  {{ soloGameDisplay(game, $t).title }}
                </RouterLink>
              </h3>
              <p class="game-desc">{{ soloGameDisplay(game, $t).description || $t('solo.hub.no_description') }}</p>
            </div>
          </article>
        </div>
      </section>
    </main>

    <SoloNicknameModal
      :open="nicknameModalOpen"
      :initial-name="player?.displayName || ''"
      theme="warm"
      @close="nicknameModalOpen = false"
      @saved="handlePlayerSaved"
    />

    <Teleport to="body">
      <div
        v-if="leaderboardGame"
        class="lb-modal-backdrop"
        role="presentation"
        @click.self="closeLeaderboard"
      >
        <div
          class="lb-modal-card"
          role="dialog"
          aria-modal="true"
          :aria-label="`${soloGameDisplay(leaderboardGame, $t).title} ${$t('solo.hub.leaderboard_btn')}`"
        >
          <div class="lb-modal-header">
            <div>
              <p class="lb-modal-eyebrow">{{ $t('solo.hub.leaderboard_btn') }}</p>
              <h2 class="lb-modal-title">{{ soloGameDisplay(leaderboardGame, $t).title }}</h2>
            </div>
            <button
              type="button"
              class="lb-modal-close"
              :aria-label="$t('common.close')"
              @click="closeLeaderboard"
            >
              <AppIcon name="close" :size="18" aria-hidden="true" />
            </button>
          </div>

          <SoloLeaderboardPanel
            theme="warm"
            :entries="lbEntries"
            :caller-entry="lbCallerEntry"
            :caller-player-id="player?.id || ''"
            :total="lbTotal"
            :loading="lbLoading"
            :has-more="lbEntries.length < lbTotal"
            :boards="lbBoards"
            :active-board="lbActiveBoard"
            @change-board="handleBoardChange"
            @load-more="loadMoreLeaderboard"
          />
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { setLocale } from '../locale.js'
import AppIcon from '../components/AppIcon.vue'
import AdminThemeToggle from '../components/AdminThemeToggle.vue'
import SoloGameIllustration from '../components/SoloGameIllustration.vue'
import SoloNicknameModal from '../components/SoloNicknameModal.vue'
import SoloLeaderboardPanel from '../components/SoloLeaderboardPanel.vue'
import {
  getSoloLeaderboard,
  getSoloPlayer,
  getStoredSoloPlayer,
  listSoloGames
} from '../services/soloGames'
import { resolveSoloGameIllustration } from '../utils/soloIllustration'
import { soloGameDisplay } from '../utils/builtinSoloGames'
import { safeLocalSet } from '../utils/storage'

const { t, locale } = useI18n()

const games = ref([])
const loading = ref(true)
const loadError = ref('')
const activeFilter = ref('all')
const searchQuery = ref('')

const player = ref(getStoredSoloPlayer())
const nicknameModalOpen = ref(false)

const BUILTIN_CONFIGS = [
  {
    slug: 'bible-books-order',
    cardTestId: 'builtin-bible-order-card',
    playTestId: 'builtin-bible-order-play',
    icon: 'book',
    titleKey: 'solo.bible_order.title',
    descKey: 'solo.bible_order.short_desc',
    countKey: 'solo.bible_order.books_count',
    defaultCount: 66,
    boards: ['all', 'ot', 'nt']
  },
  {
    slug: 'odd-one-out',
    cardTestId: 'builtin-odd-one-out-card',
    playTestId: 'builtin-odd-one-out-play',
    icon: 'search',
    titleKey: 'solo.odd_one_out.title',
    descKey: 'solo.odd_one_out.short_desc',
    countKey: 'solo.odd_one_out.puzzles_count',
    defaultCount: 150,
    boards: ['standard']
  },
  {
    slug: 'true-name',
    cardTestId: 'builtin-true-name-card',
    playTestId: 'builtin-true-name-play',
    icon: 'listCheck',
    titleKey: 'solo.true_name.title',
    descKey: 'solo.true_name.short_desc',
    countKey: 'solo.true_name.names_count',
    defaultCount: 60,
    boards: ['standard']
  },
  {
    slug: 'continue-verse',
    cardTestId: 'builtin-continue-verse-card',
    playTestId: 'builtin-continue-verse-play',
    icon: 'edit',
    titleKey: 'solo.continue_verse.title',
    descKey: 'solo.continue_verse.short_desc',
    countKey: 'solo.continue_verse.verses_count',
    defaultCount: 60,
    boards: ['standard']
  },
  {
    slug: 'scripture-slip',
    cardTestId: 'builtin-scripture-slip-card',
    playTestId: 'builtin-scripture-slip-play',
    icon: 'book',
    titleKey: 'solo.scripture_slip.title',
    descKey: 'solo.scripture_slip.short_desc',
    countKey: 'solo.scripture_slip.puzzles_count',
    defaultCount: 2000,
    preferDefaultCount: true,
    boards: ['endless', 'classic']
  }
]

const BUILTIN_BY_SLUG = Object.fromEntries(BUILTIN_CONFIGS.map((cfg) => [cfg.slug, cfg]))

const leaderboardGame = ref(null)
const lbEntries = ref([])
const lbCallerEntry = ref(null)
const lbTotal = ref(0)
const lbLoading = ref(false)
const lbActiveBoard = ref('standard')
const lbBoards = ref(['standard'])
const lbLimit = 25

const filterOptions = [
  { id: 'all', labelKey: 'solo.hub.filter_all' },
  { id: 'quiz', labelKey: 'solo.types.quiz' },
  { id: 'wrong_pictures', labelKey: 'solo.types.wrong_pictures' }
]

const builtinCards = computed(() => {
  const apiBuiltins = games.value.filter((g) => g.kind === 'builtin')
  const bySlug = Object.fromEntries(apiBuiltins.map((g) => [g.slug, g]))
  const hasApiBuiltins = apiBuiltins.length > 0

  return BUILTIN_CONFIGS
    .filter((cfg) => !hasApiBuiltins || Boolean(bySlug[cfg.slug]))
    .map((cfg) => {
      const apiRow = bySlug[cfg.slug]
      const count = cfg.preferDefaultCount ? cfg.defaultCount : (apiRow?.questionCount || cfg.defaultCount)
      return {
        ...(apiRow || {}),
        slug: cfg.slug,
        route: `/play/${cfg.slug}`,
        cardTestId: cfg.cardTestId,
        playTestId: cfg.playTestId,
        icon: cfg.icon,
        title: t(cfg.titleKey),
        displayTitle: t(cfg.titleKey),
        displayDesc: t(cfg.descKey),
        countText: t(cfg.countKey, { count }),
        leaderboardEnabled: apiRow ? apiRow.leaderboardEnabled !== false : true,
        boards: (Array.isArray(apiRow?.config?.boards) && apiRow.config.boards.length > 0)
          ? apiRow.config.boards
          : cfg.boards
      }
    })
})

const catalogGames = computed(() => {
  return games.value.filter((game) => game.kind !== 'builtin')
})

const filteredGames = computed(() => {
  const query = searchQuery.value.trim().toLowerCase()
  return catalogGames.value.filter((game) => {
    if (activeFilter.value !== 'all' && game.gameType !== activeFilter.value) {
      return false
    }
    if (!query) return true
    const title = String(game.title || '').toLowerCase()
    const desc = String(game.description || '').toLowerCase()
    return title.includes(query) || desc.includes(query)
  })
})

function gameTypeLabel(type) {
  if (type === 'wrong_pictures') return t('solo.types.wrong_pictures')
  return t('solo.types.quiz')
}

function changeLanguage(event) {
  setLocale(event?.target?.value || locale.value)
}

async function loadGames() {
  loading.value = true
  loadError.value = ''
  try {
    const data = await listSoloGames()
    games.value = Array.isArray(data) ? data : []
  } catch (err) {
    loadError.value = err?.message || t('solo.hub.load_failed')
  } finally {
    loading.value = false
  }
}

async function refreshPlayer() {
  if (!getStoredSoloPlayer()) {
    player.value = null
    return
  }
  try {
    const me = await getSoloPlayer()
    player.value = me ? getStoredSoloPlayer() : null
  } catch {
    player.value = getStoredSoloPlayer()
  }
}

function handlePlayerSaved(saved) {
  player.value = getStoredSoloPlayer() || saved
}

async function openLeaderboard(game) {
  const boards = game?.boards || BUILTIN_BY_SLUG[game?.slug]?.boards || ['standard']
  leaderboardGame.value = game
  lbBoards.value = boards
  lbActiveBoard.value = boards[0] || 'standard'
  lbEntries.value = []
  lbCallerEntry.value = null
  lbTotal.value = 0
  await fetchLeaderboardPage(0, false)
}

function handleBoardChange(board) {
  if (board === lbActiveBoard.value) return
  lbActiveBoard.value = board
  lbEntries.value = []
  lbCallerEntry.value = null
  lbTotal.value = 0
  fetchLeaderboardPage(0, false)
}

function closeLeaderboard() {
  leaderboardGame.value = null
}

async function fetchLeaderboardPage(offset, append) {
  if (!leaderboardGame.value) return
  lbLoading.value = true
  try {
    const data = await getSoloLeaderboard(leaderboardGame.value.slug, {
      board: lbActiveBoard.value,
      limit: lbLimit,
      offset
    })
    const nextEntries = Array.isArray(data?.entries) ? data.entries : []
    if (Array.isArray(data?.boards) && data.boards.length > 0) {
      lbBoards.value = data.boards
    }
    if (data?.boardKey) {
      lbActiveBoard.value = data.boardKey
    }
    lbEntries.value = append ? [...lbEntries.value, ...nextEntries] : nextEntries
    lbCallerEntry.value = data?.callerEntry || null
    lbTotal.value = Number(data?.total ?? nextEntries.length)
  } catch {
    // Keep existing entries visible if pagination fails
  } finally {
    lbLoading.value = false
  }
}

function loadMoreLeaderboard() {
  if (lbLoading.value) return
  fetchLeaderboardPage(lbEntries.value.length, true)
}

function handleKeydown(event) {
  if (event.key === 'Escape' && leaderboardGame.value) {
    closeLeaderboard()
  }
}

onMounted(() => {
  window.addEventListener('keydown', handleKeydown)
  loadGames()
  refreshPlayer()
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleKeydown)
})
</script>

<style scoped>
.solo-hub-screen {
  min-height: 100vh;
  min-height: 100dvh;
  background: var(--app-bg);
  color: var(--app-ink);
  position: relative;
  overflow-x: hidden;
  padding-bottom: 56px;
}

.solo-hub-screen :focus-visible {
  outline: 3px solid var(--app-accent);
  outline-offset: 2px;
}

.hub-header {
  position: sticky;
  top: 0;
  z-index: 20;
  border-bottom: 1px solid var(--app-border);
  background: var(--app-header-bg);
  padding-top: env(safe-area-inset-top, 0px);
}

.hub-header-inner {
  max-width: 1080px;
  margin: 0 auto;
  padding: 12px 20px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.hub-home-link {
  height: 36px;
  padding: 0 12px;
  border-radius: 10px;
  border: 1px solid var(--app-border-strong);
  background: var(--app-card);
  color: var(--app-ink);
  text-decoration: none;
  font-size: 13px;
  font-weight: 700;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  white-space: nowrap;
  transition: border-color 0.16s, background-color 0.16s;
}

.hub-home-link:hover {
  border-color: var(--app-accent-border);
  background: var(--app-surface);
}

.hub-controls {
  display: flex;
  align-items: center;
  gap: 8px;
}

.hub-controls :deep(.admin-theme-control) {
  height: 36px;
  padding: 3px;
  border-radius: 10px;
  border-color: var(--app-border-strong);
}

.hub-controls :deep(.admin-theme-option) {
  height: 28px;
  min-height: 0;
  padding: 0 10px;
  border-radius: 7px;
  font-size: 13px;
}

.nickname-pill {
  height: 36px;
  padding: 0 12px;
  border-radius: 10px;
  border: 1px solid var(--app-accent-border);
  background: var(--app-accent-soft);
  color: var(--app-accent-deep);
  font-size: 13px;
  font-weight: 700;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  white-space: nowrap;
  cursor: pointer;
  transition: background-color 0.16s, border-color 0.16s;
}

.nickname-label-short {
  display: none;
}

.nickname-pill:hover {
  border-color: var(--app-accent);
}

.hub-lang-wrap {
  position: relative;
  display: inline-flex;
  align-items: center;
}

.hub-lang-select {
  appearance: none;
  -webkit-appearance: none;
  height: 36px;
  background-color: var(--app-card);
  color: var(--app-ink);
  border: 1px solid var(--app-border-strong);
  padding: 0 28px 0 12px;
  border-radius: 10px;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
}

.hub-lang-chevron {
  position: absolute;
  right: 9px;
  color: var(--app-muted);
  pointer-events: none;
}

.hub-main {
  position: relative;
  z-index: 1;
  max-width: 1080px;
  margin: 0 auto;
  padding: 24px 20px 0;
}

.hub-hero {
  position: relative;
  overflow: hidden;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  padding: 24px 26px;
  margin-bottom: 28px;
  border-radius: var(--app-radius-md);
  border: 1px solid var(--app-border);
  background: var(--app-solo-hero-bg);
  box-shadow: var(--app-shadow-soft);
}

.hub-hero-copy {
  position: relative;
  z-index: 1;
}

.hub-eyebrow {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 10px;
  border-radius: 999px;
  background: var(--app-accent-soft);
  border: 1px solid var(--app-accent-border);
  color: var(--app-accent-deep);
  font-size: 11.5px;
  font-weight: 700;
  letter-spacing: 0.02em;
  margin-bottom: 10px;
}

.hub-title {
  margin: 0 0 6px;
  font-family: var(--app-font);
  font-size: clamp(26px, 4vw, 38px);
  font-weight: 800;
  letter-spacing: -0.035em;
  line-height: 1.08;
  color: var(--app-ink);
}

.hub-subtitle {
  margin: 0;
  font-size: 15px;
  line-height: 1.55;
  color: var(--app-muted);
  max-width: 580px;
}

.hub-hero-decor {
  width: 150px;
  height: 100px;
  flex-shrink: 0;
  opacity: 0.85;
}

:global(html[data-app-theme="dark"]) .hub-hero-decor {
  opacity: 1;
  filter: brightness(1.18);
}

.builtin-section {
  margin-bottom: 32px;
}

.section-heading {
  margin: 0 0 14px;
  font-family: var(--app-font);
  font-size: 13px;
  font-weight: 800;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--app-muted);
}

.builtin-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}

@media (min-width: 860px) {
  .builtin-grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}

.hub-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 18px;
}

.filter-chips {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.filter-chip {
  min-height: 36px;
  padding: 6px 14px;
  border-radius: 999px;
  border: 1px solid var(--app-border);
  background: var(--app-card);
  color: var(--app-muted);
  font-size: 13px;
  font-weight: 700;
  cursor: pointer;
  transition: background-color 0.16s, border-color 0.16s, color 0.16s;
}

.filter-chip:hover {
  border-color: var(--app-border-strong);
  color: var(--app-ink);
}

.filter-chip.active {
  background: var(--app-accent-soft);
  border-color: var(--app-accent-border);
  color: var(--app-accent-deep);
}

.search-box {
  position: relative;
  flex: 1 1 220px;
  max-width: 320px;
}

.search-icon {
  position: absolute;
  left: 12px;
  top: 50%;
  transform: translateY(-50%);
  color: var(--app-muted);
  pointer-events: none;
}

.search-input {
  width: 100%;
  min-height: 38px;
  padding: 8px 12px 8px 36px;
  border-radius: 999px;
  border: 1px solid var(--app-border-strong);
  background: var(--app-surface);
  color: var(--app-ink);
  font-size: 13.5px;
  box-sizing: border-box;
}

.search-input::placeholder {
  color: var(--app-placeholder);
}

.search-input:focus {
  outline: none;
  background: var(--app-input-focus);
  border-color: var(--app-accent);
}

.hub-state-card {
  background: var(--app-card);
  border: 1px solid var(--app-border);
  border-radius: var(--app-radius-md);
  padding: 36px 24px;
  text-align: center;
  color: var(--app-muted);
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  box-shadow: var(--app-shadow-soft);
}

.state-error {
  color: var(--app-rose-ink);
  margin: 0;
  font-weight: 700;
}

.empty-icon {
  color: var(--app-accent);
}

.retry-btn {
  min-height: 40px;
  padding: 8px 20px;
  border-radius: 999px;
  border: none;
  background: #2563eb;
  color: #ffffff;
  font-weight: 700;
  cursor: pointer;
  box-shadow: var(--app-shadow-btn);
}

.games-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 14px;
}

.game-card,
.builtin-game-card {
  position: relative;
  background: var(--app-card);
  border: 1px solid var(--app-border);
  border-radius: var(--app-radius-md);
  overflow: hidden;
  display: flex;
  flex-direction: column;
  cursor: pointer;
  box-shadow: var(--app-shadow-soft);
  transition: transform 0.16s var(--app-ease), border-color 0.16s var(--app-ease), box-shadow 0.16s var(--app-ease);
}

.game-card:hover,
.builtin-game-card:hover {
  transform: translateY(-2px);
  border-color: var(--app-accent-border);
  box-shadow: var(--app-shadow-lift);
}

.game-card:active,
.builtin-game-card:active {
  transform: scale(0.99);
}

.game-card:has(.game-card-link:focus-visible),
.builtin-game-card:has(.game-card-link:focus-visible) {
  outline: 3px solid var(--app-accent);
  outline-offset: 2px;
}

.game-card:hover :deep(.solo-illustration__svg),
.builtin-game-card:hover :deep(.solo-illustration__svg) {
  transform: scale(1.03);
}

.game-card:hover .game-title,
.builtin-game-card:hover .game-title {
  color: var(--app-accent-deep);
}

.game-card-art {
  width: 100%;
  flex-shrink: 0;
  border-bottom: 1px solid var(--app-border);
}

.game-card-body {
  padding: 14px 16px 16px;
  display: flex;
  flex-direction: column;
  gap: 7px;
  flex: 1;
}

.game-card-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.game-card-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  min-width: 0;
}

.game-type-badge {
  padding: 2px 8px;
  border-radius: 6px;
  font-size: 11px;
  font-weight: 700;
  display: inline-flex;
  align-items: center;
  gap: 5px;
}

.game-type-badge.type-quiz {
  background: var(--app-accent-soft);
  color: var(--app-accent-deep);
}

.game-type-badge.type-wrong_pictures {
  background: var(--app-violet-bg);
  color: var(--app-violet-ink);
}

.game-question-count {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 11.5px;
  font-weight: 700;
  color: var(--app-muted);
  white-space: nowrap;
}

.game-title-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 8px;
}

.game-card-arrow {
  color: var(--app-dim);
  flex-shrink: 0;
  margin-top: 3px;
  transition: transform 0.16s ease, color 0.16s ease;
}

.builtin-game-card:hover .game-card-arrow,
.game-card:hover .game-card-arrow {
  transform: translateX(2px);
  color: var(--app-accent);
}

.game-title {
  margin: 0;
  font-family: var(--app-font);
  font-size: 16px;
  font-weight: 800;
  letter-spacing: -0.02em;
  color: var(--app-ink);
  line-height: 1.3;
  transition: color 0.16s ease;
}

.game-card-link {
  color: inherit;
  text-decoration: none;
}

.game-card-link:focus-visible {
  outline: none;
}

.game-card-link::after {
  content: '';
  position: absolute;
  inset: 0;
  z-index: 1;
}

.game-desc {
  margin: 0;
  font-size: 13px;
  line-height: 1.45;
  color: var(--app-muted);
  flex: 1;
}

.leaderboard-btn {
  position: relative;
  z-index: 2;
  min-height: 28px;
  padding: 4px 10px;
  border-radius: 999px;
  border: 1px solid var(--app-border);
  background: var(--app-surface);
  color: var(--app-ink);
  font-size: 11.5px;
  font-weight: 700;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 5px;
  flex-shrink: 0;
  cursor: pointer;
  text-decoration: none;
  transition: background-color 0.16s, border-color 0.16s, color 0.16s;
}

.leaderboard-btn:hover {
  border-color: var(--app-accent-border);
  background: var(--app-accent-soft);
  color: var(--app-accent-deep);
}

.lb-modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: 880;
  background: rgba(16, 17, 20, 0.56);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
}

.lb-modal-backdrop :focus-visible {
  outline: 3px solid var(--app-accent);
  outline-offset: 2px;
}

.lb-modal-card {
  width: 100%;
  max-width: 600px;
  max-height: 85vh;
  overflow-y: auto;
  background: var(--app-card);
  border: 1px solid var(--app-border-strong);
  border-radius: var(--app-radius-md);
  padding: 20px;
  color: var(--app-ink);
  box-shadow: var(--app-shadow-lift);
}

.lb-modal-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 16px;
}

.lb-modal-eyebrow {
  margin: 0 0 4px;
  font-size: 11px;
  font-weight: 800;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--app-accent-deep);
}

.lb-modal-title {
  margin: 0;
  font-family: var(--app-font);
  font-size: 19px;
  font-weight: 800;
  letter-spacing: -0.025em;
  color: var(--app-ink);
}

.lb-modal-close {
  width: 36px;
  height: 36px;
  border-radius: 8px;
  border: 1px solid var(--app-border-strong);
  background: var(--app-surface);
  color: var(--app-muted);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
}

.lb-modal-close:hover {
  border-color: var(--app-accent-border);
  color: var(--app-ink);
}

@media (max-width: 640px) {
  .hub-header {
    position: static;
  }

  .hub-header-inner {
    padding: 10px 14px;
    gap: 6px;
    flex-wrap: nowrap;
  }

  .hub-home-link,
  .nickname-pill {
    padding: 0 10px;
    font-size: 12.5px;
  }

  .nickname-label-full {
    display: none;
  }

  .nickname-label-short {
    display: inline;
    max-width: 82px;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .hub-controls {
    gap: 6px;
    flex-shrink: 0;
  }

  .hub-controls :deep(.admin-theme-option) {
    min-height: 0;
    height: 28px;
    padding: 0 8px;
  }

  .hub-controls :deep(.admin-theme-option span) {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip: rect(0 0 0 0);
    white-space: nowrap;
  }

  .hub-lang-select {
    padding: 0 24px 0 10px;
    font-size: 12.5px;
  }

  .hub-lang-chevron {
    right: 8px;
  }

  .hub-main {
    padding: 14px 14px 0;
  }

  .hub-hero {
    padding: 16px;
    margin-bottom: 18px;
    gap: 12px;
  }

  .hub-title {
    font-size: 24px;
  }

  .hub-subtitle {
    font-size: 13px;
  }

  .hub-hero-decor {
    width: 84px;
    height: 56px;
    opacity: 0.9;
  }

  .builtin-section {
    margin-bottom: 24px;
  }

  .builtin-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px;
  }

  .builtin-game-card:last-child:nth-child(odd) {
    grid-column: 1 / -1;
  }

  .games-grid {
    gap: 12px;
  }

  .game-card-art :deep(.solo-illustration) {
    height: 82px;
  }

  .game-card-body {
    padding: 10px 12px 12px;
    gap: 5px;
  }

  .game-title {
    font-size: 14px;
    line-height: 1.25;
  }

  .game-desc {
    flex: 0 0 auto;
    font-size: 12px;
    line-height: 1.38;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .leaderboard-btn {
    min-width: 36px;
    min-height: 36px;
    padding: 0;
    border-radius: 8px;
  }

  .leaderboard-btn-label {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip: rect(0 0 0 0);
    white-space: nowrap;
  }

  .hub-toolbar {
    gap: 10px;
    margin-bottom: 14px;
  }

  .search-box {
    max-width: none;
  }
}

@media (prefers-reduced-motion: reduce) {
  .game-card,
  .builtin-game-card,
  .game-title,
  .hub-home-link,
  .nickname-pill,
  .filter-chip,
  .leaderboard-btn {
    transition: none;
  }

  .game-card:hover,
  .builtin-game-card:hover,
  .game-card:active,
  .builtin-game-card:active {
    transform: none;
  }

  .game-card:hover :deep(.solo-illustration__svg),
  .builtin-game-card:hover :deep(.solo-illustration__svg) {
    transform: none;
  }
}

@media (forced-colors: active) {
  .solo-hub-screen {
    background: Canvas;
    color: CanvasText;
  }

  .game-card,
  .builtin-game-card,
  .hub-hero,
  .hub-state-card,
  .lb-modal-card {
    border: 1px solid CanvasText;
    box-shadow: none;
  }

  .filter-chip.active {
    border: 2px solid Highlight;
  }
}
</style>
