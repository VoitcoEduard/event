import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'

import i18n from '../src/i18n.js'
import AppDialogHost from '../src/components/AppDialogHost.vue'
import ContinueVerseScreen from '../src/views/ContinueVerseScreen.vue'
import SoloGamesHubScreen from '../src/views/SoloGamesHubScreen.vue'

const wrappers = []

function track(wrapper) {
  wrappers.push(wrapper)
  return wrapper
}

function makeRouter(initialPath = '/play/continue-verse') {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'main', component: { template: '<div />' } },
      { path: '/play', name: 'solo-hub', component: SoloGamesHubScreen },
      { path: '/play/continue-verse', name: 'bible-continue-verse', component: ContinueVerseScreen },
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
    totalItems: 60,
    counts: { easy: 20, medium: 20, hard: 20, total: 60 },
    modes: ['ladder', 'easy', 'medium', 'hard']
  },
  ru: {
    lang: 'ru',
    translation: 'Синодальный',
    aiJudgeEnabled: true,
    totalItems: 60,
    counts: { easy: 20, medium: 20, hard: 20, total: 60 },
    modes: ['ladder', 'easy', 'medium', 'hard']
  },
  ro: {
    lang: 'ro',
    translation: 'Cornilescu',
    aiJudgeEnabled: false,
    totalItems: 60,
    counts: { easy: 20, medium: 20, hard: 20, total: 60 },
    modes: ['ladder', 'easy', 'medium', 'hard']
  }
}

beforeEach(() => {
  i18n.global.locale.value = 'en'
})

afterEach(() => {
  while (wrappers.length) {
    wrappers.pop().unmount()
  }
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

describe('SoloGamesHubScreen Continue the Verse card', () => {
  it('displays the Continue the Verse card and links to /play/continue-verse', async () => {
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

    const card = wrapper.find('[data-testid="builtin-continue-verse-card"]')
    expect(card.exists()).toBe(true)
    const link = wrapper.find('[data-testid="builtin-continue-verse-play"]')
    expect(link.exists()).toBe(true)
    expect(link.attributes('href')).toBe('/play/continue-verse')
  })
})

describe('ContinueVerseScreen', () => {
  it('renders setup translation badge, 4 mode cards, AI judge badge, and switches language cleanly', async () => {
    const fetchMock = vi.fn(async (url) => {
      if (url.startsWith('/solo/builtin/continue-verse/meta?lang=ru')) return jsonResponse(META_BY_LANG.ru)
      if (url.startsWith('/solo/builtin/continue-verse/meta?lang=ro')) return jsonResponse(META_BY_LANG.ro)
      if (url.startsWith('/solo/builtin/continue-verse/meta')) return jsonResponse(META_BY_LANG.en)
      return jsonResponse({}, 404)
    })
    vi.stubGlobal('fetch', fetchMock)

    const router = makeRouter()
    await router.isReady()

    const wrapper = track(mount(ContinueVerseScreen, {
      global: { plugins: [router, i18n] }
    }))
    await flushPromises()

    expect(wrapper.find('.sg-translation-badge').text()).toContain('KJV')
    expect(wrapper.findAll('.sg-translation-badge')).toHaveLength(1)
    expect(wrapper.find('.sg-meta-count').text()).toContain('60')
    expect(wrapper.findAll('.sg-meta-count')).toHaveLength(1)
    expect(wrapper.find('.sg-judge-badge').text()).toContain('AI Semantic Judge Active')
    expect(wrapper.findAll('.sg-judge-badge')).toHaveLength(1)
    expect(wrapper.find('[data-testid="cv-mode-ladder"]').attributes('aria-pressed')).toBe('true')
    expect(wrapper.find('[data-testid="cv-mode-easy"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="cv-mode-medium"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="cv-mode-hard"]').exists()).toBe(true)

    await wrapper.find('[data-testid="cv-mode-hard"]').trigger('click')
    expect(wrapper.find('[data-testid="cv-mode-hard"]').attributes('aria-pressed')).toBe('true')

    await wrapper.find('[data-testid="cv-lang-ru"]').trigger('click')
    await vi.waitFor(() => {
      expect(wrapper.find('.sg-translation-badge').text()).toContain('Синодальный')
    })

    await wrapper.find('[data-testid="cv-lang-ro"]').trigger('click')
    await vi.waitFor(() => {
      expect(wrapper.find('.sg-translation-badge').text()).toContain('Cornilescu')
    })
    expect(wrapper.find('.sg-judge-badge').text()).toContain('Evaluare Locală')
  })

  it('plays choice rounds with keyboard shortcuts 1-4, medium hint, hard free-text with wordDiff, and final summary', async () => {
    const fetchMock = vi.fn(async (url, opts = {}) => {
      if (url.startsWith('/solo/builtin/continue-verse/meta')) return jsonResponse(META_BY_LANG.en)

      if (url === '/solo/builtin/continue-verse/sessions' && opts.method === 'POST') {
        return jsonResponse({
          sessionId: 'cv-sess-1',
          sessionToken: 'cv-tok-1',
          lang: 'en',
          translation: 'KJV',
          mode: 'ladder',
          totalRounds: 3,
          aiJudgeEnabled: true,
          round: {
            roundIndex: 0,
            totalRounds: 3,
            difficulty: 'easy',
            category: 'gospels',
            inputMode: 'choice',
            prompt: 'For God so loved the world, that he gave his only begotten Son,',
            suffix: '',
            ref: 'John 3:16',
            hasHint: false,
            options: [
              { index: 0, text: 'that whosoever believeth in him should not perish, but have everlasting life.' },
              { index: 1, text: 'and he shall lead them beside the still waters.' },
              { index: 2, text: 'for the Lord knoweth the way of the righteous.' },
              { index: 3, text: 'and his mercy endureth for ever.' }
            ]
          }
        }, 201)
      }

      if (url === '/solo/builtin/continue-verse/sessions/cv-sess-1/hint' && opts.method === 'POST') {
        expect(opts.headers['X-Solo-Session-Token']).toBe('cv-tok-1')
        const body = JSON.parse(opts.body)
        if (body.roundIndex === 1) {
          return jsonResponse({
            roundIndex: 1,
            ref: 'Psalm 23:1',
            hint: 'A shepherd psalm of David.',
            maskedText: '',
            pointsMultiplier: 0.5
          })
        }
        return jsonResponse({
          roundIndex: 2,
          ref: 'Proverbs 3:5',
          hint: 'Trusting God rather than your own understanding.',
          maskedText: 'a___ l___ n__ u___ t____ o__ u____________.',
          pointsMultiplier: 0.5
        })
      }

      if (url === '/solo/builtin/continue-verse/sessions/cv-sess-1/answer' && opts.method === 'POST') {
        expect(opts.headers['X-Solo-Session-Token']).toBe('cv-tok-1')
        const body = JSON.parse(opts.body)

        if (body.roundIndex === 0) {
          expect(body.selectedIndex).toBe(0)
          return jsonResponse({
            roundIndex: 0,
            inputMode: 'choice',
            verdict: 'correct',
            pointsAwarded: 100,
            streakBonus: 0,
            totalScore: 100,
            streak: 1,
            maxStreak: 1,
            selectedIndex: 0,
            correctIndex: 0,
            prompt: 'For God so loved the world, that he gave his only begotten Son,',
            missing: 'that whosoever believeth in him should not perish, but have everlasting life.',
            suffix: '',
            ref: 'John 3:16',
            context: 'Jesus speaking to Nicodemus about God’s love.',
            finished: false,
            nextRound: {
              roundIndex: 1,
              totalRounds: 3,
              difficulty: 'medium',
              category: 'psalms',
              inputMode: 'choice',
              prompt: 'The LORD is my shepherd;',
              suffix: '',
              ref: '',
              hasHint: true,
              options: [
                { index: 0, text: 'I shall not fear.' },
                { index: 1, text: 'I shall not want.' },
                { index: 2, text: 'my cup runneth over.' },
                { index: 3, text: 'he restoreth my soul.' }
              ]
            }
          })
        }

        if (body.roundIndex === 1) {
          expect(body.selectedIndex).toBe(1)
          return jsonResponse({
            roundIndex: 1,
            inputMode: 'choice',
            verdict: 'correct',
            pointsAwarded: 75,
            streakBonus: 25,
            totalScore: 200,
            streak: 2,
            maxStreak: 2,
            selectedIndex: 1,
            correctIndex: 1,
            prompt: 'The LORD is my shepherd;',
            missing: 'I shall not want.',
            suffix: '',
            ref: 'Psalm 23:1',
            context: 'Opening verse of Psalm 23.',
            finished: false,
            nextRound: {
              roundIndex: 2,
              totalRounds: 3,
              difficulty: 'hard',
              category: 'proverbs',
              inputMode: 'type',
              prompt: 'Trust in the LORD with all thine heart;',
              suffix: '',
              ref: '',
              hasHint: true,
              wordCount: 7
            }
          })
        }

        expect(body.typedText).toBe('and lean not unto your own understanding.')
        return jsonResponse({
          roundIndex: 2,
          inputMode: 'type',
          verdict: 'partial',
          pointsAwarded: 63,
          streakBonus: 0,
          totalScore: 263,
          streak: 2,
          maxStreak: 2,
          typedText: body.typedText,
          similarity: 0.78,
          judgeTier: 'fuzzy',
          wordDiff: [
            { word: 'and', status: 'matched' },
            { word: 'lean', status: 'matched' },
            { word: 'not', status: 'matched' },
            { word: 'unto', status: 'matched' },
            { word: 'thine', status: 'close' },
            { word: 'own', status: 'matched' },
            { word: 'understanding.', status: 'matched' }
          ],
          prompt: 'Trust in the LORD with all thine heart;',
          missing: 'and lean not unto thine own understanding.',
          suffix: '',
          ref: 'Proverbs 3:5',
          context: 'A call to wholehearted trust in God.',
          finished: true,
          finalSummary: {
            totalScore: 263,
            correctCount: 2,
            partialCount: 1,
            incorrectCount: 0,
            totalRounds: 3,
            accuracy: 83,
            maxStreak: 2,
            hintsUsed: 2,
            mode: 'ladder',
            lang: 'en',
            history: [
              {
                prompt: 'For God so loved the world, that he gave his only begotten Son,',
                missing: 'that whosoever believeth in him should not perish, but have everlasting life.',
                suffix: '',
                ref: 'John 3:16',
                difficulty: 'easy',
                inputMode: 'choice',
                verdict: 'correct',
                userAnswer: 'that whosoever believeth in him should not perish, but have everlasting life.',
                pointsAwarded: 100,
                context: 'Jesus speaking to Nicodemus about God’s love.'
              },
              {
                prompt: 'The LORD is my shepherd;',
                missing: 'I shall not want.',
                suffix: '',
                ref: 'Psalm 23:1',
                difficulty: 'medium',
                inputMode: 'choice',
                verdict: 'correct',
                userAnswer: 'I shall not want.',
                pointsAwarded: 100,
                context: 'Opening verse of Psalm 23.'
              },
              {
                prompt: 'Trust in the LORD with all thine heart;',
                missing: 'and lean not unto thine own understanding.',
                suffix: '',
                ref: 'Proverbs 3:5',
                difficulty: 'hard',
                inputMode: 'type',
                verdict: 'partial',
                userAnswer: 'and lean not unto your own understanding.',
                pointsAwarded: 63,
                context: 'A call to wholehearted trust in God.'
              }
            ]
          }
        })
      }

      return jsonResponse({}, 404)
    })
    vi.stubGlobal('fetch', fetchMock)

    const router = makeRouter()
    await router.isReady()

    track(mount(AppDialogHost, { attachTo: document.body, global: { plugins: [i18n] } }))
    const wrapper = track(mount(ContinueVerseScreen, {
      attachTo: document.body,
      global: { plugins: [router, i18n] }
    }))
    await flushPromises()

    await wrapper.find('[data-testid="cv-start-btn"]').trigger('click')
    await flushPromises()

    // Round 1 (easy choice): ref visible, no hint button, keyboard shortcut "1" submits option 0
    expect(wrapper.find('[data-testid="cv-ref-badge"]').text()).toContain('John 3:16')
    expect(wrapper.find('[data-testid="cv-hint-btn"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="cv-blank-slot"]').text()).toContain('…')

    window.dispatchEvent(new KeyboardEvent('keydown', { key: '1' }))
    await flushPromises()

    expect(wrapper.find('[data-testid="cv-verdict-label"]').text()).toBe('Correct!')
    expect(wrapper.find('[data-testid="cv-blank-slot"]').text()).toContain('everlasting life')
    expect(wrapper.find('[data-testid="cv-context"]').text()).toContain('Nicodemus')

    // Advance with Enter key
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter' }))
    await flushPromises()

    // Round 2 (medium choice): ref hidden until hint, request hint, then select option 2
    expect(wrapper.find('[data-testid="cv-ref-badge"]').exists()).toBe(false)
    await wrapper.find('[data-testid="cv-hint-btn"]').trigger('click')
    await flushPromises()

    expect(wrapper.find('[data-testid="cv-ref-badge"]').text()).toContain('Psalm 23:1')
    expect(wrapper.find('[data-testid="cv-hint-banner"]').text()).toContain('shepherd psalm of David')

    await wrapper.find('[data-testid="cv-option-1"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="cv-streak-bonus"]').text()).toContain('+25')

    await wrapper.find('[data-testid="cv-next-btn"]').trigger('click')
    await flushPromises()

    // Round 3 (hard type): wordCount cue, hint with maskedText, textarea input ignores global shortcut
    expect(wrapper.find('[data-testid="cv-word-count"]').text()).toContain('7')
    await wrapper.find('[data-testid="cv-hint-btn"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="cv-hint-masked"]').text()).toContain('a___ l___')

    const textarea = wrapper.find('[data-testid="cv-typed-input"]')
    textarea.element.focus()
    textarea.element.dispatchEvent(new KeyboardEvent('keydown', { key: '1', bubbles: true }))
    await textarea.setValue('and lean not unto your own understanding.')
    expect(wrapper.find('[data-testid="cv-char-counter"]').text()).toContain('41 / 400')

    await wrapper.find('[data-testid="cv-type-form"]').trigger('submit')
    await flushPromises()

    expect(wrapper.find('[data-testid="cv-verdict-label"]').text()).toBe('Partially Correct')
    const diffChips = wrapper.findAll('[data-testid="cv-word-diff"] .cv-diff-chip')
    expect(diffChips.length).toBe(7)
    expect(diffChips[4].classes()).toContain('is-close')

    await wrapper.find('[data-testid="cv-next-btn"]').trigger('click')
    await flushPromises()

    // Finished phase
    expect(wrapper.find('[data-testid="cv-finished"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="cv-final-score"]').text()).toBe('263')
    expect(wrapper.find('[data-testid="cv-accuracy"]').text()).toBe('83%')
    expect(wrapper.find('[data-testid="cv-max-streak"]').text()).toBe('2')
    expect(wrapper.findAll('[data-testid="cv-history"] .cv-history-item').length).toBe(3)

    await wrapper.find('[data-testid="cv-change-mode-btn"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="cv-setup"]').exists()).toBe(false)
    expect(document.body.querySelector('.app-dialog')).not.toBeNull()
    document.body.querySelector('.app-dialog-btn--danger').click()
    await flushPromises()
    expect(wrapper.find('[data-testid="cv-setup"]').exists()).toBe(true)
  })
})
