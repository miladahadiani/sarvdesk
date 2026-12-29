<template>
  <div class="form-card">
    <el-form ref="root" label-width="120px" :model="form" :rules="rules">
      <el-form-item :label="T('Username')" prop="username">
        <el-input v-model="form.username"></el-input>
      </el-form-item>
      <el-form-item :label="T('Email')" prop="email">
        <el-input v-model="form.email"></el-input>
      </el-form-item>
      <el-form-item :label="T('Nickname')" prop="nickname">
        <el-input v-model="form.nickname"></el-input>
      </el-form-item>
      <el-form-item :label="T('Group')" prop="group_id">
        <el-select v-model="form.group_id">
          <el-option
              v-for="item in groupsList"
              :key="item.id"
              :label="item.name"
              :value="item.id"
          ></el-option>
        </el-select>
      </el-form-item>
      <el-form-item :label="T('IsAdmin')" prop="is_admin">
        <el-switch v-model="form.is_admin"
                   :active-value="true"
                   :inactive-value="false"
        ></el-switch>
      </el-form-item>
      <el-form-item v-if="!form.is_admin" :label="L('Can connect to')">
        <el-radio-group v-model="form.limited">
          <el-radio :value="false">{{ L('All computers, new ones too') }}</el-radio>
          <el-radio :value="true">{{ L('Only these groups') }}</el-radio>
        </el-radio-group>
        <template v-if="form.limited">
          <el-select v-model="form.access_groups" multiple :placeholder="L('Choose computer groups')" :aria-label="L('Choose computer groups')">
            <el-option :value="0" :label="L('No group assigned')"/>
            <el-option v-for="g in deviceGroups" :key="g.id" :label="g.name" :value="g.id"/>
          </el-select>
          <p class="hint">{{ L('New computers have no group assigned, so choose that too if this technician helps new customers. The server checks this before every session.') }}</p>
        </template>
      </el-form-item>
      <el-form-item :label="T('Status')" prop="status">
        <el-switch v-model="form.status"
                   :active-value="ENABLE_STATUS"
                   :inactive-value="DISABLE_STATUS"
        ></el-switch>
      </el-form-item>
      <el-form-item :label="T('Remark')" prop="remark">
          <el-input v-model="form.remark"></el-input>
      </el-form-item>
      <el-form-item>
        <el-button @click="cancel">{{ T('Cancel') }}</el-button>
        <el-button @click="submit" type="primary">{{ T('Submit') }}</el-button>
      </el-form-item>
    </el-form>
  </div>
</template>

<script setup>
  import { useRoute } from 'vue-router'
  import { useGetDetail, useSubmit } from '@/views/user/composables/edit'
  import { ENABLE_STATUS, DISABLE_STATUS } from '@/utils/common_options'
  import { L, T } from '@/utils/i18n'

  const route = useRoute()
  const { form, item, getDetail, groupsList, deviceGroups } = useGetDetail(route.params.id)

  const { root, rules, validate, submit, cancel } = useSubmit(form, route.params.id)

</script>

<style lang="scss" scoped>
.hint { margin: 6px 0 0; color: var(--ink-2); line-height: 1.5; }
.el-form-item :deep(.el-select) { width: 100%; }
</style>
