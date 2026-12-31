<template>
  <div v-if="state" class="stack">
    <p class="lead">{{ L(state.can_delete ? 'Help requests from the Sarvdesk app, and messages from your download page. New ones appear here by themselves.' : 'Help requests from the computers you may open. New ones appear here by themselves.') }}</p>
    <el-card v-if="!state.list.length"><p style="margin: 0">{{ L('There are no messages yet.') }}</p></el-card>
    <el-card v-for="m in state.list" :key="m.id" :class="{ done: m.done_at }">
      <h2><bdi>{{ m.name || L('No name given') }}</bdi> <bdi class="number">#{{ m.number }}</bdi> <el-tag v-if="waits(m)" type="warning" size="small">{{ L('The customer waits for an answer') }}</el-tag></h2>
      <p>{{ L(m.device ? 'Help request, {0}, from {1}' : 'Message, {0}, from {1}', [day(m.at), m.ip]) }}</p>
      <p class="text" dir="auto">{{ m.message }}</p>
      <ul v-if="m.replies.length" class="talk" :aria-label="L('Conversation')">
        <li v-for="r in m.replies" :key="r.id" :class="{ ours: r.by }">
          <span class="who"><bdi>{{ r.by || L('The customer') }}</bdi> · <bdi>{{ day(r.at) }}</bdi></span>
          <span class="text" dir="auto">{{ r.text }}</span>
        </li>
      </ul>
      <form v-if="m.device" class="answer" @submit.prevent="answer(m)">
        <el-input v-model="drafts[m.id]" type="textarea" :autosize="{ minRows: 1, maxRows: 8 }" maxlength="2000" :dir="drafts[m.id] ? 'auto' : null" :placeholder="L('Write an answer. The customer sees it in the app.')" :aria-label="L('Answer')"/>
        <el-button native-type="submit" :type="drafts[m.id]?.trim() ? 'primary' : ''" :disabled="!drafts[m.id]?.trim() || sending === m.id">{{ L('Send') }}</el-button>
      </form>
      <p>{{ L('Contact:') }} <bdi class="contact">{{ m.contact }}</bdi> <el-button text circle size="small" class="copy" :title="L('Copy the contact')" :aria-label="L('Copy the contact')" @click="handleClipboard(m.contact, $event)"><el-icon><CopyDocument/></el-icon></el-button></p>
      <p v-if="m.device">{{ L('Sarvdesk ID:') }} <bdi class="contact">{{ m.device }}</bdi></p>
      <p v-if="m.password">{{ L('One-time password:') }} <bdi class="contact secret" dir="ltr">{{ m.password }}</bdi> <el-button text circle size="small" class="copy" :title="L('Copy the password')" :aria-label="L('Copy the password')" @click="handleClipboard(m.password, $event)"><el-icon><CopyDocument/></el-icon></el-button></p>
      <p v-else-if="m.device && !m.done_at">{{ L('No password: the app is closed now, or it is Sarvdesk Unattended or an older version.') }}</p>
      <p v-if="m.taken_at && !m.done_at" class="taken">{{ L('{0} is helping since {1}', [m.taken_by, day(m.taken_at)]) }}</p>
      <p v-if="m.done_at">{{ L('Done by {0}, {1}', [m.done_by === 'the customer' ? L('the customer') : m.done_by, day(m.done_at)]) }}</p>
      <el-button v-if="m.device && !m.done_at" :type="m.taken_at ? '' : 'primary'" @click="take(m)">{{ L(m.taken_at ? 'Give it back' : 'I\'ll take it') }}</el-button>
      <el-button :type="m.done_at || m.device && !m.taken_at ? '' : 'primary'" @click="mark(m)">{{ L(m.done_at ? 'Open it again' : 'Mark as done') }}</el-button>
      <el-button v-if="m.device" @click="handleClipboard(m.device, $event)">{{ L('Copy the ID') }}</el-button>
      <el-button @click="toBook(m)">{{ L('Add to address book') }}</el-button>
      <el-button v-if="state.can_delete" @click="remove(m)">{{ L('Delete') }}</el-button>
    </el-card>
    <el-dialog v-model="bookOpen" width="min(480px, 92vw)" :title="L('Add to address book')">
      <el-form label-position="top" @submit.prevent="saveBook">
        <el-form-item :label="L('Sarvdesk ID of the customer\'s computer')">
          <el-autocomplete v-model="entry.computer" :fetch-suggestions="find" :trigger-on-focus="!entry.computer" clearable style="width: 100%" :placeholder="L('Type an ID or a computer name')">
            <template #default="{ item }"><bdi>{{ item.value }}</bdi> <small>{{ item.hostname }}</small></template>
          </el-autocomplete>
        </el-form-item>
        <p v-if="entry.web" class="hint">{{ L('This message came from the web page, so it has no ID. Ask the customer to open Sarvdesk and read it to you.') }}</p>
        <el-form-item :label="L('Address book')">
          <el-select v-model="entry.book">
            <el-option :value="0" :label="L('My address book')"/>
            <el-option v-for="b in books" :key="b.id" :value="b.id" :label="`${b.name} (${b.owner})`"/>
          </el-select>
        </el-form-item>
        <el-form-item :label="L('Name')"><el-input v-model="entry.name" maxlength="100"/></el-form-item>
        <el-form-item :label="L('Contact and note')"><el-input v-model="entry.note" type="textarea" autosize maxlength="300"/></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="bookOpen = false">{{ L('Cancel') }}</el-button>
        <el-button type="primary" :disabled="!entry.computer?.trim()" @click="saveBook">{{ L('Save') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
  import { onBeforeUnmount, reactive, ref, watch } from 'vue'
  import { ElMessage, ElMessageBox } from 'element-plus'
  import { CopyDocument } from '@element-plus/icons-vue'
  import { answerMessage, contactToBook, deleteMessage, markMessage, messageBooks, messages, takeMessage } from '@/api/server'
  import { list as peers } from '@/api/peer'
  import { handleClipboard } from '@/utils/clipboard'
  import { waiting } from '@/utils/waiting'
  import { L, showDate } from '@/utils/i18n'

  const state = ref(null)
  const drafts = ref({})
  const sending = ref(0)
  const load = async () => { state.value = (await messages().catch(_ => null))?.data || state.value }
  load()
  watch(() => [waiting.open, waiting.newest, waiting.answer], load)

  // The one-time password changes, and goes away when the customer closes the app.
  const timer = setInterval(() => { if (!document.hidden && state.value?.list.some(m => m.device && !m.done_at)) load() }, 10000)
  onBeforeUnmount(() => clearInterval(timer))

  const day = s => showDate(s, true)
  const waits = m => !m.done_at && m.replies.length && !m.replies.at(-1).by
  const answer = async m => {
    if (!drafts.value[m.id]?.trim() || sending.value) return
    sending.value = m.id
    if (await answerMessage(m.id, drafts.value[m.id]).catch(_ => null)) {
      drafts.value[m.id] = ''
      await load()
    }
    sending.value = 0
  }
  const mark = async m => { if (await markMessage(m.id, !m.done_at).catch(_ => null)) load() }
  const take = async m => {
    await takeMessage(m.id, !m.taken_at).catch(_ => null)
    load()
  }
  const bookOpen = ref(false)
  const books = ref([])
  const entry = reactive({ computer: '', book: 0, name: '', note: '', web: false })
  const toBook = async m => {
    Object.assign(entry, { computer: m.device, book: 0, name: m.name, note: m.contact, web: !m.device })
    bookOpen.value = true
    books.value = (await messageBooks().catch(_ => null))?.data || []
  }
  // Only admins can see every computer. Others type the ID.
  const find = async (text, show) => {
    if (!state.value.can_delete) return show([])
    const ask = q => peers({ page: 1, page_size: 10, ...q }).then(r => r.data.list, _ => [])
    const found = text ? (await Promise.all([ask({ id: text }), ask({ hostname: text })])).flat() : await ask({})
    show([...new Map(found.map(p => [p.id, { value: p.id, hostname: p.hostname }])).values()])
  }
  const saveBook = async () => {
    const { computer, book, name, note } = entry
    if (!computer?.trim() || !await contactToBook({ computer: computer.replace(/\s/g, ''), book, name, note }).catch(_ => null)) return
    ElMessage.success(L('Saved in the address book.'))
    bookOpen.value = false
  }
  const remove = async m => {
    const yes = await ElMessageBox.confirm(L('It cannot be brought back.'), L('Delete this message?'), { confirmButtonText: L('Delete'), cancelButtonText: L('Cancel') }).catch(_ => null)
    if (yes && await deleteMessage(m.id).catch(_ => null)) load()
  }
</script>

<style scoped lang="scss" src="./page.scss"></style>
<style scoped lang="scss">
.el-card p { margin-bottom: 12px; }
.el-card p.text { max-width: none; color: var(--ink); white-space: pre-wrap; overflow-wrap: anywhere; }
.copy { margin: 0 !important; vertical-align: middle; }
.hint { margin: -8px 0 16px; color: var(--ink-2); line-height: 1.5; }
.contact { color: var(--ink); overflow-wrap: anywhere; }
.secret { font-family: ui-monospace, Consolas, monospace; font-size: 1.1em; letter-spacing: .06em; }
.el-card p.taken { color: var(--action); font-weight: 550; }
.el-button { margin: 0 10px 8px 0; }
.done { opacity: .7; }
.done:focus-within { opacity: 1; }
.number { color: var(--ink-2); font-weight: 500; font-variant-numeric: tabular-nums; }
.talk { display: grid; gap: 8px; margin: 0 0 14px; padding: 0; list-style: none; }
.talk li { display: grid; gap: 2px; max-width: min(85%, 60ch); padding: 9px 14px; border-radius: 14px; background: var(--page); justify-self: start; }
.talk li.ours { background: var(--action-soft); justify-self: end; }
.talk .who { color: var(--ink-2); font-size: 12px; }
.talk .text { color: var(--ink); line-height: 1.55; white-space: pre-wrap; overflow-wrap: anywhere; }
.answer { display: flex; align-items: flex-end; gap: 10px; margin-bottom: 14px; }
.answer .el-button { margin: 0; }
</style>
