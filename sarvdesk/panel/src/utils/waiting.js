import { reactive } from 'vue'
import { ElNotification } from 'element-plus'
import { openMessages, recentAlerts } from '@/api/server'
import { L, P } from '@/utils/i18n'

const SEEN = 'alert_seen'
const POPUPS = 3

// What waits for a person, shared by the menu, the bell and the Messages page.
export const waiting = reactive({ open: 0, newest: null, answer: null, alert: null, alerts: [], unread: [] })

const seen = () => Number(localStorage.getItem(SEEN)) || 0
const count = () => { waiting.unread = waiting.alerts.filter(a => a.id > seen()) }

export const markAlertsSeen = () => {
  localStorage.setItem(SEEN, waiting.alert || 0)
  count()
}

export const readAlert = id => { waiting.unread = waiting.unread.filter(a => a.id !== id) }

// Each one needs a moment to get its height, or the next would cover it.
const popup = async (type, title, message, onClick) => {
  const note = ElNotification({
    title,
    message,
    type,
    // Mirrored to the other side for Persian, where the bell is too.
    position: 'top-right',
    offset: 72,
    duration: 0,
    customClass: 'clickable',
    onClick: () => { note.close(); onClick() },
  })
  await new Promise(done => setTimeout(done, 120))
}

export const checkWaiting = async (openInbox, openAlerts) => {
  const d = (await openMessages().catch(_ => null))?.data
  if (!d) return
  if (waiting.newest !== null && d.newest > waiting.newest) {
    await popup('info', L('A customer needs help'), L('Open Messages to see the request.'), openInbox)
  }
  if (waiting.answer !== null && d.answer > waiting.answer) {
    await popup('info', L('A customer answered'), L('Open Messages to see the ticket.'), openInbox)
  }
  if (d.alert && d.alert !== waiting.alert) {
    const known = waiting.alert
    waiting.alerts = (await recentAlerts().catch(_ => null))?.data || []
    waiting.alert = d.alert
    count()
    if (known !== null) {
      for (const a of waiting.alerts.filter(a => a.id > known).slice(0, POPUPS).reverse()) {
        await popup('warning', P(a.subject), P(a.text), openAlerts)
      }
    }
  }
  waiting.alert ??= 0
  Object.assign(waiting, { open: d.open, newest: Math.max(d.newest, waiting.newest || 0), answer: Math.max(d.answer || 0, waiting.answer || 0) })
  const waits = d.open + waiting.unread.length
  document.title = (waits ? `(${waits}) ` : '') + document.title.replace(/^\(\d+\) /, '')
}
