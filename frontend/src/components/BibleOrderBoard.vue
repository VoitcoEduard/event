<template>
  <div
    class="bible-board"
    :class="{ 'is-playing': !revealNumbers, 'is-review': revealNumbers }"
    :data-control-mode="controlMode"
    data-orientation="vertical"
  >
    <!-- Playing Mode: Minimal HUD + Vertical Typographic List + Footer -->
    <template v-if="!revealNumbers">
      <div class="bible-dock" data-testid="bible-dock">
        <div class="bible-dock__hud">
          <span class="bible-dock__progress" data-testid="bible-progress">
            {{ $t('solo.bible_order.progress_label', { placed: placedCount, total: totalToPlace }) }}
          </span>

          <span
            v-if="isCursorMode && currentBook"
            class="bible-hud-book"
            :class="{ 'is-correct-flash': status === 'correct' }"
            data-testid="bible-hud-current-book"
          >
            <AppIcon name="book" :size="14" />
            <span class="bible-hud-book__name">{{ bookTitle(currentBook) }}</span>
          </span>

          <button
            type="button"
            class="bible-dock__quit"
            @click="$emit('quit')"
          >
            <AppIcon name="logOut" :size="15" />
            <span>{{ $t('solo.bible_order.quit_round') }}</span>
          </button>
        </div>

        <div class="bible-progress-bar" aria-hidden="true">
          <div
            class="bible-progress-bar__fill"
            :style="{ width: `${progressPercent}%` }"
          ></div>
        </div>

        <div
          v-if="timed && (status === 'playing' || status === 'correct')"
          class="bible-timer"
          role="timer"
          :aria-label="$t('solo.play.time_remaining')"
        >
          <div class="bible-timer__track">
            <div
              class="bible-timer__fill"
              :class="{ 'is-warning': timerPercent <= 30, 'is-danger': timerPercent <= 15 }"
              :style="{ width: `${timerPercent}%` }"
            ></div>
          </div>
          <span class="bible-timer__label" data-testid="bible-timer-label">
            {{ Math.ceil(Math.max(0, timeRemaining)) }}s
          </span>
        </div>
      </div>

      <!-- Unified Vertical Typographic List Viewport (Desktop Cursor + Mobile Touch) -->
      <div
        ref="viewportRef"
        class="bible-shelf-viewport"
        :class="[
          isCursorMode ? 'is-cursor-mode' : 'is-scroll-mode',
          !isCursorMode ? `is-touch-${touchDropState}` : ''
        ]"
        :data-control-mode="controlMode"
        data-orientation="vertical"
        :data-touch-state="!isCursorMode ? touchDropState : undefined"
        data-testid="bible-shelf-viewport"
      >
        <!-- Edge Auto-Scroll Indicators (Touch Long Lists) -->
        <div
          v-if="!isCursorMode && edgeAutoScrollDir !== 0"
          class="bible-edge-scroll-indicator"
          :class="edgeAutoScrollDir < 0 ? 'is-top' : 'is-bottom'"
          aria-hidden="true"
        >
          <AppIcon :name="edgeAutoScrollDir < 0 ? 'chevronUp' : 'chevronDown'" :size="18" />
        </div>

        <div
          ref="scrollerRef"
          class="bible-shelf-scroller"
          :class="{ 'more-start': hasMoreStart, 'more-end': hasMoreEnd }"
          data-testid="bible-shelf-scroller"
          role="region"
          :aria-label="$t('solo.bible_order.shelf_region_label')"
          tabindex="0"
          @pointerdown="onShelfPointerDown"
          @pointermove="onShelfPointerMove"
          @pointerleave="onShelfPointerLeave"
        >
          <div class="bible-v-stage">
            <!-- Layer 1: Snap Stops (Touch Scroll Mode only) -->
            <div v-if="!isCursorMode" class="bible-snap-track" aria-hidden="true">
              <div
                v-for="slotIdx in slotIndices"
                :key="`snap-${slotIdx}`"
                :ref="(el) => setSnapStopRef(slotIdx, el)"
                class="bible-snap-stop"
                :data-slot-index="slotIdx"
              ></div>
            </div>

            <!-- Layer 2: Placed Books (Cardless Typographic Dial with Continuous Magnification) -->
            <ol
              ref="booksTrackRef"
              class="bible-books-track"
              :aria-label="$t('solo.bible_order.title')"
            >
              <li
                v-for="(book, index) in placed"
                :key="book.id"
                :ref="(el) => setBookEdgeRef(index, el)"
                class="bible-book-row"
                :class="[
                  book.testament === 'ot' ? 'is-ot' : 'is-nt',
                  {
                    'is-anchor': index === 0 || index === placed.length - 1,
                    'is-neighbor-above': index === activeSlotIndex,
                    'is-neighbor-below': index === activeSlotIndex + 1,
                    'is-just-placed': book.id === lastInsertedBookId
                  }
                ]"
                :style="rowDialStyle(index)"
                :data-testid="`bible-book-${book.id}`"
                @click="onBookClick($event, index)"
              >
                <span class="bible-book-row__content">
                  <span class="bible-book-row__dot" aria-hidden="true"></span>
                  <span class="bible-book-row__name">{{ bookTitle(book) }}</span>
                  <span v-if="index === 0" class="bible-anchor-tag">
                    {{ $t('solo.bible_order.anchor_first') }}
                  </span>
                  <span v-else-if="index === placed.length - 1" class="bible-anchor-tag">
                    {{ $t('solo.bible_order.anchor_last') }}
                  </span>
                  <span v-if="book.id === lastInsertedBookId" class="bible-placed-mark" aria-hidden="true">
                    <AppIcon name="check" :size="14" />
                  </span>
                </span>
              </li>
            </ol>

            <!-- Layer 3: Highlighted Insertion Focal Line (Sticky Center on Touch / Smooth Dial on Desktop) -->
            <div class="bible-lens-track">
              <div
                :class="isCursorMode ? 'bible-cursor-lens' : 'bible-lens-sticky'"
                :style="isCursorMode ? { transform: `translate3d(0, ${cursorLensY}px, 0)` } : undefined"
              >
                <button
                  v-if="currentBook"
                  ref="activeSlotBtnRef"
                  type="button"
                  class="bible-active-slot-btn"
                  :class="{
                    'is-scrolling': !isCursorMode && isScrolling && status === 'playing',
                    'is-touch-armed': !isCursorMode && touchDropState === 'armed' && status === 'playing',
                    'is-touch-scrolling': !isCursorMode && touchDropState === 'scrolling' && status === 'playing',
                    'is-touch-cancel': !isCursorMode && touchDropState === 'cancel' && status === 'playing',
                    'is-correct-flash': status === 'correct'
                  }"
                  :data-testid="`bible-slot-${activeSlotIndex}`"
                  :data-slot-index="activeSlotIndex"
                  :data-state="slotState(activeSlotIndex)"
                  :data-touch-state="!isCursorMode ? touchDropState : undefined"
                  :disabled="status !== 'playing'"
                  :aria-label="activeSlotAriaLabel"
                  @click="onActiveSlotClick($event)"
                >
                  <span class="bible-active-slot-btn__rule" aria-hidden="true"></span>

                  <span class="bible-active-slot-btn__center">
                    <span
                      v-if="status === 'correct'"
                      class="bible-feedback-inline"
                      data-testid="bible-feedback-correct"
                    >
                      <AppIcon name="check" :size="15" />
                      <span>{{ bookTitle(currentBook) }}</span>
                    </span>
                    <span
                      v-else
                      class="bible-active-slot-btn__title"
                      data-testid="bible-current-book"
                    >
                      {{ bookTitle(currentBook) }}
                    </span>
                  </span>

                  <span class="bible-active-slot-btn__rule" aria-hidden="true"></span>
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Minimal Footer -->
      <div class="bible-shelf-footer">
        <div
          v-if="!isCursorMode && touchDropState !== 'idle'"
          class="bible-touch-cancel-zone"
          :class="{ 'is-cancel-active': touchDropState === 'cancel' }"
          data-testid="bible-touch-cancel-zone"
        >
          <AppIcon name="x" :size="15" />
          <span>
            {{
              touchDropState === 'cancel'
                ? $t('solo.bible_order.release_to_cancel')
                : $t('solo.bible_order.drag_here_to_cancel')
            }}
          </span>
        </div>

        <template v-else>
          <div class="bible-shelf-footer__info">
            <span class="bible-shelf-footer__hint">
              {{
                slotCount <= 1
                  ? $t('solo.bible_order.tap_to_place_hint')
                  : isCursorMode
                    ? $t('solo.bible_order.hover_hint')
                    : $t('solo.bible_order.mobile_release_hint')
              }}
            </span>
            <span class="bible-slot-counter" data-testid="bible-slot-counter">
              {{ $t('solo.bible_order.slot_position', { current: activeSlotIndex + 1, total: slotCount }) }}
            </span>
          </div>

          <div v-if="slotCount > 1" class="bible-shelf-footer__controls">
            <button
              type="button"
              class="bible-step-btn"
              data-testid="bible-slot-up"
              :disabled="activeSlotIndex <= 0 || status !== 'playing'"
              :aria-label="$t('solo.bible_order.move_slot_up')"
              @click="stepSlot(-1)"
            >
              <AppIcon name="chevronUp" :size="18" />
            </button>
            <button
              type="button"
              class="bible-step-btn"
              data-testid="bible-slot-down"
              :disabled="activeSlotIndex >= slotCount - 1 || status !== 'playing'"
              :aria-label="$t('solo.bible_order.move_slot_down')"
              @click="stepSlot(1)"
            >
              <AppIcon name="chevronDown" :size="18" />
            </button>
          </div>
        </template>

        <span class="bible-sr-only" aria-live="polite">{{ settledAnnouncement }}</span>
      </div>
    </template>

    <!-- Review Mode (Finished): Clean Typographic Numbered List -->
    <ol v-else class="bible-review-list" :aria-label="$t('solo.bible_order.title')">
      <template v-for="(book, index) in placed" :key="book.id">
        <li
          class="bible-review-row"
          :class="[
            book.testament === 'ot' ? 'is-ot' : 'is-nt',
            {
              'is-anchor': index === 0 || index === placed.length - 1,
              'is-just-placed': book.id === lastInsertedBookId
            }
          ]"
          :data-testid="`bible-book-${book.id}`"
        >
          <div class="bible-review-row__main">
            <span class="bible-book-row__dot" aria-hidden="true"></span>
            <span class="bible-review-row__num">
              {{ $t('solo.bible_order.canonical_position', { num: book.canonicalNumber }) }}
            </span>
            <span class="bible-review-row__name">{{ bookTitle(book) }}</span>
          </div>

          <div class="bible-review-row__tags">
            <span v-if="index === 0" class="bible-anchor-tag">
              {{ $t('solo.bible_order.anchor_first') }}
            </span>
            <span v-else-if="index === placed.length - 1" class="bible-anchor-tag">
              {{ $t('solo.bible_order.anchor_last') }}
            </span>
          </div>
        </li>

        <li
          v-if="index < placed.length - 1 && isRevealedSlot(index)"
          :ref="(el) => setReviewSlotRef(index, el)"
          class="bible-review-slot-item"
        >
          <div
            class="bible-review-slot-band"
            :class="{
              'is-wrong': status === 'wrong' && wrongSlotIndex === index,
              'is-correct-reveal': (status === 'wrong' || status === 'timeout') && correctSlotIndex === index
            }"
            :data-testid="`bible-slot-${index}`"
            :data-state="slotState(index)"
          >
            <template v-if="status === 'wrong' && wrongSlotIndex === index">
              <span class="bible-slot-btn__icon bible-slot-btn__icon--wrong">
                <AppIcon name="x" :size="15" />
              </span>
              <span class="bible-slot-btn__text">
                <strong>{{ $t('solo.bible_order.wrong_spot_tag') }}:</strong>
                {{ currentBook ? bookTitle(currentBook) : '' }}
              </span>
            </template>

            <template v-else>
              <span class="bible-slot-btn__icon bible-slot-btn__icon--correct">
                <AppIcon name="check" :size="15" />
              </span>
              <span class="bible-slot-btn__text">
                <strong>{{ $t('solo.bible_order.belongs_here') }}:</strong>
                {{ currentBook ? bookTitle(currentBook) : '' }}
              </span>
            </template>
          </div>
        </li>
      </template>
    </ol>
  </div>
</template>

<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AppIcon from './AppIcon.vue'

function getBookName(book, loc = 'en') {
  if (!book) return ''
  const key = ['en', 'ro', 'ru'].includes(loc) ? loc : 'en'
  return book.names?.[key] || book.names?.en || book.id || ''
}

// Unified Vertical Typographic Dial metrics (Mobile Touch vs Desktop Cursor)
const TOUCH_METRICS = {
  bookH: 44,
  bookGap: 4,
  pitch: 48,
  openExtra: 64,
  lensH: 56,
  padTop: 24,
  focalOffset: 44 + (4 + 64) / 2 // 78px
}

const DESKTOP_METRICS = {
  bookH: 56,
  bookGap: 6,
  pitch: 62,
  openExtra: 86,
  lensH: 74,
  padTop: 32,
  focalOffset: 56 + (6 + 86) / 2 // 102px
}

// Mobile touch velocity & flick thresholds
const FAST_FLICK_VELOCITY = 0.65
const FAST_FLICK_MS = 80
const TOUCH_MOVE_THRESHOLD_PX = 6

const props = defineProps({
  placed: { type: Array, required: true },
  currentBook: { type: Object, default: null },
  locale: { type: String, default: 'en' },
  placedCount: { type: Number, default: 0 },
  totalToPlace: { type: Number, default: 0 },
  timed: { type: Boolean, default: false },
  timeRemaining: { type: Number, default: 0 },
  timerDuration: { type: Number, default: 15 },
  status: { type: String, default: 'playing' },
  lastInsertedBookId: { type: String, default: null },
  wrongSlotIndex: { type: Number, default: null },
  correctSlotIndex: { type: Number, default: null },
  revealNumbers: { type: Boolean, default: false }
})

const emit = defineEmits(['select-slot', 'quit'])
const { t } = useI18n()

const viewportRef = ref(null)
const scrollerRef = ref(null)
const booksTrackRef = ref(null)
const activeSlotBtnRef = ref(null)
const activeSlotIndex = ref(0)
const settledSlotIndex = ref(0)
const dialPos = ref(0)
const isScrolling = ref(false)
const hasMoreStart = ref(false)
const hasMoreEnd = ref(false)
const touchDropState = ref('idle') // 'idle' | 'armed' | 'scrolling' | 'cancel'
const edgeAutoScrollDir = ref(0) // -1 | 0 | 1

const fineHoverQuery =
  typeof window !== 'undefined' && typeof window.matchMedia === 'function'
    ? window.matchMedia('(hover: hover) and (pointer: fine)')
    : null
const controlMode = ref(fineHoverQuery?.matches ? 'cursor' : 'scroll')
const isCursorMode = computed(() => controlMode.value === 'cursor')
const metrics = computed(() => (isCursorMode.value ? DESKTOP_METRICS : TOUCH_METRICS))

const snapStopRefs = ref({})
const bookEdgeRefs = ref({})
const reviewSlotRefs = ref({})

let scrollRafId = null
let scrollEndTimeoutId = null
let programmaticGuard = false
let programmaticTimerId = null
let edgeObserver = null
let cleanupScrollerListeners = null
let lastPointerClientY = null

// Smooth audio-dial animation loop state
let targetDialPos = 0
let dialRafId = null
let lastDialFrameTime = 0
let detentTimeoutId = null

// Touch gesture state
let touchStartY = 0
let lastTouchY = 0
let lastTouchTime = 0
let touchVelocity = 0
let touchMoved = false
let lastTouchDropAt = 0
let edgeAutoScrollSpeed = 0
let edgeAutoScrollRafId = null

const slotCount = computed(() => Math.max(1, props.placed.length - 1))
const slotIndices = computed(() => Array.from({ length: slotCount.value }, (_, i) => i))

const cursorLensY = computed(() => {
  const m = metrics.value
  const gapStart = m.padTop + dialPos.value * m.pitch + m.bookH
  const gapHeight = m.bookGap + m.openExtra
  return gapStart + (gapHeight - m.lensH) / 2
})

const progressPercent = computed(() => {
  if (!props.totalToPlace || props.totalToPlace <= 0) return 0
  return Math.max(0, Math.min(100, (props.placedCount / props.totalToPlace) * 100))
})

const timerPercent = computed(() => {
  if (!props.timerDuration || props.timerDuration <= 0) return 0
  return Math.max(0, Math.min(100, (props.timeRemaining / props.timerDuration) * 100))
})

function bookTitle(book) {
  return getBookName(book, props.locale)
}

function clampSlot(index) {
  return Math.max(0, Math.min(slotCount.value - 1, index))
}

function clampFloatSlot(value) {
  return Math.max(0, Math.min(slotCount.value - 1, value))
}

function stopDialAnimation() {
  if (dialRafId !== null) {
    cancelAnimationFrame(dialRafId)
    dialRafId = null
  }
  if (detentTimeoutId !== null) {
    clearTimeout(detentTimeoutId)
    detentTimeoutId = null
  }
  lastDialFrameTime = 0
}

function syncDialToViewportCenter(pos) {
  const scroller = scrollerRef.value
  if (!scroller || !scroller.clientHeight) return
  if (scroller.scrollHeight <= scroller.clientHeight + 2) return

  const m = metrics.value
  const lensCenterY = m.padTop + pos * m.pitch + m.focalOffset
  const desiredTop = lensCenterY - scroller.clientHeight / 2
  const maxScroll = Math.max(0, scroller.scrollHeight - scroller.clientHeight)
  scroller.scrollTop = Math.max(0, Math.min(maxScroll, desiredTop))
}

function animateDialTo(target, { followViewport = false, immediate = false } = {}) {
  targetDialPos = clampFloatSlot(target)
  const rounded = clampSlot(Math.round(targetDialPos))
  activeSlotIndex.value = rounded

  if (immediate || prefersReducedMotion()) {
    stopDialAnimation()
    dialPos.value = targetDialPos
    settledSlotIndex.value = rounded
    if (followViewport) {
      syncDialToViewportCenter(targetDialPos)
    }
    return
  }

  if (dialRafId !== null) return
  lastDialFrameTime = performance.now()

  const tick = (now) => {
    const dt = Math.min(0.05, Math.max(0.001, (now - lastDialFrameTime) / 1000))
    lastDialFrameTime = now

    const diff = targetDialPos - dialPos.value
    if (Math.abs(diff) < 0.002) {
      dialPos.value = targetDialPos
      settledSlotIndex.value = clampSlot(Math.round(dialPos.value))
      if (followViewport) {
        syncDialToViewportCenter(dialPos.value)
      }
      dialRafId = null
      return
    }

    // Critically-damped silky exponential glide (weighted audio-dial feel)
    const alpha = 1 - Math.exp(-dt * 20)
    dialPos.value = clampFloatSlot(dialPos.value + diff * alpha)
    activeSlotIndex.value = clampSlot(Math.round(dialPos.value))
    if (followViewport) {
      syncDialToViewportCenter(dialPos.value)
    }
    dialRafId = requestAnimationFrame(tick)
  }

  dialRafId = requestAnimationFrame(tick)
}

function scheduleDialDetent({ followViewport = false } = {}) {
  if (detentTimeoutId !== null) {
    clearTimeout(detentTimeoutId)
  }
  detentTimeoutId = setTimeout(() => {
    detentTimeoutId = null
    animateDialTo(Math.round(targetDialPos), { followViewport })
  }, 110)
}

/**
 * Computes continuous GPU-composited vertical parting, scale, and opacity
 * for each text row based on the smooth floating-point dial position.
 */
function rowDialStyle(index) {
  const m = metrics.value
  const p = dialPos.value
  const floorP = Math.floor(p)
  const frac = p - floorP
  const ease = frac * frac * (3 - 2 * frac)

  let shiftY = 0
  if (index > floorP + 1) {
    shiftY = m.openExtra
  } else if (index === floorP + 1) {
    shiftY = (1 - ease) * m.openExtra
  }

  const dist = Math.abs(index - (p + 0.5))
  const normalized = Math.max(0, dist - 0.5)
  const proximity = Math.exp(-(normalized * normalized) / 2.6)
  const scale = 0.86 + proximity * 0.44
  const opacity = 0.34 + proximity * 0.66

  return {
    transform: `translate3d(0, ${shiftY.toFixed(2)}px, 0)`,
    '--book-scale': scale.toFixed(3),
    '--book-opacity': opacity.toFixed(3)
  }
}

function formatSlotAriaLabel(index) {
  const prev = props.placed[index]
  const next = props.placed[index + 1]
  if (!prev || !next) return ''
  return t('solo.bible_order.place_between_aria', {
    prev: bookTitle(prev),
    next: bookTitle(next)
  })
}

const activeSlotAriaLabel = computed(() => formatSlotAriaLabel(activeSlotIndex.value))
const settledAnnouncement = computed(() => formatSlotAriaLabel(settledSlotIndex.value))

function slotState(index) {
  if (props.status === 'wrong' && props.wrongSlotIndex === index) return 'wrong'
  if ((props.status === 'wrong' || props.status === 'timeout') && props.correctSlotIndex === index) {
    return 'correct-reveal'
  }
  return 'idle'
}

function isRevealedSlot(index) {
  if (props.status === 'wrong' && props.wrongSlotIndex === index) return true
  if ((props.status === 'wrong' || props.status === 'timeout') && props.correctSlotIndex === index) {
    return true
  }
  return false
}

function setSnapStopRef(index, el) {
  if (el) {
    snapStopRefs.value[index] = el
  } else {
    delete snapStopRefs.value[index]
  }
}

function setBookEdgeRef(index, el) {
  if (el) {
    bookEdgeRefs.value[index] = el
  } else {
    delete bookEdgeRefs.value[index]
  }
}

function setReviewSlotRef(index, el) {
  if (el) {
    reviewSlotRefs.value[index] = el
  } else {
    delete reviewSlotRefs.value[index]
  }
}

function prefersReducedMotion() {
  return typeof window !== 'undefined' &&
    typeof window.matchMedia === 'function' &&
    window.matchMedia('(prefers-reduced-motion: reduce)').matches
}

function clearProgrammaticGuard() {
  programmaticGuard = false
  if (programmaticTimerId !== null) {
    clearTimeout(programmaticTimerId)
    programmaticTimerId = null
  }
}

function stopEdgeAutoScroll() {
  edgeAutoScrollSpeed = 0
  edgeAutoScrollDir.value = 0
  if (edgeAutoScrollRafId !== null) {
    cancelAnimationFrame(edgeAutoScrollRafId)
    edgeAutoScrollRafId = null
  }
}

function startEdgeAutoScroll() {
  if (edgeAutoScrollRafId !== null) return
  const tick = () => {
    const scroller = scrollerRef.value
    if (!scroller || edgeAutoScrollSpeed === 0 || props.status !== 'playing') {
      edgeAutoScrollRafId = null
      return
    }
    scroller.scrollTop += edgeAutoScrollSpeed
    const rawSlot = scroller.scrollTop / metrics.value.pitch
    dialPos.value = clampFloatSlot(rawSlot)
    targetDialPos = dialPos.value
    activeSlotIndex.value = clampSlot(Math.round(rawSlot))
    edgeAutoScrollRafId = requestAnimationFrame(tick)
  }
  edgeAutoScrollRafId = requestAnimationFrame(tick)
}

function scrollToSlot(targetIndex, { instant = false } = {}) {
  const clamped = clampSlot(targetIndex)
  activeSlotIndex.value = clamped
  settledSlotIndex.value = clamped
  isScrolling.value = false

  const scroller = scrollerRef.value
  if (!scroller) {
    dialPos.value = clamped
    targetDialPos = clamped
    return
  }

  if (isCursorMode.value) {
    animateDialTo(clamped, { followViewport: !instant, immediate: instant })
    if (instant) {
      if (typeof scroller.scrollTo === 'function') {
        scroller.scrollTo({ top: 0, behavior: 'auto' })
      } else {
        scroller.scrollTop = 0
      }
    }
    return
  }

  dialPos.value = clamped
  targetDialPos = clamped
  const targetTop = clamped * metrics.value.pitch
  if (!instant && !prefersReducedMotion()) {
    clearProgrammaticGuard()
    programmaticGuard = true
    programmaticTimerId = setTimeout(() => {
      programmaticGuard = false
      programmaticTimerId = null
    }, 320)
  } else {
    clearProgrammaticGuard()
  }

  if (typeof scroller.scrollTo === 'function') {
    scroller.scrollTo({
      top: targetTop,
      behavior: instant || prefersReducedMotion() ? 'auto' : 'smooth'
    })
  } else {
    scroller.scrollTop = targetTop
  }
}

function stepSlot(delta) {
  if (props.revealNumbers || props.status !== 'playing') return
  scrollToSlot(activeSlotIndex.value + delta)
}

function updateSlotFromPointerClientY(clientY) {
  if (!isCursorMode.value || props.status !== 'playing') return
  const track = booksTrackRef.value
  if (!track) return

  const m = metrics.value
  const yInTrack = clientY - track.getBoundingClientRect().top - m.padTop
  const rawPos = clampFloatSlot((yInTrack - m.focalOffset) / m.pitch)
  const nextSlot = clampSlot(Math.round(rawPos))

  stopDialAnimation()
  targetDialPos = rawPos
  dialPos.value = rawPos
  if (nextSlot !== activeSlotIndex.value) {
    activeSlotIndex.value = nextSlot
    settledSlotIndex.value = nextSlot
  }
}

function onShelfPointerDown(event) {
  if (event?.pointerType === 'touch') {
    stopDialAnimation()
    controlMode.value = 'scroll'
    lastPointerClientY = null
  }
}

function onShelfPointerMove(event) {
  if (!event || event.pointerType === 'touch') return
  if (event.pointerType === 'mouse' && fineHoverQuery?.matches && controlMode.value !== 'cursor') {
    controlMode.value = 'cursor'
  }
  if (!isCursorMode.value || props.status !== 'playing') return
  lastPointerClientY = event.clientY
  updateSlotFromPointerClientY(event.clientY)
}

function onShelfPointerLeave() {
  lastPointerClientY = null
  if (isCursorMode.value) {
    animateDialTo(activeSlotIndex.value)
  }
}

function onBookClick(event, bookIndex) {
  if (props.revealNumbers || props.status !== 'playing') return

  if (isCursorMode.value) {
    if (typeof event?.clientY === 'number' && Number.isFinite(event.clientY) && event.clientY !== 0) {
      updateSlotFromPointerClientY(event.clientY)
    } else {
      const current = activeSlotIndex.value
      const targetSlot = bookIndex <= current ? Math.max(0, bookIndex) : Math.min(slotCount.value - 1, bookIndex - 1)
      const clamped = clampSlot(targetSlot)
      activeSlotIndex.value = clamped
      dialPos.value = clamped
      targetDialPos = clamped
    }
    emit('select-slot', activeSlotIndex.value)
    return
  }

  const current = activeSlotIndex.value
  let targetSlot = current
  if (bookIndex < current) {
    targetSlot = bookIndex
  } else if (bookIndex === current) {
    targetSlot = Math.max(0, bookIndex - 1)
  } else if (bookIndex === current + 1) {
    targetSlot = Math.min(slotCount.value - 1, bookIndex)
  } else {
    targetSlot = bookIndex - 1
  }
  scrollToSlot(targetSlot)
}

function onActiveSlotClick(event) {
  if (props.status !== 'playing') return
  if (!isCursorMode.value && Date.now() - lastTouchDropAt < 400) return
  if (isCursorMode.value && typeof event?.clientY === 'number' && Number.isFinite(event.clientY) && event.clientY !== 0) {
    updateSlotFromPointerClientY(event.clientY)
  }
  event?.currentTarget?.blur?.()
  emit('select-slot', activeSlotIndex.value)
}

function setupEdgeObserver(scroller) {
  if (edgeObserver) {
    edgeObserver.disconnect()
    edgeObserver = null
  }
  if (!scroller || typeof IntersectionObserver === 'undefined') return
  const supportsScrollTimeline =
    typeof CSS !== 'undefined' &&
    typeof CSS.supports === 'function' &&
    CSS.supports('animation-timeline', 'scroll()')
  if (supportsScrollTimeline) return

  const first = isCursorMode.value ? bookEdgeRefs.value[0] : snapStopRefs.value[0]
  const last = isCursorMode.value
    ? bookEdgeRefs.value[props.placed.length - 1]
    : snapStopRefs.value[slotCount.value - 1]
  if (!first || !last) return

  edgeObserver = new IntersectionObserver(
    (entries) => {
      for (const entry of entries) {
        if (entry.target === first) {
          hasMoreStart.value = entry.intersectionRatio < 1
        }
        if (entry.target === last) {
          hasMoreEnd.value = entry.intersectionRatio < 1
        }
      }
    },
    { root: scroller, threshold: 1, rootMargin: '1px' }
  )
  edgeObserver.observe(first)
  if (last !== first) {
    edgeObserver.observe(last)
  } else {
    hasMoreEnd.value = false
  }
}

function attachScrollerEvents() {
  if (cleanupScrollerListeners) {
    cleanupScrollerListeners()
    cleanupScrollerListeners = null
  }
  const scroller = scrollerRef.value
  if (!scroller) return

  const supportsSnapEvents =
    !isCursorMode.value &&
    typeof HTMLElement !== 'undefined' &&
    'onscrollsnapchanging' in HTMLElement.prototype

  const onUserInterrupt = () => {
    clearProgrammaticGuard()
  }

  const settleScroll = () => {
    isScrolling.value = false
    settledSlotIndex.value = activeSlotIndex.value
    dialPos.value = activeSlotIndex.value
    targetDialPos = activeSlotIndex.value
    clearProgrammaticGuard()
  }

  const onCursorWheel = (event) => {
    if (props.status !== 'playing' || slotCount.value <= 1) return
    event.preventDefault()
    // Normalize wheel/trackpad delta into smooth continuous dial rotation
    const rawDelta = event.deltaMode === 1 ? event.deltaY * 18 : event.deltaY
    const stepDelta = rawDelta / (metrics.value.pitch * 1.15)
    animateDialTo(targetDialPos + stepDelta, { followViewport: true })
    scheduleDialDetent({ followViewport: true })
  }

  const onCursorScroll = () => {
    if (dialRafId !== null || lastPointerClientY === null || props.status !== 'playing') return
    if (scrollRafId === null) {
      scrollRafId = requestAnimationFrame(() => {
        scrollRafId = null
        if (lastPointerClientY !== null && dialRafId === null) {
          updateSlotFromPointerClientY(lastPointerClientY)
        }
      })
    }
  }

  const onScrollSnapChanging = (event) => {
    if (programmaticGuard) return
    const idx = Number(event?.snapTargetBlock?.dataset?.slotIndex)
    if (!Number.isNaN(idx)) {
      isScrolling.value = true
      activeSlotIndex.value = clampSlot(idx)
      const rawSlot = clampFloatSlot(scroller.scrollTop / metrics.value.pitch)
      dialPos.value = rawSlot
      targetDialPos = rawSlot
    }
  }

  const onScrollSnapChange = (event) => {
    const idx = Number(event?.snapTargetBlock?.dataset?.slotIndex)
    if (!Number.isNaN(idx)) {
      const clamped = clampSlot(idx)
      activeSlotIndex.value = clamped
      settledSlotIndex.value = clamped
      dialPos.value = clamped
      targetDialPos = clamped
    } else {
      settledSlotIndex.value = activeSlotIndex.value
      dialPos.value = activeSlotIndex.value
      targetDialPos = activeSlotIndex.value
    }
    isScrolling.value = false
    clearProgrammaticGuard()
  }

  const syncFromScrollTop = () => {
    const rawSlot = clampFloatSlot(scroller.scrollTop / metrics.value.pitch)
    dialPos.value = rawSlot
    targetDialPos = rawSlot
    activeSlotIndex.value = clampSlot(Math.round(rawSlot))
  }

  const onScroll = () => {
    if (programmaticGuard) return
    isScrolling.value = true
    // Immediate 1:1 sync with native scroll position for zero-lag audio-dial feel
    syncFromScrollTop()
    if (scrollEndTimeoutId !== null) {
      clearTimeout(scrollEndTimeoutId)
    }
    scrollEndTimeoutId = setTimeout(() => {
      scrollEndTimeoutId = null
      syncFromScrollTop()
      settleScroll()
    }, 110)
  }

  const onScrollEnd = () => {
    if (scrollEndTimeoutId !== null) {
      clearTimeout(scrollEndTimeoutId)
      scrollEndTimeoutId = null
    }
    if (!supportsSnapEvents) {
      syncFromScrollTop()
    }
    settleScroll()
  }

  // Mobile Release-to-Place touch handlers
  const onTouchStart = (event) => {
    onUserInterrupt()
    if (props.status !== 'playing') return
    const touch = event?.touches?.[0]
    if (!touch) return
    touchStartY = touch.clientY
    lastTouchY = touch.clientY
    lastTouchTime = performance.now()
    touchVelocity = 0
    touchMoved = false
    touchDropState.value = 'armed'
  }

  const onTouchMove = (event) => {
    if (props.status !== 'playing') return
    const touch = event?.touches?.[0]
    if (!touch) return
    const now = performance.now()
    const dt = Math.max(1, now - lastTouchTime)
    const dy = touch.clientY - lastTouchY
    const instantVelocity = dy / dt
    touchVelocity = touchVelocity * 0.55 + instantVelocity * 0.45
    lastTouchY = touch.clientY
    lastTouchTime = now

    if (Math.abs(touch.clientY - touchStartY) > TOUCH_MOVE_THRESHOLD_PX) {
      touchMoved = true
    }

    const viewportRect = viewportRef.value?.getBoundingClientRect?.()
    const hasBounds = viewportRect && viewportRect.height > 0
    const isOutsideBounds =
      hasBounds && (touch.clientY < viewportRect.top || touch.clientY > viewportRect.bottom)

    if (isOutsideBounds) {
      touchDropState.value = 'cancel'
      stopEdgeAutoScroll()
      return
    }

    if (Math.abs(touchVelocity) > FAST_FLICK_VELOCITY) {
      touchDropState.value = 'scrolling'
    } else {
      touchDropState.value = 'armed'
    }

    // Edge auto-scroll for long lists when holding near top/bottom edge
    if (hasBounds && touchMoved && scroller.scrollHeight > scroller.clientHeight + 4) {
      const topThreshold = viewportRect.top + viewportRect.height * 0.16
      const bottomThreshold = viewportRect.bottom - viewportRect.height * 0.16
      if (touch.clientY < topThreshold) {
        edgeAutoScrollSpeed = -6
        edgeAutoScrollDir.value = -1
        startEdgeAutoScroll()
      } else if (touch.clientY > bottomThreshold) {
        edgeAutoScrollSpeed = 6
        edgeAutoScrollDir.value = 1
        startEdgeAutoScroll()
      } else {
        stopEdgeAutoScroll()
      }
    } else {
      stopEdgeAutoScroll()
    }
  }

  const onTouchEnd = () => {
    stopEdgeAutoScroll()
    syncFromScrollTop()
    const timeSinceMove = performance.now() - lastTouchTime
    const isFastFlick = timeSinceMove < FAST_FLICK_MS && Math.abs(touchVelocity) > FAST_FLICK_VELOCITY
    const shouldPlace =
      touchMoved &&
      touchDropState.value !== 'cancel' &&
      !isFastFlick &&
      props.status === 'playing'

    touchDropState.value = 'idle'
    touchMoved = false
    isScrolling.value = false
    dialPos.value = activeSlotIndex.value
    targetDialPos = activeSlotIndex.value

    if (shouldPlace) {
      lastTouchDropAt = Date.now()
      emit('select-slot', activeSlotIndex.value)
    }
  }

  const onTouchCancel = () => {
    stopEdgeAutoScroll()
    touchDropState.value = 'idle'
    touchMoved = false
    isScrolling.value = false
    dialPos.value = activeSlotIndex.value
    targetDialPos = activeSlotIndex.value
  }

  if (isCursorMode.value) {
    scroller.addEventListener('scroll', onCursorScroll, { passive: true })
    scroller.addEventListener('wheel', onCursorWheel, { passive: false })
  } else {
    scroller.addEventListener('wheel', onUserInterrupt, { passive: true })
    scroller.addEventListener('pointerdown', onUserInterrupt, { passive: true })
    scroller.addEventListener('touchstart', onTouchStart, { passive: true })
    scroller.addEventListener('touchmove', onTouchMove, { passive: true })
    scroller.addEventListener('touchend', onTouchEnd, { passive: true })
    scroller.addEventListener('touchcancel', onTouchCancel, { passive: true })

    if (supportsSnapEvents) {
      scroller.addEventListener('scrollsnapchanging', onScrollSnapChanging)
      scroller.addEventListener('scrollsnapchange', onScrollSnapChange)
      scroller.addEventListener('scroll', onScroll, { passive: true })
    } else {
      scroller.addEventListener('scroll', onScroll, { passive: true })
    }
    scroller.addEventListener('scrollend', onScrollEnd)
  }

  setupEdgeObserver(scroller)

  cleanupScrollerListeners = () => {
    scroller.removeEventListener('scroll', onCursorScroll)
    scroller.removeEventListener('wheel', onCursorWheel)
    scroller.removeEventListener('wheel', onUserInterrupt)
    scroller.removeEventListener('pointerdown', onUserInterrupt)
    scroller.removeEventListener('touchstart', onTouchStart)
    scroller.removeEventListener('touchmove', onTouchMove)
    scroller.removeEventListener('touchend', onTouchEnd)
    scroller.removeEventListener('touchcancel', onTouchCancel)
    if (supportsSnapEvents) {
      scroller.removeEventListener('scrollsnapchanging', onScrollSnapChanging)
      scroller.removeEventListener('scrollsnapchange', onScrollSnapChange)
    }
    scroller.removeEventListener('scroll', onScroll)
    scroller.removeEventListener('scrollend', onScrollEnd)
  }
}

function handleWindowKeydown(event) {
  if (props.revealNumbers || props.status !== 'playing') return
  if (event.metaKey || event.ctrlKey || event.altKey) return

  const activeEl = typeof document !== 'undefined' ? document.activeElement : null
  const tag = activeEl?.tagName?.toLowerCase()
  if (tag === 'input' || tag === 'select' || tag === 'textarea') return

  if (event.key === 'ArrowUp' || event.key === 'ArrowLeft') {
    event.preventDefault()
    stepSlot(-1)
  } else if (event.key === 'ArrowDown' || event.key === 'ArrowRight') {
    event.preventDefault()
    stepSlot(1)
  } else if (event.key === 'Home') {
    event.preventDefault()
    scrollToSlot(0)
  } else if (event.key === 'End') {
    event.preventDefault()
    scrollToSlot(slotCount.value - 1)
  } else if (event.key === 'Enter' || event.key === ' ') {
    const isInteractiveChild =
      activeEl &&
      activeEl !== scrollerRef.value &&
      activeEl !== activeSlotBtnRef.value &&
      ['button', 'a', 'select'].includes(tag)
    if (isInteractiveChild) return
    if (activeEl === activeSlotBtnRef.value) return
    event.preventDefault()
    onActiveSlotClick()
  }
}

function onMediaQueryChange(event) {
  controlMode.value = event.matches ? 'cursor' : 'scroll'
}

onMounted(() => {
  if (!props.revealNumbers) {
    attachScrollerEvents()
  }
  if (typeof window !== 'undefined') {
    window.addEventListener('keydown', handleWindowKeydown)
  }
  if (fineHoverQuery) {
    if (typeof fineHoverQuery.addEventListener === 'function') {
      fineHoverQuery.addEventListener('change', onMediaQueryChange)
    } else if (typeof fineHoverQuery.addListener === 'function') {
      fineHoverQuery.addListener(onMediaQueryChange)
    }
  }
})

watch(controlMode, async () => {
  stopDialAnimation()
  stopEdgeAutoScroll()
  touchDropState.value = 'idle'
  if (!props.revealNumbers) {
    await nextTick()
    attachScrollerEvents()
  }
})

watch(
  () => props.placed.length,
  async (newLen) => {
    if (props.revealNumbers) return
    if (newLen <= 2) {
      await nextTick()
      scrollToSlot(0, { instant: true })
    } else {
      const clamped = clampSlot(activeSlotIndex.value)
      activeSlotIndex.value = clamped
      settledSlotIndex.value = clamped
      dialPos.value = clamped
      targetDialPos = clamped
      await nextTick()
    }
    setupEdgeObserver(scrollerRef.value)
  }
)

watch(
  () => props.revealNumbers,
  async (isReview) => {
    if (!isReview) {
      await nextTick()
      attachScrollerEvents()
    } else if (cleanupScrollerListeners) {
      stopDialAnimation()
      stopDialAnimation()
  stopEdgeAutoScroll()
      cleanupScrollerListeners()
      cleanupScrollerListeners = null
    }
  }
)

watch(
  () => [props.status, props.correctSlotIndex],
  async ([nextStatus, nextCorrectSlot]) => {
    if (
      props.revealNumbers &&
      (nextStatus === 'wrong' || nextStatus === 'timeout') &&
      nextCorrectSlot !== null &&
      nextCorrectSlot >= 0
    ) {
      await nextTick()
      const target = reviewSlotRefs.value[nextCorrectSlot]
      target?.scrollIntoView?.({
        behavior: prefersReducedMotion() ? 'auto' : 'smooth',
        block: 'center'
      })
    }
  },
  { immediate: true }
)

onBeforeUnmount(() => {
  if (typeof window !== 'undefined') {
    window.removeEventListener('keydown', handleWindowKeydown)
  }
  if (fineHoverQuery) {
    if (typeof fineHoverQuery.removeEventListener === 'function') {
      fineHoverQuery.removeEventListener('change', onMediaQueryChange)
    } else if (typeof fineHoverQuery.removeListener === 'function') {
      fineHoverQuery.removeListener(onMediaQueryChange)
    }
  }
  stopDialAnimation()
  stopEdgeAutoScroll()
  if (cleanupScrollerListeners) {
    cleanupScrollerListeners()
    cleanupScrollerListeners = null
  }
  if (edgeObserver) {
    edgeObserver.disconnect()
    edgeObserver = null
  }
  if (scrollRafId !== null) {
    cancelAnimationFrame(scrollRafId)
    scrollRafId = null
  }
  if (scrollEndTimeoutId !== null) {
    clearTimeout(scrollEndTimeoutId)
    scrollEndTimeoutId = null
  }
  clearProgrammaticGuard()
})
</script>

<style>
@property --bible-fade-start {
  syntax: "<length>";
  inherits: false;
  initial-value: 0px;
}

@property --bible-fade-end {
  syntax: "<length>";
  inherits: false;
  initial-value: 0px;
}
</style>

<style scoped>
.bible-board {
  /* Unified Vertical Typographic Dial Metrics (Mobile Default) */
  --book-h: 44px;
  --book-gap: 4px;
  --book-pitch: 48px;
  --slot-open-extra: 64px;
  --lens-h: 56px;
  --half-open-span: 78px;
  --cursor-pad-top: 24px;

  display: flex;
  flex-direction: column;
  gap: 10px;
}

/* Larger, bolder editorial proportions on Desktop */
.bible-board[data-control-mode="cursor"] {
  --book-h: 56px;
  --book-gap: 6px;
  --book-pitch: 62px;
  --slot-open-extra: 86px;
  --lens-h: 74px;
  --half-open-span: 102px;
  --cursor-pad-top: 32px;
  gap: 14px;
}

.bible-board[data-control-mode="cursor"] .bible-dock {
  padding: 8px 6px 12px;
  gap: 10px;
}

.bible-board[data-control-mode="cursor"] .bible-dock__progress {
  font-size: 0.96rem;
}

.bible-board[data-control-mode="cursor"] .bible-hud-book {
  font-size: 1.06rem;
  gap: 8px;
}

.bible-board[data-control-mode="cursor"] .bible-dock__quit {
  min-height: 38px;
  padding: 6px 14px;
  font-size: 0.92rem;
}

.bible-board[data-control-mode="cursor"] .bible-book-row__content {
  gap: 10px;
}

.bible-board[data-control-mode="cursor"] .bible-book-row__dot {
  width: 7px;
  height: 7px;
}

.bible-board[data-control-mode="cursor"] .bible-book-row__name {
  font-size: 1.32rem;
}

.bible-board[data-control-mode="cursor"] .bible-anchor-tag {
  font-size: 0.74rem;
}

.bible-board[data-control-mode="cursor"] .bible-active-slot-btn__rule {
  width: min(100%, 480px);
}

.bible-board[data-control-mode="cursor"] .bible-active-slot-btn__title,
.bible-board[data-control-mode="cursor"] .bible-feedback-inline {
  font-size: clamp(1.8rem, 3.2vw, 2.35rem);
}

.bible-board[data-control-mode="cursor"] .bible-shelf-footer__hint {
  font-size: 0.9rem;
}

.bible-board[data-control-mode="cursor"] .bible-slot-counter {
  font-size: 0.88rem;
}

.bible-board[data-control-mode="cursor"] .bible-step-btn {
  min-width: 40px;
  min-height: 40px;
}

.bible-board.is-playing {
  flex: 1;
  min-height: 0;
  height: 100%;
}

/* Minimal Editorial HUD */
.bible-dock {
  flex-shrink: 0;
  padding: 6px 4px 10px;
  border-bottom: 1px solid var(--app-border);
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.bible-dock__hud {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.bible-dock__progress {
  display: inline-flex;
  align-items: center;
  color: var(--app-muted);
  font-size: 0.85rem;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  letter-spacing: 0.01em;
  flex-shrink: 0;
}

.bible-hud-book {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
  color: var(--app-accent-deep);
  font-size: 0.92rem;
  font-weight: 700;
  transition: color 0.2s ease;
}

.bible-hud-book.is-correct-flash {
  color: var(--app-mint-ink);
}

.bible-hud-book__name {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.bible-dock__quit {
  min-height: 34px;
  padding: 5px 12px;
  border-radius: var(--app-radius-pill);
  border: 1px solid var(--app-border-strong);
  background: var(--app-card);
  color: var(--app-muted);
  font-size: 0.82rem;
  font-weight: 700;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  cursor: pointer;
  flex-shrink: 0;
  transition: background-color 0.16s ease, color 0.16s ease, border-color 0.16s ease;
}

.bible-dock__quit:hover {
  background: var(--app-surface-hover);
  border-color: var(--app-accent-border);
  color: var(--app-ink);
}

.bible-progress-bar {
  width: 100%;
  height: 4px;
  border-radius: var(--app-radius-pill);
  background: var(--app-surface-hover);
  overflow: hidden;
}

.bible-progress-bar__fill {
  height: 100%;
  border-radius: var(--app-radius-pill);
  background: var(--app-accent);
  transition: width 0.25s ease;
}

.bible-timer {
  display: flex;
  align-items: center;
  gap: 10px;
}

.bible-timer__track {
  flex: 1;
  height: 6px;
  border-radius: var(--app-radius-pill);
  background: var(--app-surface-hover);
  border: 1px solid var(--app-border);
  overflow: hidden;
}

.bible-timer__fill {
  height: 100%;
  border-radius: var(--app-radius-pill);
  background: var(--app-accent);
  transition: width 0.1s linear, background-color 0.2s ease;
}

.bible-timer__fill.is-warning {
  background: var(--app-amber-ink);
}

.bible-timer__fill.is-danger {
  background: var(--app-rose-ink);
}

.bible-timer__label {
  min-width: 34px;
  text-align: right;
  font-size: 0.82rem;
  font-weight: 800;
  color: var(--app-ink);
  font-variant-numeric: tabular-nums;
}

/* Open Frameless Vertical List Viewport */
.bible-shelf-viewport {
  flex: 1;
  min-height: 280px;
  container-type: size;
  position: relative;
  border-radius: var(--app-radius-md);
  background: transparent;
  overflow: hidden;
  transition: box-shadow 0.16s ease;
}

.bible-shelf-viewport.is-touch-armed {
  box-shadow: inset 0 0 0 1.5px color-mix(in srgb, var(--app-mint-ink) 45%, transparent);
}

.bible-shelf-viewport.is-touch-cancel {
  box-shadow: inset 0 0 0 1.5px color-mix(in srgb, var(--app-rose-ink) 48%, transparent);
}

.bible-shelf-viewport:has(> .bible-shelf-scroller:focus-visible) {
  box-shadow: inset 0 0 0 2px var(--app-accent-border);
}

.bible-edge-scroll-indicator {
  position: absolute;
  left: 50%;
  transform: translateX(-50%);
  z-index: 14;
  pointer-events: none;
  width: 36px;
  height: 24px;
  border-radius: var(--app-radius-pill);
  background: var(--app-accent-soft);
  border: 1px solid var(--app-accent-border);
  color: var(--app-accent-deep);
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.bible-edge-scroll-indicator.is-top {
  top: 6px;
}

.bible-edge-scroll-indicator.is-bottom {
  bottom: 6px;
}

/* Vertical Scroller (Unified Desktop & Mobile) */
.bible-shelf-scroller {
  --scrollbar-thumb: var(--app-border-strong);
  --scrollbar-track: transparent;
  --fade-size: 3rem;
  width: 100%;
  height: 100%;
  overflow-y: auto;
  overflow-x: hidden;
  scroll-snap-type: y mandatory;
  scroll-padding-block: var(--fade-size);
  overscroll-behavior-y: contain;
  position: relative;
  outline: none;
  scrollbar-width: thin;
  scrollbar-color: var(--scrollbar-thumb) var(--scrollbar-track);
  mask:
    linear-gradient(black, black) no-clip subtract,
    linear-gradient(to bottom, black, transparent) 0 0 / 100% var(--bible-fade-start) no-repeat no-clip,
    linear-gradient(to bottom, transparent, black) 0 100% / 100% var(--bible-fade-end) no-repeat no-clip;
  animation: bible-reveal-fade-start linear both, bible-hide-fade-end linear both;
  animation-timeline: scroll(self block);
  animation-range: 0 var(--fade-size), calc(100% - var(--fade-size)) 100%;
}

/* Desktop Cursor Scroller: free vertical scroll, vertically centered when short */
.bible-shelf-viewport.is-cursor-mode .bible-shelf-scroller {
  scroll-snap-type: none;
  display: flex;
  flex-direction: column;
}

@supports not (animation-timeline: scroll()) {
  .bible-shelf-scroller {
    animation: none;
    transition: --bible-fade-start 0.2s, --bible-fade-end 0.2s;
  }

  .bible-shelf-scroller.more-start {
    --bible-fade-start: var(--fade-size);
  }

  .bible-shelf-scroller.more-end {
    --bible-fade-end: var(--fade-size);
  }
}

@supports not (scrollbar-color: auto) {
  .bible-shelf-scroller {
    scrollbar-width: auto;
  }

  .bible-shelf-scroller::-webkit-scrollbar {
    width: 6px;
  }

  .bible-shelf-scroller::-webkit-scrollbar-thumb {
    background: var(--scrollbar-thumb);
    border-radius: 999px;
  }

  .bible-shelf-scroller::-webkit-scrollbar-track {
    background: var(--scrollbar-track);
  }
}

@keyframes bible-reveal-fade-start {
  to {
    --bible-fade-start: var(--fade-size);
  }
}

@keyframes bible-hide-fade-end {
  from {
    --bible-fade-end: var(--fade-size);
  }
}

/* Stage Container */
.bible-v-stage {
  display: grid;
  grid-template-columns: 1fr;
  width: 100%;
  position: relative;
}

.bible-shelf-viewport.is-cursor-mode .bible-v-stage {
  margin-block: auto;
}

/* Layer 1: Snap Stops (Touch Scroll Mode) */
.bible-snap-track {
  grid-area: 1 / 1;
  pointer-events: none;
  z-index: 0;
  padding-block: max(0px, calc(50cqh - var(--book-pitch) / 2));
}

.bible-snap-stop {
  height: var(--book-pitch);
  scroll-snap-align: center;
}

/* Layer 2: Cardless Vertical Text List */
.bible-books-track {
  grid-area: 1 / 1;
  z-index: 2;
  list-style: none;
  margin: 0;
  padding-inline: 12px;
  padding-top: max(0px, calc(50cqh - var(--half-open-span)));
  padding-bottom: max(0px, calc(50cqh - var(--half-open-span) + var(--slot-open-extra)));
  display: flex;
  flex-direction: column;
  gap: var(--book-gap);
}

.bible-shelf-viewport.is-cursor-mode .bible-books-track {
  padding-top: var(--cursor-pad-top);
  padding-bottom: calc(var(--cursor-pad-top) + var(--slot-open-extra));
}

.bible-book-row {
  position: relative;
  height: var(--book-h);
  box-sizing: border-box;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 0 12px;
  background: transparent;
  border: 0;
  cursor: pointer;
  user-select: none;
  will-change: transform;
}

.bible-book-row__content {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  max-width: 100%;
  transform: scale(var(--book-scale, 1));
  opacity: var(--book-opacity, 0.85);
  transform-origin: center center;
  will-change: transform, opacity;
}

@media (prefers-reduced-motion: no-preference) {
  .bible-book-row__name {
    transition: color 120ms ease;
  }

  .bible-book-row.is-just-placed .bible-book-row__content {
    animation: bible-text-settle 0.36s ease;
  }
}

.bible-book-row__dot {
  width: 6px;
  height: 6px;
  border-radius: 999px;
  background: var(--app-dim);
  flex-shrink: 0;
  opacity: 0.85;
}

.bible-book-row.is-ot .bible-book-row__dot,
.bible-review-row.is-ot .bible-book-row__dot {
  background: var(--app-peach-ink);
}

.bible-book-row.is-nt .bible-book-row__dot,
.bible-review-row.is-nt .bible-book-row__dot {
  background: var(--app-mint-ink);
}

.bible-book-row__name {
  font-size: 1.02rem;
  font-weight: 500;
  color: var(--app-muted);
  letter-spacing: -0.005em;
  line-height: 1.25;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.bible-book-row.is-neighbor-above .bible-book-row__name,
.bible-book-row.is-neighbor-below .bible-book-row__name {
  font-weight: 700;
  color: var(--app-ink);
}

.bible-book-row.is-just-placed .bible-book-row__name {
  color: var(--app-mint-ink);
}

.bible-anchor-tag {
  font-size: 0.64rem;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--app-dim);
  flex-shrink: 0;
}

.bible-placed-mark {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--app-mint-ink);
  flex-shrink: 0;
}

/* Layer 3: Typographic Insertion Focal Line */
.bible-lens-track {
  grid-area: 1 / 1;
  align-self: stretch;
  position: relative;
  pointer-events: none;
  z-index: 10;
}

.bible-lens-sticky {
  position: sticky;
  top: calc(50cqh - var(--lens-h) / 2);
  height: var(--lens-h);
  padding-inline: 12px;
  display: flex;
  align-items: center;
  pointer-events: none;
}

.bible-cursor-lens {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: var(--lens-h);
  padding-inline: 12px;
  display: flex;
  align-items: center;
  pointer-events: none;
  will-change: transform;
}

.bible-active-slot-btn {
  pointer-events: auto;
  touch-action: pan-y;
  width: 100%;
  height: 100%;
  padding: 4px 12px;
  border: 1px solid var(--app-accent-border);
  border-radius: var(--app-radius-md);
  background: var(--app-accent-soft);
  color: var(--app-accent-deep);
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: space-between;
  text-align: center;
  cursor: pointer;
  transition: background-color 0.16s ease, color 0.16s ease, border-color 0.16s ease;
}

.bible-active-slot-btn:hover:not(:disabled) {
  background: color-mix(in srgb, var(--app-accent-soft) 80%, var(--app-accent) 20%);
}

.bible-active-slot-btn:focus-visible {
  outline: 2px solid var(--app-accent);
  outline-offset: 2px;
}

.bible-active-slot-btn:disabled:not(.is-correct-flash) {
  opacity: 0.7;
  cursor: default;
}

.bible-active-slot-btn__rule {
  display: block;
  width: min(100%, 340px);
  height: 1px;
  background: linear-gradient(
    90deg,
    transparent 0%,
    var(--app-accent-border) 22%,
    var(--app-accent-border) 78%,
    transparent 100%
  );
  flex-shrink: 0;
}

.bible-active-slot-btn__center {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  max-width: 100%;
  min-width: 0;
}

.bible-feedback-inline {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: clamp(1.32rem, 3.5vw, 1.72rem);
  font-weight: 800;
  letter-spacing: -0.015em;
  line-height: 1.2;
  color: var(--app-mint-ink);
}

.bible-active-slot-btn__title {
  font-size: clamp(1.32rem, 3.5vw, 1.72rem);
  font-weight: 800;
  color: var(--app-accent-deep);
  letter-spacing: -0.015em;
  line-height: 1.2;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

/* Armed / Correct / Cancel States (Typographic Tint, No Heavy Cards) */
.bible-active-slot-btn.is-touch-armed,
.bible-active-slot-btn.is-correct-flash {
  background: radial-gradient(
    ellipse 88% 100% at 50% 50%,
    color-mix(in srgb, var(--app-mint-ink) 16%, transparent) 0%,
    color-mix(in srgb, var(--app-mint-ink) 4%, transparent) 72%,
    transparent 100%
  );
  color: var(--app-mint-ink);
}

.bible-active-slot-btn.is-touch-armed .bible-active-slot-btn__rule,
.bible-active-slot-btn.is-correct-flash .bible-active-slot-btn__rule {
  background: linear-gradient(
    90deg,
    transparent 0%,
    color-mix(in srgb, var(--app-mint-ink) 50%, transparent) 22%,
    color-mix(in srgb, var(--app-mint-ink) 50%, transparent) 78%,
    transparent 100%
  );
}

.bible-active-slot-btn.is-touch-armed .bible-active-slot-btn__title,
.bible-active-slot-btn.is-correct-flash .bible-active-slot-btn__title {
  color: var(--app-mint-ink);
}

.bible-active-slot-btn.is-touch-cancel {
  background: radial-gradient(
    ellipse 88% 100% at 50% 50%,
    color-mix(in srgb, var(--app-rose-ink) 15%, transparent) 0%,
    color-mix(in srgb, var(--app-rose-ink) 4%, transparent) 72%,
    transparent 100%
  );
  color: var(--app-rose-ink);
}

.bible-active-slot-btn.is-touch-cancel .bible-active-slot-btn__rule {
  background: linear-gradient(
    90deg,
    transparent 0%,
    color-mix(in srgb, var(--app-rose-ink) 48%, transparent) 22%,
    color-mix(in srgb, var(--app-rose-ink) 48%, transparent) 78%,
    transparent 100%
  );
}

.bible-active-slot-btn.is-touch-cancel .bible-active-slot-btn__title {
  color: var(--app-rose-ink);
}

/* Minimal Footer */
.bible-shelf-footer {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 8px 4px 2px;
  border-top: 1px solid var(--app-border);
  min-height: 40px;
}

.bible-touch-cancel-zone {
  width: 100%;
  min-height: 36px;
  padding: 6px 12px;
  border-radius: var(--app-radius-pill);
  border: 1px dashed var(--app-border-strong);
  background: var(--app-surface);
  color: var(--app-ink);
  font-size: 0.82rem;
  font-weight: 600;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
}

.bible-touch-cancel-zone.is-cancel-active {
  border-style: solid;
  border-color: color-mix(in srgb, var(--app-rose-ink) 40%, transparent);
  background: var(--app-rose-bg);
  color: var(--app-rose-ink);
}

.bible-shelf-footer__info {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  min-width: 0;
}

.bible-shelf-footer__hint {
  font-size: 0.8rem;
  color: var(--app-muted);
  line-height: 1.3;
}

.bible-slot-counter {
  display: inline-flex;
  align-items: center;
  color: var(--app-dim);
  font-size: 0.78rem;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}

.bible-shelf-footer__controls {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  flex-shrink: 0;
}

.bible-step-btn {
  min-width: 36px;
  min-height: 36px;
  border-radius: var(--app-radius-pill);
  border: 1px solid var(--app-border-strong);
  background: var(--app-card);
  color: var(--app-muted);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: background-color 0.16s ease, color 0.16s ease, border-color 0.16s ease;
}

.bible-step-btn:hover:not(:disabled) {
  background: var(--app-surface-hover);
  border-color: var(--app-accent-border);
  color: var(--app-ink);
}

.bible-step-btn:disabled {
  opacity: 0.35;
  cursor: not-allowed;
}

.bible-sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  padding: 0;
  margin: -1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
  white-space: nowrap;
  border: 0;
}

/* Review Mode (Finished): Clean Typographic List */
.bible-review-list {
  list-style: none;
  margin: 0;
  padding: 4px 0;
  display: flex;
  flex-direction: column;
}

.bible-review-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 10px 8px;
  border-bottom: 1px solid var(--app-border);
}

.bible-review-row:last-child {
  border-bottom: 0;
}

.bible-review-row__main {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
  flex: 1;
}

.bible-review-row__num {
  font-size: 0.78rem;
  font-weight: 700;
  color: var(--app-dim);
  font-variant-numeric: tabular-nums;
  min-width: 28px;
  flex-shrink: 0;
}

.bible-review-row__name {
  font-size: 0.96rem;
  font-weight: 600;
  color: var(--app-ink);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.bible-review-row__tags {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-shrink: 0;
}

.bible-review-slot-item {
  display: flex;
  padding: 6px 0;
}

.bible-review-slot-band {
  width: 100%;
  padding: 9px 12px;
  border-radius: var(--app-radius-sm);
  font-size: 0.88rem;
  font-weight: 600;
  display: flex;
  align-items: center;
  gap: 10px;
}

.bible-review-slot-band.is-wrong {
  background: var(--app-rose-bg);
  border: 1px solid color-mix(in srgb, var(--app-rose-ink) 32%, transparent);
  color: var(--app-rose-ink);
}

@media (prefers-reduced-motion: no-preference) {
  .bible-review-slot-band.is-wrong {
    animation: bible-shake 0.36s ease;
  }
}

.bible-review-slot-band.is-correct-reveal {
  background: var(--app-mint-bg);
  border: 1px solid color-mix(in srgb, var(--app-mint-ink) 32%, transparent);
  color: var(--app-mint-ink);
}

.bible-slot-btn__icon {
  width: 22px;
  height: 22px;
  border-radius: 999px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.bible-slot-btn__icon--wrong {
  background: color-mix(in srgb, var(--app-rose-ink) 18%, transparent);
  color: var(--app-rose-ink);
}

.bible-slot-btn__icon--correct {
  background: color-mix(in srgb, var(--app-mint-ink) 18%, transparent);
  color: var(--app-mint-ink);
}

.bible-slot-btn__text {
  text-align: left;
  line-height: 1.3;
}

@keyframes bible-text-settle {
  0% { transform: scale(1.36); }
  100% { transform: scale(var(--book-scale, 1)); }
}

@keyframes bible-shake {
  0%, 100% { transform: translateX(0); }
  25% { transform: translateX(-5px); }
  50% { transform: translateX(5px); }
  75% { transform: translateX(-3px); }
}

@media (max-width: 600px) {
  .bible-shelf-footer__hint {
    font-size: 0.76rem;
  }
}

@media (prefers-reduced-motion: reduce) {
  .bible-timer__fill,
  .bible-progress-bar__fill,
  .bible-active-slot-btn,
  .bible-book-row,
  .bible-book-row__content,
  .bible-cursor-lens {
    transition: none;
  }

  .bible-book-row__content {
    transform: none;
  }
}
</style>
