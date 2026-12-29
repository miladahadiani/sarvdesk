import { reactive } from 'vue'
import { ElNotification } from 'element-plus'
import { openMessages } from '@/api/server'

// How many customers wait for an answer, shared by the menu and the Messages page.
export const waiting = reactive({ open: 0, newest: null })

export const checkWaiting = async onOpen => {
  const d = (await openMessages().catch(_ => null))?.data
  if (!d) return
  if (waiting.newest !== null && d.newest > waiting.newest) {
    const note = ElNotification({
      title: 'A customer needs help',
      message: 'Open Messages to see the request.',
      type: 'info',
      duration: 0,
      customClass: 'clickable',
      onClick: () => { note.close(); onOpen() },
    })
  }
  Object.assign(waiting, { open: d.open, newest: Math.max(d.newest, waiting.newest || 0) })
  document.title = (d.open ? `(${d.open}) ` : '') + document.title.replace(/^\(\d+\) /, '')
}
