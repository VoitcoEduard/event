<template>
  <div class="solo-hub-screen">
    <div class="bg-glow bg-glow--warm" aria-hidden="true"></div>
    <div class="bg-glow bg-glow--peach" aria-hidden="true"></div>

    <header class="hub-header">
      <div class="hub-header-inner">
        <RouterLink to="/" class="hub-home-link">
          <AppIcon name="arrowLeft" :size="18" aria-hidden="true" />
          <span>{{ $t('solo.hub.home_link') }}</span>
        </RouterLink>

        <div class="hub-controls">
          <button
            type="button"
            class="nickname-pill"
            data-testid="solo-nickname-pill"
            @click="nicknameModalOpen = true"
          >
            <AppIcon name="crown" :size="16" aria-hidden="true" />
            <span>{{ player ? player.displayName : $t('solo.hub.set_nickname') }}</span>
          </button>

          <select
            v-model="$i18n.locale"
            class="hub-lang-select"
            :aria-label="$t('library.language_label')"
            @change="changeLanguage"
          >
            <option value="en">English</option>
            <option value="ru">Русский</option>
            <option value="ro">Română</option>
          </select>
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
                  :data-testid="`builtin-${card.slug}-leaderboard`"
                  @click.stop="openLeaderboard(card)"
                >
                  <AppIcon name="trophy" :size="14" aria-hidden="true" />
                  <span>{{ $t('solo.hub.leaderboard_btn') }}</span>
                </button>
              </div>

              <h3 class="game-title">
                <RouterLink
                  :to="card.route"
                  class="game-card-link"
                  :data-testid="card.playTestId"
                >
                  {{ card.displayTitle }}
                </RouterLink>
              </h3>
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
                  {{ game.title }}
                </RouterLink>
              </h3>
              <p class="game-desc">{{ game.description || $t('solo.hub.no_description') }}</p>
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
          :aria-label="`${leaderboardGame.title} ${$t('solo.hub.leaderboard_btn')}`"
        >
          <div class="lb-modal-header">
            <div>
              <p class="lb-modal-eyebrow">{{ $t('solo.hub.leaderboard_btn') }}</p>
              <h2 class="lb-modal-title">{{ leaderboardGame.title }}</h2>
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
import AppIcon from '../components/AppIcon.vue'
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

function changeLanguage() {
  safeLocalSet('userLanguage', locale.value)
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
  color-scheme: light;
  min-height: 100vh;
  background: #faf5ec;
  color: #2c221b;
  position: relative;
  overflow-x: hidden;
  padding-bottom: 56px;
}

.solo-hub-screen :focus-visible {
  outline: 3px solid #b84e29;
  outline-offset: 2px;
}

.bg-glow {
  position: absolute;
  pointer-events: none;
  border-radius: 50%;
}

.bg-glow--warm {
  top: -160px;
  left: 10%;
  width: 640px;
  height: 460px;
  background: radial-gradient(ellipse at center, rgba(232, 165, 92, 0.18) 0%, transparent 70%);
}

.bg-glow--peach {
  top: -120px;
  right: 4%;
  width: 520px;
  height: 420px;
  background: radial-gradient(ellipse at center, rgba(214, 122, 92, 0.11) 0%, transparent 70%);
}

.hub-header {
  position: relative;
  z-index: 2;
  border-bottom: 1px solid #e7d8c3;
  background: rgba(255, 251, 244, 0.88);
  backdrop-filter: blur(10px);
}

.hub-header-inner {
  max-width: 1080px;
  margin: 0 auto;
  padding: 14px 20px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.hub-home-link {
  min-height: 44px;
  padding: 8px 14px;
  border-radius: 12px;
  border: 1px solid #b39a7d;
  background: #fffdf9;
  color: #3e2f25;
  text-decoration: none;
  font-size: 14px;
  font-weight: 600;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  transition: border-color 0.2s, background-color 0.2s;
}

.hub-home-link:hover {
  border-color: #b84e29;
  background: #fdf6ea;
  color: #2c221b;
}

.hub-controls {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.nickname-pill {
  min-height: 44px;
  padding: 8px 16px;
  border-radius: 999px;
  border: 1px solid #e0b879;
  background: #fdf1dc;
  color: #7a4408;
  font-size: 13px;
  font-weight: 700;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  transition: background-color 0.2s, border-color 0.2s;
}

.nickname-pill:hover {
  background: #fae5c2;
  border-color: #c99446;
}

.hub-lang-select {
  min-height: 44px;
  background-color: #fffdf9;
  color: #2c221b;
  border: 1px solid #b39a7d;
  padding: 8px 12px;
  border-radius: 12px;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
}

.hub-main {
  position: relative;
  z-index: 1;
  max-width: 1080px;
  margin: 0 auto;
  padding: 28px 20px 0;
}

.hub-hero {
  position: relative;
  overflow: hidden;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  padding: 26px 28px;
  margin-bottom: 30px;
  border-radius: 24px;
  border: 1px solid #e8d4b8;
  background: linear-gradient(135deg, #fff9ee 0%, #f7e8d0 100%);
  box-shadow: 0 8px 26px rgba(92, 62, 34, 0.06);
}

.hub-hero-copy {
  position: relative;
  z-index: 1;
}

.hub-eyebrow {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 5px 12px;
  border-radius: 999px;
  background: #fdf1dc;
  border: 1px solid #e4c188;
  color: #7a4408;
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.03em;
  margin-bottom: 10px;
}

.hub-title {
  margin: 0 0 8px;
  font-family: 'Lora', Georgia, 'Times New Roman', serif;
  font-size: clamp(28px, 4vw, 40px);
  font-weight: 700;
  letter-spacing: -0.02em;
  color: #2c221b;
}

.hub-subtitle {
  margin: 0;
  font-size: 15px;
  line-height: 1.55;
  color: #5e4d40;
  max-width: 580px;
}

.hub-hero-decor {
  width: 170px;
  height: 112px;
  flex-shrink: 0;
}

.builtin-section {
  margin-bottom: 34px;
}

.section-heading {
  margin: 0 0 14px;
  font-family: 'Lora', Georgia, 'Times New Roman', serif;
  font-size: 20px;
  font-weight: 700;
  color: #2c221b;
  letter-spacing: -0.01em;
}

.builtin-grid {
  display: grid;
  grid-template-columns: 1fr;
  gap: 20px;
}

@media (min-width: 680px) {
  .builtin-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

.hub-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  flex-wrap: wrap;
  margin-bottom: 22px;
}

.filter-chips {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.filter-chip {
  min-height: 44px;
  padding: 8px 16px;
  border-radius: 999px;
  border: 1px solid #b39a7d;
  background: #fffdf9;
  color: #4d3c2e;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  transition: background-color 0.2s, border-color 0.2s, color 0.2s;
}

.filter-chip:hover {
  border-color: #b84e29;
  background: #fdf6ea;
}

.filter-chip.active {
  background: linear-gradient(135deg, #d16840 0%, #b84e29 100%);
  border-color: #b84e29;
  color: #fffdf9;
}

.search-box {
  position: relative;
  flex: 1 1 240px;
  max-width: 340px;
}

.search-icon {
  position: absolute;
  left: 14px;
  top: 50%;
  transform: translateY(-50%);
  color: #766454;
  pointer-events: none;
}

.search-input {
  width: 100%;
  min-height: 44px;
  padding: 10px 14px 10px 40px;
  border-radius: 12px;
  border: 1px solid #b39a7d;
  background: #fffdf9;
  color: #2c221b;
  font-size: 14px;
  box-sizing: border-box;
}

.search-input::placeholder {
  color: #8a7562;
}

.search-input:focus {
  outline: none;
  border-color: #b84e29;
  box-shadow: 0 0 0 3px rgba(184, 78, 41, 0.16);
}

.hub-state-card {
  background: #fffdf9;
  border: 1px solid #e5d6c1;
  border-radius: 22px;
  padding: 40px 24px;
  text-align: center;
  color: #5e4d40;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  box-shadow: 0 6px 22px rgba(92, 62, 34, 0.05);
}

.state-error {
  color: #b42318;
  margin: 0;
  font-weight: 600;
}

.empty-icon {
  color: #b84e29;
}

.retry-btn {
  min-height: 44px;
  padding: 10px 20px;
  border-radius: 12px;
  border: none;
  background: linear-gradient(135deg, #d16840 0%, #b84e29 100%);
  color: #fffdf9;
  font-weight: 700;
  cursor: pointer;
}

.games-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(290px, 1fr));
  gap: 20px;
}

.game-card,
.builtin-game-card {
  position: relative;
  background: #fffdf9;
  border: 1px solid #e5d6c1;
  border-radius: 22px;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  cursor: pointer;
  box-shadow: 0 6px 22px rgba(92, 62, 34, 0.07);
  transition: transform 0.22s ease, border-color 0.22s ease, box-shadow 0.22s ease;
}

.game-card:hover,
.builtin-game-card:hover {
  transform: translateY(-3px);
  border-color: #cfaf8c;
  box-shadow: 0 12px 30px rgba(92, 62, 34, 0.13);
}

.game-card:active,
.builtin-game-card:active {
  transform: scale(0.99);
}

.game-card:has(.game-card-link:focus-visible),
.builtin-game-card:has(.game-card-link:focus-visible) {
  outline: 3px solid #b84e29;
  outline-offset: 2px;
}

.game-card:hover :deep(.solo-illustration__svg),
.builtin-game-card:hover :deep(.solo-illustration__svg) {
  transform: scale(1.03);
}

.game-card:hover .game-title,
.builtin-game-card:hover .game-title {
  color: #963c1e;
}

.game-card-art {
  width: 100%;
  flex-shrink: 0;
}

.game-card-body {
  padding: 16px 20px 20px;
  display: flex;
  flex-direction: column;
  gap: 8px;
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
  gap: 8px;
  min-width: 0;
}

.game-type-badge {
  padding: 3px 10px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 700;
  border: 1px solid transparent;
  display: inline-flex;
  align-items: center;
  gap: 5px;
}

.game-type-badge.type-quiz {
  background: #e8f2f4;
  border-color: #bed8dd;
  color: #21535b;
}

.game-type-badge.type-wrong_pictures {
  background: #fbeceb;
  border-color: #e8c4c0;
  color: #89302b;
}

.game-question-count {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  font-weight: 600;
  color: #766454;
}

.game-title {
  margin: 0;
  font-family: 'Lora', Georgia, 'Times New Roman', serif;
  font-size: 20px;
  font-weight: 700;
  color: #2c221b;
  line-height: 1.3;
  transition: color 0.2s ease;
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
  font-size: 14px;
  line-height: 1.5;
  color: #5e4d40;
  flex: 1;
}

.leaderboard-btn {
  position: relative;
  z-index: 2;
  min-height: 32px;
  padding: 5px 11px;
  border-radius: 999px;
  border: 1px solid #d4c0a7;
  background: #f4ebdc;
  color: #3e2f25;
  font-size: 12px;
  font-weight: 700;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 5px;
  flex-shrink: 0;
  cursor: pointer;
  text-decoration: none;
  transition: background-color 0.2s, border-color 0.2s, color 0.2s;
}

.leaderboard-btn:hover {
  border-color: #b84e29;
  background: #ecdec8;
  color: #2c221b;
}

.lb-modal-backdrop {
  color-scheme: light;
  position: fixed;
  inset: 0;
  z-index: 880;
  background: rgba(44, 34, 27, 0.45);
  backdrop-filter: blur(6px);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
}

.lb-modal-backdrop :focus-visible {
  outline: 3px solid #b84e29;
  outline-offset: 2px;
}

.lb-modal-card {
  width: 100%;
  max-width: 640px;
  max-height: 85vh;
  overflow-y: auto;
  background: #fffdf9;
  border: 1px solid #e5d6c1;
  border-radius: 22px;
  padding: 22px;
  color: #2c221b;
  box-shadow: 0 24px 60px rgba(68, 44, 22, 0.2);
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
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: #b84e29;
}

.lb-modal-title {
  margin: 0;
  font-family: 'Lora', Georgia, 'Times New Roman', serif;
  font-size: 21px;
  font-weight: 700;
  color: #2c221b;
}

.lb-modal-close {
  width: 40px;
  height: 40px;
  border-radius: 10px;
  border: 1px solid #d9c7b0;
  background: #f7efe2;
  color: #4d3c2e;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
}

.lb-modal-close:hover {
  border-color: #b84e29;
  color: #2c221b;
}

@media (max-width: 640px) {
  .hub-header-inner {
    padding: 10px 14px;
    gap: 8px;
  }

  .hub-home-link,
  .nickname-pill,
  .hub-lang-select {
    min-height: 38px;
    padding: 6px 11px;
    font-size: 13px;
  }

  .hub-main {
    padding: 14px 14px 0;
  }

  .hub-hero {
    padding: 14px 16px;
    margin-bottom: 18px;
    border-radius: 18px;
  }

  .hub-eyebrow {
    padding: 3px 9px;
    font-size: 11px;
    margin-bottom: 6px;
  }

  .hub-title {
    font-size: 24px;
    margin-bottom: 4px;
  }

  .hub-subtitle {
    font-size: 13px;
    line-height: 1.4;
  }

  .hub-hero-decor {
    display: none;
  }

  .builtin-section {
    margin-bottom: 24px;
  }

  .section-heading {
    font-size: 18px;
    margin-bottom: 10px;
  }

  .builtin-grid,
  .games-grid {
    gap: 12px;
  }

  .game-card,
  .builtin-game-card {
    border-radius: 18px;
  }

  .game-card-art :deep(.solo-illustration) {
    height: 104px;
  }

  .game-card-body {
    padding: 12px 14px 14px;
    gap: 6px;
  }

  .game-title {
    font-size: 17px;
    line-height: 1.25;
  }

  .game-desc {
    font-size: 13px;
    line-height: 1.4;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .leaderboard-btn {
    min-height: 34px;
    padding: 5px 10px;
  }

  .hub-toolbar {
    gap: 10px;
    margin-bottom: 14px;
  }

  .filter-chip {
    min-height: 36px;
    padding: 6px 12px;
    font-size: 12px;
  }

  .search-input {
    min-height: 38px;
    padding: 8px 12px 8px 36px;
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
