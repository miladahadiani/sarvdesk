import { ElMessage } from 'element-plus'
import { getToken } from '@/utils/auth'
import { L } from '@/utils/i18n'

// Downloads a file that needs the signed-in person's token.
export const saveFile = async path => {
  const res = await fetch(import.meta.env.VITE_SERVER_API + path, { headers: { 'api-token': getToken() } }).catch(_ => null)
  const name = res?.headers.get('content-disposition')?.match(/filename="([^"]+)"/)?.[1]
  if (!res?.ok || !name) return ElMessage.error(L('The download did not work. Reload the page and try again.'))
  const url = URL.createObjectURL(await res.blob())
  Object.assign(document.createElement('a'), { href: url, download: name }).click()
  setTimeout(() => URL.revokeObjectURL(url), 60000)
}
