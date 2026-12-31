import { L } from '@/utils/i18n'
import { useAppStore } from '@/store/app'

export const persian = () => useAppStore().setting.lang === 'fa'
export const KINDS = { 0: L('Remote control'), 1: L('File transfer'), 2: L('Tunnel'), 3: L('Camera'), 4: L('Terminal') }

const day = (d = new Date(), add = 0) => new Date(d.getFullYear(), d.getMonth(), d.getDate() + add)
const month = add => new Date(new Date().getFullYear(), new Date().getMonth() + add, 1)
const solarDay = d => +new Intl.DateTimeFormat('en-u-ca-persian-nu-latn', { day: 'numeric' }).format(d)
const solarStart = d => day(d, 1 - solarDay(d))
export const solar = seconds => new Intl.DateTimeFormat('fa-IR-u-ca-persian-nu-latn', { year: 'numeric', month: '2-digit', day: '2-digit' }).format(new Date(seconds * 1000))

// Each period is [name, first day, last day].
export const periods = () => {
  const list = [
    ['today', L('Today'), day(), day()],
    ['week', L('Last 7 days'), day(undefined, -6), day()],
    ['days', L('Last 30 days'), day(undefined, -29), day()],
    ['month', L('This month'), month(0), day()],
    ['before', L('Last month'), month(-1), day(month(0), -1)],
    ['year', L('This year'), new Date(new Date().getFullYear(), 0, 1), day()],
  ]
  if (persian()) {
    const start = solarStart(day())
    list.splice(3, 0, ['solar', L('This month (solar)'), start, day()], ['solarBefore', L('Last month (solar)'), solarStart(day(start, -1)), day(start, -1)])
  }
  return list
}
export const bounds = ([from, to]) => [Math.floor(day(from) / 1000), Math.floor(day(to, 1) / 1000)]

export const hours = seconds => {
  if (!seconds) return '-'
  const m = Math.max(1, Math.round(seconds / 60))
  return m < 60 ? L('{0} min', [m]) : L('{0} h {1} min', [Math.floor(m / 60), m % 60])
}

// Counts the supports for each customer group, computer or technician, the most first.
export const rank = (list, by) => {
  const key = { group: s => s.group_id, computer: s => s.computer, user: s => s.user }[by]
  const name = { group: s => s.group || L('No group assigned'), computer: s => s.name || s.computer, user: s => s.user }[by]
  const rows = new Map()
  for (const s of list) {
    const k = key(s)
    if (!rows.has(k)) rows.set(k, { key: k, name: name(s), count: 0, seconds: 0, last: 0, computers: new Set(), users: new Set() })
    const r = rows.get(k)
    r.count++
    r.seconds += s.seconds
    r.last = Math.max(r.last, s.at)
    r.computers.add(s.computer)
    r.users.add(s.user)
  }
  return [...rows.values()].sort((a, b) => b.count - a.count || b.seconds - a.seconds)
}
export const about = s => s.note || (s.ticket ? L('Ticket #{0}: {1}', [s.ticket, s.asked]) : '')

// Excel has no time zones, so the clock time of this browser is written as it is.
const clock = seconds => new Date(seconds * 1000 - new Date(seconds * 1000).getTimezoneOffset() * 60000)

export const toExcel = async (list, [from, to]) => {
  const { default: write } = await import('write-excel-file/universal-single-thread')
  const fa = persian()
  const head = names => names.map(value => ({ value, fontWeight: 'bold', backgroundColor: '#e0f0ea' }))
  const text = value => ({ value: String(value || ''), type: String, wrap: true, alignVertical: 'top' })
  const number = value => ({ value, type: Number, alignVertical: 'top' })
  const date = (value, format) => ({ value: clock(value), type: Date, format, alignVertical: 'top' })
  const summary = by => rank(list, by).map(r => [text(r.name), number(r.count), number(Math.round(r.seconds / 60)), number(r.computers.size), number(r.users.size), date(r.last, 'yyyy-mm-dd'), ...(fa ? [text(solar(r.last))] : [])])
  const heads = first => head([first, L('Supports'), L('Minutes'), L('Computers'), L('Technicians'), L('Last support'), ...(fa ? [L('Solar date')] : [])])
  const sheet = (name, data, widths) => ({ sheet: name, data, columns: widths.map(width => ({ width })), stickyRowsCount: 1, rightToLeft: fa })
  const wide = [34, 12, 12, 12, 14, 14, 14]
  const file = write([
    sheet(L('Customer groups'), [heads(L('Customer group')), ...summary('group')], wide),
    sheet(L('Computers'), [heads(L('Computer')), ...summary('computer')], wide),
    sheet(L('Technicians'), [heads(L('Technician')), ...summary('user')], wide),
    sheet(L('Supports'), [
      head([L('Start'), ...(fa ? [L('Solar date')] : []), L('Customer group'), L('Computer'), L('Sarvdesk ID'), L('Technician'), L('Minutes'), L('Type'), L('What it was about')]),
      ...list.map(s => [date(s.at, 'yyyy-mm-dd hh:mm'), ...(fa ? [text(solar(s.at))] : []), text(s.group || L('No group assigned')), text(s.name), text(s.computer), text(s.user),
        s.ended ? number(Math.round(s.seconds / 60)) : text(''), text(s.kinds.map(k => KINDS[k]).join(', ')), text(about(s))]),
    ], [18, ...(fa ? [13] : []), 24, 24, 14, 18, 10, 20, 60]),
  ])
  const url = URL.createObjectURL(await file.toBlob())
  const iso = d => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, 0)}-${String(d.getDate()).padStart(2, 0)}`
  Object.assign(document.createElement('a'), { href: url, download: `Sarvdesk-report-${iso(from)}-${iso(to)}.xlsx` }).click()
  setTimeout(() => URL.revokeObjectURL(url), 60000)
}
