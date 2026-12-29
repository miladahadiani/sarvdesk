<template>
  <div>
    <el-card class="list-query" shadow="hover">
      <el-form inline label-width="80px">
        <el-form-item :label="T('Username')">
          <el-input v-model="listQuery.username"></el-input>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handlerQuery">{{ T('Filter') }}</el-button>
          <el-button @click="toAdd">{{ T('Add') }}</el-button>
          <el-button type="success" @click="toExport">{{ T('Export') }}</el-button>
        </el-form-item>
      </el-form>
    </el-card>
    <el-card class="list-body" shadow="hover">
      <el-table :data="listRes.list" v-loading="listRes.loading" border>
        <el-table-column prop="id" :label="L('ID')" align="center"></el-table-column>
        <el-table-column prop="username" :label="T('Username')" align="center" min-width="130"/>
        <el-table-column prop="email" :label="T('Email')" align="center" min-width="170"/>
        <el-table-column prop="nickname" :label="T('Nickname')" align="center" min-width="120"/>
        <el-table-column :label="T('Group')" align="center" min-width="110">
          <template #default="{row}">
            <span v-if="row.group_id"> <el-tag>{{ listRes.groups?.find(g => g.id === row.group_id)?.name }} </el-tag> </span>
            <span v-else> - </span>
          </template>
        </el-table-column>
        <el-table-column :label="L('Can connect to')" align="center" min-width="150">
          <template #default="{row}">
            <span v-if="row.is_admin || !row.limited">{{ L('All computers, new ones too') }}</span>
            <template v-else>
              <el-tag v-for="g in row.access_groups || []" :key="g" style="margin: 2px">{{ g ? deviceGroups.find(d => d.id === g)?.name : L('No group assigned') }}</el-tag>
              <span v-if="!row.access_groups?.length">{{ L('No computers yet') }}</span>
            </template>
          </template>
        </el-table-column>
        <el-table-column :label="T('Status')" align="center">
          <template #default="{row}">
            <el-switch v-model="row.status"
                       :active-value="ENABLE_STATUS"
                       :inactive-value="DISABLE_STATUS"
                       @change="changeStatus(row)"
            ></el-switch>
          </template>
        </el-table-column>
        <el-table-column prop="remark" :label="T('Remark')" align="center"/>
        <el-table-column prop="created_at" :label="T('CreatedAt')" align="center" min-width="190"/>
        <el-table-column prop="updated_at" :label="T('UpdatedAt')" align="center" min-width="190"/>
        <el-table-column :label="T('Actions')" align="center" width="650" fixed="right">
          <template #default="{row}">
            <el-button @click="toTag(row)">{{ T('UserTags') }}</el-button>
            <el-button @click="toAddressBook(row)">{{ T('UserAddressBook') }}</el-button>
            <el-button @click="toEdit(row)">{{ T('Edit') }}</el-button>
            <el-button type="warning" @click="changePass(row)">{{ T('ResetPassword') }}</el-button>
            <el-button v-if="secured.includes(row.id)" @click="reset2fa(row)">{{ T('ResetTwoFactor') }}</el-button>
            <el-button type="danger" @click="remove(row)">{{ T('Delete') }}</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
    <el-card class="list-page" shadow="hover">
      <el-pagination background
                     layout="prev, pager, next, sizes, jumper"
                     :page-sizes="[10,20,50,100]"
                     v-model:page-size="listQuery.page_size"
                     v-model:current-page="listQuery.page"
                     :total="listRes.total">
      </el-pagination>
    </el-card>
  </div>
</template>

<script setup>
  import { protectedUsers, resetUser } from '@/api/two_factor'
  import { askCode } from '@/utils/askCode'

  import { useRepositories, useDel, useToEditOrAdd, useChangePwd } from '@/views/user/composables'
  import { L, T } from '@/utils/i18n'
  import { DISABLE_STATUS, ENABLE_STATUS } from '@/utils/common_options'
  import { update } from '@/api/user'
  import { list as computerGroups } from '@/api/device_group'
  import { ElMessageBox, ElMessage } from 'element-plus'
  import { onMounted, ref, watch } from 'vue'
  //列表
  const {
    listRes,
    listQuery,
    handlerQuery,
    getList,
    getGroups,
    toExport,
  } = useRepositories()

  onMounted(getGroups)

  onMounted(getList)

  watch(() => listQuery.page, getList)
  watch(() => listQuery.page_size, handlerQuery)

  const { toEdit, toAdd, toAddressBook, toTag } = useToEditOrAdd()

  const { changePass } = useChangePwd()

  //删除
  const { del } = useDel()
  const remove = async (row) => {
    const res = await del(row.id)
    if (res) {
      getList(listQuery)
    }
  }

  const changeStatus = async (row) => {
    /*const confirm = await ElMessageBox.confirm(T('Confirm?', { param: T('Update') }), {
      confirmButtonText: T('Confirm'),
      cancelButtonText: T('Cancel'),
    }).catch(_ => false)
    if (!confirm) {
      return false
    }*/
    const res = await update(row).catch(_ => false)
    if (res) {
      ElMessage.success(T('OperationSuccess'))
      getList(listQuery)
    }
  }


  const secured = ref([])
  const loadSecured = async () => { secured.value = (await protectedUsers().catch(_ => null))?.data || [] }
  loadSecured()
  const reset2fa = async (row) => {
    const code = await askCode(T('ResetTwoFactor'), T('ResetTwoFactorNote', { param: row.username }))
    if (code && await resetUser(row.id, code).catch(_ => null)) {
      ElMessage.success(T('ResetTwoFactorDone', { param: row.username }))
      loadSecured()
    }
  }

  const deviceGroups = ref([])
  onMounted(async () => { deviceGroups.value = (await computerGroups({ page_size: 9999 }).catch(_ => null))?.data.list || [] })
</script>

<style scoped>
</style>
