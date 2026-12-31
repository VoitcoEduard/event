<template>
  <div class="projector-view" :data-projector-theme="projectorTheme">
    <div class="language-switcher-container">
      <button
        type="button"
        class="projector-theme-btn"
        :aria-label="$t(projectorTheme === 'light' ? 'appearance.dark' : 'appearance.light')"
        :title="$t(projectorTheme === 'light' ? 'appearance.dark' : 'appearance.light')"
        @click="toggleProjectorTheme"
      >
        <AppIcon :name="projectorTheme === 'light' ? 'moon' : 'sun'" :size="16" />
      </button>
      <select :value="$i18n.locale" @change="changeLanguage" class="lang-select">
        <option value="en">English</option>
        <option value="ru">Русский</option>
        <option value="ro">Română</option>
      </select>
    </div>

    <div v-if="displayMode === 'idle'" class="projector-idle">
      <div class="projector-idle-grid">
        <div class="projector-idle-copy">
          <div class="projector-kicker">{{ $t("projector.kicker") }}</div>
          <h1 class="projector-event-title">{{ currentEvent?.name || $t('projector.event_fallback') }}</h1>
          <p v-if="currentEvent?.description" class="projector-event-description">
            {{ currentEvent.description }}
          </p>
          <div class="projector-join-meta">
            <div class="projector-pin-card">
              <span class="projector-pin-label">{{ $t('quiz.host.game_pin') }}</span>
              <span class="projector-pin-value">{{ pinCode }}</span>
            </div>
            <div class="projector-url">{{ joinUrl }}</div>
          </div>
        </div>

        <div class="projector-qr-shell">
          <div class="projector-qr-frame">
            <QRCodeVue :value="joinUrl" :size="360" level="H" />
          </div>
          <div class="projector-qr-caption">{{ $t('quiz.host.join_title') }}</div>
        </div>
      </div>
    </div>

    <div v-else-if="displayMode === 'connecting'" class="connecting-container">
      <div class="loading-content">
        <h1>{{ $t('projector.connecting') }}</h1>
        <div class="loader"></div>
      </div>
    </div>

    <div v-else-if="displayMode === 'error'" class="error-container">
      <h1>{{ $t('projector.conn_error') }}</h1>
      <p>{{ errorMessage }}</p>
      <button @click="retryConnection" class="retry-btn">{{ $t('projector.retry') }}</button>
    </div>

    <template v-else>
      <TeamsProjector v-if="isTeams" :key="activeModuleId" :event-id="eventId" :module-id="activeModuleId" />
      <SupplyHuntProjector
        v-else-if="isSupplyHunt"
        :key="`sh-${activeModuleId}`"
        :event-id="eventId"
        :module-id="activeModuleId"
        :pin="String(pinCode)"
        :join-url="joinUrl"
      />
      <SimpleQuizProjector
        v-else-if="isSimpleQuiz"
        :event-id="eventId"
        :module-id="activeModuleId"
        :pin="String(pinCode)"
        :visible="displayMode === 'module' || displayMode === 'idle'"
      />
      <div v-else-if="gameState === 'lobby'" class="state-container lobby-container">
        <div class="lobby-header">
          <h1 class="game-title">{{ $t('quiz.host.join_title') }}</h1>
          <div class="pin-display">
            <span class="pin-label">{{ $t('quiz.host.game_pin') }}</span>
            <span class="pin-code">{{ pinCode }}</span>
          </div>
          <div class="qr-container">
            <QRCodeVue :value="joinUrl" :size="220" level="H" />
          </div>
        </div>
        
        <div class="players-area">
          <div class="players-count">
            <span><AppIcon name="teams" :size="18" /> {{ players.length }}</span> {{ $t('quiz.host.players', players.length) }}
          </div>
          <div class="players-grid">
            <div v-for="player in players" :key="player.id" class="player-chip">
              {{ player.nickname }}
            </div>
          </div>
        </div>
      </div>

      <div v-else-if="gameState === 'get-ready'" class="state-container get-ready-container">
        <div class="loading-content">
          <h1>{{ $t('quiz.player.get_ready') }}</h1>
          <div class="loader"></div>
        </div>
      </div>

      <div v-else-if="gameState === 'question-active' || gameState === 'question-presenting'" class="state-container question-container has-edge-timer">
        <QuizTimerEdgeBar
          class="projector-edge-timer"
          :progress="stageTimerProgress"
          :duration-sec="stageTimerDuration"
          :phase="stageTimerPhase"
          :is-hurry="gameState === 'question-active' && countdown.isHurry.value"
          :is-critical="gameState === 'question-active' && countdown.isCritical.value"
        />
        <div class="question-header">
          <div class="question-header-left">
            <QuizTimerRing
              :progress="stageTimerProgress"
              :phase="stageTimerPhase"
              :is-hurry="gameState === 'question-active' && countdown.isHurry.value"
              :is-critical="gameState === 'question-active' && countdown.isCritical.value"
              :size="72"
            >
              <div class="timer" :class="{ 'timer-low': gameState === 'question-active' && timeRemaining <= 5 }" v-if="gameState === 'question-active'">
                {{ timeRemaining }}
              </div>
              <div class="timer timer--presenting" v-else-if="gameState === 'question-presenting'" :style="explainTimeRemaining > 0 ? '' : 'font-size: 1rem'">
                {{ explainTimeRemaining > 0 ? explainTimeRemaining : $t('quiz.player.get_ready') }}
              </div>
            </QuizTimerRing>
            <div class="proj-phase-meta">
              <div class="proj-phase-meta__row">
                <span
                  class="proj-phase-badge"
                  :class="{ 'is-hurry': gameState === 'question-active' && timeRemaining <= 5 }"
                >
                  {{ gameState === 'question-presenting' ? $t('quiz.player.get_ready') : (timeRemaining <= 5 ? $t('quiz.timer.hurry') : $t('quiz.timer.answering')) }}
                </span>
                <span v-if="autoAdvance" class="proj-auto-chip">{{ $t('quiz.timer.auto_badge') }}</span>
              </div>
              <span class="proj-phase-sub" v-if="gameState === 'question-active'">
                {{ $t('quiz.timer.seconds_remaining', { sec: timeRemaining }) }}
              </span>
            </div>
          </div>
          <div class="proj-header-right">
            <div v-if="showStepPips" class="proj-step-pips" aria-hidden="true">
              <span
                v-for="n in totalQuestions"
                :key="n"
                class="proj-step-pip"
                :class="{ 'is-done': n - 1 < currentQuestionIndex, 'is-current': n - 1 === currentQuestionIndex }"
              ></span>
            </div>
            <div class="question-counter">{{ currentQuestionIndex + 1 }} / {{ totalQuestions }}</div>
          </div>
        </div>

        <div v-if="isCorrectPicture" class="correct-picture-layout">
           <div class="cp-images-grid">
              <div 
                v-for="(option, idx) in currentQuestion.imageOptions" 
                :key="idx"
                class="cp-image-card"
              >
                 <img :src="getImageUrl(option.imageId)" class="cp-image" decoding="async" loading="eager" />
                 <div class="cp-number-badge">{{ idx + 1 }}</div>
              </div>
           </div>
           <div class="cp-question-text">
              <h2>{{ currentQuestion.text }}</h2>
           </div>
        </div>

        <div v-else-if="isWrongPictures" class="wrong-picture-layout">
          <div class="question-text-overlay-wp">
             <h2>{{ currentQuestion.text }}</h2>
          </div>
          <div class="wp-image-container">
             <img :src="questionImageUrl" class="wp-big-img" decoding="async" loading="eager" />
          </div>
        </div>

        <div v-else class="question-main-content">
          <div class="question-column">
            <div class="question-card" :class="{ 'has-image': !!questionImageUrl }">
              <div v-if="questionImageUrl" class="question-image-container">
                <img :src="questionImageUrl" :alt="currentQuestion?.imageAlt || $t('projector.question_image')" class="question-image" decoding="async" loading="eager" />
                <div class="image-overlay-gradient"></div>
              </div>
              <div class="question-text-overlay">
                <h2 class="question-text" :style="{ fontSize: questionFontSize }">{{ currentQuestion?.text }}</h2>
              </div>
            </div>
          </div>

          <div class="answers-column">
            <div v-if="isRange" class="range-projector-view">
              <div class="sbs-label sbs-label-max">
                {{ formatWithUnit(currentQuestion?.rangeConfig?.maxValue, currentQuestion?.rangeConfig?.unit) }}
              </div>

              <div class="sbs-track">
                <div class="sbs-track-fill sbs-fill-anim"></div>
                <div class="sbs-thumb sbs-thumb-pulse">
                  <div class="sbs-thumb-lines"><span></span><span></span><span></span></div>
                </div>
              </div>

              <div class="sbs-label sbs-label-min">
                {{ formatWithUnit(currentQuestion?.rangeConfig?.minValue, currentQuestion?.rangeConfig?.unit) }}
              </div>

              <div class="sbs-hint">{{ $t("projector.scroll_hint") }}</div>
            </div>
            <template v-else-if="isNumber">
              <div class="number-host-view">
                <div class="nh-input-icon"><AppIcon name="hash" :size="32" /></div>
                <div class="nh-label">{{ $t('quiz.host.players_entering_number') }}</div>
              </div>
            </template>
            <template v-else>
              <div 
                v-for="(answer, idx) in currentQuestion?.answers" 
                :key="idx" 
                class="answer-card-stacked"
                :class="getAnswerColorClass(idx)"
                v-show="!isTrueFalse || idx < 2"
              >
                <span class="answer-shape-chip"><AppIcon class="answer-icon" :name="getShapeIcon(idx)" :size="30" /></span>
                <div class="answer-text" :style="{ fontSize: getAnswerFontSize(answer) }">{{ isTrueFalse ? (idx === 0 ? $t('quiz.player.true') : $t('quiz.player.false')) : answer }}</div>
              </div>
            </template>
          </div>
        </div>
        
        <div class="answer-counter-widget">
          <div class="counter-value">{{ totalAnswered }}</div>
          <div class="counter-label">{{ $t('quiz.host.answers_label') }}</div>
        </div>
      </div>

      <div v-else-if="gameState === 'results'" class="state-container results-container-new" :class="{ 'has-edge-timer': autoAdvance }">
        <QuizTimerEdgeBar
          v-if="autoAdvance"
          class="projector-edge-timer"
          :progress="revealCountdown.progress.value"
          :duration-sec="revealCountdown.durationSec.value || 3"
          phase="reveal"
        />
        <div class="question-header">
           <div class="question-header-left">
             <QuizTimerRing
               v-if="autoAdvance"
               :progress="revealCountdown.progress.value"
               phase="reveal"
               :size="60"
             >
               <div class="timer timer--reveal">{{ revealDisplaySeconds }}</div>
             </QuizTimerRing>
             <div class="proj-phase-meta">
               <div class="results-mode-title">{{ $t('quiz.host.results_title', { num: currentQuestionIndex + 1 }) }}</div>
               <div v-if="autoAdvance" class="proj-next-inline">
                 <span>{{ isLastQuestion ? $t('quiz.timer.results_in', { sec: revealRemainingLabel }) : $t('quiz.timer.next_in', { sec: revealRemainingLabel }) }}</span>
                 <span class="proj-next-inline__track">
                   <span class="proj-next-inline__fill" :style="{ width: `${revealCountdown.progress.value * 100}%` }"></span>
                 </span>
               </div>
             </div>
           </div>
           <div class="proj-header-right">
             <div v-if="showStepPips" class="proj-step-pips" aria-hidden="true">
               <span
                 v-for="n in totalQuestions"
                 :key="n"
                 class="proj-step-pip"
                 :class="{ 'is-done': n - 1 <= currentQuestionIndex }"
               ></span>
             </div>
             <div class="question-counter">{{ currentQuestionIndex + 1 }} / {{ totalQuestions }}</div>
           </div>
        </div>

        <div v-if="isCorrectPicture" class="correct-picture-results">
          <div class="cp-correct-hero">
            <div v-for="(option, idx) in currentQuestion.imageOptions" :key="idx">
              <div v-if="isAnswerCorrect(idx)" class="cp-hero-frame">
                <div class="cp-hero-glow"></div>
                <img :src="getImageUrl(option.imageId)" class="cp-hero-img" decoding="async" loading="eager" />
                <div class="cp-hero-check"><AppIcon name="check" :size="24" /></div>
                <div class="cp-hero-label">{{ currentQuestion.text }}</div>
              </div>
            </div>
          </div>
          <div class="cp-wrong-thumbnails">
            <template v-for="(option, idx) in currentQuestion.imageOptions" :key="idx">
              <div v-if="!isAnswerCorrect(idx)" class="cp-thumb-card">
                <img :src="getImageUrl(option.imageId)" class="cp-thumb-img" decoding="async" loading="eager" />
                <div class="cp-thumb-count">{{ answerCounts[idx] || 0 }}</div>
              </div>
            </template>
          </div>
        </div>

        <div v-else-if="isWrongPictures" class="wrong-picture-results">
          <div class="question-text-overlay-wp">
            <h2>{{ currentQuestion.text }}</h2>
          </div>

          <div class="wp-result-stage">
            <div v-if="wrongPictureTargets.length" class="wp-result-progress" :aria-label="$t('projector.answer_progress')">
              <span
                v-for="(target, idx) in wrongPictureTargets"
                :key="target.id || idx"
                :class="{
                  'is-active': wpResultMode === 'targets' && idx === wpResultTargetIndex,
                  'is-complete': wpResultMode === 'overview' || idx < wpResultTargetIndex
                }"
              >
                {{ idx + 1 }}
              </span>
            </div>

            <WrongPictureTargetCrop
              v-if="questionImageUrl && activeWrongPictureTarget && wpResultMode === 'targets' && revealCorrect"
              class="wp-result-target-crop"
              :image-url="questionImageUrl"
              :target="activeWrongPictureTarget"
              :target-number="wpResultTargetIndex + 1"
              :label="activeWrongPictureTarget.label"
            />

            <div
              v-else-if="questionImageUrl && wrongPictureTargets.length && wpResultMode === 'overview'"
              class="wp-result-overview"
              :style="wrongPictureOverviewSize"
            >
              <img :src="questionImageUrl" class="wp-big-img" decoding="async" loading="eager" @load="onWrongPictureImageLoad" />
              <div
                v-for="(target, idx) in wrongPictureTargets"
                :key="target.id || idx"
                class="wp-target-area"
                :class="{ 'wp-target-reveal': revealCorrect }"
                :style="{
                  left: `${target.xPercent}%`,
                  top: `${target.yPercent}%`,
                  width: `${target.radius * 2}%`,
                  aspectRatio: '1'
                }"
              >
                <div class="wp-target-pulse"></div>
                <div class="wp-target-label">{{ target.label || idx + 1 }}</div>
              </div>
            </div>

            <div v-else-if="questionImageUrl" class="wp-result-overview" :style="wrongPictureOverviewSize">
              <img :src="questionImageUrl" class="wp-big-img" decoding="async" loading="eager" @load="onWrongPictureImageLoad" />
            </div>
          </div>
        </div>

        <div v-else-if="isRange" class="range-results-new">
          <div class="question-column">
            <div class="question-card" :class="{ 'has-image': !!questionImageUrl }">
              <div v-if="questionImageUrl" class="question-image-container">
                <img :src="questionImageUrl" :alt="currentQuestion?.imageAlt || $t('projector.question_image')" class="question-image" decoding="async" loading="eager" />
                <div class="image-overlay-gradient"></div>
              </div>
              <div class="question-text-overlay">
                <h2 class="question-text" :style="{ fontSize: questionFontSize }">{{ currentQuestion?.text }}</h2>
              </div>
            </div>
          </div>

          <div class="answers-column">
            <div class="range-result-timeline">
              <div class="srt-correct-badge" :class="{ 'srt-reveal': revealCorrect }">
                <AppIcon class="srt-check" name="check" :size="18" />
                <span class="srt-value">{{ formatWithUnit(currentQuestion?.correctValue, currentQuestion?.rangeConfig?.unit) }}</span>
              </div>

              <div class="srt-label srt-label-max">
                {{ formatWithUnit(currentQuestion?.rangeConfig?.maxValue, currentQuestion?.rangeConfig?.unit) }}
              </div>

              <div class="srt-track">
                <div 
                  class="srt-fill"
                  :style="{ height: revealCorrect ? correctMarkerPercentage + '%' : '0%' }"
                ></div>
                <div 
                  class="srt-marker"
                  :class="{ 'srt-marker-reveal': revealCorrect }"
                  :style="{ bottom: correctMarkerPercentage + '%' }"
                >
                  <div class="srt-marker-line"></div>
                  <div class="srt-marker-bubble">
                    {{ formatWithUnit(currentQuestion?.correctValue, currentQuestion?.rangeConfig?.unit) }}
                  </div>
                </div>
              </div>

              <div class="srt-label srt-label-min">
                {{ formatWithUnit(currentQuestion?.rangeConfig?.minValue, currentQuestion?.rangeConfig?.unit) }}
              </div>
            </div>
          </div>
        </div>

        <div v-else-if="isNumber" class="number-results-host">
          <div class="question-column">
            <div class="question-card" :class="{ 'has-image': !!questionImageUrl }">
              <div v-if="questionImageUrl" class="question-image-container">
                <img :src="questionImageUrl" :alt="currentQuestion?.imageAlt || $t('projector.question_image')" class="question-image" decoding="async" loading="eager" />
                <div class="image-overlay-gradient"></div>
              </div>
              <div class="question-text-overlay">
                <h2 class="question-text" :style="{ fontSize: questionFontSize }">{{ currentQuestion?.text }}</h2>
              </div>
            </div>
          </div>
          <div class="answers-column">
             <div class="number-result-card">
                <div class="nr-label">{{ $t('quiz.host.correct_answer') }}</div>
                <div class="nr-value">{{ currentQuestion?.correctNumber }}</div>
                <div class="nr-check"><AppIcon name="check" :size="20" /></div>
             </div>
          </div>
        </div>

        <div v-else class="question-main-content">
          <div class="question-column">
            <div class="question-card has-distribution" :class="{ 'has-image': !!questionImageUrl }">
              <div v-if="questionImageUrl" class="question-image-container">
                <img :src="questionImageUrl" :alt="currentQuestion?.imageAlt || $t('projector.question_image')" class="question-image dimmed-image" decoding="async" loading="eager" />
                <div class="image-overlay-gradient"></div>
              </div>

              <div class="distribution-overlay-container">
                  <div class="dist-chart">
                      <div 
                          v-for="(count, idx) in (isTrueFalse ? 2 : 4)"
                          :key="idx"
                          class="dist-bar-col"
                      >
                          <div class="dist-bar-track">
                              <div 
                                  class="dist-bar-fill"
                                  :class="getAnswerColorClass(idx)"
                                  :style="{ height: getBarHeight(idx) + '%' }"
                              ></div>
                          </div>
                          <div class="dist-count">{{ answerCounts[idx] || 0 }}</div>
                          <AppIcon class="dist-icon" :name="getShapeIcon(idx)" :size="20" />
                      </div>
                  </div>
              </div>

              <div class="question-text-overlay">
                <h2 class="question-text" :style="{ fontSize: questionFontSize }">{{ currentQuestion?.text }}</h2>
              </div>
            </div>
          </div>

          <div class="answers-column">
             <div 
                v-for="(answer, idx) in currentQuestion?.answers" 
                :key="idx" 
                class="answer-card-stacked result-card"
                :class="[
                    getAnswerColorClass(idx),
                    isAnswerCorrect(idx) ? 'result-correct' : 'result-wrong'
                ]"
                v-show="!isTrueFalse || idx < 2"
              >
                <span class="answer-shape-chip"><AppIcon class="answer-icon" :name="getShapeIcon(idx)" :size="30" /></span>
                <div class="answer-text" :style="{ fontSize: getAnswerFontSize(answer) }">{{ isTrueFalse ? (idx === 0 ? $t('quiz.player.true') : $t('quiz.player.false')) : answer }}</div>
                <AppIcon v-if="isAnswerCorrect(idx)" class="result-check-icon" name="check" :size="24" />
              </div>
          </div>
        </div>
      </div>

      <div v-else-if="gameState === 'leaderboard'" class="state-container leaderboard-container" :key="leaderboardAnimKey">
        <div class="lb-bg-glow"></div>
        <div class="lb-header">
          <AppIcon class="lb-trophy" name="trophy" :size="54" />
          <h2 class="lb-title">{{ $t('quiz.host.leaderboard_title') }}</h2>
          <div class="lb-subtitle">{{ currentQuestionIndex + 1 }} / {{ totalQuestions }}</div>
        </div>
        <div class="lb-list">
          <div 
            v-for="(player, idx) in topPlayers" 
            :key="player.id" 
            class="lb-row"
            :class="['lb-rank-' + (idx + 1)]"
            :style="{ animationDelay: ((topPlayers.length - 1 - idx) * 0.12) + 's' }"
          >
            <div class="lb-rank-badge" :class="'lb-badge-' + (idx + 1)">
              <AppIcon v-if="idx < 3" name="medal" :size="22" />
              <span v-else>{{ idx + 1 }}</span>
            </div>
            <div class="lb-player-name">{{ player.nickname }}</div>
              <div class="lb-score-area">
              <div class="lb-score-bar-wrap">
                <div 
                  class="lb-score-bar" 
                  :class="'lb-bar-' + (idx + 1)"
                  :style="{ width: getScoreBarWidth(displayedScores[player.id] || 0) + '%' }"
                ></div>
              </div>
              <div class="lb-score-value" style="position: relative;">
                {{ (displayedScores[player.id] || 0).toLocaleString() }}
                <span v-if="player.showDiff" class="lb-diff-anim" :style="{ animationDelay: (((topPlayers.length - 1 - idx) * 0.12) + 0.5) + 's' }">+{{ player.diffValue }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
      
      <div v-else-if="gameState === 'finished'" class="state-container final-container" :key="finalAnimKey">
        <div class="confetti-wrap">
          <div v-for="i in 30" :key="i" class="confetti-particle" :style="getConfettiStyle(i)"></div>
        </div>

        <div class="final-header">
          <AppIcon class="final-trophy" name="trophy" :size="64" />
          <h1 class="final-title">{{ $t('quiz.host.quiz_complete') }}</h1>
          <p class="final-subtitle">{{ $t('quiz.host.final_standings') }}</p>
        </div>

        <div class="final-podium">
          <div class="final-podium-place fp-second" v-if="topPlayers[1]">
            <AppIcon class="fp-avatar" name="medal" :size="32" />
            <div class="fp-name">{{ topPlayers[1].nickname }}</div>
            <div class="fp-score">{{ topPlayers[1].score.toLocaleString() }}</div>
            <div class="fp-block fp-block-2"><span>2</span></div>
          </div>
          <div class="final-podium-place fp-first" v-if="topPlayers[0]">
            <AppIcon class="fp-crown" name="crown" :size="28" />
            <AppIcon class="fp-avatar" name="medal" :size="32" />
            <div class="fp-name">{{ topPlayers[0].nickname }}</div>
            <div class="fp-score">{{ topPlayers[0].score.toLocaleString() }}</div>
            <div class="fp-block fp-block-1"><span>1</span></div>
          </div>
          <div class="final-podium-place fp-third" v-if="topPlayers[2]">
            <AppIcon class="fp-avatar" name="medal" :size="32" />
            <div class="fp-name">{{ topPlayers[2].nickname }}</div>
            <div class="fp-score">{{ topPlayers[2].score.toLocaleString() }}</div>
            <div class="fp-block fp-block-3"><span>3</span></div>
          </div>
        </div>

        <div class="final-rest" v-if="topPlayers.length > 3">
          <div 
            v-for="(player, idx) in topPlayers.slice(3)" 
            :key="player.id" 
            class="final-rest-row"
            :style="{ animationDelay: (0.8 + idx * 0.15) + 's' }"
          >
            <span class="final-rest-rank">{{ idx + 4 }}</span>
            <span class="final-rest-name">{{ player.nickname }}</span>
            <span class="final-rest-score">{{ player.score.toLocaleString() }}</span>
          </div>
        </div>
      </div>
    </template>
    <audio ref="bgMusicPlayer" :src="fullMusicUrl" loop id="bg-music-player"></audio>
    
    <div v-if="showUnmuteButton && !isTimerOverlayVisible" class="unmute-overlay">
        <button @click="enableAudio" class="unmute-btn">
            {{ $t('projector.enable_sound') }}
        </button>
    </div>

    <div v-if="isTimerOverlayVisible" class="projector-timer-overlay">
      <EventTimerDisplay
        :timer="eventTimer.activeTimer.value"
        :now-ms="eventTimer.adjustedNowMs.value"
        :show-unmute="eventTimer.audioBlocked.value"
        variant="fullscreen"
        @unlock-audio="enableAudio"
      />
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { setLocale } from '../locale.js'
import QRCodeVue from 'qrcode.vue'
import { quizWS } from '../services/websocket'
import { API_BASE_URL } from '../utils'
import { getImageUrl } from '../services/media'
import { preloader } from '../utils/imagePreload'
import WrongPictureTargetCrop from '../components/WrongPictureTargetCrop.vue'
import SimpleQuizProjector from '../components/SimpleQuizProjector.vue'
import TeamsProjector from '../components/TeamsProjector.vue'
import SupplyHuntProjector from '../components/SupplyHuntProjector.vue'
import EventTimerDisplay from '../components/EventTimerDisplay.vue'
import AppIcon from '../components/AppIcon.vue'
import QuizTimerEdgeBar from '../components/QuizTimerEdgeBar.vue'
import QuizTimerRing from '../components/QuizTimerRing.vue'
import { useEventTimer } from '../composables/useEventTimer'
import { useSmoothCountdown } from '../composables/useSmoothCountdown'
import { getOverviewSize } from '../utils/wrongPictureGeometry'

const getScaledFontSize = (size) => {
  const ratio = window.innerWidth / 1920
  return size * ratio
}

const { locale } = useI18n()
const route = useRoute()
const eventId = route.params.eventId
const eventTimer = useEventTimer(eventId)
const isTimerOverlayVisible = computed(() => Boolean(eventTimer.activeTimer.value))
const activeModuleId = ref('')
const currentEvent = ref(null)
const activeModule = computed(() => currentEvent.value?.modules?.find(m => m.id === activeModuleId.value) || null)
const isTeams = computed(() => activeModule.value?.type === 'teams')
const isSimpleQuiz = computed(() => activeModule.value?.type === 'simple_quiz')
const isSupplyHunt = computed(() => activeModule.value?.type === 'supply_hunt')
const supportedProjectorTypes = new Set(['quiz', 'wrong_pictures', 'simple_quiz', 'teams', 'supply_hunt'])
let pollingInterval = null
let stopped = false

const changeLanguage = (event) => {
  setLocale(event?.target?.value || locale.value)
}

const PROJECTOR_THEME_KEY = 'projectorTheme'
const normalizeProjectorTheme = (value) => (value === 'light' || value === 'dark' ? value : null)
const readInitialProjectorTheme = () => {
  const queryTheme = route.query?.theme
  const fromQuery = normalizeProjectorTheme(Array.isArray(queryTheme) ? queryTheme[0] : queryTheme)
  if (fromQuery) return fromQuery
  try {
    return normalizeProjectorTheme(window.localStorage.getItem(PROJECTOR_THEME_KEY)) || 'dark'
  } catch {
    return 'dark'
  }
}
const projectorTheme = ref(readInitialProjectorTheme())
const toggleProjectorTheme = () => {
  const next = projectorTheme.value === 'light' ? 'dark' : 'light'
  projectorTheme.value = next
  try {
    window.localStorage.setItem(PROJECTOR_THEME_KEY, next)
  } catch {
  }
}
watch(() => route.query?.theme, (val) => {
  const next = normalizeProjectorTheme(Array.isArray(val) ? val[0] : val)
  if (next) projectorTheme.value = next
})

const joinUrl = computed(() => `${window.location.origin}/?pin=${currentEvent.value?.pin || eventId}`)

const displayMode = ref('idle')
const errorMessage = ref('')

const bgMusicPlayer = ref(null)
const backgroundMusicUrl = ref('')
const audioOutput = ref('projector')
const showUnmuteButton = ref(false)
const isMusicPlaying = ref(false)

const fullMusicUrl = computed(() => {
  if (!backgroundMusicUrl.value) return ''
  return `${API_BASE_URL}${backgroundMusicUrl.value}`
})

const gameState = ref('lobby')
const pinCode = computed(() => currentEvent.value?.pin || eventId)
const players = ref([])
const questions = ref([])
const currentQuestionIndex = ref(0)
const timeRemaining = ref(20)
const explainTimeRemaining = ref(0)
const autoAdvance = ref(false)
const countdown = useSmoothCountdown()
const explainCountdown = useSmoothCountdown()
const revealCountdown = useSmoothCountdown()

watch(() => countdown.remainingSec.value, (sec) => {
  if (gameState.value === 'question-active') {
    timeRemaining.value = sec
  }
})
watch(() => explainCountdown.remainingSec.value, (sec) => {
  if (gameState.value === 'question-presenting') {
    explainTimeRemaining.value = sec
  }
})

const showStepPips = computed(() => totalQuestions.value > 0 && totalQuestions.value <= 20)
const stageTimerPhase = computed(() => {
  if (gameState.value === 'results') return 'reveal'
  if (gameState.value === 'question-presenting') return 'presenting'
  return 'active'
})
const stageTimerProgress = computed(() => {
  if (gameState.value === 'results') return revealCountdown.progress.value
  if (gameState.value === 'question-presenting') return explainCountdown.progress.value
  return countdown.progress.value
})
const stageTimerDuration = computed(() => {
  if (gameState.value === 'results') return revealCountdown.durationSec.value || 3
  if (gameState.value === 'question-presenting') return explainCountdown.durationSec.value || 5
  return countdown.durationSec.value || (currentQuestion.value?.timeLimit || (autoAdvance.value ? 15 : 20))
})
const revealRemainingLabel = computed(() => (revealCountdown.remainingMs.value / 1000).toFixed(1))
const revealDisplaySeconds = computed(() => Math.max(1, Math.ceil(revealCountdown.remainingMs.value / 1000)))
const answerCounts = ref({ 0: 0, 1: 0, 2: 0, 3: 0 })
const playerSignals = ref([])
const realTimeAnsweredCount = ref(0)

const totalAnswered = computed(() => realTimeAnsweredCount.value)

const totalQuestions = computed(() => Math.max(serverTotalQuestions.value, questions.value.length))
const serverTotalQuestions = ref(0)
const currentQuestion = computed(() => questions.value[currentQuestionIndex.value])
const isLastQuestion = computed(() => currentQuestionIndex.value >= totalQuestions.value - 1)
const isTrueFalse = computed(() => currentQuestion.value?.type === 'true_false')
const isRange = computed(() => currentQuestion.value?.type === 'range')
const isCorrectPicture = computed(() => currentQuestion.value?.type === 'correct_picture')
const isWrongPictures = computed(() => currentQuestion.value?.type === 'wrong_pictures')
const isNumber = computed(() => currentQuestion.value?.type === 'number')
const revealCorrect = ref(false)
let revealTimer = null
const leaderboardFrames = new Set()
const nextLeaderboardFrame = (callback) => {
  const id = requestAnimationFrame((now) => { leaderboardFrames.delete(id); callback(now) })
  leaderboardFrames.add(id)
}
const stopLeaderboardFrames = () => {
  for (const id of leaderboardFrames) cancelAnimationFrame(id)
  leaderboardFrames.clear()
}
const wrongPictureTargets = computed(() => currentQuestion.value?.wrongPictureConfig?.targets || [])
const wrongPictureAspectRatio = ref(1)
const wrongPictureOverviewSize = computed(() => getOverviewSize(wrongPictureAspectRatio.value))
const onWrongPictureImageLoad = (event) => {
  const image = event.target
  if (image.naturalWidth && image.naturalHeight) {
    wrongPictureAspectRatio.value = image.naturalWidth / image.naturalHeight
  }
}
const wpResultTargetIndex = ref(0)
const wpResultMode = ref('targets')
const activeWrongPictureTarget = computed(() => wrongPictureTargets.value[wpResultTargetIndex.value])
let wrongPicturesResultTimers = []
let wrongPicturesSequenceStarted = false

const clearWrongPicturesResultTimers = () => {
  wrongPicturesResultTimers.forEach(clearTimeout)
  wrongPicturesResultTimers = []
  wrongPicturesSequenceStarted = false
}

const startWrongPicturesResultSequence = () => {
  clearTimeout(revealTimer)
  revealTimer = null
  clearWrongPicturesResultTimers()
  revealCorrect.value = false
  wpResultTargetIndex.value = 0
  wpResultMode.value = 'targets'

  if (!wrongPictureTargets.value.length) return
  wrongPicturesSequenceStarted = true

  const focusDuration = 2800
  wrongPicturesResultTimers.push(setTimeout(() => {
    revealCorrect.value = true

    wrongPictureTargets.value.forEach((_, index) => {
      wrongPicturesResultTimers.push(setTimeout(() => {
        if (index === wrongPictureTargets.value.length - 1) {
          wpResultMode.value = 'overview'
        } else {
          wpResultTargetIndex.value = index + 1
        }
      }, focusDuration * (index + 1)))
    })
  }, 300))
}

watch(gameState, (newVal) => {
    clearTimeout(revealTimer)
    revealTimer = null
    stopLeaderboardFrames()
    if (newVal === 'results') {
        revealCorrect.value = false
        if (isWrongPictures.value) {
          startWrongPicturesResultSequence()
        } else {
          revealTimer = setTimeout(() => {
            revealCorrect.value = true
            revealTimer = null
          }, 1500)
        }
    } else {
        clearWrongPicturesResultTimers()
        revealCorrect.value = false
    }

    if (newVal === 'leaderboard') {
        leaderboardAnimKey.value++
        
        topPlayers.value.forEach((p, idx) => {
            const startScore = displayedScores.value[p.id] || 0
            const targetScore = p.score
            const pointsGained = targetScore - startScore
            
            p.showDiff = pointsGained > 0
            p.diffValue = pointsGained
            
            displayedScores.value[p.id] = startScore
            
            const duration = 1500
            const delay = ((topPlayers.value.length - 1 - idx) * 120)
            const startTime = performance.now() + delay
            
            const animate = (currentTime) => {
                if (currentTime < startTime) {
                    nextLeaderboardFrame(animate)
                    return
                }
                const elapsed = currentTime - startTime
                const progress = Math.min(elapsed / duration, 1)
                const easeOut = 1 - Math.pow(1 - progress, 3) 
                
                displayedScores.value[p.id] = Math.floor(startScore + (pointsGained * easeOut))
                
                if (progress < 1) {
                    nextLeaderboardFrame(animate)
                } else {
                    displayedScores.value[p.id] = targetScore
                }
            }
            nextLeaderboardFrame(animate)
        })
    }
    if (newVal === 'finished') {
        finalAnimKey.value++
    }
    
    manageAudioPlayback()
})

watch(questions, (newQuestions) => {
  if (Array.isArray(newQuestions) && newQuestions.length > 0) {
    preloader.preloadQuestions(newQuestions)
  }
}, { immediate: true })

watch(currentQuestionIndex, (newIdx) => {
  if (questions.value && questions.value[newIdx + 1]) {
    preloader.preloadQuestion(questions.value[newIdx + 1])
  }
  if (gameState.value === 'results' && isWrongPictures.value) {
    startWrongPicturesResultSequence()
  }
})

const questionImageUrl = computed(() => {
  const imageId = currentQuestion.value?.imageId
  return imageId ? getImageUrl(imageId) : null
})
watch(questionImageUrl, () => { wrongPictureAspectRatio.value = 1 })

const questionFontSize = computed(() => {
  const text = currentQuestion.value?.text || ''
  let baseSize
  if (text.length < 30) {
    baseSize = 7.0
  } else if (text.length < 60) {
    baseSize = 5.5
  } else if (text.length < 100) {
    baseSize = 4.0
  } else {
    baseSize = 3.0
  }
  return `${baseSize}vw`
})

const getAnswerFontSize = (answerText) => {
  const text = answerText || ''
  const length = text.length
  let size
  if (length < 15) size = 2.4
  else if (length < 25) size = 2.0
  else if (length < 40) size = 1.6
  else if (length < 60) size = 1.3
  else if (length < 100) size = 1.0
  else size = 0.85
  return `${size}vw`
}

const formatNumber = (num, decimals = 0) => {
  if (num === undefined || num === null) return ''
  return Number(num).toFixed(decimals).replace(/\.0+$/, '')
}

const formatWithUnit = (num, unit, decimals = 0) => {
  const formatted = formatNumber(num, decimals)
  if (!formatted) return ''
  const cleanUnit = typeof unit === 'string' ? unit.trim() : ''
  if (!cleanUnit) return formatted
  return /^[%°'"′″]/.test(cleanUnit) ? `${formatted}${cleanUnit}` : `${formatted} ${cleanUnit}`
}

const topPlayers = computed(() => {
  return [...players.value].sort((a, b) => b.score - a.score).slice(0, 6)
})

const leaderboardAnimKey = ref(0)
const finalAnimKey = ref(0)
const displayedScores = ref({})

const getScoreBarWidth = (score) => {
  const max = topPlayers.value[0]?.score || 1
  return Math.max(5, (score / max) * 100)
}

const getConfettiStyle = (i) => {
  const colors = ['#FFD700', '#FF6B6B', '#4ECDC4', '#45B7D1', '#96CEB4', '#FFEAA7', '#DDA0DD', '#98D8C8']
  const color = colors[i % colors.length]
  const left = ((i * 37) % 100)
  const delay = ((i * 0.13) % 3)
  const duration = 2.5 + (i % 3) * 0.5
  const size = 8 + (i % 4) * 4
  return {
    left: left + '%',
    animationDelay: delay + 's',
    animationDuration: duration + 's',
    background: color,
    width: size + 'px',
    height: size + 'px',
    borderRadius: i % 3 === 0 ? '50%' : '2px',
  }
}

const getBarHeight = (idx) => {
  const counts = Object.values(answerCounts.value)
  const max = Math.max(...counts, 1)
  const count = answerCounts.value[idx] || 0
  return (count / max) * 100
}

const histogramBuckets = computed(() => {
  if (!isRange.value) return []
  const q = currentQuestion.value
  if (!q || !q.rangeConfig) return []

  const min = q.rangeConfig.minValue
  const max = q.rangeConfig.maxValue
  const bucketCount = 20
  const buckets = new Array(bucketCount).fill(0)
  const range = max - min
  if (range === 0) return buckets

  playerSignals.value.forEach(sig => {
    if (sig.questionIndex !== currentQuestionIndex.value) return
    const val = sig.answerValue !== undefined ? sig.answerValue : (sig.payload?.answerValue || 0)
    let bucketIdx = Math.floor(((val - min) / range) * bucketCount)
    if (bucketIdx < 0) bucketIdx = 0
    if (bucketIdx >= bucketCount) bucketIdx = bucketCount - 1
    buckets[bucketIdx]++
  })
  return buckets
})

const getHistogramBarHeight = (count) => {
  const max = Math.max(...histogramBuckets.value, 1)
  return (count / max) * 100
}

const correctMarkerPercentage = computed(() => {
  if (!isRange.value) return 0
  const q = currentQuestion.value
  const min = q?.rangeConfig?.minValue ?? 0
  const max = q?.rangeConfig?.maxValue ?? 100
  const range = max - min
  if (range === 0) return 0
  return ((q.correctValue - min) / range) * 100
})

const isBucketCorrect = (bucketIdx) => {
  const q = currentQuestion.value
  const min = q.rangeConfig.minValue
  const max = q.rangeConfig.maxValue
  const bucketCount = 20
  const range = max - min
  const val = q.correctValue
  let correctIdx = Math.floor(((val - min) / range) * bucketCount)
  if (correctIdx < 0) correctIdx = 0
  if (correctIdx >= bucketCount) correctIdx = bucketCount - 1
  return bucketIdx === correctIdx
}

const getShapeIcon = (idx) => {
  if (isTrueFalse.value) {
    return idx === 0 ? 'check' : 'close'
  }
  return ['triangle', 'diamond', 'circle', 'square'][idx]
}

const getAnswerColorClass = (idx) => {
  if (isTrueFalse.value) {
    return idx === 0 ? 'color-true' : 'color-false'
  }
  return 'color-' + idx
}

const isAnswerCorrect = (idx) => {
  const q = currentQuestion.value
  if (!q) return false
  
  if (q.type === 'multi_select' && Array.isArray(q.correctIndices)) {
      return q.correctIndices.includes(idx)
  }
  return q.correctIndex === idx
}

const startLocalTimer = (duration, deadline = 0, serverNow = 0) => {
  timeRemaining.value = duration
  if (gameState.value !== 'question-active') return
  countdown.start(duration, deadline, serverNow)
  timeRemaining.value = countdown.remainingSec.value
}

const startExplainTimer = (duration) => {
    explainTimeRemaining.value = duration
    if (duration <= 0) {
        explainCountdown.stop()
        return
    }
    explainCountdown.start(duration)
    explainTimeRemaining.value = explainCountdown.remainingSec.value
}

const applyModuleConfig = (module) => {
  backgroundMusicUrl.value = module?.data?.backgroundMusicUrl || ''
  audioOutput.value = module?.data?.audioOutput || 'projector'
  if (typeof module?.data?.autoAdvance === 'boolean') {
    autoAdvance.value = module.data.autoAdvance
  }
  if (Array.isArray(module?.data?.questions) && module.data.questions.length > 0) {
    questions.value = module.data.questions
  }
  manageAudioPlayback()
}

const manageAudioPlayback = async () => {
  const shouldPlay =
    !isTimerOverlayVisible.value &&
    displayMode.value === 'module' &&
    backgroundMusicUrl.value &&
    (audioOutput.value === 'projector' || audioOutput.value === 'both') &&
    (gameState.value === 'get-ready' || gameState.value === 'question-presenting' || gameState.value === 'question-active')

  const player = bgMusicPlayer.value
  if (!player) return

  if (shouldPlay) {
    if (player.paused) {
      try {
        await player.play()
        isMusicPlaying.value = true
        showUnmuteButton.value = false
      } catch (err) {
        console.warn('Autoplay prevented:', err)
        showUnmuteButton.value = true
      }
    }
  } else if (!player.paused) {
    player.pause()
    isMusicPlaying.value = false
  }
}

const enableAudio = async () => {
  await eventTimer.unlockAudio()
  const player = bgMusicPlayer.value
  if (player && !isTimerOverlayVisible.value) {
    player.play().then(() => {
      isMusicPlaying.value = true
      showUnmuteButton.value = false
    }).catch(err => console.error('Still cannot play:', err))
  }
}

watch(isTimerOverlayVisible, () => {
  manageAudioPlayback()
})

const resetModuleState = () => {
  countdown.stop()
  explainCountdown.stop()
  revealCountdown.stop()
  autoAdvance.value = false
  gameState.value = 'lobby'
  players.value = []
  questions.value = []
  serverTotalQuestions.value = 0
  currentQuestionIndex.value = 0
  timeRemaining.value = 20
  explainTimeRemaining.value = 0
  answerCounts.value = { 0: 0, 1: 0, 2: 0, 3: 0 }
  playerSignals.value = []
  realTimeAnsweredCount.value = 0
  displayedScores.value = {}
  revealCorrect.value = false
  backgroundMusicUrl.value = ''
  audioOutput.value = 'projector'
  preloader.clear()
  manageAudioPlayback()
}

const exitActiveModule = () => {
  activeModuleId.value = ''
  quizWS.disconnect()
  quizWS.clearHandlers()
  resetModuleState()
  displayMode.value = 'idle'
}

const connectToModule = (module) => {
  if (!module?.id) return

  quizWS.disconnect()
  quizWS.clearHandlers()
  resetModuleState()

  activeModuleId.value = module.id
  applyModuleConfig(module)
  displayMode.value = 'connecting'
  if (module.type === 'teams' || module.type === 'supply_hunt') {
    displayMode.value = 'module'
    return
  }

  if (module.type === 'wrong_pictures') {
    fetch(`${API_BASE_URL}/events/${eventId}/modules/${module.id}/wrongpictures/preload`)
      .then(res => (res.ok ? res.json() : null))
      .then(data => {
        if (data?.questions?.length > 0) {
          preloader.preloadQuestions(data.questions)
        }
      })
      .catch(err => console.warn('Failed to fetch wrongpictures preload metadata:', err))
  }

  quizWS.on('cmd:state', (payload) => {
    const prevState = gameState.value
    const prevIndex = currentQuestionIndex.value
    gameState.value = payload.state
    displayMode.value = 'module'
    if (typeof payload.autoAdvance === 'boolean') {
      autoAdvance.value = payload.autoAdvance
    }

    if (payload.currentIndex !== undefined) {
      currentQuestionIndex.value = payload.currentIndex
    }
    if (typeof payload.totalQuestions === 'number' && payload.totalQuestions > 0) {
      serverTotalQuestions.value = payload.totalQuestions
    }
    const questionChanged = payload.currentIndex !== undefined && payload.currentIndex !== prevIndex

    if (payload.state === 'question-presenting' || payload.state === 'lobby' || questionChanged) {
      realTimeAnsweredCount.value = 0
      answerCounts.value = { 0: 0, 1: 0, 2: 0, 3: 0 }
      playerSignals.value = []
    }

    if (payload.state === 'get-ready' || payload.state === 'question-active' || payload.state === 'question-presenting') {
      revealCountdown.stop()
      const player = bgMusicPlayer.value
      if (prevState !== 'get-ready' && prevState !== 'question-presenting' && prevState !== 'question-active') {
        if (!isTimerOverlayVisible.value && player && backgroundMusicUrl.value && (audioOutput.value === 'projector' || audioOutput.value === 'both')) {
          player.load()
          player.play().then(() => {
            isMusicPlaying.value = true
            showUnmuteButton.value = false
          }).catch(() => {
            showUnmuteButton.value = false
          })
        }
      }

      if (payload.state === 'question-active' && (prevState !== 'question-active' || questionChanged)) {
        explainCountdown.stop()
        const limit = payload.timeLimit || currentQuestion.value?.timeLimit || (autoAdvance.value ? 15 : 20)
        startLocalTimer(limit, payload.deadline, payload.serverNow)
      } else if (payload.state === 'question-presenting') {
        countdown.stop()
        if (currentQuestion.value?.timeLimit) timeRemaining.value = currentQuestion.value.timeLimit
        startExplainTimer(payload.timeLimit || 5)
      }
    } else if (payload.state === 'results') {
      countdown.stop()
      explainCountdown.stop()
      if (autoAdvance.value) {
        revealCountdown.start(payload.timeLimit || 3, payload.deadline, payload.serverNow)
      } else {
        revealCountdown.stop()
      }
    } else {
      countdown.stop()
      explainCountdown.stop()
      revealCountdown.stop()
    }

    manageAudioPlayback()
  })

  quizWS.on('screen:state_update', (payload) => {
    eventTimer.applyIncomingState(payload, null)
  })

  quizWS.on('sync:minimal', (payload) => {
    if (payload.questionIndex !== undefined && payload.questionIndex !== currentQuestionIndex.value) return

    if (payload.answerCounts) {
      answerCounts.value = {
        0: payload.answerCounts["0"] || 0,
        1: payload.answerCounts["1"] || 0,
        2: payload.answerCounts["2"] || 0,
        3: payload.answerCounts["3"] || 0,
      }
    }
    if (payload.answeredCount !== undefined) {
      realTimeAnsweredCount.value = payload.answeredCount
    }
  })

  quizWS.on('state:update', (session) => {
    displayMode.value = 'module'

    if (session.Players || session.players) {
      const playersMap = session.Players || session.players
      players.value = Object.values(playersMap)

      players.value.forEach(p => {
        if (displayedScores.value[p.id] === undefined) {
          displayedScores.value[p.id] = p.score
        }
      })
    }

    if (session.PlayerSignals || session.playerSignals) {
      const signals = session.PlayerSignals || session.playerSignals
      playerSignals.value = signals.filter(s => s.questionIndex === currentQuestionIndex.value)
    }

    if (typeof session.autoAdvance === 'boolean') {
      autoAdvance.value = session.autoAdvance
    }
    if (session.AnswerCounts || session.answerCounts) {
      const counts = session.AnswerCounts || session.answerCounts
      answerCounts.value = {
        0: counts["0"] || 0,
        1: counts["1"] || 0,
        2: counts["2"] || 0,
        3: counts["3"] || 0,
      }
    }
    if (typeof session.totalQuestions === 'number' && session.totalQuestions > 0) {
      serverTotalQuestions.value = session.totalQuestions
    }
    if (session.answeredCount !== undefined) {
      realTimeAnsweredCount.value = session.answeredCount
    }
  })

  quizWS.on('data:batch', (batch) => {
    if (typeof batch.totalQuestions === 'number' && batch.totalQuestions > 0) {
      serverTotalQuestions.value = batch.totalQuestions
    }
    if (batch.questions) {
      const updated = [...questions.value]
      batch.questions.forEach((question, index) => {
        const existing = updated[batch.startIndex + index]
        if (existing) {
          updated[batch.startIndex + index] = {
            ...existing,
            ...question,
            wrongPictureConfig: existing.wrongPictureConfig?.targets
              ? { ...question.wrongPictureConfig, ...existing.wrongPictureConfig }
              : question.wrongPictureConfig,
          }
        } else {
          updated[batch.startIndex + index] = question
        }
      })
      questions.value = updated
      if (
        gameState.value === 'results' &&
        isWrongPictures.value &&
        wrongPictureTargets.value.length > 0 &&
        !wrongPicturesSequenceStarted
      ) {
        startWrongPicturesResultSequence()
      }
    }
  })

  quizWS.on('data:reveal', (payload) => {
    const existing = questions.value[payload.questionIndex]
    const updated = [...questions.value]
    updated[payload.questionIndex] = existing ? { ...existing, ...payload } : { ...payload }
    questions.value = updated
    if (
      gameState.value === 'results' &&
      payload.questionIndex === currentQuestionIndex.value &&
      isWrongPictures.value &&
      wrongPictureTargets.value.length > 0 &&
      !wrongPicturesSequenceStarted
    ) {
      startWrongPicturesResultSequence()
    }
  })

  quizWS.on('disconnect', () => {
    if (activeModuleId.value === module.id) {
      displayMode.value = 'connecting'
      manageAudioPlayback()
    }
  })

  quizWS.connect(module.id, '', false, true, eventId)

  setTimeout(() => {
    if (displayMode.value === 'connecting' && activeModuleId.value === module.id) {
      displayMode.value = 'module'
    }
  }, 2000)
}

const retryConnection = () => {
  const module = currentEvent.value?.modules?.find(m => m.id === activeModuleId.value)
  if (module) {
    connectToModule(module)
    return
  }
  fetchEventState()
}

const fetchEventState = async () => {
  try {
    const res = await fetch(`${API_BASE_URL}/events/${eventId}`)
    if (stopped) return
    if (!res.ok) {
      throw new Error(`Failed to load event: ${res.status}`)
    }

    const eventData = await res.json()
    if (stopped) return
    currentEvent.value = eventData

    const nextModule = eventData.modules?.find(m => m.isActive && supportedProjectorTypes.has(m.type))

    if (!nextModule) {
      if (activeModuleId.value) {
        exitActiveModule()
      } else {
        displayMode.value = 'idle'
      }
      return
    }

    if (activeModuleId.value !== nextModule.id) {
      connectToModule(nextModule)
      return
    }

    applyModuleConfig(nextModule)
  } catch (err) {
    if (stopped) return
    console.error('[Projector] Failed to fetch event state:', err)
    if (!currentEvent.value) {
      errorMessage.value = 'Failed to load projector state.'
      displayMode.value = 'error'
    }
  }
}

onMounted(() => {
  fetchEventState()
  pollingInterval = setInterval(fetchEventState, 3000)
})

onUnmounted(() => {
  clearTimeout(revealTimer)
  stopLeaderboardFrames()
  stopped = true
  countdown.stop()
  explainCountdown.stop()
  revealCountdown.stop()
  clearWrongPicturesResultTimers()
  if (pollingInterval) {
    clearInterval(pollingInterval)
  }
  quizWS.disconnect()
  quizWS.clearHandlers()
})
</script>

<style scoped src="../styles/projector.css"></style>
<style scoped>
.projector-timer-overlay {
  position: fixed;
  inset: 0;
  z-index: 1050;
  height: 100dvh;
}
</style>
