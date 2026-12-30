import en from '@/utils/i18n/en.json'
import fr from '@/utils/i18n/fr.json'
import fa from '@/utils/i18n/fa.json'
import phrases from '@/utils/i18n/phrases.json'
import { useAppStore } from '@/store/app'

const trans = { en, fr, fa }
export const lang = () => useAppStore().setting.lang

// Short texts with a name, such as T('Save').
export function T (key, params, num = 0) {
  const tran = trans[lang()]?.[key] || en[key]
  if (!tran) {
    return key
  }
  const msg = num > 1 ? (tran.Other ? tran.Other : tran.One) : tran.One
  return msg.replace(/{(\w+)}/g, (match, key) => params?.[key] ?? match)
}

const column = { fr: 0, fa: 1 }
const translated = text => phrases[text]?.[column[lang()]] || text
const fill = (text, values) => text.replace(/{(\d)}/g, (match, n) => values[n] ?? match)

// Whole sentences, written in English where they are used: L('Test sent to {0}', [address]).
export const L = (text, values = []) => fill(translated(text), values)

const patterns = Object.keys(phrases).filter(k => k.includes('{0}')).sort((a, b) => b.length - a.length)
  .map(k => [k, new RegExp('^' + k.replace(/[.*+?^$()|[\]\\]/g, '\\$&').replace(/{\d}/g, '(.+?)') + '$', 's')])

// Messages from the server arrive in English and are translated here.
export const P = message => {
  const text = (message || '').replace(/\s+/g, ' ').trim()
  if (lang() === 'en' || !text) return message
  if (phrases[text]) return translated(text)
  for (const [k, pattern] of patterns) {
    const found = text.match(pattern)
    if (found) return fill(translated(k), found.slice(1).map(P))
  }
  return message
}

// Western digits and the same calendar as the tables, in every language.
const dates = { en: 'en-CA', fr: 'fr-CA', fa: 'fa-IR-u-ca-gregory-nu-latn' }
export const showDate = (seconds, withTime) =>
  new Date(seconds * 1000).toLocaleString(dates[lang()], { dateStyle: 'medium', ...(withTime ? { timeStyle: 'short' } : {}) })
