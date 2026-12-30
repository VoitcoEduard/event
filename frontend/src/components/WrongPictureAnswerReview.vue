<template>
  <section class="wrong-picture-answer-review" aria-labelledby="wrong-picture-review-title">
    <header class="wrong-picture-answer-review__header">
      <div>
        <p class="wrong-picture-answer-review__eyebrow">{{ $t('quiz.player.wrong_picture_review.eyebrow') }}</p>
        <h1 id="wrong-picture-review-title">{{ $t('quiz.player.wrong_picture_review.title') }}</h1>
      </div>
      <div class="wrong-picture-answer-review__total">
        <span>{{ $t('quiz.player.wrong_picture_review.total_score') }}</span>
        <strong>+{{ review.totalScore.toLocaleString() }}</strong>
      </div>
    </header>

    <div class="wrong-picture-answer-review__summary" aria-live="polite">
      <span class="summary-item summary-item--correct">
        <AppIcon class="summary-icon" name="check" :size="16" />
        {{ $t('quiz.player.wrong_picture_review.correct_count', { count: review.correctCount }) }}
      </span>
      <span class="summary-item summary-item--incorrect">
        <AppIcon class="summary-icon" name="close" :size="16" />
        {{ $t('quiz.player.wrong_picture_review.incorrect_count', { count: review.incorrectCount }) }}
      </span>
    </div>

    <div v-if="review.guesses.length" class="wrong-picture-answer-review__list">
      <article
        v-for="guess in review.guesses"
        :key="guess.number"
        class="wrong-picture-answer-card"
        :class="guess.isCorrect ? 'is-correct' : 'is-incorrect'"
      >
        <WrongPictureTargetCrop
          class="wrong-picture-answer-card__crop"
          :image-url="review.imageUrl"
          :target="cropTarget(guess)"
          :show-marker="false"
        />

        <div class="wrong-picture-answer-card__details">
          <div class="wrong-picture-answer-card__header">
            <div>
              <span class="wrong-picture-answer-card__number">
                {{ $t('quiz.player.wrong_picture_review.answer', { number: guess.number }) }}
              </span>
              <span class="wrong-picture-answer-card__status">
                <AppIcon :name="guess.isCorrect ? 'check' : 'close'" :size="15" aria-hidden="true" />
                {{ guess.isCorrect ? $t('quiz.player.correct') : $t('quiz.player.incorrect') }}
              </span>
            </div>
            <span class="wrong-picture-answer-card__points">
              {{ $t('quiz.player.wrong_picture_review.points', { points: guess.scoreEarned.toLocaleString() }) }}
            </span>
          </div>

          <p v-if="guess.isCorrect" class="wrong-picture-answer-card__target">
            {{ matchedTarget(guess)?.label || $t('quiz.player.wrong_picture_review.correct_location') }}
          </p>
        </div>
      </article>
    </div>

    <div v-else class="wrong-picture-answer-review__empty">
      <span aria-hidden="true">◎</span>
      <p>{{ $t('quiz.player.wrong_picture_review.no_answers') }}</p>
    </div>
  </section>
</template>

<script setup>
import WrongPictureTargetCrop from './WrongPictureTargetCrop.vue'
import AppIcon from './AppIcon.vue'

const props = defineProps({
  review: {
    type: Object,
    required: true
  }
})

const matchedTarget = (guess) => {
  if (!guess.isCorrect) return null
  return props.review.targets?.find((target) => target.id === guess.targetId) || null
}

const cropTarget = (guess) => {
  const target = matchedTarget(guess)

  return {
    xPercent: guess.xPercent,
    yPercent: guess.yPercent,
    radius: target?.radius || 5
  }
}
</script>

<style scoped>
.wrong-picture-answer-review {
  width: min(100%, 900px);
  height: 100%;
  min-height: 0;
  box-sizing: border-box;
  overflow: auto;
  margin-inline: auto;
  padding: 12px clamp(16px, 4vw, 48px) 32px;
  color: var(--app-ink, #14213d);
  text-align: left;
  font-family: var(--app-font, ui-sans-serif, system-ui, sans-serif);
}

.wrong-picture-answer-review__header {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 20px;
  padding: 8px 0 20px;
}

.wrong-picture-answer-review__eyebrow {
  margin: 0 0 4px;
  color: var(--app-dim, #60708f);
  font-size: 0.78rem;
  font-weight: 800;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.wrong-picture-answer-review h1 {
  margin: 0;
  font-size: clamp(1.5rem, 4vw, 2.2rem);
  font-weight: 800;
  letter-spacing: -0.025em;
  line-height: 1.1;
  color: var(--app-ink, #14213d);
}

.wrong-picture-answer-review__total {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  color: var(--app-muted, #465472);
  font-size: 0.8rem;
  font-weight: 700;
  white-space: nowrap;
}

.wrong-picture-answer-review__total strong {
  color: var(--app-accent, #2563eb);
  font-size: clamp(1.4rem, 3vw, 2.1rem);
  font-weight: 800;
  font-variant-numeric: tabular-nums;
  line-height: 1.1;
}

.wrong-picture-answer-review__summary {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-bottom: 18px;
  font-size: 0.9rem;
  font-weight: 800;
}

.summary-item {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 7px 13px;
  border: 1px solid var(--app-border, rgba(20, 33, 61, 0.14));
  border-radius: 999px;
  background: var(--app-card, #ffffff);
}

.summary-item--correct {
  background: var(--app-mint-bg, #dcfce7);
  border-color: color-mix(in srgb, var(--app-mint-ink, #15803d) 30%, transparent);
  color: var(--app-mint-ink, #15803d);
}

.summary-item--incorrect {
  background: var(--app-rose-bg, #fee2e2);
  border-color: color-mix(in srgb, var(--app-rose-ink, #b91c1c) 30%, transparent);
  color: var(--app-rose-ink, #b91c1c);
}

.summary-icon {
  display: inline-flex;
  width: 20px;
  height: 20px;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  font-size: 0.85rem;
}

.summary-item--correct .summary-icon {
  background: var(--app-mint-ink, #15803d);
  color: var(--app-mint-bg, #dcfce7);
}

.summary-item--incorrect .summary-icon {
  background: var(--app-rose-ink, #b91c1c);
  color: var(--app-rose-bg, #fee2e2);
}

.wrong-picture-answer-review__list {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 10px;
  padding-bottom: 12px;
}

.wrong-picture-answer-card {
  display: grid;
  grid-template-columns: 112px minmax(0, 1fr);
  align-items: center;
  gap: 16px;
  min-width: 0;
  padding: 12px;
  border: 1.5px solid var(--app-border, rgba(20, 33, 61, 0.14));
  border-radius: var(--app-radius-lg, 12px);
  background: var(--app-card, #ffffff);
  box-shadow: var(--app-shadow-soft, 0 1px 2px rgba(20, 33, 61, 0.06));
}

.wrong-picture-answer-card.is-correct {
  border-color: color-mix(in srgb, var(--app-mint-ink, #15803d) 45%, var(--app-border, rgba(20, 33, 61, 0.14)));
}

.wrong-picture-answer-card.is-incorrect {
  border-color: color-mix(in srgb, var(--app-rose-ink, #b91c1c) 45%, var(--app-border, rgba(20, 33, 61, 0.14)));
}

.wrong-picture-answer-card__details {
  min-width: 0;
}

.wrong-picture-answer-card__header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
}

.wrong-picture-answer-card__number,
.wrong-picture-answer-card__status,
.wrong-picture-answer-card__points {
  display: block;
}

.wrong-picture-answer-card__number {
  font-size: 0.95rem;
  font-weight: 800;
  color: var(--app-ink, #14213d);
}

.wrong-picture-answer-card__status {
  margin-top: 2px;
  color: var(--app-muted, #465472);
  font-size: 0.78rem;
  font-weight: 700;
}

.is-correct .wrong-picture-answer-card__status {
  color: var(--app-mint-ink, #15803d);
}

.is-incorrect .wrong-picture-answer-card__status {
  color: var(--app-rose-ink, #b91c1c);
}

.wrong-picture-answer-card__points {
  color: var(--app-ink, #14213d);
  font-size: 0.8rem;
  font-weight: 800;
  font-variant-numeric: tabular-nums;
  text-align: right;
}

.wrong-picture-answer-card__crop {
  display: block;
  width: 112px;
  border-radius: var(--app-radius-sm, 8px);
  overflow: hidden;
  border: 1px solid var(--app-border, rgba(20, 33, 61, 0.14));
}

.wrong-picture-answer-card__target {
  margin: 7px 0 0;
  color: var(--app-muted, #465472);
  font-size: 0.82rem;
  line-height: 1.35;
  overflow-wrap: anywhere;
}

.wrong-picture-answer-review__empty {
  display: flex;
  min-height: 240px;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  background: var(--app-card, #ffffff);
  border: 1.5px dashed var(--app-border-strong, rgba(20, 33, 61, 0.24));
  border-radius: var(--app-radius-lg, 12px);
  color: var(--app-muted, #465472);
  text-align: center;
}

.wrong-picture-answer-review__empty > span {
  color: var(--app-rose-ink, #b91c1c);
  font-size: 3rem;
}

.wrong-picture-answer-review__empty p {
  margin: 0;
  font-weight: 700;
}

@media (max-width: 600px) {
  .wrong-picture-answer-review {
    padding-right: 12px;
    padding-left: 12px;
  }

  .wrong-picture-answer-review__header {
    align-items: flex-start;
    flex-direction: column;
    gap: 10px;
  }

  .wrong-picture-answer-review__total {
    align-items: flex-start;
    flex-direction: row;
    gap: 8px;
  }

  .wrong-picture-answer-card {
    grid-template-columns: 88px minmax(0, 1fr);
    gap: 10px;
    padding: 8px;
  }

  .wrong-picture-answer-card__crop {
    width: 88px;
  }
}
</style>
