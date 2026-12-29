import request from '@/utils/request'

const post = (url, data, more) => request({ url, method: 'post', data, ...more })

export const systemState = () => request({ url: '/system' })

export const ubuntuUpdates = () => request({ url: '/system/updates' })
export const askUbuntu = data => post('/system/updates', data)

export const alerts = () => request({ url: '/alert' })
export const recentAlerts = all => request({ url: '/alert/recent', params: all ? { all: 1 } : {} })
export const saveAlerts = data => post('/alert', data)
export const testAlerts = data => post('/alert/test', data)

export const backups = () => request({ url: '/backup' })
export const saveBackups = data => post('/backup', data)
export const newBackupKey = code => post('/backup/key', { code })
// Emailing a large file can take minutes.
export const runBackup = email => post('/backup/run', { email }, { timeout: 330000 })
export const uploadBackup = (file, key) => {
  const form = new FormData()
  form.append('key', key)
  form.append('file', file)
  return post('/backup/upload', form, { timeout: 600000 })
}

export const apps = () => request({ url: '/apps' })
export const removeApp = edition => post('/apps/delete', { edition })
export const uploadApp = (data, onUploadProgress) => {
  const form = new FormData()
  for (const k of ['code', 'edition', 'version', 'file']) form.append(k, data[k])
  return post('/apps', form, { timeout: 1800000, onUploadProgress })
}

export const messages = () => request({ url: '/messages' })
export const openMessages = () => request({ url: '/messages/open' })
export const markMessage = (id, done) => post('/messages/done', { id, done })
export const takeMessage = (id, take) => post('/messages/take', { id, take })
export const answerMessage = (id, text) => post('/messages/reply', { id, text })
export const deleteMessage = id => post('/messages/delete', { id })
