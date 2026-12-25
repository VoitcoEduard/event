import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import enLocale from '../src/locales/en.json'
import SoloGamePlayScreen from '../src/views/SoloGamePlayScreen.vue'
import SoloQuizPlayer from '../src/components/SoloQuizPlayer.vue'
import SoloPostGameSummary from '../src/components/SoloPostGameSummary.vue'

function resolveEn(key, paramsOrFallback, maybeFallback) {
  let value = enLocale
  for (const part of String(key).split('.')) {
    value = value && typeof value === 'object' ? value[part] : undefined
  }
  if (typeof value === 'string') {
    if (paramsOrFallback && typeof paramsOrFallback === 'object') {
      return value.replace(/\{(\w+)\}/g, (_, name) => (
        paramsOrFallback[name] !== undefined ? String(paramsOrFallback[name]) : `{${name}}`
      ))
    }
    return value
  }
  if (typeof paramsOrFallback === 'string') return paramsOrFallback
  if (typeof maybeFallback === 'string') return maybeFallback
  return key
}

const { mockSoloService, mockDialogConfirm } = vi.hoisted(() => ({
  mockSoloService: {
    getStoredSoloPlayer: vi.fn(),
    createSoloPlayer: vi.fn(),
    updateSoloPlayerName: vi.fn(),
    getSoloGame: vi.fn(),
    getSoloLeaderboard: vi.fn(),
    startSoloRun: vi.fn(),
    getSoloRun: vi.fn(),
    submitSoloAnswer: vi.fn(),
    finishSoloRun: vi.fn(),
    clearSoloPlayer: vi.fn()
  },
  mockDialogConfirm: vi.fn()
}))

vi.mock('../src/services/soloGames', () => mockSoloService)
vi.mock('../src/components/SoloLeaderboardPanel.vue', () => ({
  default: {
    name: 'SoloLeaderboardPanel',
    props: ['entries', 'callerEntry', 'callerPlayerId', 'total', 'loading', 'hasMore'],
    emits: ['load-more'],
    template: '<div class="solo-leaderboard-stub" :data-caller-id="callerPlayerId">{{ entries?.length || 0 }} entries</div>'
  }
}))
vi.mock('../src/components/SoloNicknameModal.vue', () => ({
  default: {
    name: 'SoloNicknameModal',
    props: ['open', 'initialName'],
    emits: ['close', 'saved'],
    template: '<div v-if="open" class="solo-nickname-modal-stub"></div>'
  }
}))
vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { slug: 'science-trivia' } })
}))
vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (...args) => resolveEn(...args),
    locale: { value: 'en' }
  })
}))
vi.mock('../src/services/media', () => ({
  getImageUrl: (id) => `/media/${id}`
}))
vi.mock('../src/composables/useDialog', () => ({
  useDialog: () => ({ confirm: mockDialogConfirm })
}))

const globalMountOptions = {
  mocks: {
    $t: (...args) => resolveEn(...args)
  },
  stubs: {
    'router-link': {
      props: ['to'],
      template: '<a :href="to"><slot /></a>'
    },
    AppIcon: {
      props: ['name', 'size'],
      template: '<span class="app-icon-stub" :data-icon="name"></span>'
    },
    ZoomPanImage: {
      template: '<div class="zoom-pan-stub"><slot /></div>'
    },
    RangeComponent: {
      props: ['modelValue', 'min', 'max', 'step', 'unit', 'decimalPlaces'],
      emits: ['update:modelValue'],
      template: '<button type="button" class="range-stub" @click="$emit(\'update:modelValue\', 42)">Range {{ modelValue }}</button>'
    },
    HorizontalCarousel: {
      props: ['images', 'initialIndex'],
      emits: ['snap'],
      template: '<button type="button" class="carousel-stub" @click="$emit(\'snap\', 1)">Carousel {{ images?.length }}</button>'
    },
    MapCoordinatePicker: {
      props: ['imageUrl', 'maxTargets', 'showTargetCount', 'initialMarkers'],
      emits: ['update:markers'],
      template: '<button type="button" class="map-picker-stub" @click="$emit(\'update:markers\', [{ xPercent: 25, yPercent: 50, isPlaced: true }])">MapPicker</button>'
    },
    WrongPictureAnswerReview: {
      props: ['review'],
      template: '<div class="wp-review-stub">Review {{ review.totalScore }}</div>'
    },
    SoloLeaderboardPanel: {
      props: ['entries', 'callerEntry', 'callerPlayerId', 'total', 'loading', 'hasMore'],
      emits: ['load-more'],
      template: '<div class="solo-leaderboard-stub" :data-caller-id="callerPlayerId">{{ entries?.length || 0 }} entries</div>'
    },
    SoloNicknameModal: {
      props: ['open', 'initialName'],
      emits: ['close', 'saved'],
      template: '<div v-if="open" class="solo-nickname-modal-stub"></div>'
    }
  }
}

const baseGame = {
  id: 'g1',
  slug: 'science-trivia',
  gameType: 'quiz',
  title: 'Science Trivia',
  description: 'Test your knowledge',
  leaderboardEnabled: true,
  questionCount: 7,
  config: {
    useQuestionTimers: false,
    showCorrectAnswer: true,
    shuffleQuestions: false
  }
}

let wrapper = null

beforeEach(() => {
  vi.clearAllMocks()
  sessionStorage.clear()
  mockSoloService.getStoredSoloPlayer.mockReturnValue({ id: 'p1', displayName: 'Ada' })
  mockSoloService.getSoloGame.mockResolvedValue(baseGame)
  mockSoloService.getSoloLeaderboard.mockResolvedValue({ entries: [], callerEntry: null, total: 0 })
  mockDialogConfirm.mockResolvedValue(true)
})

afterEach(() => {
  wrapper?.unmount()
  wrapper = null
})

describe('SoloQuizPlayer question types', () => {
  it('supports classic questions with shape icons and advances to next question', async () => {
    mockSoloService.submitSoloAnswer.mockResolvedValue({
      correct: true,
      pointsEarned: 950,
      totalScore: 950,
      streak: 1,
      correctAnswer: 1,
      finished: false,
      currentIndex: 1,
      nextQuestion: {
        id: 'q2',
        type: 'true_false',
        text: 'Earth is round?',
        answers: ['True', 'False']
      },
      questionStartedAt: Date.now()
    })

    wrapper = mount(SoloQuizPlayer, {
      props: {
        game: baseGame,
        runId: 'run-1',
        runToken: 'tok-1',
        initialState: {
          totalQuestions: 2,
          currentIndex: 0,
          score: 0,
          streak: 0,
          questionStartedAt: Date.now(),
          currentQuestion: {
            id: 'q1',
            type: 'classic',
            text: 'Chemical symbol for water?',
            answers: ['CO2', 'H2O', 'O2', 'NaCl']
          }
        }
      },
      global: globalMountOptions
    })

    const icons = wrapper.findAll('.solo-choice-card__icon .app-icon-stub').map((el) => el.attributes('data-icon'))
    expect(icons).toEqual(['triangle', 'diamond', 'circle', 'square'])

    await wrapper.findAll('.solo-choice-card')[1].trigger('click')
    await flushPromises()

    expect(mockSoloService.submitSoloAnswer).toHaveBeenCalledWith('run-1', 'tok-1', {
      questionIndex: 0,
      answerIndex: 1
    })
    expect(wrapper.text()).toContain('Correct!')
    expect(wrapper.text()).toContain('+950')
    expect(wrapper.text()).toContain('H2O')

    await wrapper.find('.solo-submit-btn--next').trigger('click')
    expect(wrapper.text()).toContain('Earth is round?')
  })

  it('supports true_false questions', async () => {
    mockSoloService.submitSoloAnswer.mockResolvedValue({
      correct: true,
      pointsEarned: 1000,
      totalScore: 1000,
      streak: 1,
      correctAnswer: 0,
      finished: true,
      summary: { score: 1000, correctCount: 1, totalQuestions: 1, totalTimeMs: 1200 }
    })

    wrapper = mount(SoloQuizPlayer, {
      props: {
        game: baseGame,
        runId: 'run-1',
        runToken: 'tok-1',
        initialState: {
          totalQuestions: 1,
          currentIndex: 0,
          score: 0,
          streak: 0,
          questionStartedAt: Date.now(),
          currentQuestion: {
            id: 'q-tf',
            type: 'true_false',
            text: 'The sun is a star.'
          }
        }
      },
      global: globalMountOptions
    })

    const buttons = wrapper.findAll('.solo-choice-card')
    expect(buttons).toHaveLength(2)
    await buttons[0].trigger('click')
    await flushPromises()

    expect(mockSoloService.submitSoloAnswer).toHaveBeenCalledWith('run-1', 'tok-1', {
      questionIndex: 0,
      answerIndex: 0
    })
    expect(wrapper.text()).toContain('See Results')
  })

  it('supports multi_select questions with sorted answerIndices', async () => {
    mockSoloService.submitSoloAnswer.mockResolvedValue({
      correct: true,
      pointsEarned: 800,
      totalScore: 800,
      streak: 1,
      correctAnswer: [0, 2],
      finished: true,
      summary: { score: 800, correctCount: 1, totalQuestions: 1, totalTimeMs: 2500 }
    })

    wrapper = mount(SoloQuizPlayer, {
      props: {
        game: baseGame,
        runId: 'run-1',
        runToken: 'tok-1',
        initialState: {
          totalQuestions: 1,
          currentIndex: 0,
          score: 0,
          streak: 0,
          questionStartedAt: Date.now(),
          currentQuestion: {
            id: 'q-ms',
            type: 'multi_select',
            text: 'Select prime numbers',
            answers: ['2', '4', '3', '9']
          }
        }
      },
      global: globalMountOptions
    })

    const checkboxes = wrapper.findAll('[role="checkbox"]')
    await checkboxes[2].trigger('click')
    await checkboxes[0].trigger('click')
    await wrapper.find('.solo-submit-btn').trigger('click')
    await flushPromises()

    expect(mockSoloService.submitSoloAnswer).toHaveBeenCalledWith('run-1', 'tok-1', {
      questionIndex: 0,
      answerIndices: [0, 2]
    })
  })

  it('supports number questions', async () => {
    mockSoloService.submitSoloAnswer.mockResolvedValue({
      correct: true,
      pointsEarned: 1000,
      totalScore: 1000,
      streak: 1,
      correctAnswer: 365,
      finished: true,
      summary: { score: 1000, correctCount: 1, totalQuestions: 1, totalTimeMs: 3000 }
    })

    wrapper = mount(SoloQuizPlayer, {
      props: {
        game: baseGame,
        runId: 'run-1',
        runToken: 'tok-1',
        initialState: {
          totalQuestions: 1,
          currentIndex: 0,
          score: 0,
          streak: 0,
          questionStartedAt: Date.now(),
          currentQuestion: {
            id: 'q-num',
            type: 'number',
            text: 'Days in a non-leap year?'
          }
        }
      },
      global: globalMountOptions
    })

    const input = wrapper.find('.solo-number__input')
    await input.setValue('365')
    await wrapper.find('.solo-submit-btn').trigger('click')
    await flushPromises()

    expect(mockSoloService.submitSoloAnswer).toHaveBeenCalledWith('run-1', 'tok-1', {
      questionIndex: 0,
      answerValue: 365
    })
  })

  it('supports range questions', async () => {
    mockSoloService.submitSoloAnswer.mockResolvedValue({
      correct: true,
      pointsEarned: 900,
      totalScore: 900,
      streak: 1,
      correctAnswer: 42,
      finished: true,
      summary: { score: 900, correctCount: 1, totalQuestions: 1, totalTimeMs: 2100 }
    })

    wrapper = mount(SoloQuizPlayer, {
      props: {
        game: baseGame,
        runId: 'run-1',
        runToken: 'tok-1',
        initialState: {
          totalQuestions: 1,
          currentIndex: 0,
          score: 0,
          streak: 0,
          questionStartedAt: Date.now(),
          currentQuestion: {
            id: 'q-rng',
            type: 'range',
            text: 'Meaning of life?',
            rangeConfig: { minValue: 0, maxValue: 100, step: 1, unit: '' }
          }
        }
      },
      global: globalMountOptions
    })

    await wrapper.find('.range-stub').trigger('click')
    await wrapper.find('.solo-submit-btn').trigger('click')
    await flushPromises()

    expect(mockSoloService.submitSoloAnswer).toHaveBeenCalledWith('run-1', 'tok-1', {
      questionIndex: 0,
      answerValue: 42
    })
  })

  it('supports correct_picture questions via HorizontalCarousel', async () => {
    mockSoloService.submitSoloAnswer.mockResolvedValue({
      correct: true,
      pointsEarned: 1000,
      totalScore: 1000,
      streak: 1,
      correctAnswer: 1,
      finished: true,
      summary: { score: 1000, correctCount: 1, totalQuestions: 1, totalTimeMs: 1800 }
    })

    wrapper = mount(SoloQuizPlayer, {
      props: {
        game: baseGame,
        runId: 'run-1',
        runToken: 'tok-1',
        initialState: {
          totalQuestions: 1,
          currentIndex: 0,
          score: 0,
          streak: 0,
          questionStartedAt: Date.now(),
          currentQuestion: {
            id: 'q-cp',
            type: 'correct_picture',
            text: 'Pick the Eiffel Tower',
            imageOptions: [{ imageId: 'img-a' }, { imageId: 'img-b' }]
          }
        }
      },
      global: globalMountOptions
    })

    await wrapper.find('.carousel-stub').trigger('click')
    await wrapper.find('.solo-submit-btn').trigger('click')
    await flushPromises()

    expect(mockSoloService.submitSoloAnswer).toHaveBeenCalledWith('run-1', 'tok-1', {
      questionIndex: 0,
      answerIndex: 1
    })
  })

  it('supports wrong_pictures questions and renders WrongPictureAnswerReview in feedback', async () => {
    mockSoloService.submitSoloAnswer.mockResolvedValue({
      correct: true,
      pointsEarned: 1000,
      totalScore: 1000,
      streak: 1,
      correctAnswer: [{ id: 't1', xPercent: 25, yPercent: 50, radius: 8 }],
      finished: true,
      summary: { score: 1000, correctCount: 1, totalQuestions: 1, totalTimeMs: 4000 }
    })

    wrapper = mount(SoloQuizPlayer, {
      props: {
        game: baseGame,
        runId: 'run-1',
        runToken: 'tok-1',
        initialState: {
          totalQuestions: 1,
          currentIndex: 0,
          score: 0,
          streak: 0,
          questionStartedAt: Date.now(),
          currentQuestion: {
            id: 'q-wp',
            type: 'wrong_pictures',
            text: 'Find the mistake',
            imageId: 'wp-img-1',
            wrongPictureConfig: { showTargetCount: true, targetCount: 1, maxPoints: 1000 }
          }
        }
      },
      global: globalMountOptions
    })

    await wrapper.find('.map-picker-stub').trigger('click')
    await wrapper.find('.solo-submit-btn').trigger('click')
    await flushPromises()

    expect(mockSoloService.submitSoloAnswer).toHaveBeenCalledWith('run-1', 'tok-1', {
      questionIndex: 0,
      guesses: [{ xPercent: 25, yPercent: 50 }]
    })
    expect(wrapper.find('.wp-review-stub').exists()).toBe(true)
    expect(wrapper.find('.wp-review-stub').text()).toContain('1000')
  })

  it('confirms quit via useDialog and calls finishSoloRun', async () => {
    mockSoloService.finishSoloRun.mockResolvedValue({
      runId: 'run-1',
      status: 'abandoned',
      summary: { score: 200, correctCount: 1, totalQuestions: 2, totalTimeMs: 5000 }
    })

    wrapper = mount(SoloQuizPlayer, {
      props: {
        game: baseGame,
        runId: 'run-1',
        runToken: 'tok-1',
        initialState: {
          totalQuestions: 2,
          currentIndex: 0,
          score: 0,
          streak: 0,
          questionStartedAt: Date.now(),
          currentQuestion: { id: 'q1', type: 'classic', text: 'Q1', answers: ['A', 'B'] }
        }
      },
      global: globalMountOptions
    })

    await wrapper.find('.solo-hud__quit').trigger('click')
    await flushPromises()

    expect(mockDialogConfirm).toHaveBeenCalled()
    expect(mockSoloService.finishSoloRun).toHaveBeenCalledWith('run-1', 'tok-1')
    expect(wrapper.emitted('quit')).toBeTruthy()
  })
})

describe('SoloGamePlayScreen refresh-safe resume', () => {
  it('offers and resumes an in-progress run stored in sessionStorage', async () => {
    sessionStorage.setItem('soloRun:science-trivia', JSON.stringify({ runId: 'run-resumed', runToken: 'tok-resumed' }))
    mockSoloService.getSoloRun.mockResolvedValue({
      runId: 'run-resumed',
      status: 'in_progress',
      game: baseGame,
      totalQuestions: 7,
      currentIndex: 3,
      score: 2400,
      streak: 2,
      questionStartedAt: Date.now(),
      currentQuestion: {
        id: 'q4',
        type: 'classic',
        text: 'Resumed Question 4',
        answers: ['A', 'B', 'C', 'D']
      }
    })

    wrapper = mount(SoloGamePlayScreen, { global: globalMountOptions })
    await flushPromises()

    expect(mockSoloService.getSoloRun).toHaveBeenCalledWith('run-resumed', 'tok-resumed')
    expect(wrapper.find('.solo-resume-card').exists()).toBe(true)
    expect(wrapper.text()).toContain('Continue from Question 4 of 7')

    await wrapper.find('.solo-resume-card .solo-btn--primary').trigger('click')
    await flushPromises()

    expect(wrapper.text()).toContain('Resumed Question 4')
    expect(wrapper.text()).toContain('Question 4 / 7')
  })
})

describe('SoloPostGameSummary', () => {
  it('displays New Personal Best! badge, stats, rank, and embedded leaderboard', () => {
    wrapper = mount(SoloPostGameSummary, {
      props: {
        game: baseGame,
        summary: {
          score: 4250,
          correctCount: 6,
          totalQuestions: 7,
          totalTimeMs: 18400,
          accuracyPercent: 85.7
        },
        isNewBest: true,
        rank: 2,
        callerPlayerId: 'p1',
        leaderboardEntries: [{ playerId: 'p1', displayName: 'Ada', primaryValue: 4250 }],
        leaderboardTotal: 1
      },
      global: globalMountOptions
    })

    expect(wrapper.text()).toContain('New Personal Best!')
    expect(wrapper.text()).toContain('4,250')
    expect(wrapper.text()).toContain('6 / 7')
    expect(wrapper.text()).toContain('18.4s')
    expect(wrapper.text()).toContain('Rank #2')
    expect(wrapper.find('.solo-leaderboard-stub').attributes('data-caller-id')).toBe('p1')
  })
})
