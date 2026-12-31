<template>
  <div class="sh-host">
    <header class="sh-topbar">
      <div class="sh-topbar-left">
        <button type="button" class="sh-back-btn" @click="goBack">
          <AppIcon name="arrowLeft" :size="15" aria-hidden="true" />
          <span>Назад к событию</span>
        </button>
        <div class="sh-context">
          <span class="sh-eyebrow">Охота за припасами · Кастомный модуль</span>
          <h1 class="sh-title">{{ moduleName || 'Охота за припасами' }}</h1>
        </div>
      </div>

      <div class="sh-topbar-right">
        <div v-if="pin" class="sh-pin-pill">
          <span class="sh-pin-label">PIN</span>
          <strong class="sh-pin-val">{{ pin }}</strong>
        </div>

        <div class="sh-seg" role="group" aria-label="Режим проектора">
          <button
            type="button"
            class="sh-seg-btn"
            :class="{ 'is-active': projectorMode === 'quiz' }"
            @click="setProjectorMode('quiz')"
          >
            Проектор: Квиз
          </button>
          <button
            type="button"
            class="sh-seg-btn"
            :class="{ 'is-active': projectorMode === 'audit' }"
            @click="setProjectorMode('audit')"
          >
            Итоги карточек
          </button>
        </div>

        <button
          type="button"
          class="sh-proj-btn"
          :class="{ 'is-live': isOnProjector }"
          :aria-pressed="String(isOnProjector)"
          :disabled="isOnProjector"
          @click="showOnProjector"
        >
          <span v-if="isOnProjector" class="sh-live-dot" aria-hidden="true"></span>
          <AppIcon v-else name="eye" :size="15" aria-hidden="true" />
          <span>{{ isOnProjector ? 'На проекторе' : 'На проектор' }}</span>
        </button>

        <AdminThemeToggle variant="inline" />
      </div>
    </header>

    <div class="sh-body">
      <nav class="sh-tabs-row" aria-label="Разделы модуля">
        <div class="sh-tabs" role="tablist" aria-label="Разделы модуля">
          <button
            id="sh-tab-quiz"
            type="button"
            role="tab"
            class="sh-tab"
            :class="{ 'is-active': activeTab === 'quiz' }"
            :aria-selected="String(activeTab === 'quiz')"
            aria-controls="sh-panel-quiz"
            @click="activeTab = 'quiz'"
          >
            <AppIcon name="quiz" :size="16" aria-hidden="true" />
            <span>Викторина и роли</span>
            <span class="sh-tab-badge">{{ currentIndex + 1 }}/{{ totalQuestions || questionCount }}</span>
          </button>

          <button
            id="sh-tab-audit"
            type="button"
            role="tab"
            class="sh-tab"
            :class="{ 'is-active': activeTab === 'audit' }"
            :aria-selected="String(activeTab === 'audit')"
            aria-controls="sh-panel-audit"
            @click="focusAuditTab"
          >
            <AppIcon name="listCheck" :size="16" aria-hidden="true" />
            <span>Проверка карточек (400)</span>
            <span class="sh-tab-badge">{{ scans.length }}</span>
          </button>
        </div>

        <div class="sh-tabs-meta">
          <span class="sh-conn-pill">
            <AppIcon name="teams" :size="14" aria-hidden="true" />
            <span>{{ players.length }} подключено</span>
            <template v-if="gameState === 'question-active'">
              · Ответили: <strong>{{ answeredCount }}/{{ players.length }}</strong>
            </template>
          </span>
        </div>
      </nav>

      <!-- Cue Rail: Role rotation segments + Card Audit act -->
      <section v-show="activeTab === 'quiz'" class="sh-cue-wrap" aria-label="Прогресс по блокам ролей">
        <div class="sh-cue-meta">
          <span>
            Вопрос {{ currentIndex + 1 }} из {{ totalQuestions || questionCount }}
            <template v-if="autoAdvance"> · Автопереход 15 сек</template>
          </span>
          <span>
            Текущая пара: <strong>{{ activeRole?.label || 'все должности' }}</strong>
          </span>
        </div>
        <div class="sh-cue-rail">
          <span
            v-for="seg in cueSegments"
            :key="seg.id"
            class="sh-cue-seg"
            :class="{ 'is-past': seg.isPast, 'is-current': seg.isCurrent }"
            tabindex="0"
            :title="seg.tooltip"
            :aria-label="seg.tooltip"
          >
            {{ seg.range }}
          </span>
          <button
            type="button"
            class="sh-cue-seg is-audit"
            title="Перейти к проверке 400 карточек"
            @click="focusAuditTab"
          >
            400 карт
          </button>
        </div>
      </section>

      <!-- TAB 1: QUIZ & ROLES -->
      <main id="sh-panel-quiz" role="tabpanel" aria-labelledby="sh-tab-quiz" v-show="activeTab === 'quiz'" class="sh-stage sh-stage--quiz">
        <!-- Left: Live Room Mirror -->
        <section class="sh-card sh-quiz-stage">
          <div class="sh-card-head">
            <div class="sh-pill-group">
              <span class="sh-phase-pill" :class="`state-${gameState}`">
                <span class="sh-pulse-dot" aria-hidden="true"></span>
                <span>{{ stateLabel }}</span>
              </span>
              <span v-if="paused" class="sh-phase-pill is-amber">Пауза</span>
            </div>
            <div v-if="gameState !== 'lobby' && gameState !== 'finished'" class="sh-timer-pill" :class="{ 'is-hurry': timeRemaining <= 5 && gameState === 'question-active' && !paused }">
              <AppIcon name="clock" :size="15" aria-hidden="true" />
              <span>{{ paused ? `${Math.ceil(pausedRemainingMs / 1000)}с (пауза)` : `${timeRemaining} с` }}</span>
            </div>
          </div>

          <!-- Lobby -->
          <div v-if="gameState === 'lobby'" class="sh-lobby">
            <div class="sh-lobby-qr">
              <QRCodeVue :value="joinUrl" :size="164" level="M" />
              <div class="sh-lobby-pin">{{ pin }}</div>
            </div>
            <div class="sh-lobby-info">
              <h2 class="sh-lobby-title">Готовы к «Охоте за припасами»</h2>
              <p class="sh-muted">
                Вопросов в модуле: <strong>{{ questionCount }}</strong> · Темп: <strong>15 сек</strong> · Автопереход включён.
              </p>
              <div class="sh-preset-row">
                <span class="sh-muted">Загрузить базу вопросов:</span>
                <button type="button" class="sh-btn sh-btn--sm" :disabled="busy" @click="loadPresetQuestions(60)">
                  60 вопросов
                </button>
                <button type="button" class="sh-btn sh-btn--sm" :disabled="busy" @click="loadPresetQuestions(80)">
                  Все 80 вопросов
                </button>
              </div>
              <div v-if="availableTeamSources.length || teamMode.sourceModuleId" class="sh-team-mode-box">
                <div class="sh-team-mode-head">
                  <strong>Командные роли (Викторина + Сканер стихов)</strong>
                  <span v-if="teamMode.sourceModuleId" class="sh-phase-pill is-mint">Включено</span>
                </div>
                <p class="sh-muted">
                  <template v-if="teamMode.sourceModuleId">
                    Команды из «<strong>{{ activeTeamSourceName }}</strong>»: 1 человек от команды отвечает на викторину, остальные сразу сканируют стихи со своих телефонов.
                  </template>
                  <template v-else>
                    Подключите команды — 1 участник от команды сможет отвечать на викторину, а остальные будут вводить 3-символьные коды стихов прямо со своих телефонов.
                  </template>
                </p>
                <div class="sh-team-mode-controls">
                  <select
                    v-model="selectedTeamSourceId"
                    class="sh-input sh-input--sm"
                    :disabled="busy || !availableTeamSources.length"
                    aria-label="Исходный модуль команд"
                  >
                    <option v-for="src in availableTeamSources" :key="src.id" :value="src.id">
                      {{ src.name }}
                    </option>
                  </select>
                  <button
                    v-if="!teamMode.sourceModuleId || selectedTeamSourceId !== teamMode.sourceModuleId"
                    type="button"
                    class="sh-btn sh-btn--primary sh-btn--sm"
                    :disabled="busy || !selectedTeamSourceId"
                    @click="enableTeamModeSource"
                  >
                    {{ teamMode.sourceModuleId ? 'Сменить команды' : 'Включить командный режим' }}
                  </button>
                  <button
                    v-if="teamMode.sourceModuleId"
                    type="button"
                    class="sh-btn sh-btn--sm"
                    :disabled="busy"
                    @click="disableTeamModeSource"
                  >
                    Отключить
                  </button>
                </div>
              </div>
              <div class="sh-actions-row">
                <button
                  type="button"
                  class="sh-btn sh-btn--primary sh-btn--lg"
                  :disabled="questionCount === 0 || starting"
                  @click="startQuiz"
                >
                  <AppIcon name="play" :size="17" aria-hidden="true" />
                  <span>{{ starting ? 'Запускаем...' : 'Запустить авто-викторину' }}</span>
                </button>
              </div>
              <div v-if="players.length" class="sh-player-chips">
                <span v-for="p in visiblePlayers" :key="p.id" class="sh-chip">{{ p.nickname }}</span>
                <span v-if="hiddenPlayersCount > 0" class="sh-chip sh-chip--more">+{{ hiddenPlayersCount }}</span>
              </div>
            </div>
          </div>

          <!-- Active Question / Results -->
          <div v-else-if="gameState === 'question-active' || gameState === 'question-presenting' || gameState === 'results'" class="sh-live-question">
            <div class="sh-q-surface">
              <p class="sh-q-meta">Вопрос {{ currentIndex + 1 }} из {{ totalQuestions }}</p>
              <h2 class="sh-q-text">{{ currentQuestion?.text || 'Загрузка вопроса...' }}</h2>
            </div>

            <div v-if="currentQuestion?.answers?.length" class="sh-options-grid">
              <div
                v-for="(ans, idx) in currentQuestion.answers"
                :key="idx"
                class="sh-option"
                :class="[`color-${idx}`, { 'is-correct': currentQuestion.correctIndex === idx }]"
              >
                <span class="sh-shape-chip">
                  <AppIcon :name="shapeIcons[idx] || 'circle'" :size="15" aria-hidden="true" />
                </span>
                <span class="sh-opt-text">{{ ans }}</span>
                <span v-if="gameState === 'results' || (answerCounts[idx] || 0) > 0" class="sh-opt-count">
                  {{ answerCounts[idx] || 0 }}
                </span>
              </div>
            </div>

            <div v-if="currentQuestion?.correctAnswerText" class="sh-ref-note">
              <span>Ответ ведущему: <strong>{{ currentQuestion.correctAnswerText }}</strong></span>
              <span>Верно → +1 карточка</span>
            </div>

            <div class="sh-actions-row sh-actions-row--controls">
              <button
                v-if="autoAdvance && !paused && (gameState === 'question-active' || gameState === 'results')"
                type="button"
                class="sh-btn sh-btn--amber"
                @click="pauseQuiz"
              >
                <AppIcon name="pause" :size="15" aria-hidden="true" />
                <span>Пауза</span>
              </button>
              <button
                v-if="paused"
                type="button"
                class="sh-btn sh-btn--primary"
                @click="resumeQuiz"
              >
                <AppIcon name="play" :size="15" aria-hidden="true" />
                <span>Продолжить</span>
              </button>
              <button
                v-if="gameState === 'question-active'"
                type="button"
                class="sh-btn"
                :disabled="paused"
                @click="showResults"
              >
                Показать ответ
              </button>
              <button
                v-if="currentIndex + 1 < totalQuestions"
                type="button"
                class="sh-btn"
                :disabled="paused"
                @click="nextQuestion"
              >
                <span>Далее</span>
                <AppIcon name="arrowRight" :size="15" aria-hidden="true" />
              </button>
              <button
                type="button"
                class="sh-btn sh-btn--danger sh-push-end"
                @click="endQuiz"
              >
                Завершить
              </button>
            </div>
          </div>

          <!-- Finished -->
          <div v-else-if="gameState === 'finished'" class="sh-finished">
            <div class="sh-finished-icon">
              <AppIcon name="trophy" :size="28" aria-hidden="true" />
            </div>
            <h2>Викторина завершена!</h2>
            <p class="sh-muted">Переходите во вкладку «Проверка карточек», чтобы пробить 3-символьные коды собранных карточек по командам.</p>
            <div class="sh-actions-row">
              <button type="button" class="sh-btn sh-btn--primary sh-btn--lg" @click="focusAuditTab">
                <AppIcon name="listCheck" :size="17" aria-hidden="true" />
                <span>Перейти к проверке карточек</span>
              </button>
              <button type="button" class="sh-btn" @click="resetQuiz">
                Сбросить викторину
              </button>
            </div>
          </div>
        </section>

        <!-- Right: Role Restrictions Control -->
        <aside class="sh-card sh-roles-panel">
          <div class="sh-card-head">
            <h2>Роли у тазика</h2>
            <span class="sh-phase-pill" :class="activeRole?.isOverride ? 'is-violet' : 'is-amber'">
              {{ activeRole?.isOverride ? 'Ручной режим' : 'Расписание' }}
            </span>
          </div>

          <div class="sh-role-hero" :class="{ 'is-override': activeRole?.isOverride, 'is-neutral': !hasRoleRestriction }">
            <span class="sh-role-kicker">{{ hasRoleRestriction ? 'Сейчас бегут к тазику' : 'Ограничения нет — бегут все' }}</span>
            <strong class="sh-role-name">{{ activeRole?.label || 'Все должности' }}</strong>
            <span v-if="activeRole?.nextLabel && !activeRole?.isOverride" class="sh-role-next">
              Далее с в. {{ activeRole.nextAt }}: <b>{{ activeRole.nextLabel }}</b>
            </span>
          </div>

          <div class="sh-role-quick-actions">
            <button
              type="button"
              class="sh-btn sh-btn--sm"
              :class="{ 'sh-btn--primary': !activeRole?.isOverride }"
              @click="clearRoleOverride"
            >
              По расписанию
            </button>
            <button
              type="button"
              class="sh-btn sh-btn--sm"
              :class="{ 'sh-btn--primary': activeRole?.isOverride && activeRole?.label === 'Все должности' }"
              @click="setRoleOverride(['Все должности'], 'Все должности')"
            >
              Все должности
            </button>
          </div>

          <div class="sh-role-picker">
            <p class="sh-label">Быстрый ручной выбор ролей (1–3 должности):</p>
            <div class="sh-role-chips">
              <button
                v-for="role in garrisonRoles"
                :key="role"
                type="button"
                class="sh-role-chip"
                :class="{ 'is-selected': manualRoles.includes(role) }"
                @click="toggleManualRole(role)"
              >
                {{ role }}
              </button>
            </div>
            <button
              type="button"
              class="sh-btn sh-btn--full"
              :disabled="manualRoles.length === 0 || busy"
              @click="applyManualRoles"
            >
              Вывести на экран: {{ manualRoles.length ? manualRoles.join(' и ') : 'выберите роли' }}
            </button>
          </div>

          <details class="sh-schedule-details">
            <summary>Расписание по вопросам ({{ roleSchedule.length }})</summary>
            <div class="sh-schedule-list">
              <div
                v-for="(rule, i) in roleSchedule"
                :key="rule.id || i"
                class="sh-schedule-row"
                :class="{ 'is-now': !activeRole?.isOverride && currentIndex + 1 >= rule.fromQuestion && (!rule.toQuestion || currentIndex + 1 <= rule.toQuestion) }"
              >
                <span class="sh-schedule-range">
                  В. {{ rule.fromQuestion }}{{ rule.toQuestion ? `–${rule.toQuestion}` : '+' }}
                </span>
                <span class="sh-schedule-label">{{ rule.label || rule.roles.join(' и ') }}</span>
                <button
                  type="button"
                  class="sh-btn sh-btn--xs"
                  @click="setRoleOverride(rule.roles, rule.label || rule.roles.join(' и '))"
                >
                  Вкл.
                </button>
              </div>
            </div>
          </details>
        </aside>
      </main>

      <!-- TAB 2: CARD AUDIT (400 Cards) -->
      <main id="sh-panel-audit" role="tabpanel" aria-labelledby="sh-tab-audit" v-show="activeTab === 'audit'" class="sh-stage sh-stage--audit">
        <section class="sh-card sh-scanner-panel">
          <div class="sh-card-head">
            <div>
              <h2>Проверка карточек по коду</h2>
              <p class="sh-muted">
                База: {{ catalog?.totalCards || 400 }} карточек (200 верных · 100 искажённых · 100 цитат).
                Пробито: <strong>{{ scans.length }}</strong>.
              </p>
            </div>
            <button
              type="button"
              class="sh-btn sh-btn--sm"
              :disabled="!selectedTeamScans.length || scanBusy"
              @click="undoLastForTeam"
            >
              Отменить последний
            </button>
          </div>

          <!-- Team Selector -->
          <div class="sh-team-selector">
            <div class="sh-team-pills">
              <button
                v-for="t in teams"
                :key="t.id"
                type="button"
                class="sh-team-pill"
                :class="{ 'is-active': selectedTeamId === t.id }"
                @click="selectTeam(t.id)"
              >
                <span class="sh-team-dot" :style="{ background: t.color || 'var(--app-accent)' }"></span>
                <span class="sh-team-name">{{ t.name }}</span>
                <span class="sh-team-mini">{{ teamSummaryMap[t.id]?.score ?? 0 }} б. ({{ teamSummaryMap[t.id]?.totalCards ?? 0 }})</span>
              </button>
            </div>

            <form class="sh-add-team-inline" @submit.prevent="addCustomTeam">
              <input
                v-model="newTeamName"
                type="text"
                class="sh-input sh-input--sm"
                placeholder="Добавить команду вручную..."
                maxlength="60"
              />
              <button type="submit" class="sh-btn sh-btn--sm" :disabled="!newTeamName.trim() || busy">
                <AppIcon name="plus" :size="14" aria-hidden="true" />
                <span>Команда</span>
              </button>
            </form>
          </div>

          <!-- 3-Char Auto-Submit Input -->
          <div class="sh-code-entry" :class="{ disabled: !selectedTeamId }">
            <label for="sh-code-input" class="sh-code-label">
              <template v-if="selectedTeam">
                Команда: <strong>{{ selectedTeam.name }}</strong> — введите 3 символа кода (отправка автоматически)
              </template>
              <template v-else>
                Сначала выберите или добавьте команду выше
              </template>
            </label>
            <div class="sh-code-input-wrap">
              <input
                id="sh-code-input"
                ref="codeInputRef"
                v-model="codeInput"
                type="text"
                maxlength="3"
                autocomplete="off"
                autocapitalize="characters"
                spellcheck="false"
                enterkeyhint="go"
                class="sh-code-input"
                placeholder="23K"
                :disabled="!selectedTeamId"
                @input="onCodeInput"
                @compositionstart="isComposingCode = true"
                @compositionend="onCodeCompositionEnd"
                @keydown.enter.prevent="submitCode"
              />
              <button
                type="button"
                class="sh-btn sh-btn--primary sh-btn--lg"
                :disabled="!selectedTeamId || codeInput.trim().length !== 3 || scanBusy"
                @click="submitCode"
              >
                Проверить
              </button>
            </div>
          </div>

          <!-- Instant Verdict Feedback -->
          <div v-if="lastFeedback" class="sh-verdict" :class="`verdict-${lastFeedback.kind}`" role="status" aria-live="polite">
            <div class="sh-verdict-top">
              <span class="sh-verdict-code">{{ lastFeedback.code }}</span>
              <strong class="sh-verdict-title">{{ lastFeedback.title }}</strong>
              <span v-if="lastFeedback.reference" class="sh-verdict-ref">{{ lastFeedback.reference }}</span>
            </div>
            <div v-if="lastFeedback.flawedWord || lastFeedback.originalWord" class="sh-verdict-swap">
              Подменено слово:
              <span class="swap-bad">{{ lastFeedback.flawedWord }}</span>
              →
              <span class="swap-good">{{ lastFeedback.originalWord }}</span>
            </div>
            <p v-if="lastFeedback.text" class="sh-verdict-text">{{ lastFeedback.text }}</p>
            <p v-if="lastFeedback.detail" class="sh-verdict-detail">{{ lastFeedback.detail }}</p>
          </div>

          <!-- Scanned Cards List for Selected Team -->
          <div class="sh-team-scans">
            <div class="sh-section-head">
              <h3>Карточки команды {{ selectedTeam?.name || '' }} ({{ selectedTeamScans.length }})</h3>
            </div>
            <div v-if="!selectedTeamScans.length" class="sh-empty">
              Пока нет проверенных карточек для этой команды.
            </div>
            <ul v-else class="sh-scans-list">
              <li v-for="scan in selectedTeamScans" :key="scan.id" class="sh-scan-row" :class="`cat-${scan.category}`">
                <span class="sh-scan-code">{{ scan.code }}</span>
                <span class="sh-scan-badge" :class="`cat-${scan.category}`">{{ categoryLabel(scan.category) }}</span>
                <div class="sh-scan-body">
                  <div class="sh-scan-ref">
                    <strong>{{ scan.reference }}</strong>
                    <span v-if="scan.flawedWord" class="sh-scan-swap">
                      ({{ scan.flawedWord }} → {{ scan.originalWord }})
                    </span>
                    <span v-if="scan.scannedBy" class="sh-scan-by">· {{ scan.scannedBy }}</span>
                  </div>
                  <div class="sh-scan-text">{{ scan.text }}</div>
                </div>
                <button
                  type="button"
                  class="sh-icon-btn"
                  title="Удалить карточку"
                  aria-label="Удалить карточку"
                  @click="deleteScan(scan.id)"
                >
                  <AppIcon name="trash" :size="15" aria-hidden="true" />
                </button>
              </li>
            </ul>
          </div>
        </section>

        <!-- Right: Standings, Scoring & Publish -->
        <aside class="sh-card sh-summary-panel">
          <div class="sh-card-head">
            <h2>Сводка по командам</h2>
            <span v-if="scoresPublished" class="sh-phase-pill is-mint">Опубликовано</span>
          </div>

          <div v-if="!summaries.length" class="sh-empty">
            Добавьте команды или откройте модуль «Команды» в событии.
          </div>

          <div v-else class="sh-table-wrap">
            <table class="sh-table">
              <thead>
                <tr>
                  <th>#</th>
                  <th>Команда</th>
                  <th class="num" title="Настоящие стихи">Верн</th>
                  <th class="num" title="Искажённые стихи">Иск</th>
                  <th class="num" title="Цитаты">Цит</th>
                  <th class="num">Баллы</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="(row, idx) in summaries"
                  :key="row.teamId"
                  :class="{ 'is-selected': row.teamId === selectedTeamId }"
                  @click="selectTeam(row.teamId)"
                >
                  <td class="sh-rank-cell">{{ idx + 1 }}</td>
                  <td class="sh-team-cell">
                    <button
                      type="button"
                      class="sh-team-row-btn"
                      :aria-pressed="String(row.teamId === selectedTeamId)"
                      @click.stop="selectTeam(row.teamId)"
                    >
                      <span class="sh-team-dot" :style="{ background: row.teamColor || 'var(--app-accent)' }"></span>
                      <span>{{ row.teamName }}</span>
                    </button>
                  </td>
                  <td class="num c-good">{{ row.validCount }}</td>
                  <td class="num c-bad">{{ row.distortedCount }}</td>
                  <td class="num c-warn">{{ row.quoteCount }}</td>
                  <td class="num c-score">{{ row.score }}</td>
                </tr>
              </tbody>
            </table>
          </div>

          <div class="sh-scoring-box">
            <h3>Формула подсчёта</h3>
            <div class="sh-scoring-grid">
              <label>
                <span>+ верный</span>
                <input v-model.number="scoring.validPoints" type="number" min="0" max="100" class="sh-input sh-input--num" />
              </label>
              <label>
                <span>− искажён</span>
                <input v-model.number="scoring.distortedPenalty" type="number" min="0" max="100" class="sh-input sh-input--num" />
              </label>
              <label>
                <span>− цитата</span>
                <input v-model.number="scoring.quotePenalty" type="number" min="0" max="100" class="sh-input sh-input--num" />
              </label>
            </div>
            <label class="sh-checkbox">
              <input v-model="scoring.allowNegative" type="checkbox" />
              <span>Разрешить отрицательный итог</span>
            </label>
            <button type="button" class="sh-btn sh-btn--full" :disabled="busy" @click="saveScoring">
              Сохранить формулу
            </button>
          </div>

          <div class="sh-publish-actions">
            <button
              type="button"
              class="sh-btn sh-btn--primary sh-btn--full"
              :disabled="busy || !summaries.length"
              @click="publishScores"
            >
              <AppIcon name="trophy" :size="16" aria-hidden="true" />
              <span>{{ scoresPublished ? 'Обновить баллы в событии' : 'Начислить баллы в событие' }}</span>
            </button>
            <button
              type="button"
              class="sh-btn sh-btn--full"
              @click="showAuditOnProjector"
            >
              <AppIcon name="chart" :size="16" aria-hidden="true" />
              <span>Показать итоги на проекторе</span>
            </button>
            <button
              type="button"
              class="sh-btn sh-btn--danger sh-btn--full"
              :disabled="busy || !scans.length"
              @click="resetAllScans"
            >
              Сбросить все сканы
            </button>
          </div>
        </aside>
      </main>
    </div>
  </div>
</template>

<script setup>
import { computed, nextTick, onMounted, onUnmounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import QRCodeVue from 'qrcode.vue'
import AdminThemeToggle from '../components/AdminThemeToggle.vue'
import AppIcon from '../components/AppIcon.vue'
import { quizWS } from '../services/websocket'
import { API_BASE_URL, getAuthHeaders } from '../utils'
import { useToast } from '../composables/useToast'
import { useDialog } from '../composables/useDialog'
import { useSmoothCountdown } from '../composables/useSmoothCountdown'

const props = defineProps({
  eventName: { type: String, default: '' },
  moduleName: { type: String, default: '' },
  pin: { type: String, default: '' }
})

const route = useRoute()
const router = useRouter()
const { success, error, info } = useToast()
const { confirm } = useDialog()

const eventId = computed(() => String(route.params.eventId || ''))
const moduleId = computed(() => String(route.params.moduleId || ''))
const joinUrl = computed(() => `${window.location.origin}/?pin=${encodeURIComponent(props.pin || '')}`)

const activeTab = ref('quiz')
const busy = ref(false)
const scanBusy = ref(false)
const starting = ref(false)
const isOnProjector = ref(false)
let startResetTimer = null

// Quiz state
const gameState = ref('lobby')
const autoAdvance = ref(true)
const paused = ref(false)
const pausedRemainingMs = ref(0)
const players = ref([])
const questions = ref([])
const questionCount = ref(60)
const totalQuestions = ref(0)
const currentIndex = ref(0)
const answerCounts = ref({})
const answeredCount = ref(0)
const timeRemaining = ref(15)

const countdown = useSmoothCountdown()

// Supply Hunt state
const projectorMode = ref('quiz')
const teams = ref([])
const customTeams = ref([])
const scans = ref([])
const summaries = ref([])
const roleSchedule = ref([])
const roleOverride = ref(null)
const garrisonRoles = ref([
  'Плотник', 'Певчий', 'Страж', 'Повар', 'Гонец',
  'Земледелец', 'Врачеватель', 'Писчий', 'Пастырь', 'Кормчий'
])
const manualRoles = ref([])
const catalog = ref(null)
const scoresPublished = ref(false)
const scoring = reactive({
  validPoints: 20,
  distortedPenalty: 1,
  quotePenalty: 0,
  allowNegative: false
})

// Audit UI state
const selectedTeamId = ref('')
const newTeamName = ref('')
const codeInput = ref('')
const codeInputRef = ref(null)
const lastFeedback = ref(null)
const teamMode = reactive({ sourceModuleId: '', roleId: '' })
const availableTeamSources = ref([])
const selectedTeamSourceId = ref('')

let timerWatchHandle = null
let scansSyncTimer = null
let scansSyncSeq = 0

const shapeIcons = ['triangle', 'diamond', 'circle', 'square']

const currentQuestion = computed(() => questions.value[currentIndex.value] || null)

const MAX_VISIBLE_LOBBY_CHIPS = 24
const visiblePlayers = computed(() => players.value.slice(0, MAX_VISIBLE_LOBBY_CHIPS))
const hiddenPlayersCount = computed(() => Math.max(0, players.value.length - MAX_VISIBLE_LOBBY_CHIPS))

const cueSegments = computed(() => {
  const qNum = currentIndex.value + 1
  const list = roleSchedule.value || []
  return list
    .filter(r => r && r.fromQuestion && (r.toQuestion > 0 || list.length <= 12))
    .map((rule, i) => {
      const end = rule.toQuestion || (totalQuestions.value || questionCount.value)
      const label = rule.label || (rule.roles || []).join(' и ')
      const isPast = end > 0 && qNum > end
      const isCurrent = qNum >= rule.fromQuestion && (!rule.toQuestion || qNum <= rule.toQuestion)
      return {
        id: rule.id || `seg-${i}`,
        range: rule.toQuestion ? `${rule.fromQuestion}–${rule.toQuestion}` : `${rule.fromQuestion}+`,
        roles: rule.roles || [],
        label,
        tooltip: `В. ${rule.fromQuestion}${rule.toQuestion ? `–${rule.toQuestion}` : '+'}: ${label}`,
        isPast,
        isCurrent
      }
    })
})

const activeRole = computed(() => {
  if (roleOverride.value?.active && (roleOverride.value.roles?.length || roleOverride.value.label)) {
    const roles = roleOverride.value.roles || []
    return {
      roles,
      label: roleOverride.value.label || roles.join(' и '),
      isOverride: true
    }
  }
  const qNum = currentIndex.value + 1
  const list = roleSchedule.value || []
  for (let i = 0; i < list.length; i++) {
    const r = list[i]
    if (qNum >= r.fromQuestion && (!r.toQuestion || qNum <= r.toQuestion)) {
      const next = list[i + 1]
      return {
        roles: r.roles || [],
        label: r.label || (r.roles || []).join(' и '),
        isOverride: false,
        nextLabel: next ? (next.label || (next.roles || []).join(' и ')) : '',
        nextAt: next?.fromQuestion || 0
      }
    }
  }
  return null
})

// No concrete-roles rule in effect (fallback or an explicit
// "Все должности" rule) means no restriction.
const hasRoleRestriction = computed(() => {
  const r = activeRole.value
  if (!r || !r.label || r.label === 'Все должности') return false
  if ((r.roles || []).length === 1 && r.roles[0] === 'Все должности') return false
  return true
})

const stateLabel = computed(() => ({
  lobby: 'Лобби',
  'question-presenting': 'Подготовка',
  'question-active': 'Идёт вопрос',
  results: 'Показ ответа',
  finished: 'Завершено'
}[gameState.value] || gameState.value))

const selectedTeam = computed(() => teams.value.find(t => t.id === selectedTeamId.value) || null)

const teamSummaryMap = computed(() => {
  const m = {}
  for (const row of summaries.value) m[row.teamId] = row
  return m
})

const selectedTeamScans = computed(() => (
  [...scans.value]
    .filter(s => s.teamId === selectedTeamId.value)
    .reverse()
))

const activeTeamSourceName = computed(() => (
  availableTeamSources.value.find(s => s.id === teamMode.sourceModuleId)?.name || 'Команды'
))

function categoryLabel(cat) {
  if (cat === 'true') return 'Верный'
  if (cat === 'distorted' || cat === 'distorted_hard') return 'Искажён'
  return 'Цитата'
}

function goBack() {
  router.push(`/admin/events/${eventId.value}`)
}

async function fetchAdminData() {
  try {
    const headers = getAuthHeaders()
    const [adminRes, modRes, screenRes] = await Promise.all([
      fetch(`${API_BASE_URL}/events/${eventId.value}/modules/${moduleId.value}/supply-hunt/admin`, { headers }),
      fetch(`${API_BASE_URL}/events/${eventId.value}/modules/${moduleId.value}`, { headers }),
      fetch(`${API_BASE_URL}/events/${eventId.value}/screen-state`, { headers })
    ])
    if (adminRes.ok) {
      const data = await adminRes.json()
      applyAdminPayload(data)
    }
    if (modRes.ok) {
      const mod = await modRes.json()
      if (Array.isArray(mod?.data?.questions)) {
        questions.value = mod.data.questions
        questionCount.value = mod.data.questions.length
      }
      if (typeof mod?.data?.autoAdvance === 'boolean') {
        autoAdvance.value = mod.data.autoAdvance
      }
    }
    if (screenRes.ok) {
      const st = await screenRes.json()
      isOnProjector.value = st?.currentView === 'module' && st?.activeModuleId === moduleId.value
    }
  } catch (e) {
    error('Не удалось загрузить данные модуля')
  }
}

function applyAdminPayload(data) {
  if (!data) return
  if (data.projectorMode) projectorMode.value = data.projectorMode
  if (Array.isArray(data.teams)) {
    teams.value = data.teams
    if (!selectedTeamId.value && teams.value.length > 0) {
      selectedTeamId.value = teams.value[0].id
    }
  }
  if (Array.isArray(data.customTeams)) customTeams.value = data.customTeams
  if (Array.isArray(data.scans)) scans.value = data.scans
  if (Array.isArray(data.summaries)) summaries.value = data.summaries
  if (Array.isArray(data.roleSchedule)) roleSchedule.value = data.roleSchedule
  roleOverride.value = data.roleOverride || null
  if (Array.isArray(data.garrisonRoles) && data.garrisonRoles.length) {
    garrisonRoles.value = data.garrisonRoles
  }
  if (data.catalog) catalog.value = data.catalog
  if (typeof data.questionCount === 'number') questionCount.value = data.questionCount
  scoresPublished.value = Boolean(data.scoresPublished)
  if (data.scoring) {
    scoring.validPoints = data.scoring.validPoints ?? 20
    scoring.distortedPenalty = data.scoring.distortedPenalty ?? 1
    scoring.quotePenalty = data.scoring.quotePenalty ?? 0
    scoring.allowNegative = Boolean(data.scoring.allowNegative)
  }
  if (data.teamMode) {
    teamMode.sourceModuleId = data.teamMode.sourceModuleId || ''
    teamMode.roleId = data.teamMode.roleId || ''
  }
  if (Array.isArray(data.availableTeamSources)) {
    availableTeamSources.value = data.availableTeamSources
    if (teamMode.sourceModuleId) {
      selectedTeamSourceId.value = teamMode.sourceModuleId
    } else if (!selectedTeamSourceId.value && availableTeamSources.value.length > 0) {
      selectedTeamSourceId.value = availableTeamSources.value[availableTeamSources.value.length - 1].id
    }
  }
}

async function enableTeamModeSource() {
  if (!selectedTeamSourceId.value) return
  await patchSettings(
    { teamMode: { sourceModuleId: selectedTeamSourceId.value, roleId: 'team_responder' } },
    'Командный режим включён: 1 отвечает на викторину, остальные сканируют стихи'
  )
}

async function disableTeamModeSource() {
  await patchSettings(
    { teamMode: { sourceModuleId: '', roleId: '' } },
    'Командный режим отключён'
  )
}

function scheduleScansSync() {
  if (scansSyncTimer) return
  scansSyncTimer = setTimeout(async () => {
    scansSyncTimer = null
    const mySeq = ++scansSyncSeq
    try {
      const res = await fetch(
        `${API_BASE_URL}/events/${eventId.value}/modules/${moduleId.value}/supply-hunt/admin`,
        { headers: getAuthHeaders() }
      )
      if (!res.ok || mySeq !== scansSyncSeq) return
      const data = await res.json()
      if (mySeq !== scansSyncSeq || !data) return
      if (Array.isArray(data.scans)) scans.value = data.scans
      if (Array.isArray(data.summaries)) summaries.value = data.summaries
      if (Array.isArray(data.teams)) {
        teams.value = data.teams
        if (!selectedTeamId.value && teams.value.length > 0) {
          selectedTeamId.value = teams.value[0].id
        }
      }
      scoresPublished.value = Boolean(data.scoresPublished)
      if (data.teamMode) {
        teamMode.sourceModuleId = data.teamMode.sourceModuleId || ''
        teamMode.roleId = data.teamMode.roleId || ''
      }
      if (Array.isArray(data.availableTeamSources)) {
        availableTeamSources.value = data.availableTeamSources
      }
    } catch {
      // Non-fatal; next update will reconcile
    }
  }, 250)
}

async function showOnProjector() {
  try {
    const res = await fetch(`${API_BASE_URL}/events/${eventId.value}/screen-state`, {
      method: 'PUT',
      headers: { ...getAuthHeaders(), 'Content-Type': 'application/json' },
      body: JSON.stringify({ currentView: 'module', activeModuleId: moduleId.value })
    })
    if (!res.ok) throw new Error('Failed')
    isOnProjector.value = true
    success('Модуль выведен на проектор')
  } catch {
    error('Не удалось переключить проектор')
  }
}

async function patchSettings(body, toastMsg = '') {
  busy.value = true
  try {
    const res = await fetch(`${API_BASE_URL}/events/${eventId.value}/modules/${moduleId.value}/supply-hunt/settings`, {
      method: 'PUT',
      headers: { ...getAuthHeaders(), 'Content-Type': 'application/json' },
      body: JSON.stringify(body)
    })
    if (!res.ok) throw new Error(await res.text())
    const data = await res.json()
    applyAdminPayload(data)
    if (toastMsg) success(toastMsg)
    return true
  } catch (e) {
    error(e?.message || 'Ошибка сохранения настроек')
    return false
  } finally {
    busy.value = false
  }
}

async function setProjectorMode(mode) {
  await patchSettings({ projectorMode: mode })
}

async function showAuditOnProjector() {
  await patchSettings({ projectorMode: 'audit' })
  await showOnProjector()
}

async function loadPresetQuestions(count) {
  const ok = await patchSettings({ loadPresetQuestions: count }, `Загружено ${count} вопросов`)
  if (ok) {
    await fetchAdminData()
  }
}

function toggleManualRole(role) {
  const idx = manualRoles.value.indexOf(role)
  if (idx >= 0) {
    manualRoles.value.splice(idx, 1)
  } else {
    manualRoles.value.push(role)
  }
}

async function setRoleOverride(roles, label = '') {
  await patchSettings({
    roleOverride: { active: true, roles, label: label || roles.join(' и ') }
  }, `Активные роли: ${label || roles.join(' и ')}`)
}

async function applyManualRoles() {
  if (!manualRoles.value.length) return
  await setRoleOverride([...manualRoles.value])
}

async function clearRoleOverride() {
  await patchSettings({ clearOverride: true }, 'Включён режим ролей по расписанию')
}

async function saveScoring() {
  await patchSettings({ scoring: { ...scoring } }, 'Формула подсчёта сохранена')
}

async function addCustomTeam() {
  const name = newTeamName.value.trim()
  if (!name) return
  const palette = ['#3b82f6', '#10b981', '#f59e0b', '#ef4444', '#8b5cf6', '#ec4899', '#14b8a6', '#f97316']
  const next = [
    ...customTeams.value,
    { name, color: palette[teams.value.length % palette.length] }
  ]
  const ok = await patchSettings({ customTeams: next }, `Команда «${name}» добавлена`)
  if (ok) {
    newTeamName.value = ''
    const added = teams.value.find(t => t.name === name)
    if (added) selectedTeamId.value = added.id
  }
}

function selectTeam(teamId) {
  selectedTeamId.value = teamId
  nextTick(() => codeInputRef.value?.focus())
}

function focusAuditTab() {
  activeTab.value = 'audit'
  nextTick(() => codeInputRef.value?.focus())
}

let isComposingCode = false

function onCodeInput(e) {
  if (isComposingCode) return
  const raw = e?.target?.value ?? codeInput.value
  const cleaned = raw.toUpperCase().replace(/[^A-Z0-9]/g, '').slice(0, 3)
  // Write the model back only when normalization changes the value:
  // rewriting it on every keystroke resets the DOM value mid-input and
  // drops the IME session/caret (and mobile keyboard) in some browsers.
  if (cleaned !== raw) {
    codeInput.value = cleaned
    const pos = e?.target?.selectionStart
    if (typeof pos === 'number') {
      const caret = Math.min(
        cleaned.length,
        raw.slice(0, pos).toUpperCase().replace(/[^A-Z0-9]/g, '').length
      )
      nextTick(() => {
        const el = codeInputRef.value
        if (el && document.activeElement === el) {
          try { el.setSelectionRange(caret, caret) } catch { /* noop */ }
        }
      })
    }
  }
  if (cleaned.length === 3 && selectedTeamId.value && !scanBusy.value) {
    submitCode()
  }
}

function onCodeCompositionEnd(e) {
  isComposingCode = false
  onCodeInput(e)
}

async function submitCode() {
  const code = codeInput.value.trim().toUpperCase()
  if (code.length !== 3 || !selectedTeamId.value || scanBusy.value) return
  scanBusy.value = true
  try {
    const res = await fetch(`${API_BASE_URL}/events/${eventId.value}/modules/${moduleId.value}/supply-hunt/scan`, {
      method: 'POST',
      headers: { ...getAuthHeaders(), 'Content-Type': 'application/json' },
      body: JSON.stringify({ teamId: selectedTeamId.value, code })
    })
    const payload = await res.json().catch(() => ({}))
    if (res.status === 404) {
      lastFeedback.value = {
        kind: 'error',
        code,
        title: 'Код не найден в базе 400 карточек',
        detail: 'Проверьте правильность ввода 3 символов.'
      }
      return
    }
    if (res.status === 409) {
      lastFeedback.value = {
        kind: 'duplicate',
        code,
        title: 'Эта карточка уже была пробита!',
        detail: payload.teamName ? `Уже записана за командой: ${payload.teamName}` : 'Дубликат кода.'
      }
      return
    }
    if (!res.ok) {
      throw new Error(payload?.error || 'Ошибка проверки кода')
    }
    if (Array.isArray(payload.scans)) scans.value = payload.scans
    if (Array.isArray(payload.summaries)) summaries.value = payload.summaries
    const s = payload.scan
    const isDistorted = s.category === 'distorted' || s.category === 'distorted_hard'
    lastFeedback.value = {
      kind: s.category === 'true' ? 'valid' : (isDistorted ? 'distorted' : 'quote'),
      code: s.code,
      title: s.category === 'true' ? 'Настоящий библейский стих' : (isDistorted ? 'Искажённый стих (фейк!)' : 'Цитата известного человека'),
      reference: s.reference,
      text: s.text,
      flawedWord: s.flawedWord,
      originalWord: s.originalWord
    }
  } catch (e) {
    error(e?.message || 'Ошибка при проверке кода')
  } finally {
    if (codeInput.value.trim().toUpperCase() === code) codeInput.value = ''
    scanBusy.value = false
    nextTick(() => {
      const el = codeInputRef.value
      if (el && document.activeElement !== el) el.focus()
    })
  }
}

async function undoLastForTeam() {
  if (!selectedTeamId.value || scanBusy.value) return
  scanBusy.value = true
  try {
    const res = await fetch(`${API_BASE_URL}/events/${eventId.value}/modules/${moduleId.value}/supply-hunt/undo`, {
      method: 'POST',
      headers: { ...getAuthHeaders(), 'Content-Type': 'application/json' },
      body: JSON.stringify({ teamId: selectedTeamId.value })
    })
    if (!res.ok) throw new Error('Нет записей для отмены')
    const data = await res.json()
    scans.value = data.scans || []
    summaries.value = data.summaries || []
    info(`Отменена карточка ${data.removed?.code || ''}`)
  } catch (e) {
    error(e?.message || 'Ошибка отмены')
  } finally {
    scanBusy.value = false
    nextTick(() => codeInputRef.value?.focus())
  }
}

async function deleteScan(scanId) {
  const ok = await confirm('Удалить эту карточку из проверки?')
  if (!ok) return
  try {
    const res = await fetch(`${API_BASE_URL}/events/${eventId.value}/modules/${moduleId.value}/supply-hunt/scan/${scanId}`, {
      method: 'DELETE',
      headers: getAuthHeaders()
    })
    if (!res.ok) throw new Error('Ошибка удаления')
    const data = await res.json()
    scans.value = data.scans || []
    summaries.value = data.summaries || []
  } catch {
    error('Не удалось удалить запись')
  }
}

async function publishScores() {
  busy.value = true
  try {
    const res = await fetch(`${API_BASE_URL}/events/${eventId.value}/modules/${moduleId.value}/supply-hunt/publish-scores`, {
      method: 'POST',
      headers: getAuthHeaders()
    })
    if (!res.ok) throw new Error('Ошибка публикации')
    const data = await res.json()
    if (Array.isArray(data.summaries)) summaries.value = data.summaries
    scoresPublished.value = true
    success('Баллы начислены в таблицу очков события')
  } catch {
    error('Не удалось начислить баллы')
  } finally {
    busy.value = false
  }
}

async function resetAllScans() {
  const ok = await confirm('Удалить все пробитые карточки по всем командам?')
  if (!ok) return
  busy.value = true
  try {
    const res = await fetch(`${API_BASE_URL}/events/${eventId.value}/modules/${moduleId.value}/supply-hunt/reset-scans`, {
      method: 'POST',
      headers: getAuthHeaders()
    })
    if (!res.ok) throw new Error('Ошибка сброса')
    const data = await res.json()
    scans.value = data.scans || []
    summaries.value = data.summaries || []
    scoresPublished.value = false
    lastFeedback.value = null
    info('Все сканы очищены')
  } catch {
    error('Не удалось сбросить сканы')
  } finally {
    busy.value = false
  }
}

// Quiz WS commands
function startQuiz() {
  if (starting.value || questionCount.value === 0) return
  starting.value = true
  quizWS.send('host:start_quiz', { moduleId: moduleId.value })
  if (startResetTimer) clearTimeout(startResetTimer)
  startResetTimer = setTimeout(() => {
    starting.value = false
  }, 4000)
}

function showResults() {
  quizWS.send('host:show_results', { moduleId: moduleId.value })
}

function nextQuestion() {
  quizWS.send('host:next_question', { moduleId: moduleId.value })
}

async function endQuiz() {
  const ok = await confirm('Завершить викторину для всех игроков?')
  if (!ok) return
  quizWS.send('host:end_quiz', { moduleId: moduleId.value })
}

async function resetQuiz() {
  const ok = await confirm('Сбросить текущую сессию викторины в лобби?')
  if (!ok) return
  quizWS.send('host:reset_quiz', { moduleId: moduleId.value })
}

async function pauseQuiz() {
  try {
    const res = await fetch(`${API_BASE_URL}/events/${eventId.value}/modules/${moduleId.value}/supply-hunt/pause`, {
      method: 'POST',
      headers: getAuthHeaders()
    })
    if (!res.ok) throw new Error('Не удалось поставить паузу')
  } catch {
    error('Не удалось поставить викторину на паузу')
  }
}

async function resumeQuiz() {
  try {
    const res = await fetch(`${API_BASE_URL}/events/${eventId.value}/modules/${moduleId.value}/supply-hunt/resume`, {
      method: 'POST',
      headers: getAuthHeaders()
    })
    if (!res.ok) throw new Error('Не удалось продолжить')
  } catch {
    error('Не удалось продолжить викторину')
  }
}

function setupWS() {
  quizWS.clearHandlers()
  quizWS.on('cmd:error', (p) => {
    if (p?.message) error(p.message)
  })
  quizWS.on('cmd:state', (p) => {
    if (!p) return
    gameState.value = p.state || gameState.value
    if (gameState.value !== 'lobby') {
      starting.value = false
      if (startResetTimer) {
        clearTimeout(startResetTimer)
        startResetTimer = null
      }
    }
    if (typeof p.currentIndex === 'number') currentIndex.value = p.currentIndex
    if (typeof p.totalQuestions === 'number') totalQuestions.value = p.totalQuestions
    if (typeof p.autoAdvance === 'boolean') autoAdvance.value = p.autoAdvance
    paused.value = Boolean(p.paused)
    if (typeof p.pausedRemainingMs === 'number') pausedRemainingMs.value = p.pausedRemainingMs

    if (paused.value) {
      countdown.stop()
      timeRemaining.value = Math.ceil(pausedRemainingMs.value / 1000)
    } else if (p.state === 'question-active' || (p.state === 'results' && autoAdvance.value)) {
      const limit = p.timeLimit || (p.state === 'results' ? 3 : 15)
      countdown.start(limit, p.deadline || 0, p.serverNow || 0)
      timeRemaining.value = countdown.remainingSec.value
    } else {
      countdown.stop()
    }
  })
  quizWS.on('state:update', (s) => {
    if (!s) return
    if (s.players) players.value = Object.values(s.players)
    if (s.answerCounts) answerCounts.value = s.answerCounts
    if (typeof s.currentIndex === 'number') currentIndex.value = s.currentIndex
    if (typeof s.paused === 'boolean') paused.value = s.paused
    if (typeof s.pausedRemainingMs === 'number') pausedRemainingMs.value = s.pausedRemainingMs
    if (Array.isArray(s.playerSignals)) {
      answeredCount.value = s.playerSignals.filter(sig => sig.questionIndex === currentIndex.value).length
    }
  })
  quizWS.on('sync:minimal', (p) => {
    if (typeof p?.answeredCount === 'number') answeredCount.value = p.answeredCount
  })
  quizWS.on('supply_hunt:state', (p) => {
    if (p?.moduleId && p.moduleId !== moduleId.value) return
    if (p?.projectorMode) projectorMode.value = p.projectorMode
    if (Array.isArray(p?.summaries)) summaries.value = p.summaries
    if (Array.isArray(p?.roleSchedule)) roleSchedule.value = p.roleSchedule
    roleOverride.value = p?.roleOverride || null
    if (typeof p?.teamSourceModuleId === 'string') teamMode.sourceModuleId = p.teamSourceModuleId
    if (typeof p?.teamRoleId === 'string') teamMode.roleId = p.teamRoleId
    if (typeof p?.scanCount === 'number' && p.scanCount !== scans.value.length) {
      scheduleScansSync()
    }
  })
  quizWS.connect(moduleId.value, '', true, false, eventId.value)
}

onMounted(async () => {
  await fetchAdminData()
  setupWS()
  timerWatchHandle = setInterval(() => {
    if (!paused.value && countdown.active.value) {
      timeRemaining.value = countdown.remainingSec.value
    }
  }, 150)
})

onUnmounted(() => {
  if (timerWatchHandle) clearInterval(timerWatchHandle)
  if (startResetTimer) clearTimeout(startResetTimer)
  if (scansSyncTimer) clearTimeout(scansSyncTimer)
  countdown.stop()
  quizWS.disconnect()
  quizWS.clearHandlers()
})
</script>

<style scoped>
.sh-host {
  min-height: 100vh;
  min-height: 100dvh;
  background: var(--admin-bg, var(--app-bg));
  color: var(--admin-text, var(--app-ink));
  font-family: var(--app-font);
  display: flex;
  flex-direction: column;
}

/* Unified topbar matching SimpleQuizHostScreen */
.sh-topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px 14px;
  padding: max(10px, env(safe-area-inset-top, 0px)) max(18px, env(safe-area-inset-right, 0px)) 10px max(18px, env(safe-area-inset-left, 0px));
  background: var(--admin-surface, var(--app-card));
  border-bottom: 1px solid var(--admin-border, var(--app-border));
  position: sticky;
  top: 0;
  z-index: 20;
}

.sh-topbar-left,
.sh-topbar-right {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  min-width: 0;
}

.sh-back-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 36px;
  padding: 6px 12px;
  border-radius: 8px;
  border: 1px solid var(--admin-border-strong, var(--app-border-strong));
  background: var(--admin-surface-subtle, var(--app-surface));
  color: var(--admin-text, var(--app-ink));
  font-size: 13px;
  font-weight: 700;
  white-space: nowrap;
  transition: background-color 0.14s var(--app-ease);
}

.sh-back-btn:hover {
  background: var(--admin-surface-hover, var(--app-surface-hover));
}

.sh-context {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
  line-height: 1.15;
}

.sh-eyebrow {
  font-size: 11px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--admin-text-muted, var(--app-muted));
}

.sh-title {
  margin: 0;
  font-size: 15px;
  font-weight: 800;
  color: var(--admin-text, var(--app-ink));
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sh-pin-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 5px 11px;
  border-radius: 999px;
  background: var(--app-accent-soft);
  border: 1px solid var(--app-accent-border);
  color: var(--app-accent-deep);
  font-size: 11.5px;
  font-weight: 800;
}

.sh-pin-label {
  letter-spacing: 0.06em;
  opacity: 0.85;
}

.sh-pin-val {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 13px;
  letter-spacing: 0.1em;
}

.sh-seg {
  display: inline-flex;
  padding: 3px;
  border-radius: 8px;
  background: var(--admin-surface-subtle, var(--app-surface));
  border: 1px solid var(--admin-border, var(--app-border));
}

.sh-seg-btn {
  border: 0;
  background: transparent;
  color: var(--admin-text-muted, var(--app-muted));
  padding: 5px 10px;
  border-radius: 6px;
  font-size: 12px;
  font-weight: 700;
  white-space: nowrap;
  transition: background-color 0.14s ease, color 0.14s ease;
}

.sh-seg-btn:hover {
  color: var(--admin-text, var(--app-ink));
}

.sh-seg-btn.is-active {
  background: var(--app-seg-active, var(--app-card));
  color: var(--admin-text, var(--app-ink));
  box-shadow: var(--app-seg-shadow);
}

.sh-proj-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 36px;
  padding: 6px 12px;
  border-radius: 999px;
  border: 1px solid var(--admin-border-strong, var(--app-border-strong));
  background: var(--admin-surface, var(--app-card));
  color: var(--admin-text, var(--app-ink));
  font-size: 12.5px;
  font-weight: 700;
  white-space: nowrap;
}

.sh-proj-btn:hover {
  background: var(--admin-surface-hover, var(--app-surface-hover));
}

.sh-proj-btn.is-live {
  background: var(--app-mint-bg);
  border-color: color-mix(in srgb, var(--app-mint-ink) 32%, transparent);
  color: var(--app-mint-ink);
  cursor: default;
}

.sh-live-dot {
  width: 7px;
  height: 7px;
  border-radius: 999px;
  background: currentColor;
}

.sh-body {
  width: 100%;
  max-width: 1440px;
  margin: 0 auto;
  padding: 16px 18px 28px;
  display: flex;
  flex-direction: column;
  gap: 14px;
  flex: 1;
}

/* Workspace tabs */
.sh-tabs-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px;
}

.sh-tabs {
  display: inline-flex;
  flex-wrap: wrap;
  gap: 8px;
}

.sh-tab {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 8px 14px;
  border-radius: 10px;
  border: 1px solid var(--admin-border, var(--app-border));
  background: var(--admin-surface, var(--app-card));
  color: var(--admin-text-muted, var(--app-muted));
  font-size: 13px;
  font-weight: 700;
  transition: background-color 0.14s ease, border-color 0.14s ease, color 0.14s ease;
}

.sh-tab:hover {
  background: var(--admin-surface-hover, var(--app-surface-hover));
  color: var(--admin-text, var(--app-ink));
}

.sh-tab.is-active {
  background: var(--app-accent-soft);
  border-color: var(--app-accent-border);
  color: var(--app-accent-deep);
}

.sh-tab-badge {
  padding: 2px 7px;
  border-radius: 999px;
  background: var(--admin-surface-subtle, var(--app-surface));
  color: var(--admin-text, var(--app-ink));
  font-size: 11px;
  font-weight: 800;
  font-variant-numeric: tabular-nums;
}

.sh-tab.is-active .sh-tab-badge {
  background: var(--app-accent-solid);
  color: #ffffff;
}

.sh-conn-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 11px;
  border-radius: 999px;
  background: var(--admin-surface, var(--app-card));
  border: 1px solid var(--admin-border, var(--app-border));
  color: var(--admin-text-muted, var(--app-muted));
  font-size: 12.5px;
  font-weight: 600;
}

/* Cue Rail */
.sh-cue-wrap {
  background: var(--admin-surface, var(--app-card));
  border: 1px solid var(--admin-border, var(--app-border));
  border-radius: var(--app-radius-lg);
  padding: 10px 12px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.sh-cue-meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
  font-size: 12px;
  font-weight: 600;
  color: var(--admin-text-muted, var(--app-muted));
}

.sh-cue-meta strong {
  color: var(--admin-text, var(--app-ink));
}

.sh-cue-rail {
  display: flex;
  flex-wrap: nowrap;
  gap: 5px;
  overflow-x: auto;
  padding-bottom: 2px;
}

.sh-cue-seg {
  flex: 1 0 56px;
  height: 28px;
  border-radius: 6px;
  border: 1px solid var(--admin-border, var(--app-border));
  background: var(--admin-surface-subtle, var(--app-surface));
  color: var(--admin-text-muted, var(--app-muted));
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 11px;
  font-weight: 800;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
  padding: 0 6px;
  transition: background-color 0.14s ease, border-color 0.14s ease, color 0.14s ease;
}

button.sh-cue-seg {
  cursor: pointer;
}

button.sh-cue-seg:hover {
  border-color: var(--app-accent-border);
  color: var(--admin-text, var(--app-ink));
}

.sh-cue-seg.is-past {
  background: var(--app-mint-bg);
  border-color: color-mix(in srgb, var(--app-mint-ink) 30%, transparent);
  color: var(--app-mint-ink);
}

.sh-cue-seg.is-current {
  background: var(--app-accent-solid);
  border-color: var(--app-accent-solid);
  color: #ffffff;
  box-shadow: 0 0 0 2px color-mix(in srgb, var(--app-accent) 20%, transparent);
}

.sh-cue-seg.is-audit {
  flex: 1.25 0 76px;
  border-style: dashed;
}

/* Asymmetric 2-zone stage */
.sh-stage {
  display: grid;
  gap: 16px;
  align-items: start;
}

.sh-stage--quiz {
  grid-template-columns: minmax(0, 1.55fr) minmax(300px, 1fr);
}

.sh-stage--audit {
  grid-template-columns: minmax(0, 1.5fr) minmax(320px, 1fr);
}

@media (max-width: 980px) {
  .sh-stage--quiz,
  .sh-stage--audit {
    grid-template-columns: 1fr;
  }
}

.sh-card {
  background: var(--admin-surface, var(--app-card));
  border: 1px solid var(--admin-border, var(--app-border));
  border-radius: var(--app-radius-lg);
  padding: 18px;
  box-shadow: var(--admin-shadow, var(--app-shadow-soft));
  display: flex;
  flex-direction: column;
  gap: 14px;
  min-width: 0;
}

.sh-card-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.sh-card-head h2 {
  margin: 0;
  font-size: 16px;
  font-weight: 800;
  color: var(--admin-text, var(--app-ink));
}

.sh-muted {
  color: var(--admin-text-muted, var(--app-muted));
  margin: 2px 0 0;
  font-size: 13px;
  line-height: 1.45;
}

.sh-pill-group {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.sh-phase-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 10px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 800;
  letter-spacing: 0.04em;
  text-transform: uppercase;
  background: var(--app-accent-soft);
  border: 1px solid var(--app-accent-border);
  color: var(--app-accent-deep);
}

.sh-phase-pill.state-finished,
.sh-phase-pill.state-results,
.sh-phase-pill.is-mint {
  background: var(--app-mint-bg);
  border-color: color-mix(in srgb, var(--app-mint-ink) 32%, transparent);
  color: var(--app-mint-ink);
}

.sh-phase-pill.is-amber {
  background: var(--app-amber-bg);
  border-color: color-mix(in srgb, var(--app-amber-ink) 32%, transparent);
  color: var(--app-amber-ink);
}

.sh-phase-pill.is-violet {
  background: var(--app-violet-bg);
  border-color: color-mix(in srgb, var(--app-violet-ink) 32%, transparent);
  color: var(--app-violet-ink);
}

.sh-phase-pill.state-lobby {
  background: var(--admin-surface-subtle, var(--app-surface));
  border-color: var(--admin-border-strong, var(--app-border-strong));
  color: var(--admin-text-muted, var(--app-muted));
}

.sh-pulse-dot {
  width: 6px;
  height: 6px;
  border-radius: 999px;
  background: currentColor;
}

.sh-timer-pill {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 4px 11px;
  border-radius: 999px;
  background: var(--admin-surface-subtle, var(--app-surface));
  border: 1px solid var(--admin-border, var(--app-border));
  color: var(--admin-text, var(--app-ink));
  font-size: 13.5px;
  font-weight: 800;
  font-variant-numeric: tabular-nums;
}

.sh-timer-pill.is-hurry {
  background: var(--app-rose-bg);
  border-color: color-mix(in srgb, var(--app-rose-ink) 38%, transparent);
  color: var(--app-rose-ink);
}

/* Lobby */
.sh-lobby {
  display: flex;
  gap: 22px;
  flex-wrap: wrap;
  align-items: flex-start;
}

.sh-lobby-qr {
  background: #ffffff;
  color: #14213d;
  border: 1px solid var(--admin-border, var(--app-border));
  padding: 12px;
  border-radius: 14px;
  text-align: center;
  box-shadow: var(--app-shadow-soft);
}

.sh-lobby-pin {
  margin-top: 8px;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-weight: 800;
  font-size: 20px;
  letter-spacing: 0.14em;
}

.sh-lobby-info {
  flex: 1;
  min-width: 240px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.sh-lobby-title {
  margin: 0;
  font-size: 22px;
  font-weight: 800;
  letter-spacing: -0.02em;
}

.sh-preset-row,
.sh-actions-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.sh-push-end {
  margin-left: auto;
}

.sh-player-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.sh-chip {
  padding: 4px 10px;
  border-radius: 999px;
  background: var(--admin-surface-subtle, var(--app-surface));
  border: 1px solid var(--admin-border, var(--app-border));
  color: var(--admin-text, var(--app-ink));
  font-size: 12.5px;
  font-weight: 700;
}

.sh-chip--more {
  background: var(--app-accent-soft);
  border-color: var(--app-accent-border);
  color: var(--app-accent-deep);
}

/* Live Question */
.sh-live-question {
  display: flex;
  flex-direction: column;
  gap: 13px;
}

.sh-q-surface {
  background: var(--admin-surface-subtle, var(--app-surface));
  border: 1px solid var(--admin-border, var(--app-border));
  border-radius: 10px;
  padding: 15px 16px;
}

.sh-q-meta {
  margin: 0 0 6px;
  font-size: 12px;
  font-weight: 700;
  color: var(--admin-text-dim, var(--app-dim));
}

.sh-q-text {
  margin: 0;
  font-size: 19px;
  font-weight: 800;
  line-height: 1.32;
  letter-spacing: -0.015em;
  color: var(--admin-text, var(--app-ink));
}

.sh-options-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 9px;
}

@media (max-width: 600px) {
  .sh-options-grid {
    grid-template-columns: 1fr;
  }
}

.sh-option {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  border-radius: 10px;
  border: 1.5px solid var(--admin-border, var(--app-border));
  background: var(--admin-surface, var(--app-card));
  color: var(--admin-text, var(--app-ink));
}

.sh-option.color-0 { background: var(--app-brick-bg); border-color: color-mix(in srgb, var(--app-brick-ink) 28%, transparent); }
.sh-option.color-1 { background: var(--app-accent-soft); border-color: var(--app-accent-border); }
.sh-option.color-2 { background: var(--app-amber-bg); border-color: color-mix(in srgb, var(--app-amber-ink) 28%, transparent); }
.sh-option.color-3 { background: var(--app-mint-bg); border-color: color-mix(in srgb, var(--app-mint-ink) 28%, transparent); }

.sh-option.is-correct {
  border-color: var(--app-mint-ink);
  box-shadow: 0 0 0 2px color-mix(in srgb, var(--app-mint-ink) 24%, transparent);
}

.sh-shape-chip {
  width: 30px;
  height: 30px;
  border-radius: 8px;
  display: grid;
  place-items: center;
  flex: none;
  background: var(--admin-surface, var(--app-card));
}

.sh-option.color-0 .sh-shape-chip { color: var(--app-brick-ink); }
.sh-option.color-1 .sh-shape-chip { color: var(--app-accent-deep); }
.sh-option.color-2 .sh-shape-chip { color: var(--app-amber-ink); }
.sh-option.color-3 .sh-shape-chip { color: var(--app-mint-ink); }

.sh-opt-text {
  flex: 1;
  font-size: 14px;
  font-weight: 700;
}

.sh-opt-count {
  font-size: 12.5px;
  font-weight: 800;
  color: var(--admin-text-muted, var(--app-muted));
  font-variant-numeric: tabular-nums;
  padding: 2px 7px;
  border-radius: 999px;
  background: var(--admin-surface, var(--app-card));
}

.sh-ref-note {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
  padding: 8px 12px;
  border-radius: 8px;
  background: var(--app-mint-bg);
  color: var(--app-mint-ink);
  font-size: 12.5px;
  font-weight: 700;
}

/* Finished */
.sh-finished {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  gap: 12px;
  padding: 28px 18px;
}

.sh-finished-icon {
  width: 58px;
  height: 58px;
  border-radius: 999px;
  display: grid;
  place-items: center;
  background: var(--app-mint-bg);
  color: var(--app-mint-ink);
}

.sh-finished h2 {
  margin: 0;
  font-size: 22px;
  font-weight: 800;
}

/* Right rail: Role Restrictions */
.sh-role-hero {
  border-radius: 10px;
  padding: 14px;
  background: var(--app-amber-bg);
  border: 1px solid color-mix(in srgb, var(--app-amber-ink) 32%, transparent);
  color: var(--app-amber-ink);
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.sh-role-hero.is-neutral {
  background: var(--app-mint-bg);
  border-color: color-mix(in srgb, var(--app-mint-ink) 32%, transparent);
  color: var(--app-mint-ink);
}

.sh-role-hero.is-override {
  background: var(--app-violet-bg);
  border-color: color-mix(in srgb, var(--app-violet-ink) 34%, transparent);
  color: var(--app-violet-ink);
}

.sh-role-kicker {
  font-size: 10.5px;
  font-weight: 800;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.sh-role-name {
  font-size: 22px;
  font-weight: 800;
  letter-spacing: -0.02em;
  color: var(--admin-text, var(--app-ink));
}

.sh-role-next {
  font-size: 12.5px;
  font-weight: 600;
  color: var(--admin-text-muted, var(--app-muted));
}

.sh-role-next b {
  color: var(--admin-text, var(--app-ink));
}

.sh-role-quick-actions {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}

.sh-role-picker {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.sh-label {
  margin: 0;
  font-size: 12px;
  font-weight: 600;
  color: var(--admin-text-muted, var(--app-muted));
}

.sh-role-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.sh-role-chip {
  border: 1px solid var(--admin-border-strong, var(--app-border-strong));
  background: var(--admin-surface-subtle, var(--app-surface));
  color: var(--admin-text, var(--app-ink));
  border-radius: 999px;
  padding: 5px 11px;
  font-size: 12.5px;
  font-weight: 700;
  transition: background-color 0.14s ease, border-color 0.14s ease, color 0.14s ease;
}

.sh-role-chip:hover {
  background: var(--admin-surface-hover, var(--app-surface-hover));
}

.sh-role-chip.is-selected {
  background: var(--app-violet-bg);
  border-color: var(--app-violet-ink);
  color: var(--app-violet-ink);
}

.sh-schedule-details {
  border-top: 1px solid var(--admin-border, var(--app-border));
  padding-top: 10px;
}

.sh-schedule-details summary {
  cursor: pointer;
  font-weight: 700;
  font-size: 13px;
  color: var(--admin-text, var(--app-ink));
}

.sh-schedule-list {
  margin-top: 8px;
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.sh-schedule-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-size: 12.5px;
  padding: 5px 8px;
  border-radius: 7px;
  background: var(--admin-surface-subtle, var(--app-surface));
}

.sh-schedule-row.is-now {
  background: var(--app-amber-bg);
  color: var(--app-amber-ink);
  font-weight: 700;
}

.sh-schedule-range {
  font-weight: 800;
  color: var(--admin-text-muted, var(--app-muted));
  min-width: 60px;
  font-variant-numeric: tabular-nums;
}

.sh-schedule-row.is-now .sh-schedule-range {
  color: var(--app-amber-ink);
}

.sh-schedule-label {
  flex: 1;
}

/* Audit tab */
.sh-team-selector {
  display: flex;
  flex-direction: column;
  gap: 9px;
}

.sh-team-pills {
  display: flex;
  flex-wrap: wrap;
  gap: 7px;
}

.sh-team-pill {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 6px 11px;
  border-radius: 9px;
  border: 1.5px solid var(--admin-border, var(--app-border));
  background: var(--admin-surface-subtle, var(--app-surface));
  color: var(--admin-text, var(--app-ink));
  font-size: 13px;
  font-weight: 700;
}

.sh-team-pill.is-active {
  border-color: var(--app-accent);
  background: var(--app-accent-soft);
  color: var(--app-accent-deep);
}

.sh-team-dot {
  width: 10px;
  height: 10px;
  border-radius: 999px;
  display: inline-block;
  flex: none;
}

.sh-team-mini {
  font-size: 11.5px;
  color: var(--admin-text-muted, var(--app-muted));
  font-variant-numeric: tabular-nums;
}

.sh-add-team-inline {
  display: flex;
  gap: 7px;
  align-items: center;
  flex-wrap: wrap;
}

.sh-code-entry {
  background: var(--admin-surface-subtle, var(--app-surface));
  border: 1px solid var(--admin-border, var(--app-border));
  border-radius: 12px;
  padding: 13px 14px;
  display: flex;
  flex-direction: column;
  gap: 9px;
}

.sh-code-entry.disabled {
  opacity: 0.55;
}

.sh-code-label {
  font-size: 13px;
  color: var(--admin-text-muted, var(--app-muted));
  font-weight: 600;
}

.sh-code-label strong {
  color: var(--admin-text, var(--app-ink));
}

.sh-code-input-wrap {
  display: flex;
  gap: 10px;
  align-items: stretch;
  flex-wrap: wrap;
}

.sh-code-input {
  width: 148px;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 28px;
  font-weight: 800;
  letter-spacing: 0.2em;
  text-transform: uppercase;
  text-align: center;
  padding: 9px 12px;
  border-radius: 10px;
  border: 1.5px solid var(--app-accent-border);
  background: var(--admin-surface, var(--app-card));
  color: var(--admin-text, var(--app-ink));
}

.sh-code-input:focus {
  border-color: var(--app-accent);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--app-accent) 20%, transparent);
}

.sh-verdict {
  border-radius: 12px;
  padding: 12px 14px;
  border: 1.5px solid transparent;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.verdict-valid {
  background: var(--app-mint-bg);
  border-color: color-mix(in srgb, var(--app-mint-ink) 38%, transparent);
}

.verdict-distorted,
.verdict-duplicate,
.verdict-error {
  background: var(--app-rose-bg);
  border-color: color-mix(in srgb, var(--app-rose-ink) 38%, transparent);
}

.verdict-quote {
  background: var(--app-amber-bg);
  border-color: color-mix(in srgb, var(--app-amber-ink) 38%, transparent);
}

.sh-verdict-top {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.sh-verdict-code {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-weight: 800;
  font-size: 12px;
  padding: 2px 7px;
  border-radius: 6px;
  background: var(--admin-surface, var(--app-card));
  color: var(--admin-text, var(--app-ink));
}

.verdict-valid .sh-verdict-title { color: var(--app-mint-ink); }
.verdict-distorted .sh-verdict-title,
.verdict-duplicate .sh-verdict-title,
.verdict-error .sh-verdict-title { color: var(--app-rose-ink); }
.verdict-quote .sh-verdict-title { color: var(--app-amber-ink); }

.sh-verdict-ref {
  margin-left: auto;
  font-size: 12.5px;
  font-weight: 700;
  color: var(--admin-text-muted, var(--app-muted));
}

.sh-verdict-swap {
  font-size: 13px;
  font-weight: 700;
}

.swap-bad {
  color: var(--app-rose-ink);
  text-decoration: line-through;
  font-weight: 800;
}

.swap-good {
  color: var(--app-mint-ink);
  font-weight: 800;
}

.sh-verdict-text,
.sh-verdict-detail {
  margin: 0;
  font-size: 13px;
  line-height: 1.4;
  color: var(--admin-text, var(--app-ink));
}

.sh-section-head h3 {
  margin: 0 0 8px;
  font-size: 14px;
  font-weight: 800;
}

.sh-scans-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 6px;
  max-height: 360px;
  overflow-y: auto;
}

.sh-scan-row {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 8px 10px;
  border-radius: 9px;
  background: var(--admin-surface-subtle, var(--app-surface));
  border-left: 3.5px solid var(--admin-border-strong, var(--app-border-strong));
}

.sh-scan-row.cat-true { border-left-color: var(--app-mint-ink); }
.sh-scan-row.cat-distorted { border-left-color: var(--app-rose-ink); }
.sh-scan-row.cat-quote { border-left-color: var(--app-amber-ink); }

.sh-scan-code {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-weight: 800;
  font-size: 12.5px;
  min-width: 38px;
}

.sh-scan-badge {
  font-size: 11px;
  font-weight: 800;
  padding: 2px 7px;
  border-radius: 999px;
  white-space: nowrap;
  background: var(--admin-surface, var(--app-card));
}

.sh-scan-badge.cat-true { background: var(--app-mint-bg); color: var(--app-mint-ink); }
.sh-scan-badge.cat-distorted { background: var(--app-rose-bg); color: var(--app-rose-ink); }
.sh-scan-badge.cat-quote { background: var(--app-amber-bg); color: var(--app-amber-ink); }

.sh-scan-body {
  flex: 1;
  min-width: 0;
}

.sh-scan-ref {
  font-size: 13px;
}

.sh-scan-swap {
  margin-left: 5px;
  color: var(--app-rose-ink);
  font-weight: 700;
}

.sh-scan-text {
  font-size: 12px;
  color: var(--admin-text-muted, var(--app-muted));
  margin-top: 2px;
  line-height: 1.35;
}

/* Standings Table */
.sh-table-wrap {
  overflow-x: auto;
}

.sh-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 13px;
}

.sh-table th {
  font-size: 11px;
  font-weight: 800;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--admin-text-muted, var(--app-muted));
  padding: 6px 5px;
  border-bottom: 1px solid var(--admin-border, var(--app-border));
  text-align: left;
}

.sh-table td {
  padding: 8px 5px;
  border-bottom: 1px solid var(--admin-border, var(--app-border));
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}

.sh-table tbody tr {
  cursor: pointer;
  transition: background-color 0.12s ease;
}

.sh-table tbody tr:hover {
  background: var(--admin-surface-subtle, var(--app-surface));
}

.sh-table tbody tr.is-selected {
  background: var(--app-accent-soft);
}

.sh-rank-cell {
  color: var(--admin-text-dim, var(--app-dim));
  width: 24px;
}

.sh-team-cell {
  padding: 4px 5px;
}

.sh-team-row-btn {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  background: transparent;
  border: 0;
  padding: 4px 2px;
  color: inherit;
  font: inherit;
  font-weight: 700;
  text-align: left;
  cursor: pointer;
}

.sh-table .num {
  text-align: right;
}

.c-good { color: var(--app-mint-ink); }
.c-bad { color: var(--app-rose-ink); }
.c-warn { color: var(--app-amber-ink); }
.c-score {
  font-size: 15px;
  font-weight: 800;
  color: var(--admin-text, var(--app-ink));
}

/* Scoring Formula */
.sh-scoring-box {
  border-top: 1px solid var(--admin-border, var(--app-border));
  padding-top: 12px;
  display: flex;
  flex-direction: column;
  gap: 9px;
}

.sh-scoring-box h3 {
  margin: 0;
  font-size: 13.5px;
  font-weight: 800;
}

.sh-scoring-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 7px;
}

.sh-scoring-grid label {
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: 11.5px;
  font-weight: 700;
  color: var(--admin-text-muted, var(--app-muted));
}

.sh-checkbox {
  display: flex;
  align-items: center;
  gap: 7px;
  font-size: 12.5px;
  font-weight: 600;
  color: var(--admin-text-muted, var(--app-muted));
}

.sh-publish-actions {
  display: flex;
  flex-direction: column;
  gap: 7px;
}

/* Inputs & Buttons */
.sh-input {
  width: 100%;
  padding: 7px 10px;
  border-radius: 8px;
  border: 1px solid var(--admin-border-strong, var(--app-border-strong));
  background: var(--admin-surface-subtle, var(--app-surface));
  color: var(--admin-text, var(--app-ink));
  font-size: 13.5px;
}

.sh-input--sm {
  flex: 1 1 180px;
  max-width: 260px;
}

.sh-input--num {
  text-align: center;
  font-weight: 800;
  font-variant-numeric: tabular-nums;
}

.sh-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-height: 36px;
  padding: 7px 12px;
  border-radius: 8px;
  border: 1px solid var(--admin-border-strong, var(--app-border-strong));
  background: var(--admin-surface, var(--app-card));
  color: var(--admin-text, var(--app-ink));
  font-weight: 700;
  font-size: 13px;
  transition: background-color 0.14s ease, border-color 0.14s ease;
}

.sh-btn:hover:not(:disabled) {
  background: var(--admin-surface-hover, var(--app-surface-hover));
}

.sh-btn:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.sh-btn--primary {
  background: var(--app-accent-solid);
  border-color: var(--app-accent-solid);
  color: #ffffff;
  box-shadow: var(--app-shadow-btn);
}

.sh-team-mode-box {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 12px 14px;
  border-radius: 12px;
  border: 1px solid var(--admin-border-strong, var(--app-border-strong));
  background: var(--admin-surface-subtle, var(--app-surface));
}

.sh-team-mode-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
  font-size: 13.5px;
}

.sh-team-mode-controls {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.sh-scan-by {
  margin-left: 6px;
  font-size: 12px;
  font-weight: 600;
  color: var(--admin-text-muted, var(--app-muted));
}

.sh-btn--primary:hover:not(:disabled) {
  background: var(--app-accent-hover);
}

.sh-btn--amber {
  background: var(--app-amber-bg);
  border-color: color-mix(in srgb, var(--app-amber-ink) 35%, transparent);
  color: var(--app-amber-ink);
}

.sh-btn--danger {
  background: var(--app-rose-bg);
  border-color: color-mix(in srgb, var(--app-rose-ink) 32%, transparent);
  color: var(--app-rose-ink);
}

.sh-btn--lg {
  min-height: 44px;
  padding: 10px 18px;
  font-size: 14px;
}

.sh-btn--sm {
  min-height: 32px;
  padding: 5px 10px;
  font-size: 12px;
}

.sh-btn--xs {
  min-height: 26px;
  padding: 3px 8px;
  font-size: 11px;
}

.sh-btn--full {
  width: 100%;
}

.sh-icon-btn {
  background: transparent;
  border: none;
  color: var(--admin-text-dim, var(--app-dim));
  cursor: pointer;
  padding: 5px;
  border-radius: 6px;
}

.sh-icon-btn:hover {
  background: var(--app-rose-bg);
  color: var(--app-rose-ink);
}

.sh-empty {
  color: var(--admin-text-muted, var(--app-muted));
  font-size: 13px;
  padding: 8px 0;
}

@media (max-width: 768px), (pointer: coarse) {
  .sh-btn--sm,
  .sh-btn--xs,
  .sh-role-chip {
    min-height: 40px;
    padding-inline: 12px;
  }

  .sh-icon-btn {
    min-width: 40px;
    min-height: 40px;
    display: inline-grid;
    place-items: center;
  }
}
</style>
