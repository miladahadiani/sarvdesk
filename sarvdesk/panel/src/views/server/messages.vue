<template>
  <div v-if="state" class="stack">
    <p class="lead">{{ L('Help requests from the Sarvdesk app, and messages from your download page. New ones appear here by themselves.') }}</p>
    <el-card v-if="!state.list.length"><p style="margin: 0">{{ L('There are no messages yet.') }}</p></el-card>
    <el-card v-for="m in state.list" :key="m.id" :class="{ done: m.done_at }">
      <h2 dir="auto">{{ m.name || L('No name given') }}</h2>
      <p>{{ L(m.device ? 'Help request, {0}, from {1}' : 'Message, {0}, from {1}', [day(m.at), m.ip]) }}</p>
      <p class="text" dir="auto">{{ m.message }}</p>
      <p>{{ L('Contact:') }} <bdi class="contact">{{ m.contact }}</bdi></p>
      <p v-if="m.device">{{ L('Sarvdesk ID:') }} <bdi class="contact">{{ m.device }}</bdi></p>
      <p v-if="m.taken_at && !m.done_at" class="taken">{{ L('{0} is helping since {1}', [m.taken_by, day(m.taken_at)]) }}</p>
      <p v-if="m.done_at">{{ L('Done by {0}, {1}', [m.done_by === 'the customer' ? L('the customer') : m.done_by, day(m.done_at)]) }}</p>
      <el-button v-if="m.device && !m.done_at" :type="m.taken_at ? '' : 'primary'" @click="take(m)">{{ L(m.taken_at ? 'Give it back' : 'I\'ll take it') }}</el-button>
      <el-button :type="m.done_at || m.device && !m.taken_at ? '' : 'primary'" @click="mark(m)">{{ L(m.done_at ? 'Open it again' : 'Mark as done') }}</el-button>
      <el-button v-if="m.device" @click="handleClipboard(m.device, $event)">{{ L('Copy the ID') }}</el-button>
      <el-button @click="handleClipboard(m.contact, $event)">{{ L('Copy the contact') }}</el-button>
      <el-button v-if="state.can_delete" @click="remove(m)">{{ L('Delete') }}</el-button>
    </el-card>
  </div>
</template>

<script setup>
  import { ref, watch } from 'vue'
  import { ElMessageBox } from 'element-plus'
  import { deleteMessage, markMessage, messages, takeMessage } from '@/api/server'
  import { handleClipboard } from '@/utils/clipboard'
  import { waiting } from '@/utils/waiting'
  import { L, showDate } from '@/utils/i18n'

  const state = ref(null)
  const load = async () => { state.value = (await messages().catch(_ => null))?.data }
  load()
  watch(() => [waiting.open, waiting.newest], load)

  const day = s => showDate(s, true)
  const mark = async m => { if (await markMessage(m.id, !m.done_at).catch(_ => null)) load() }
  const take = async m => {
    await takeMessage(m.id, !m.taken_at).catch(_ => null)
    load()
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
.contact { color: var(--ink); overflow-wrap: anywhere; }
.el-card p.taken { color: var(--action); font-weight: 550; }
.el-button { margin: 0 10px 8px 0; }
.done { opacity: .7; }
</style>
