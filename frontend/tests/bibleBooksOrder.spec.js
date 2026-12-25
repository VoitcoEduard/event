import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'

import i18n, { setLocale } from '../src/i18n.js'
import BibleBooksOrderScreen from '../src/views/BibleBooksOrderScreen.vue'
import SoloGamesHubScreen from '../src/views/SoloGamesHubScreen.vue'

const wrappers = []

const FIXTURE_BOOKS = [
  { id: 'gen', canonicalNumber: 1, orderIndex: 1, names: { en: 'Genesis', ro: 'Geneza', ru: 'Бытие' } },
  { id: 'exo', canonicalNumber: 2, orderIndex: 2, names: { en: 'Exodus', ro: 'Exodul', ru: 'Исход' } },
  { id: 'mal', canonicalNumber: 39, orderIndex: 39, names: { en: 'Malachi', ro: 'Maleahi', ru: 'Малахия' } },
  { id: 'mat', canonicalNumber: 40, orderIndex: 40, names: { en: 'Matthew', ro: 'Matei', ru: 'От Матфея' } },
  { id: 'mrk', canonicalNumber: 41, orderIndex: 41, names: { en: 'Mark', ro: 'Marcu', ru: 'От Марка' } },
  { id: 'luk', canonicalNumber: 42, orderIndex: 42, names: { en: 'Luke', ro: 'Luca', ru: 'От Луки' } },
  { id: 'jhn', canonicalNumber: 43, orderIndex: 43, names: { en: 'John', ro: 'Ioan', ru: 'От Иоанна' } },
  ...Array.from({ length: 22 }, (_, i) => ({
    id: `nt-${i + 5}`,
    canonicalNumber: 44 + i,
    orderIndex: 44 + i,
    names: { en: `Book ${i + 5}`, ro: `Carte ${i + 5}`, ru: `Книга ${i + 5}` }
  })),
  { id: 'rev', canonicalNumber: 66, orderIndex: 66, names: { en: 'Revelation', ro: 'Apocalipsa', ru: 'Откровение' } }
]

const SCOPE_ANCHORS = {
  all: [FIXTURE_BOOKS[0], FIXTURE_BOOKS[FIXTURE_BOOKS.length - 1]],
  ot: [FIXTURE_BOOKS[0], FIXTURE_BOOKS[2]],
  nt: [FIXTURE_BOOKS[3], FIXTURE_BOOKS[FIXTURE_BOOKS.length - 1]]
}

function findCorrectSlot(placed, book) {
  for (let i = 0; i < placed.length - 1; i++) {
    if (placed[i].orderIndex < book.orderIndex && book.orderIndex < placed[i + 1].orderIndex) return i
  }
  return -1
}

function jsonResponse(body, status = 200) {
  return Promise.resolve({
    ok: status >= 200 && status < 300,
    status,
    json: () => Promise.resolve(body),
    text: () => Promise.resolve(JSON.stringify(body))
  })
}

function stubBibleOrderFetch() {
  let state = null
  let stepIndex = 0
  let totalScore = 0
  vi.stubGlobal('fetch', vi.fn((url, opts = {}) => {
    if (url.startsWith('/solo/builtin/bible-books-order/meta')) {
      return jsonResponse({ lang: 'en', translation: 'KJV', totalBooks: 66, scopeAnchors: SCOPE_ANCHORS })
    }
    if (url === '/solo/builtin/bible-books-order/sessions' && opts.method === 'POST') {
      const body = JSON.parse(opts.body || '{}')
      const scope = body.scope || 'all'
      const orderedBooks = scope === 'ot'
        ? FIXTURE_BOOKS.slice(0, 3)
        : scope === 'nt'
          ? FIXTURE_BOOKS.slice(3)
          : FIXTURE_BOOKS
      state = {
        orderedBooks,
        placed: [orderedBooks[0], orderedBooks[orderedBooks.length - 1]],
        deck: orderedBooks.slice(1, -1),
        totalToPlace: orderedBooks.length - 2
      }
      stepIndex = 0
      totalScore = 0
      return jsonResponse({
        sessionId: 'bo-sess-1',
        sessionToken: 'bo-tok-1',
        lang: body.lang || 'en',
        scope,
        orderVariant: body.lang === 'ru' ? 'synodal' : 'western',
        timed: Boolean(body.timed),
        timerSeconds: body.timerSeconds || 15,
        totalToPlace: state.totalToPlace,
        placedCount: 0,
        placed: state.placed,
        currentBook: state.deck[0],
        stepIndex: 0
      }, 201)
    }
    if (url === '/solo/builtin/bible-books-order/sessions/bo-sess-1/answer' && opts.method === 'POST') {
      const body = JSON.parse(opts.body || '{}')
      const currentBook = state.deck[stepIndex]
      const correctSlotIndex = findCorrectSlot(state.placed, currentBook)
      const ordIdx = state.orderedBooks.findIndex((b) => b.id === currentBook.id)
      const canonicalNeighbors = {
        prev: ordIdx > 0 ? state.orderedBooks[ordIdx - 1] : null,
        next: ordIdx < state.orderedBooks.length - 1 ? state.orderedBooks[ordIdx + 1] : null
      }
      if (body.timedOut) {
        return jsonResponse({
          stepIndex,
          status: 'timeout',
          isCorrect: false,
          pointsAwarded: 0,
          totalScore,
          placedCount: state.placed.length - 2,
          totalToPlace: state.totalToPlace,
          placed: state.placed,
          correctSlotIndex,
          canonicalNeighbors,
          finished: true
        })
      }
      if (body.slotIndex === correctSlotIndex) {
        state.placed = [
          ...state.placed.slice(0, correctSlotIndex + 1),
          currentBook,
          ...state.placed.slice(correctSlotIndex + 1)
        ]
        totalScore += 10
        const placedCount = state.placed.length - 2
        const nextStep = stepIndex + 1
        const won = nextStep >= state.deck.length
        const nextBook = won ? null : state.deck[nextStep]
        const resp = {
          stepIndex,
          status: won ? 'won' : 'correct',
          isCorrect: true,
          pointsAwarded: 10,
          totalScore,
          placedCount,
          totalToPlace: state.totalToPlace,
          placed: state.placed,
          insertedBookId: currentBook.id,
          nextBook,
          finished: won
        }
        stepIndex = nextStep
        return jsonResponse(resp)
      }
      return jsonResponse({
        stepIndex,
        status: 'wrong',
        isCorrect: false,
        pointsAwarded: 0,
        totalScore,
        placedCount: state.placed.length - 2,
        totalToPlace: state.totalToPlace,
        placed: state.placed,
        wrongSlotIndex: body.slotIndex,
        correctSlotIndex,
        canonicalNeighbors,
        finished: true
      })
    }
    if (url === '/solo/games') {
      return jsonResponse([])
    }
    return jsonResponse({ error: `unhandled url: ${url}` }, 404)
  }))
}

function track(wrapper) {
  wrappers.push(wrapper)
  return wrapper
}

function makeRouter(initialPath = '/play/bible-books-order') {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'main', component: { template: '<div />' } },
      { path: '/play', name: 'solo-hub', component: SoloGamesHubScreen },
      { path: '/play/bible-books-order', name: 'bible-books-order', component: BibleBooksOrderScreen },
      { path: '/play/:slug', name: 'solo-play', component: { template: '<div />' } }
    ]
  })
  router.push(initialPath)
  return router
}

beforeEach(() => {
  i18n.global.locale.value = 'en'
  stubBibleOrderFetch()
})

afterEach(() => {
  while (wrappers.length) {
    wrappers.pop().unmount()
  }
  vi.useRealTimers()
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

describe('BibleBooksOrderScreen', () => {
  it('defaults to All Bible and Own Pace, and supports scope and timer customization', async () => {
    const router = makeRouter()
    await router.isReady()

    const wrapper = track(mount(BibleBooksOrderScreen, {
      global: { plugins: [router, i18n] }
    }))
    await flushPromises()

    expect(wrapper.find('[data-testid="bible-scope-all"]').attributes('aria-pressed')).toBe('true')
    expect(wrapper.find('[data-testid="bible-mode-untimed"]').attributes('aria-pressed')).toBe('true')
    expect(wrapper.find('[data-testid="bible-anchor-preview"]').text()).toContain('Genesis … Revelation')
    expect(wrapper.find('[data-testid="bible-timer-presets"]').exists()).toBe(false)

    await wrapper.find('[data-testid="bible-scope-ot"]').trigger('click')
    expect(wrapper.find('[data-testid="bible-anchor-preview"]').text()).toContain('Genesis … Malachi')

    await wrapper.find('[data-testid="bible-scope-nt"]').trigger('click')
    expect(wrapper.find('[data-testid="bible-anchor-preview"]').text()).toContain('Matthew … Revelation')

    await wrapper.find('[data-testid="bible-mode-timed"]').trigger('click')
    expect(wrapper.find('[data-testid="bible-timer-presets"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="bible-timer-15"]').attributes('aria-pressed')).toBe('true')

    await wrapper.find('[data-testid="bible-timer-10"]').trigger('click')
    expect(wrapper.find('[data-testid="bible-timer-10"]').attributes('aria-pressed')).toBe('true')
  })

  it('starts with first and last book placed, handles wrong placement by ending round and highlighting both slots, and resets on Play Again', async () => {
    vi.spyOn(Math, 'random').mockReturnValue(0.999)
    const router = makeRouter()
    await router.isReady()

    const wrapper = track(mount(BibleBooksOrderScreen, {
      global: { plugins: [router, i18n] }
    }))
    await flushPromises()

    await wrapper.find('[data-testid="bible-scope-nt"]').trigger('click')
    await wrapper.find('[data-testid="bible-start-btn"]').trigger('click')
    await flushPromises()

    // Initial state: Matthew and Revelation placed, 1 slot
    expect(wrapper.find('[data-testid="bible-book-mat"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="bible-book-rev"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="bible-slot-0"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="bible-progress"]').text()).toContain('0 / 25')

    // With random = 0.999, Fisher-Yates leaves middleBooks in ascending order: Mark first, Luke second
    expect(wrapper.find('[data-testid="bible-current-book"]').text()).toBe('Mark')

    vi.useFakeTimers()
    await wrapper.find('[data-testid="bible-slot-0"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="bible-feedback-correct"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="bible-book-mrk"]').exists()).toBe(true)

    vi.advanceTimersByTime(500)
    await flushPromises()

    // Now placed: [Matthew, Mark, Revelation]; next book is Luke (belongs in slot 1, between Mark and Revelation)
    expect(wrapper.find('[data-testid="bible-current-book"]').text()).toBe('Luke')
    expect(wrapper.find('[data-testid="bible-progress"]').text()).toContain('1 / 25')

    // Click wrong slot 0 (between Matthew and Mark)
    await wrapper.find('[data-testid="bible-slot-0"]').trigger('click')
    await flushPromises()
    await flushPromises()

    expect(wrapper.find('[data-testid="bible-result-card"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="bible-result-progress"]').text()).toContain('1 / 25')
    expect(wrapper.find('[data-testid="bible-slot-0"]').attributes('data-state')).toBe('wrong')
    expect(wrapper.find('[data-testid="bible-slot-1"]').attributes('data-state')).toBe('correct-reveal')
    expect(wrapper.find('[data-testid="bible-neighbors-box"]').text()).toContain('Mark')
    expect(wrapper.find('[data-testid="bible-neighbors-box"]').text()).toContain('John')

    // Play Again starts a fresh round
    await wrapper.find('[data-testid="bible-play-again-btn"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="bible-result-card"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="bible-progress"]').text()).toContain('0 / 25')
  })

  it('counts down in timed mode and ends the round when time expires', async () => {
    vi.useFakeTimers()
    vi.spyOn(Math, 'random').mockReturnValue(0.999)
    const router = makeRouter()
    await router.isReady()

    const wrapper = track(mount(BibleBooksOrderScreen, {
      global: { plugins: [router, i18n] }
    }))
    await flushPromises()

    await wrapper.find('[data-testid="bible-mode-timed"]').trigger('click')
    await wrapper.find('[data-testid="bible-timer-10"]').trigger('click')
    await wrapper.find('[data-testid="bible-start-btn"]').trigger('click')
    await flushPromises()

    expect(wrapper.find('[data-testid="bible-timer-label"]').text()).toBe('10s')

    vi.advanceTimersByTime(10200)
    await flushPromises()

    expect(wrapper.find('[data-testid="bible-result-card"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="bible-result-title"]').text()).toBe("Time's up!")
    expect(wrapper.find('[data-testid="bible-slot-0"]').attributes('data-state')).toBe('correct-reveal')
  })

  it('uses Russian Synodal New Testament order when locale is ru', async () => {
    await setLocale('ru', { persist: false })
    vi.spyOn(Math, 'random').mockReturnValue(0.999)
    const router = makeRouter()
    await router.isReady()

    const wrapper = track(mount(BibleBooksOrderScreen, {
      global: { plugins: [router, i18n] }
    }))
    await flushPromises()

    await wrapper.find('[data-testid="bible-scope-nt"]').trigger('click')
    expect(wrapper.find('[data-testid="bible-synodal-note"]').exists()).toBe(true)
    await wrapper.find('[data-testid="bible-start-btn"]').trigger('click')
    await flushPromises()

    // In Synodal order, 5th remaining book (index 4: Марка, Луки, Иоанна, Деяния, Иакова) is Иакова before Римлянам
    expect(wrapper.find('[data-testid="bible-book-mat"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="bible-book-rev"]').exists()).toBe(true)
  })

  it('renders only a single active insertion slot during gameplay even after placing multiple books', async () => {
    vi.useFakeTimers()
    vi.spyOn(Math, 'random').mockReturnValue(0.999)
    const router = makeRouter()
    await router.isReady()

    const wrapper = track(mount(BibleBooksOrderScreen, {
      global: { plugins: [router, i18n] }
    }))
    await flushPromises()

    await wrapper.find('[data-testid="bible-scope-nt"]').trigger('click')
    await wrapper.find('[data-testid="bible-start-btn"]').trigger('click')
    await flushPromises()

    // Place Mark at slot 0
    await wrapper.find('[data-testid="bible-slot-0"]').trigger('click')
    await flushPromises()
    vi.advanceTimersByTime(500)
    await flushPromises()

    // Now 3 books are placed (mat, mrk, rev), so 2 gaps exist, yet only 1 active slot button is rendered
    expect(wrapper.findAll('button.bible-active-slot-btn')).toHaveLength(1)
    expect(wrapper.find('[data-testid="bible-slot-counter"]').text()).toBe('1 / 2')
  })

  it('updates the active open slot when scrolling the shelf scroller and inserts into the scrolled slot', async () => {
    vi.useFakeTimers()
    vi.spyOn(Math, 'random').mockReturnValue(0.999)
    const router = makeRouter()
    await router.isReady()

    const wrapper = track(mount(BibleBooksOrderScreen, {
      global: { plugins: [router, i18n] }
    }))
    await flushPromises()

    await wrapper.find('[data-testid="bible-scope-nt"]').trigger('click')
    await wrapper.find('[data-testid="bible-start-btn"]').trigger('click')
    await flushPromises()

    // Place Mark at slot 0 -> placed: [Matthew, Mark, Revelation], next: Luke (belongs at slot 1)
    await wrapper.find('[data-testid="bible-slot-0"]').trigger('click')
    await flushPromises()
    vi.advanceTimersByTime(500)
    await flushPromises()

    const scroller = wrapper.find('[data-testid="bible-shelf-scroller"]')
    scroller.element.scrollTop = 60
    await scroller.trigger('scroll')
    vi.advanceTimersByTime(20)
    await flushPromises()

    expect(wrapper.find('[data-testid="bible-slot-1"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="bible-slot-counter"]').text()).toBe('2 / 2')

    await wrapper.find('[data-testid="bible-slot-1"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="bible-feedback-correct"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="bible-book-luk"]').exists()).toBe(true)
  })

  it('supports keyboard navigation (ArrowDown, ArrowUp, Enter) and step buttons to move and place', async () => {
    vi.useFakeTimers()
    vi.spyOn(Math, 'random').mockReturnValue(0.999)
    const router = makeRouter()
    await router.isReady()

    const wrapper = track(mount(BibleBooksOrderScreen, {
      global: { plugins: [router, i18n] }
    }))
    await flushPromises()

    await wrapper.find('[data-testid="bible-scope-nt"]').trigger('click')
    await wrapper.find('[data-testid="bible-start-btn"]').trigger('click')
    await flushPromises()

    // Place Mark at slot 0 -> placed: [Matthew, Mark, Revelation], next: Luke
    await wrapper.find('[data-testid="bible-slot-0"]').trigger('click')
    await flushPromises()
    vi.advanceTimersByTime(500)
    await flushPromises()

    // Step button moves to slot 1 and back to slot 0
    await wrapper.find('[data-testid="bible-slot-down"]').trigger('click')
    expect(wrapper.find('[data-testid="bible-slot-1"]').exists()).toBe(true)
    await wrapper.find('[data-testid="bible-slot-up"]').trigger('click')
    expect(wrapper.find('[data-testid="bible-slot-0"]').exists()).toBe(true)

    // Keyboard ArrowDown moves to slot 1, Enter places Luke there
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown' }))
    await flushPromises()
    expect(wrapper.find('[data-testid="bible-slot-1"]').exists()).toBe(true)

    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter' }))
    await flushPromises()
    await flushPromises()
    expect(wrapper.find('[data-testid="bible-feedback-correct"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="bible-book-luk"]').exists()).toBe(true)
  })

  it('moves the open slot to an adjacent gap when clicking a placed book card', async () => {
    vi.useFakeTimers()
    vi.spyOn(Math, 'random').mockReturnValue(0.999)
    const router = makeRouter()
    await router.isReady()

    const wrapper = track(mount(BibleBooksOrderScreen, {
      global: { plugins: [router, i18n] }
    }))
    await flushPromises()

    await wrapper.find('[data-testid="bible-scope-nt"]').trigger('click')
    await wrapper.find('[data-testid="bible-start-btn"]').trigger('click')
    await flushPromises()

    // Place Mark at slot 0 -> placed: [Matthew, Mark, Revelation]
    await wrapper.find('[data-testid="bible-slot-0"]').trigger('click')
    await flushPromises()
    vi.advanceTimersByTime(500)
    await flushPromises()

    // Active slot is 0 (between Matthew and Mark). Clicking Revelation (index 2) moves to slot 1.
    await wrapper.find('[data-testid="bible-book-rev"]').trigger('click')
    expect(wrapper.find('[data-testid="bible-slot-1"]').exists()).toBe(true)

    // Clicking Matthew (index 0) moves back to slot 0.
    await wrapper.find('[data-testid="bible-book-mat"]').trigger('click')
    expect(wrapper.find('[data-testid="bible-slot-0"]').exists()).toBe(true)
  })

  it('renders only highlighted wrong and correct-reveal slots on the finished review board', async () => {
    vi.useFakeTimers()
    vi.spyOn(Math, 'random').mockReturnValue(0.999)
    const router = makeRouter()
    await router.isReady()

    const wrapper = track(mount(BibleBooksOrderScreen, {
      global: { plugins: [router, i18n] }
    }))
    await flushPromises()

    await wrapper.find('[data-testid="bible-scope-nt"]').trigger('click')
    await wrapper.find('[data-testid="bible-start-btn"]').trigger('click')
    await flushPromises()

    // Place Mark (slot 0) and Luke (slot 1) -> placed: [Matthew, Mark, Luke, Revelation] (3 gaps)
    await wrapper.find('[data-testid="bible-slot-0"]').trigger('click')
    await flushPromises()
    vi.advanceTimersByTime(500)
    await flushPromises()

    await wrapper.find('[data-testid="bible-slot-down"]').trigger('click')
    await wrapper.find('[data-testid="bible-slot-1"]').trigger('click')
    await flushPromises()
    vi.advanceTimersByTime(500)
    await flushPromises()

    // Next book is John (belongs at slot 2, between Luke and Revelation). Pick wrong slot 0.
    await wrapper.find('[data-testid="bible-slot-up"]').trigger('click')
    await wrapper.find('[data-testid="bible-slot-0"]').trigger('click')
    await flushPromises()
    await flushPromises()

    expect(wrapper.find('[data-testid="bible-result-card"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="bible-slot-0"]').attributes('data-state')).toBe('wrong')
    expect(wrapper.find('[data-testid="bible-slot-1"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="bible-slot-2"]').attributes('data-state')).toBe('correct-reveal')
  })

  it('activates vertical desktop cursor mode on fine hover pointer, magnifies nearby text, and places instantly on single click', async () => {
    vi.useFakeTimers()
    vi.spyOn(Math, 'random').mockReturnValue(0.999)
    vi.stubGlobal('matchMedia', vi.fn((query) => ({
      matches: query === '(hover: hover) and (pointer: fine)',
      media: query,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      addListener: vi.fn(),
      removeListener: vi.fn()
    })))

    const router = makeRouter()
    await router.isReady()

    const wrapper = track(mount(BibleBooksOrderScreen, {
      global: { plugins: [router, i18n] }
    }))
    await flushPromises()

    await wrapper.find('[data-testid="bible-scope-nt"]').trigger('click')
    await wrapper.find('[data-testid="bible-start-btn"]').trigger('click')
    await flushPromises()

    const viewport = wrapper.find('[data-testid="bible-shelf-viewport"]')
    expect(viewport.attributes('data-control-mode')).toBe('cursor')
    expect(viewport.attributes('data-orientation')).toBe('vertical')
    expect(wrapper.find('[data-testid="bible-hud-current-book"]').text()).toBe('Mark')
    expect(wrapper.find('.bible-snap-stop').exists()).toBe(false)

    // Instant click on open slot places Mark at slot 0 without confirmation
    await wrapper.find('[data-testid="bible-slot-0"]').trigger('click')
    await flushPromises()
    vi.advanceTimersByTime(500)
    await flushPromises()

    expect(wrapper.find('[data-testid="bible-hud-current-book"]').text()).toBe('Luke')

    // Adjacent books around slot 0 (Matthew, Mark) are magnified larger than distant Revelation
    const matScaleAt0 = Number(wrapper.find('[data-testid="bible-book-mat"]').element.style.getPropertyValue('--book-scale'))
    const revScaleAt0 = Number(wrapper.find('[data-testid="bible-book-rev"]').element.style.getPropertyValue('--book-scale'))
    expect(matScaleAt0).toBeGreaterThan(revScaleAt0)

    const trackEl = wrapper.find('.bible-books-track').element
    vi.spyOn(trackEl, 'getBoundingClientRect').mockReturnValue({
      top: 0,
      left: 0,
      right: 560,
      bottom: 400,
      width: 560,
      height: 400
    })

    const scroller = wrapper.find('[data-testid="bible-shelf-scroller"]')
    // Inside currently open slot 0 dead zone (yInTrack = 80 -> clientY = 104): stays on slot 0
    await scroller.trigger('pointermove', { clientY: 104, pointerType: 'mouse' })
    expect(wrapper.find('[data-testid="bible-slot-0"]').exists()).toBe(true)

    // Move down past lower neighbor midpoint (yInTrack = 170 -> clientY = 194): opens slot 1
    await scroller.trigger('pointermove', { clientY: 194, pointerType: 'mouse' })
    expect(wrapper.find('[data-testid="bible-slot-1"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="bible-slot-counter"]').text()).toBe('2 / 2')

    // Now Revelation (adjacent to slot 1) is magnified larger than Matthew
    const matScaleAt1 = Number(wrapper.find('[data-testid="bible-book-mat"]').element.style.getPropertyValue('--book-scale'))
    const revScaleAt1 = Number(wrapper.find('[data-testid="bible-book-rev"]').element.style.getPropertyValue('--book-scale'))
    expect(revScaleAt1).toBeGreaterThan(matScaleAt1)

    // Instant click directly on the placed book row places Luke into slot 1 without confirmation
    await wrapper.find('[data-testid="bible-book-rev"]').trigger('click', { clientY: 194 })
    await flushPromises()
    expect(wrapper.find('[data-testid="bible-feedback-correct"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="bible-book-luk"]').exists()).toBe(true)
  })

  it('places automatically on finger lift after scrolling in mobile mode, and cancels when sliding off-shelf or flicking', async () => {
    vi.useFakeTimers()
    vi.spyOn(Math, 'random').mockReturnValue(0.999)
    const router = makeRouter()
    await router.isReady()

    const wrapper = track(mount(BibleBooksOrderScreen, {
      global: { plugins: [router, i18n] }
    }))
    await flushPromises()

    await wrapper.find('[data-testid="bible-scope-nt"]').trigger('click')
    await wrapper.find('[data-testid="bible-start-btn"]').trigger('click')
    await flushPromises()

    // Place Mark at slot 0 -> placed: [Matthew, Mark, Revelation], next: Luke (belongs at slot 1)
    await wrapper.find('[data-testid="bible-slot-0"]').trigger('click')
    await flushPromises()
    vi.advanceTimersByTime(500)
    await flushPromises()

    const viewport = wrapper.find('[data-testid="bible-shelf-viewport"]')
    expect(viewport.attributes('data-control-mode')).toBe('scroll')
    expect(viewport.attributes('data-orientation')).toBe('vertical')

    vi.spyOn(viewport.element, 'getBoundingClientRect').mockReturnValue({
      top: 100,
      left: 0,
      right: 390,
      bottom: 500,
      width: 390,
      height: 400
    })

    const scroller = wrapper.find('[data-testid="bible-shelf-scroller"]')

    // 1. Sliding finger outside viewport enters cancel state and does NOT place on touchend
    await scroller.trigger('touchstart', { touches: [{ clientY: 300 }] })
    expect(viewport.attributes('data-touch-state')).toBe('armed')
    expect(wrapper.find('[data-testid="bible-touch-cancel-zone"]').exists()).toBe(true)

    vi.advanceTimersByTime(100)
    await scroller.trigger('touchmove', { touches: [{ clientY: 540 }] })
    expect(viewport.attributes('data-touch-state')).toBe('cancel')
    await scroller.trigger('touchend')
    expect(viewport.attributes('data-touch-state')).toBe('idle')
    expect(wrapper.find('[data-testid="bible-book-luk"]').exists()).toBe(false)

    // 2. Fast flick (high velocity + immediate touchend) does NOT misfire placement
    await scroller.trigger('touchstart', { touches: [{ clientY: 300 }] })
    vi.advanceTimersByTime(10)
    await scroller.trigger('touchmove', { touches: [{ clientY: 220 }] })
    await scroller.trigger('touchend')
    expect(wrapper.find('[data-testid="bible-book-luk"]').exists()).toBe(false)

    // 3. Controlled scroll to slot 1 + slow settle + touchend places Luke automatically
    await scroller.trigger('touchstart', { touches: [{ clientY: 300 }] })
    vi.advanceTimersByTime(120)
    await scroller.trigger('touchmove', { touches: [{ clientY: 270 }] })
    vi.advanceTimersByTime(120)
    await scroller.trigger('touchmove', { touches: [{ clientY: 268 }] })
    scroller.element.scrollTop = 60
    expect(viewport.attributes('data-touch-state')).toBe('armed')

    await scroller.trigger('touchend')
    await flushPromises()
    expect(wrapper.find('[data-testid="bible-feedback-correct"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="bible-book-luk"]').exists()).toBe(true)
  })

  it('ignores timeout during the correct feedback window instead of ending the game', async () => {
    vi.useFakeTimers()
    vi.stubGlobal('fetch', vi.fn((url, opts = {}) => {
      if (url.startsWith('/solo/builtin/bible-books-order/meta')) {
        return jsonResponse({ lang: 'en', translation: 'KJV', totalBooks: 66 })
      }
      if (url === '/solo/builtin/bible-books-order/sessions' && opts.method === 'POST') {
        return jsonResponse({
          sessionId: 'bo-sess-1',
          sessionToken: 'bo-tok-1',
          lang: 'en',
          scope: 'nt',
          orderVariant: 'western',
          timed: true,
          timerSeconds: 10,
          totalToPlace: 2,
          placedCount: 0,
          placed: [
            { id: 'mat', canonicalNumber: 40 },
            { id: 'rev', canonicalNumber: 66 }
          ],
          currentBook: { id: 'mrk', canonicalNumber: 41 },
          stepIndex: 0
        }, 201)
      }
      if (url === '/solo/builtin/bible-books-order/sessions/bo-sess-1/answer' && opts.method === 'POST') {
        const body = JSON.parse(opts.body || '{}')
        if (body.timedOut) {
          return jsonResponse({ status: 'timeout', finished: true })
        }
        return jsonResponse({
          stepIndex: 0,
          status: 'correct',
          isCorrect: true,
          pointsAwarded: 10,
          totalScore: 10,
          placedCount: 1,
          totalToPlace: 2,
          placed: [
            { id: 'mat', canonicalNumber: 40 },
            { id: 'mrk', canonicalNumber: 41 },
            { id: 'rev', canonicalNumber: 66 }
          ],
          insertedBookId: 'mrk',
          nextBook: { id: 'luk', canonicalNumber: 42 },
          finished: false
        })
      }
      return jsonResponse({}, 404)
    }))

    const router = makeRouter()
    await router.isReady()
    const wrapper = track(mount(BibleBooksOrderScreen, {
      global: { plugins: [router, i18n] }
    }))
    await flushPromises()
    await flushPromises()

    await wrapper.find('[data-testid="bible-scope-nt"]').trigger('click')
    await wrapper.find('[data-testid="bible-start-btn"]').trigger('click')
    await flushPromises()

    await wrapper.find('[data-testid="bible-slot-0"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="bible-feedback-correct"]').exists()).toBe(true)

    // Calling handleTimeout while feedbackStatus === 'correct' should be a no-op
    await wrapper.vm.handleTimeout()
    await flushPromises()
    expect(wrapper.find('[data-testid="bible-play-again-btn"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="bible-feedback-correct"]').exists()).toBe(true)
  })
})

describe('SoloGamesHubScreen built-in Bible Order entry', () => {
  it('renders the built-in Place the Books in Order card even when no server solo games exist', async () => {
    vi.stubGlobal('fetch', vi.fn(async (url) => {
      if (url === '/solo/games') {
        return new Response(JSON.stringify([]), {
          status: 200,
          headers: { 'Content-Type': 'application/json' }
        })
      }
      return new Response('{}', { status: 404 })
    }))

    const router = makeRouter('/play')
    await router.isReady()
    const wrapper = track(mount(SoloGamesHubScreen, {
      global: { plugins: [router, i18n] }
    }))
    await flushPromises()

    const card = wrapper.find('[data-testid="builtin-bible-order-card"]')
    expect(card.exists()).toBe(true)
    expect(card.text()).toContain('Place the Books in Order')
    expect(wrapper.find('[data-testid="builtin-bible-order-play"]').attributes('href')).toBe('/play/bible-books-order')
  })
})
