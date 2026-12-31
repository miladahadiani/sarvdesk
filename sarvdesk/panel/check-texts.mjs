// Finds texts that are missing in one of the panel's languages: node check-texts.mjs
import fs from 'node:fs'
import path from 'node:path'

const read = f => fs.readFileSync(f, 'utf8')
const json = f => JSON.parse(read(f))
const files = d => fs.readdirSync(d, { withFileTypes: true }).flatMap(e => e.isDirectory() ? files(path.join(d, e.name)) : /\.(vue|js)$/.test(e.name) ? [path.join(d, e.name)] : [])
const strings = s => [...s.matchAll(/'((?:[^'\\\n]|\\.)*)'/g)].map(m => m[1].replace(/\\(.)/g, '$1'))
const problems = []

const used = new Set()
for (const f of files('src')) {
  const s = read(f)
  // L('text'), L('text', values) and L(condition ? 'text' : 'text')
  for (const m of s.matchAll(/\bL\(((?:[^()'\[]|'(?:[^'\\\n]|\\.)*')*)/g)) strings(m[1]).forEach(t => used.add(t))
}
const { helpTopics, firewallRules } = await import(new URL('./src/views/help/content.js', import.meta.url))
const collect = (v, k) => typeof v === 'string' ? k !== 'id' && k !== 'code' && k !== 'words' && used.add(v) : Object.entries(v).forEach(([i, x]) => collect(x, i))
collect(helpTopics)
collect(firewallRules)

const marks = s => (s.match(/\{\w+\}/g) || []).sort().join()
const phrases = json('src/utils/i18n/phrases.json')
const plain = t => !/[a-z]{2}/i.test(t.replace(/TCP|UDP|\{\w+\}/g, ''))
for (const t of used) if (!phrases[t] && !plain(t)) problems.push(`no translation: ${t}`)
for (const [en, t] of Object.entries(phrases)) {
  if (t.length !== 2 || t.some(x => !x)) problems.push(`incomplete: ${en}`)
  else if (t.some(x => marks(x) !== marks(en))) problems.push(`different placeholders: ${en}`)
}

const en = json('src/utils/i18n/en.json')
for (const lang of ['fr', 'fa']) {
  const other = json(`src/utils/i18n/${lang}.json`)
  for (const k in en) {
    if (!other[k]?.One) problems.push(`${lang}: no ${k}`)
    else if (marks(other[k].One) !== marks(en[k].One) || !!en[k].Other !== !!other[k].Other) problems.push(`${lang}: ${k} differs`)
  }
  for (const k in other) if (!en[k]) problems.push(`${lang}: ${k} is not used`)
}
for (const f of files('src').filter(f => !/webclient|form\/upload|form\/address/.test(f))) {
  for (const m of read(f).matchAll(/\bT\('([^']+)'/g)) if (!en[m[1]]) problems.push(`${f}: T('${m[1]}') is unknown`)
}
console.log(problems.join('\n') || `Every text is there in all three languages (${used.size + Object.keys(en).length}).`)
process.exit(problems.length ? 1 : 0)
