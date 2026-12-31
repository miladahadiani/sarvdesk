// Search for the help page. It works in the panel's language and in English at the same time.
const SMALL = new Set(('how what why when where who which can could do does did is are was be i we you my our your me it its this that the s t don whats a an to of in on at for with and or if ' +
  'from by have has need want please about without via using use after before as so any all not no ' +
  'comment pourquoi quand quel quelle le la les l un une des du de d et ou je nous mon ma mes est sont que qui dans sur pour avec sans par ' +
  'چطور چگونه چرا چیست چه کی کجا را به از در و که با برای این ان یا می کنم کنیم کنید شود است هست باید من ما شما').split(' '))

// Accents, Arabic letter forms, half spaces and Persian digits do not matter.
export const plain = s => s.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase()
  .replace(/ي|ى/g, 'ی').replace(/ك/g, 'ک').replace(/ة/g, 'ه').replace(/[\u200c\u200d\u00ad]/g, '')
  .replace(/[۰-۹]/g, c => c.charCodeAt(0) - 0x6f0).replace(/[٠-٩]/g, c => c.charCodeAt(0) - 0x660).replace(/[’']/g, ' ')

const root = w => /^[a-z]{5,}$/.test(w) ? w.replace(/(ing|ed|es|s)$/, '') : w
export const searchWords = q => {
  const all = plain(q).split(/[^\p{L}\p{N}./]+/u).map(w => w.replace(/^[./]+|[./]+$/g, '')).filter(Boolean)
  const main = all.filter(w => !SMALL.has(w))
  return [...new Set((main.length ? main : all).map(root))]
}

// A word counts where it starts, so AD does not match read. Two letters have to be the whole word.
const has = (text, w) => {
  for (let i = text.indexOf(w); i >= 0; i = text.indexOf(w, i + 1)) {
    if (!/[\p{L}\p{N}]/u.test(text[i - 1] || ' ') && (w.length > 2 || !/[\p{L}\p{N}]/u.test(text[i + w.length] || ' '))) return true
  }
  return false
}

// What one block of a topic looks like as separate findings: [heading, text].
const pieces = b => b.p ? [['', b.p]]
  : b.steps ? b.steps.map((s, i) => ['', s, i + 1])
    : b.qa ? b.qa.map(([q, a]) => [q, a])
      : b.rows ? b.rows.map(r => [r[0], r.slice(1).join(' ')]) : b.code ? [['', '', 0, b.code]] : []

export const buildIndex = (topics, english) => topics.map((t, n) => {
  const other = english[n]
  return {
    id: t.id,
    title: t.title,
    head: plain(`${t.title} ${other.title} ${other.words || ''}`),
    pieces: t.body.flatMap((b, i) => pieces(b).map(([head, text, step, code], k) => {
      const [h2, x2] = pieces(other.body[i])[k]
      return { head, text, step, headText: plain(`${head} ${h2}`), all: plain(`${head} ${text} ${h2} ${x2} ${code || ''}`) }
    })),
  }
})

export const search = (index, q) => {
  const words = searchWords(q)
  if (!words.length) return []
  const run = needed => index.map(t => {
    const inTitle = words.filter(w => has(t.head, w)).length
    const found = t.pieces.map(p => {
      const hits = words.filter(w => has(p.all, w)).length
      const covered = words.filter(w => has(p.all, w) || has(t.head, w)).length
      return { ...p, hits, covered, score: hits * 2 + words.filter(w => has(p.headText, w)).length * 3 }
    }).filter(p => p.hits && p.covered >= needed && (p.head || p.text)).sort((a, b) => b.score - a.score)
    if (!found.length && inTitle < needed) return null
    return { id: t.id, title: t.title, found: found.slice(0, 4), score: inTitle * 6 + (inTitle >= needed ? 8 : 0) + (found[0]?.score || 0) }
  }).filter(Boolean).sort((a, b) => b.score - a.score)
  for (let needed = words.length; needed; needed--) {
    const res = run(needed)
    if (res.length) return res.slice(0, 12)
  }
  return []
}

// Splits a text so that the page can mark the words that were found.
export const marked = (text, words) => text.split(/(\s+)/).map(part => ({ part, hit: words.some(w => has(plain(part), w)) }))
