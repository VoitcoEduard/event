import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import i18n, { setLocale } from '../src/i18n.js'
import SoloGamesHubScreen from '../src/views/SoloGamesHubScreen.vue'
import SoloNicknameModal from '../src/components/SoloNicknameModal.vue'
import SoloLeaderboardPanel from '../src/components/SoloLeaderboardPanel.vue'
import { resolveSoloGameIllustration } from '../src/utils/soloIllustration.js'

const wrappers = []

function track(wrapper) {
  wrappers.push(wrapper)
  return wrapper
}

function makeRouter() {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', component: { template: '<div />' } },
      { path: '/play', component: SoloGamesHubScreen },
      { path: '/play/bible-books-order', component: { template: '<div />' } },
      { path: '/play/odd-one-out', component: { template: '<div />' } },
      { path: '/play/true-name', component: { template: '<div />' } },
      { path: '/play/continue-verse', component: { template: '<div />' } },
      { path: '/play/scripture-slip', component: { template: '<div />' } },
      { path: '/play/:slug', component: { template: '<div />' } }
    ]
  })
  router.push('/play')
  return router
}

function jsonResponse(data, status = 200) {
  return new Response(JSON.stringify(data), {
    status,
    headers: { 'Content-Type': 'application/json' }
  })
}

beforeEach(async () => {
  await setLocale('ru', { persist: false })
})

afterEach(() => {
  while (wrappers.length) {
    wrappers.pop().unmount()
  }
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

describe('resolveSoloGameIllustration', () => {
  it('maps wrong_pictures and multilingual topic keywords to bespoke illustration variants', () => {
    expect(resolveSoloGameIllustration({ gameType: 'wrong_pictures', title: 'World Capitals' })).toBe('wrong-pictures')
    expect(resolveSoloGameIllustration({ gameType: 'quiz', title: 'World Capitals', description: 'Geography' })).toBe('geography')
    expect(resolveSoloGameIllustration({ gameType: 'quiz', title: 'Столицы и карты мира' })).toBe('geography')
    expect(resolveSoloGameIllustration({ gameType: 'quiz', title: 'Harta orașelor' })).toBe('geography')
    expect(resolveSoloGameIllustration({ gameType: 'quiz', title: 'Ancient Kings History' })).toBe('history')
    expect(resolveSoloGameIllustration({ gameType: 'quiz', title: 'История древних царей' })).toBe('history')
    expect(resolveSoloGameIllustration({ gameType: 'quiz', title: 'Природа и животные' })).toBe('nature')
    expect(resolveSoloGameIllustration({ gameType: 'quiz', title: 'Псалмы и музыка' })).toBe('music')
    expect(resolveSoloGameIllustration({ gameType: 'quiz', title: 'Притчи Евангелия' })).toBe('scripture')
    expect(resolveSoloGameIllustration({ gameType: 'quiz', title: 'General Trivia' })).toBe('quiz')
    expect(resolveSoloGameIllustration(null)).toBe('quiz')
  })
})

describe('SoloGamesHubScreen illustrations & unique SVG defs IDs', () => {
  it('renders decorative vector illustrations for all 4 built-in cards and dynamic cards with unique SVG defs IDs', async () => {
    vi.stubGlobal('fetch', vi.fn(async (url) => {
      if (url === '/solo/games') {
        return jsonResponse([
          {
            id: 'g-geo',
            slug: 'world-capitals',
            gameType: 'quiz',
            title: 'World Capitals',
            description: 'Geography challenge',
            questionCount: 10
          },
          {
            id: 'g-wp',
            slug: 'spot-error',
            gameType: 'wrong_pictures',
            title: 'Найди ошибки',
            description: 'Картинки',
            questionCount: 5
          }
        ])
      }
      return jsonResponse({}, 404)
    }))

    const router = makeRouter()
    await router.isReady()
    const wrapper = track(mount(SoloGamesHubScreen, {
      global: { plugins: [router, i18n] }
    }))
    await flushPromises()

    const expectedBuiltin = [
      ['builtin-bible-order-card', 'bible-order'],
      ['builtin-odd-one-out-card', 'odd-one-out'],
      ['builtin-true-name-card', 'true-name'],
      ['builtin-continue-verse-card', 'continue-verse'],
      ['builtin-scripture-slip-card', 'scripture-slip']
    ]

    for (const [testId, variant] of expectedBuiltin) {
      const card = wrapper.find(`[data-testid="${testId}"]`)
      const art = card.find('[data-testid="solo-game-illustration"]')
      expect(art.exists()).toBe(true)
      expect(art.attributes('data-variant')).toBe(variant)
      const svg = art.find('svg')
      expect(svg.exists()).toBe(true)
      expect(svg.attributes('aria-hidden')).toBe('true')
    }

    const dynamicCards = wrapper.findAll('.game-card')
    expect(dynamicCards).toHaveLength(2)
    expect(dynamicCards[0].find('[data-testid="solo-game-illustration"]').attributes('data-variant')).toBe('geography')
    expect(dynamicCards[1].find('[data-testid="solo-game-illustration"]').attributes('data-variant')).toBe('wrong-pictures')

    const defIds = wrapper
      .findAll('svg defs [id]')
      .map((node) => node.attributes('id'))
    expect(defIds.length).toBeGreaterThanOrEqual(6)
    expect(new Set(defIds).size).toBe(defIds.length)
  })
})

describe('SoloNicknameModal and SoloLeaderboardPanel warm theme', () => {
  it('applies .is-warm only when theme="warm" is passed', async () => {
    const darkModal = track(mount(SoloNicknameModal, {
      props: { open: true },
      global: { plugins: [i18n] }
    }))
    await flushPromises()
    expect(document.body.querySelector('.solo-modal-backdrop').classList.contains('is-warm')).toBe(false)
    darkModal.unmount()

    const warmModal = track(mount(SoloNicknameModal, {
      props: { open: true, theme: 'warm' },
      global: { plugins: [i18n] }
    }))
    await flushPromises()
    expect(document.body.querySelector('.solo-modal-backdrop').classList.contains('is-warm')).toBe(true)
    warmModal.unmount()

    const darkLb = track(mount(SoloLeaderboardPanel, {
      props: { entries: [] },
      global: { plugins: [i18n] }
    }))
    expect(darkLb.find('.solo-leaderboard-panel').classes()).not.toContain('is-warm')

    const warmLb = track(mount(SoloLeaderboardPanel, {
      props: { entries: [], theme: 'warm' },
      global: { plugins: [i18n] }
    }))
    expect(warmLb.find('.solo-leaderboard-panel').classes()).toContain('is-warm')
  })
})
