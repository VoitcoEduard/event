import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'

import i18n from '../src/i18n.js'
import ScriptureSlipScreen from '../src/views/ScriptureSlipScreen.vue'
import SoloGamesHubScreen from '../src/views/SoloGamesHubScreen.vue'

const wrappers = []

function track(wrapper) {
  wrappers.push(wrapper)
  return wrapper
}

function makeRouter(initialPath = '/play/scripture-slip') {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'main', component: { template: '<div />' } },
      { path: '/play', name: 'solo-hub', component: SoloGamesHubScreen },
      { path: '/play/scripture-slip', name: 'scripture-slip', component: ScriptureSlipScreen },
      { path: '/play/:slug', name: 'solo-play', component: { template: '<div />' } }
    ]
  })
  router.push(initialPath)
  return router
}

function jsonResponse(body, status = 200) {
  return Promise.resolve({
    ok: status >= 200 && status < 300,
    status,
    json: () => Promise.resolve(body),
    text: () => Promise.resolve(JSON.stringify(body))
  })
}

const META_EN = {
  lang: 'en',
  translation: 'KJV',
  totalPuzzles: 2001,
  counts: { easy: 700, medium: 700, hard: 601 }
}

beforeEach(() => {
  localStorage.clear()
  i18n.global.locale.value = 'en'
})

afterEach(() => {
  while (wrappers.length) {
    wrappers.pop().unmount()
  }
  localStorage.clear()
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

describe('ScriptureSlipScreen', () => {
  it('renders setup mode cards, difficulty pills, and puzzle count from meta', async () => {
    vi.stubGlobal('fetch', vi.fn((url) => {
      if (url.startsWith('/solo/builtin/scripture-slip/meta')) {
        return jsonResponse(META_EN)
      }
      return jsonResponse({}, 404)
    }))

    const router = makeRouter()
    await router.isReady()
    const wrapper = track(mount(ScriptureSlipScreen, { global: { plugins: [router, i18n] } }))
    await flushPromises()

    expect(wrapper.find('[data-testid="ss-setup-card"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="ss-setup-card"]').text()).toContain('2001')
    expect(wrapper.find('[data-testid="ss-mode-endless"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="ss-mode-classic"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="ss-diff-all"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="ss-diff-easy"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="ss-diff-medium"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="ss-diff-hard"]').exists()).toBe(true)
  })

  it('plays rounds (word tap, authentic, giveup), shows summary, and claims guest score', async () => {
    vi.stubGlobal('fetch', vi.fn((url, opts = {}) => {
      if (url.startsWith('/solo/builtin/scripture-slip/meta')) {
        return jsonResponse(META_EN)
      }
      if (url === '/solo/builtin/scripture-slip/sessions' && opts.method === 'POST') {
        const body = JSON.parse(opts.body)
        expect(body.mode).toBe('endless')
        expect(body.difficulty).toBe('medium')
        return jsonResponse({
          sessionId: 'ss-sess-1',
          sessionToken: 'ss-tok-1',
          lang: 'en',
          translation: 'KJV',
          mode: 'endless',
          difficulty: 'medium',
          lives: 3,
          maxLives: 3,
          totalRounds: 0,
          round: {
            roundIndex: 0,
            totalRounds: 0,
            puzzleId: 'p-1',
            book: 'Genesis',
            chapter: 1,
            verse: 1,
            reference: 'Genesis 1:1',
            translation: 'KJV',
            difficulty: 'medium',
            displayText: 'In the beginning God created the heaven and the moon.',
            words: ['In', 'the', 'beginning', 'God', 'created', 'the', 'heaven', 'and', 'the', 'moon'],
            parts: [
              { type: 'word', index: 0, text: 'In', start: 0, end: 2 },
              { type: 'text', value: ' ' },
              { type: 'word', index: 9, text: 'moon', start: 46, end: 50 },
              { type: 'text', value: '.' }
            ]
          }
        }, 201)
      }
      if (url === '/solo/builtin/scripture-slip/sessions/ss-sess-1/answer' && opts.method === 'POST') {
        expect(opts.headers['X-Solo-Session-Token']).toBe('ss-tok-1')
        const body = JSON.parse(opts.body)
        if (body.roundIndex === 0) {
          expect(body.choice).toBe('word')
          expect(body.wordIndex).toBe(9)
          return jsonResponse({
            roundIndex: 0,
            result: 'correct',
            correct: true,
            gaveUp: false,
            pointsAwarded: 150,
            totalScore: 150,
            streak: 1,
            maxStreak: 1,
            multiplier: 1.2,
            lives: 3,
            roundsPlayed: 1,
            correctCount: 1,
            flawsFound: 1,
            originalText: 'In the beginning God created the heaven and the earth.',
            originalWord: 'earth',
            flawedWord: 'moon',
            highlight: { start: 46, end: 50 },
            finished: false,
            nextRound: {
              roundIndex: 1,
              totalRounds: 0,
              puzzleId: 'p-2',
              reference: 'Psalm 23:1',
              translation: 'KJV',
              difficulty: 'easy',
              parts: [
                { type: 'word', index: 0, text: 'The', start: 0, end: 3 },
                { type: 'text', value: ' Lord is my shepherd.' }
              ]
            }
          })
        }
        if (body.roundIndex === 1) {
          expect(body.choice).toBe('authentic')
          return jsonResponse({
            roundIndex: 1,
            result: 'correct',
            correct: true,
            gaveUp: false,
            pointsAwarded: 120,
            totalScore: 270,
            streak: 2,
            maxStreak: 2,
            multiplier: 1.4,
            lives: 3,
            roundsPlayed: 2,
            correctCount: 2,
            flawsFound: 1,
            originalText: 'The Lord is my shepherd.',
            finished: false,
            nextRound: {
              roundIndex: 2,
              totalRounds: 0,
              puzzleId: 'p-3',
              reference: 'John 11:35',
              translation: 'KJV',
              difficulty: 'hard',
              parts: [
                { type: 'word', index: 0, text: 'Jesus', start: 0, end: 5 },
                { type: 'text', value: ' ' },
                { type: 'word', index: 1, text: 'slept', start: 6, end: 11 },
                { type: 'text', value: '.' }
              ]
            }
          })
        }
        if (body.roundIndex === 2) {
          expect(body.choice).toBe('giveup')
          return jsonResponse({
            roundIndex: 2,
            result: 'gave_up',
            correct: false,
            gaveUp: true,
            pointsAwarded: 0,
            totalScore: 270,
            streak: 0,
            maxStreak: 2,
            multiplier: 1.0,
            lives: 0,
            roundsPlayed: 3,
            correctCount: 2,
            flawsFound: 1,
            originalText: 'Jesus wept.',
            originalWord: 'wept',
            flawedWord: 'slept',
            highlight: { start: 6, end: 11 },
            finished: true
          })
        }
      }
      if (url === '/solo/players' && opts.method === 'POST') {
        return jsonResponse({
          id: 'player-1',
          displayName: 'Grace',
          playerToken: 'ptok-1'
        }, 201)
      }
      if (url === '/solo/builtin/scripture-slip/sessions/ss-sess-1/claim' && opts.method === 'POST') {
        expect(opts.headers['X-Solo-Session-Token']).toBe('ss-tok-1')
        expect(opts.headers['X-Solo-Player-ID']).toBe('player-1')
        expect(opts.headers['X-Solo-Player-Token']).toBe('ptok-1')
        return jsonResponse({
          isNewBest: true,
          rank: 1,
          boardKey: 'endless',
          leaderboardTop: [{ rank: 1, playerId: 'player-1', displayName: 'Grace', primaryValue: 270 }]
        })
      }
      return jsonResponse({}, 404)
    }))

    const router = makeRouter()
    await router.isReady()
    const wrapper = track(mount(ScriptureSlipScreen, { global: { plugins: [router, i18n] } }))
    await flushPromises()

    await wrapper.find('[data-testid="ss-diff-medium"]').trigger('click')
    await wrapper.find('[data-testid="ss-start-btn"]').trigger('click')
    await flushPromises()

    expect(wrapper.find('[data-testid="ss-reference"]').text()).toBe('Genesis 1:1')
    expect(wrapper.find('[data-testid="ss-lives"]').text()).toContain('3 / 3')

    // Round 0: tap flawed word
    await wrapper.find('[data-testid="ss-word-9"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="ss-feedback"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="ss-word-diff"]').text()).toContain('moon')
    expect(wrapper.find('[data-testid="ss-word-diff"]').text()).toContain('earth')
    expect(wrapper.find('[data-testid="ss-original-text"]').text()).toContain('heaven and the earth.')

    await wrapper.find('[data-testid="ss-next-btn"]').trigger('click')

    // Round 1: mark authentic
    expect(wrapper.find('[data-testid="ss-reference"]').text()).toBe('Psalm 23:1')
    await wrapper.find('[data-testid="ss-authentic-btn"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="ss-next-btn"]').trigger('click')

    // Round 2: give up -> finishes
    expect(wrapper.find('[data-testid="ss-reference"]').text()).toBe('John 11:35')
    await wrapper.find('[data-testid="ss-giveup-btn"]').trigger('click')
    await flushPromises()
    await wrapper.find('[data-testid="ss-next-btn"]').trigger('click')

    expect(wrapper.find('[data-testid="ss-finished-card"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="ss-final-score"]').text()).toBe('270')

    // Claim guest score via nickname modal
    await wrapper.find('[data-testid="ss-claim-btn"]').trigger('click')
    await flushPromises()
    const input = document.body.querySelector('#solo-nickname-input')
    expect(input).not.toBeNull()
    input.value = 'Grace'
    input.dispatchEvent(new Event('input'))
    document.body.querySelector('.solo-modal-form').dispatchEvent(new Event('submit', { cancelable: true }))
    await flushPromises()

    expect(wrapper.find('[data-testid="ss-leaderboard-result"]').text()).toContain('#1')
  })
})
