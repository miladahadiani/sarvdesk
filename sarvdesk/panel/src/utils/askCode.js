import { ElMessageBox } from 'element-plus'
import { T } from '@/utils/i18n'

// Asks for the signed-in person's own code before a sensitive change.
export const askCode = (title, note) => ElMessageBox.prompt(note, title, {
  confirmButtonText: T('Continue'),
  cancelButtonText: T('Cancel'),
  inputPlaceholder: T('CodeOrRecovery'),
  inputValidator: v => /^\d{6}$/.test((v || '').trim()) || (v || '').replace(/[-\s]/g, '').length === 16 || T('CodeOrRecovery'),
}).then(r => r.value.trim()).catch(_ => null)
