import { afterEach, describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'

import i18n from '../src/i18n.js'
import { useSoloBibleGame } from '../src/composables/useSoloBibleGame.js'

const wrappers = []

afterEach(() => {
  while (wrappers.length) {
    wrappers.pop().unmount()
  }
})

describe('useSoloBibleGame', () => {
  it('quitToSetup clears stale session state so a discarded run cannot leak into the next one', async () => {
    let game
    const wrapper = mount({
      setup() {
        game = useSoloBibleGame('continue-verse')
        return () => null
      }
    }, { global: { plugins: [i18n] } })
    wrappers.push(wrapper)

    game.sessionId.value = 'stale-session'
    game.sessionToken.value = 'stale-token'
    game.sessionTranslation.value = 'KJV'
    game.sessionExpired.value = true
    game.submitError.value = 'expired'
    game.startError.value = 'start failed'
    game.claimError.value = 'claim failed'
    game.leaderboardResult.value = { rank: 3 }
    game.phase.value = 'finished'

    await game.quitToSetup({ force: true })

    expect(game.phase.value).toBe('setup')
    expect(game.sessionId.value).toBe('')
    expect(game.sessionToken.value).toBe('')
    expect(game.sessionTranslation.value).toBe('')
    expect(game.sessionExpired.value).toBe(false)
    expect(game.submitError.value).toBe('')
    expect(game.startError.value).toBe('')
    expect(game.claimError.value).toBe('')
    expect(game.leaderboardResult.value).toBeNull()
  })
})
