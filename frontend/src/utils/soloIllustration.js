/**
 * Maps a published solo game object to one of the illustration variants
 * rendered by SoloGameIllustration.vue.
 */
const TOPIC_PATTERNS = [
  {
    variant: 'geography',
    pattern: /geo|\bmap\b|\bmaps\b|capital|world|country|\bcity\b|cities|\bplace|географ|карт|столиц|стран|город|мест|hart|lume|oraș|țar/
  },
  {
    variant: 'history',
    pattern: /histor|ancient|\bking|era\b|\bera\b|chron|century|истор|древн|цар|эпох|век|istor|vechi|rege/
  },
  {
    variant: 'nature',
    pattern: /natur|animal|plant|creat|earth|star|space|science|природ|животн|растен|твор|звезд|космос|наук|natur|animal|creaț/
  },
  {
    variant: 'music',
    pattern: /music|song|psalm|hymn|melod|choir|музык|песн|псал|гимн|хор|muzic|cânt|psalm/
  },
  {
    variant: 'scripture',
    pattern: /bibl|gospel|parabl|verse|scriptur|apostl|prophet|библ|евангел|притч|писан|апостол|пророк|bibli|evanghel|pild|profet/
  }
]

const BUILTIN_VARIANTS = {
  'bible-books-order': 'bible-order',
  'bible-order': 'bible-order',
  'odd-one-out': 'odd-one-out',
  'true-name': 'true-name',
  'continue-verse': 'continue-verse',
  'scripture-slip': 'scripture-slip',
}

export function resolveSoloGameIllustration(game) {
  if (!game || typeof game !== 'object') return 'quiz'
  if (BUILTIN_VARIANTS[game.slug]) {
    return BUILTIN_VARIANTS[game.slug]
  }
  if (BUILTIN_VARIANTS[game.gameType]) {
    return BUILTIN_VARIANTS[game.gameType]
  }
  if (game.gameType === 'wrong_pictures') {
    return 'wrong-pictures'
  }

  const haystack = `${game.title || ''} ${game.description || ''} ${game.slug || ''}`.toLowerCase()
  for (const entry of TOPIC_PATTERNS) {
    if (entry.pattern.test(haystack)) {
      return entry.variant
    }
  }
  return 'quiz'
}
