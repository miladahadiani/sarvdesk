import request from '@/utils/request'

const post = (url, data) => request({ url, method: 'post', data })

export const finishSignIn = data => post('/login/2fa', data)
export const status = () => request({ url: '/user/2fa' })
export const newRecoveryCodes = code => post('/user/2fa/recovery', { code })
export const resetMine = code => post('/user/2fa/reset', { code })
export const protectedUsers = () => request({ url: '/user/2fa/users' })
export const resetUser = (id, code) => post('/user/2fa/resetUser', { id, code })
