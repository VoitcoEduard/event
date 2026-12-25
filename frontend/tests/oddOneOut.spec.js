import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'

import i18n from '../src/i18n.js'
import OddOneOutScreen from '../src/views/OddOneOutScreen.vue'
import SoloGamesHubScreen from '../src/views/SoloGamesHubScreen.vue'

const wrappers = []

function track(wrapper) {
  wrappers.push(wrapper)
  return wrapper
}

function makeRouter(initialPath = '/play/odd-one-out') {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'main', component: { template: '<div />' } },
      { path: '/play', name: 'solo-hub', component: SoloGamesHubScreen },
      { path: '/play/odd-one-out', name: 'bible-odd-one-out', component: OddOneOutScreen },
      { path: '/play/:slug', name: 'solo-play', component: { template: '<div />' } }
    ]
  })
  router.push(initialPath)
  return router
}

function jsonResponse(data, status = 200) {
  return new Response(JSON.stringify(data), {
    status,
    headers: { 'Content-Type': 'application/json' }
  })
}

const META_BY_LANG = {
  en: {
    lang: 'en',
    translation: 'KJV',
    aiJudgeEnabled: true,
    counts: { easy: 30, medium: 30, hard: 30, very_subtle: 30, expert: 30, total: 150 },
    modes: ['ladder', 'easy', 'medium', 'hard', 'very_subtle', 'expert']
  },
  ru: {
    lang: 'ru',
    translation: 'Синодальный',
    aiJudgeEnabled: true,
    counts: { easy: 30, medium: 30, hard: 30, very_subtle: 30, expert: 30, total: 150 },
    modes: ['ladder', 'easy', 'medium', 'hard', 'very_subtle', 'expert']
  },
  ro: {
    lang: 'ro',
    translation: 'Cornilescu',
    aiJudgeEnabled: false,
    counts: { easy: 30, medium: 30, hard: 30, very_subtle: 30, expert: 30, total: 150 },
    modes: ['ladder', 'easy', 'medium', 'hard', 'very_subtle', 'expert']
  }
}

beforeEach(() => {
  i18n.global.locale.value = 'en'
})

afterEach(() => {
  while (wrappers.length) {
    wrappers.pop().unmount()
  }
  vi.useRealTimers()
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

describe('SoloGamesHubScreen Odd One Out card', () => {
  it('displays the Bible Odd One Out card and links to /play/odd-one-out', async () => {
    vi.stubGlobal('fetch', vi.fn(async (url) => {
      if (url === '/solo/games') return jsonResponse([])
      return jsonResponse({}, 404)
    }))

    const router = makeRouter('/play')
    await router.isReady()

    const wrapper = track(mount(SoloGamesHubScreen, {
      global: { plugins: [router, i18n] }
    }))
    await flushPromises()

    const card = wrapper.find('[data-testid="builtin-odd-one-out-card"]')
    expect(card.exists()).toBe(true)
    const link = wrapper.find('[data-testid="builtin-odd-one-out-play"]')
    expect(link.exists()).toBe(true)
    expect(link.attributes('href')).toBe('/play/odd-one-out')
  })
})

describe('OddOneOutScreen', () => {
  it('renders setup translation badge, modes, pacing presets, and switches locale cleanly', async () => {
    const fetchMock = vi.fn(async (url) => {
      if (url.startsWith('/solo/builtin/odd-one-out/meta?lang=ru')) return jsonResponse(META_BY_LANG.ru)
      if (url.startsWith('/solo/builtin/odd-one-out/meta?lang=ro')) return jsonResponse(META_BY_LANG.ro)
      if (url.startsWith('/solo/builtin/odd-one-out/meta')) return jsonResponse(META_BY_LANG.en)
      return jsonResponse({}, 404)
    })
    vi.stubGlobal('fetch', fetchMock)

    const router = makeRouter()
    await router.isReady()

    const wrapper = track(mount(OddOneOutScreen, {
      global: { plugins: [router, i18n] }
    }))
    await flushPromises()

    expect(wrapper.find('.sg-translation-badge').text()).toContain('KJV')
    expect(wrapper.findAll('.sg-translation-badge')).toHaveLength(1)
    expect(wrapper.find('.sg-meta-count').text()).toContain('150')
    expect(wrapper.findAll('.sg-meta-count')).toHaveLength(1)
    expect(wrapper.findAll('.sg-judge-badge')).toHaveLength(1)
    expect(wrapper.find('[data-testid="odd-mode-ladder"]').attributes('aria-pressed')).toBe('true')
    expect(wrapper.find('[data-testid="odd-mode-expert"]').exists()).toBe(true)
    expect(wrapper.find('.sg-judge-badge').text()).toContain('Gemini AI Judge Active')
    expect(wrapper.find('[data-testid="odd-timer-presets"]').exists()).toBe(false)

    await wrapper.find('[data-testid="odd-pacing-timed"]').trigger('click')
    expect(wrapper.find('[data-testid="odd-timer-presets"]').exists()).toBe(true)
    await wrapper.find('[data-testid="odd-timer-15"]').trigger('click')
    expect(wrapper.find('[data-testid="odd-timer-15"]').attributes('aria-pressed')).toBe('true')

    await wrapper.find('[data-testid="odd-lang-ru"]').trigger('click')
    await vi.waitFor(() => {
      expect(wrapper.find('.sg-translation-badge').text()).toContain('Синодальный')
    })

    await wrapper.find('[data-testid="odd-lang-ro"]').trigger('click')
    await vi.waitFor(() => {
      expect(wrapper.find('.sg-translation-badge').text()).toContain('Cornilescu')
    })
    expect(wrapper.find('.sg-judge-badge').text()).toContain('Mod cu variante de motiv')
  })

  it('plays a classic/ladder session with hint, answer feedback, refs, and finished summary', async () => {
    const fetchMock = vi.fn(async (url, opts = {}) => {
      if (url.startsWith('/solo/builtin/odd-one-out/meta')) return jsonResponse(META_BY_LANG.en)
      if (url === '/solo/builtin/odd-one-out/sessions' && opts.method === 'POST') {
        return jsonResponse({
          sessionId: 'sess-1',
          sessionToken: 'tok-abc',
          lang: 'en',
          translation: 'KJV',
          mode: 'ladder',
          totalRounds: 2,
          aiJudgeEnabled: true,
          round: {
            roundIndex: 0,
            totalRounds: 2,
            puzzleId: 'puz-1',
            difficulty: 'easy',
            category: 'people',
            mode: 'classic',
            items: ['Peter', 'John', 'Moses'],
            hasHint: true
          }
        }, 201)
      }
      if (url === '/solo/builtin/odd-one-out/sessions/sess-1/hint' && opts.method === 'POST') {
        expect(opts.headers['X-Solo-Session-Token']).toBe('tok-abc')
        return jsonResponse({
          roundIndex: 0,
          hint: 'Think about the Twelve Apostles.',
          pointsMultiplier: 0.5
        })
      }
      if (url === '/solo/builtin/odd-one-out/sessions/sess-1/answer' && opts.method === 'POST') {
        expect(opts.headers['X-Solo-Session-Token']).toBe('tok-abc')
        const body = JSON.parse(opts.body)
        if (body.roundIndex === 0) {
          return jsonResponse({
            roundIndex: 0,
            verdict: 'correct',
            pointsAwarded: 50,
            totalScore: 50,
            streak: 1,
            chosenIndex: 2,
            chosenItem: 'Moses',
            matchedSolution: {
              oddIndex: 2,
              oddItem: 'Moses',
              commonTrait: 'Galilean fishermen who became Apostles',
              explanation: 'Peter and John were Apostles; Moses was the Old Testament lawgiver.',
              refs: ['Matthew 4:18-22', 'Exodus 3:10']
            },
            allSolutions: [],
            feedback: 'Peter and John were Apostles; Moses was the Old Testament lawgiver.',
            isNovelPattern: false,
            judgeTier: 'exact',
            finished: false,
            nextRound: {
              roundIndex: 1,
              totalRounds: 2,
              puzzleId: 'puz-2',
              difficulty: 'medium',
              category: 'books',
              mode: 'classic',
              items: ['Genesis', 'Exodus', 'Psalms'],
              hasHint: true
            }
          })
        }
        return jsonResponse({
          roundIndex: 1,
          verdict: 'incorrect',
          pointsAwarded: 0,
          totalScore: 50,
          streak: 0,
          chosenIndex: 0,
          chosenItem: 'Genesis',
          allSolutions: [
            {
              oddIndex: 2,
              oddItem: 'Psalms',
              commonTrait: 'Books of the Pentateuch',
              explanation: 'Genesis and Exodus are part of the Law of Moses; Psalms is poetry.',
              refs: ['Luke 24:44']
            }
          ],
          feedback: 'Genesis and Exodus are both in the Pentateuch.',
          isNovelPattern: false,
          judgeTier: 'exact',
          finished: true,
          summary: {
            totalRounds: 2,
            correctCount: 1,
            partialCount: 0,
            incorrectCount: 1,
            totalScore: 50,
            maxStreak: 1,
            hintsUsed: 1,
            mode: 'ladder',
            lang: 'en'
          }
        })
      }
      return jsonResponse({}, 404)
    })
    vi.stubGlobal('fetch', fetchMock)

    const router = makeRouter()
    await router.isReady()

    const wrapper = track(mount(OddOneOutScreen, {
      global: { plugins: [router, i18n] }
    }))
    await flushPromises()

    await wrapper.find('[data-testid="odd-start-btn"]').trigger('click')
    await flushPromises()

    expect(wrapper.find('[data-testid="odd-playing"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="odd-round-progress"]').text()).toContain('1 / 2')
    expect(wrapper.find('[data-testid="odd-lang-en"]').exists()).toBe(false)

    await wrapper.find('[data-testid="odd-hint-btn"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="odd-hint-banner"]').text()).toContain('Twelve Apostles')

    await wrapper.find('[data-testid="odd-item-2"]').trigger('click')
    await flushPromises()

    expect(wrapper.find('[data-testid="odd-feedback"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="odd-verdict-label"]').text()).toBe('Correct!')
    expect(wrapper.find('[data-testid="odd-points-awarded"]').text()).toContain('+50')
    expect(wrapper.find('[data-testid="odd-refs-row"]').text()).toContain('Matthew 4:18-22')

    await wrapper.find('[data-testid="odd-next-btn"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="odd-round-progress"]').text()).toContain('2 / 2')

    await wrapper.find('[data-testid="odd-item-0"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="odd-verdict-label"]').text()).toBe('Not quite')

    await wrapper.find('[data-testid="odd-next-btn"]').trigger('click')
    await flushPromises()

    expect(wrapper.find('[data-testid="odd-finished"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="odd-final-score"]').text()).toBe('50')
    expect(wrapper.find('[data-testid="odd-accuracy-breakdown"]').text()).toContain('1 correct · 0 partial · 1 incorrect')
  })

  it('supports expert mode with AI judge free-text reason, novel pattern badge, and other solutions', async () => {
    const fetchMock = vi.fn(async (url, opts = {}) => {
      if (url.startsWith('/solo/builtin/odd-one-out/meta')) return jsonResponse(META_BY_LANG.en)
      if (url === '/solo/builtin/odd-one-out/sessions' && opts.method === 'POST') {
        return jsonResponse({
          sessionId: 'sess-exp',
          sessionToken: 'tok-exp',
          lang: 'en',
          translation: 'KJV',
          mode: 'expert',
          totalRounds: 1,
          aiJudgeEnabled: true,
          round: {
            roundIndex: 0,
            totalRounds: 1,
            puzzleId: 'exp-1',
            difficulty: 'expert',
            category: 'people',
            mode: 'open_reason',
            items: ['David', 'Elijah', 'Jonah'],
            hasHint: false,
            fallbackReasons: [
              { index: 0, text: 'Elijah and Jonah were prophets, while David was a king.' }
            ]
          }
        }, 201)
      }
      if (url === '/solo/builtin/odd-one-out/sessions/sess-exp/answer' && opts.method === 'POST') {
        const body = JSON.parse(opts.body)
        expect(body.selectedIndex).toBe(2)
        expect(body.reasonText).toBe('David and Elijah were never swallowed by a great fish.')
        return jsonResponse({
          roundIndex: 0,
          verdict: 'correct',
          pointsAwarded: 500,
          totalScore: 500,
          streak: 1,
          chosenIndex: 2,
          chosenItem: 'Jonah',
          matchedSolution: {
            oddIndex: 2,
            oddItem: 'Jonah',
            commonTrait: 'Novel pattern',
            explanation: 'Valid distinction regarding Jonah being swallowed by a great fish.',
            refs: ['Jonah 1:17']
          },
          allSolutions: [
            {
              oddIndex: 0,
              oddItem: 'David',
              commonTrait: 'Prophets who did not rule as king',
              explanation: 'Elijah and Jonah served strictly as prophets.',
              refs: ['1 Kings 17:1', 'Jonah 1:1']
            }
          ],
          feedback: 'Valid distinction regarding Jonah being swallowed by a great fish.',
          isNovelPattern: true,
          judgeTier: 'gemini',
          finished: true,
          summary: {
            totalRounds: 1,
            correctCount: 1,
            partialCount: 0,
            incorrectCount: 0,
            totalScore: 500,
            maxStreak: 1,
            hintsUsed: 0,
            mode: 'expert',
            lang: 'en'
          }
        })
      }
      return jsonResponse({}, 404)
    })
    vi.stubGlobal('fetch', fetchMock)

    const router = makeRouter()
    await router.isReady()

    const wrapper = track(mount(OddOneOutScreen, {
      global: { plugins: [router, i18n] }
    }))
    await flushPromises()

    await wrapper.find('[data-testid="odd-mode-expert"]').trigger('click')
    await wrapper.find('[data-testid="odd-start-btn"]').trigger('click')
    await flushPromises()

    // Clicking an item in expert mode selects it without auto-submitting
    await wrapper.find('[data-testid="odd-item-2"]').trigger('click')
    expect(wrapper.find('[data-testid="odd-feedback"]').exists()).toBe(false)

    await wrapper.find('[data-testid="odd-reason-input"]').setValue('David and Elijah were never swallowed by a great fish.')
    await wrapper.find('[data-testid="odd-submit-btn"]').trigger('click')
    await flushPromises()

    expect(wrapper.find('[data-testid="odd-feedback"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="odd-novel-badge"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="odd-other-solutions"]').text()).toContain('Prophets who did not rule as king')
  })

  it('supports expert mode fallback 4-choice reason picker when aiJudgeEnabled is false', async () => {
    const fetchMock = vi.fn(async (url, opts = {}) => {
      if (url.startsWith('/solo/builtin/odd-one-out/meta')) {
        return jsonResponse({ ...META_BY_LANG.en, aiJudgeEnabled: false })
      }
      if (url === '/solo/builtin/odd-one-out/sessions' && opts.method === 'POST') {
        return jsonResponse({
          sessionId: 'sess-fb',
          sessionToken: 'tok-fb',
          lang: 'en',
          translation: 'KJV',
          mode: 'expert',
          totalRounds: 1,
          aiJudgeEnabled: false,
          round: {
            roundIndex: 0,
            totalRounds: 1,
            puzzleId: 'exp-2',
            difficulty: 'expert',
            category: 'people',
            mode: 'open_reason',
            items: ['David', 'Elijah', 'Jonah'],
            hasHint: false,
            fallbackReasons: [
              { index: 2, text: 'Distractor reason A' },
              { index: 0, text: 'Elijah and Jonah were prophets, not kings.' },
              { index: 3, text: 'Distractor reason B' },
              { index: 1, text: 'Distractor reason C' }
            ]
          }
        }, 201)
      }
      if (url === '/solo/builtin/odd-one-out/sessions/sess-fb/answer' && opts.method === 'POST') {
        const body = JSON.parse(opts.body)
        expect(body.selectedIndex).toBe(0)
        expect(body.selectedReasonIndex).toBe(0)
        return jsonResponse({
          roundIndex: 0,
          verdict: 'correct',
          pointsAwarded: 400,
          totalScore: 400,
          streak: 1,
          chosenIndex: 0,
          chosenItem: 'David',
          allSolutions: [],
          feedback: 'Elijah and Jonah were prophets, not kings.',
          isNovelPattern: false,
          judgeTier: 'fallback',
          finished: true,
          summary: {
            totalRounds: 1,
            correctCount: 1,
            partialCount: 0,
            incorrectCount: 0,
            totalScore: 400,
            maxStreak: 1,
            hintsUsed: 0,
            mode: 'expert',
            lang: 'en'
          }
        })
      }
      return jsonResponse({}, 404)
    })
    vi.stubGlobal('fetch', fetchMock)

    const router = makeRouter()
    await router.isReady()

    const wrapper = track(mount(OddOneOutScreen, {
      global: { plugins: [router, i18n] }
    }))
    await flushPromises()

    await wrapper.find('[data-testid="odd-mode-expert"]').trigger('click')
    await wrapper.find('[data-testid="odd-start-btn"]').trigger('click')
    await flushPromises()

    expect(wrapper.find('[data-testid="odd-reason-input"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="odd-fallback-box"]').exists()).toBe(true)

    await wrapper.find('[data-testid="odd-item-0"]').trigger('click')
    await wrapper.find('[data-testid="odd-reason-option-1"]').trigger('click')
    await wrapper.find('[data-testid="odd-submit-btn"]').trigger('click')
    await flushPromises()

    expect(wrapper.find('[data-testid="odd-feedback"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="odd-verdict-label"]').text()).toBe('Correct!')
  })
})
