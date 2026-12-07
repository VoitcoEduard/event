// Builtin solo games are seeded with English titles in the backend DB.
// These locale keys hold the translated names, keyed by game slug.
const BUILTIN_SOLO_GAME_KEYS = {
  'bible-books-order': { titleKey: 'solo.bible_order.title', descKey: 'solo.bible_order.short_desc' },
  'odd-one-out': { titleKey: 'solo.odd_one_out.title', descKey: 'solo.odd_one_out.short_desc' },
  'true-name': { titleKey: 'solo.true_name.title', descKey: 'solo.true_name.short_desc' },
  'continue-verse': { titleKey: 'solo.continue_verse.title', descKey: 'solo.continue_verse.short_desc' },
  'scripture-slip': { titleKey: 'solo.scripture_slip.title', descKey: 'solo.scripture_slip.short_desc' }
}

// Resolves the display title/description for a solo game, translating builtin games.
// Custom (user-created) games fall back to their stored DB values.
export function soloGameDisplay(game, t) {
  if (!game) return { title: '', description: '' }
  const keys = BUILTIN_SOLO_GAME_KEYS[game.slug]
  if (!keys) return { title: game.title, description: game.description }
  return { title: t(keys.titleKey), description: t(keys.descKey) }
}

export function soloGameTitle(game, t) {
  return soloGameDisplay(game, t).title
}
