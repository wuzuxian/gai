<script setup lang="tsx">
import { onMounted, reactive, ref } from 'vue';
import { NButton, NPopconfirm, NTag } from 'naive-ui';
import {
  DeleteGrant,
  GetGrantList,
  GetModelList,
  GetProviderList,
  GetRoleList,
  GetUserList,
  ResetGrant
} from '@/service/api';
import { $t } from '@/locales';
import { useAppStore } from '@/store/modules/app';
import { useTable } from '@/hooks/common/table';
import { formatMillionTokens, formatResetPolicy, formatSubjectType, formatTargetType } from '../shared';
import GrantOperateModal from './modules/grant-operate-modal.vue';
import GrantSearch from './modules/grant-search.vue';

defineOptions({
  name: 'AiGrantPage'
});

const appStore = useAppStore();

const deleteLoadingStatus = reactive<Record<string, boolean>>({});
const resetLoadingStatus = reactive<Record<string, boolean>>({});

const roleOptions = ref<CommonType.Option<string>[]>([]);
const userOptions = ref<CommonType.Option<string>[]>([]);
const providerOptions = ref<CommonType.Option<number>[]>([]);
const modelOptions = ref<CommonType.Option<number>[]>([]);

async function loadOptions() {
  const [roleRes, userRes, providerRes, modelRes] = await Promise.all([
    GetRoleList({ current: 1, size: 100 }),
    GetUserList({ current: 1, size: 100 }),
    GetProviderList({ current: 1, size: 100 }),
    GetModelList({ current: 1, size: 100 })
  ]);

  if (!roleRes.error && roleRes.data) {
    roleOptions.value = roleRes.data.records.map(item => ({
      label: `${item.roleName} (${item.roleCode})`,
      value: item.uuid
    }));
  }
  if (!userRes.error && userRes.data) {
    userOptions.value = userRes.data.records.map(item => ({
      label: `${item.nickName || item.username} (${item.username})`,
      value: item.uuid
    }));
  }
  if (!providerRes.error && providerRes.data) {
    providerOptions.value = providerRes.data.records.map(item => ({
      label: `${item.name} (${item.code})`,
      value: item.id
    }));
  }
  if (!modelRes.error && modelRes.data) {
    modelOptions.value = modelRes.data.records.map(item => ({
      label: `${item.name} (${item.code})`,
      value: item.id
    }));
  }
}

const {
  columns,
  columnChecks,
  data,
  loading,
  getData,
  getDataByPage,
  mobilePagination,
  searchParams,
  resetSearchParams
} = useTable({
  apiFn: GetGrantList,
  showTotal: true,
  apiParams: {
    current: 1,
    size: 10,
    subjectType: null,
    subjectUuid: null,
    targetType: null,
    targetId: null,
    status: null
  } as Api.Ai.GrantSearchParams,
  columns: () => [
    {
      key: 'index',
      title: $t('page.ai.grant.columns.index'),
      align: 'center',
      width: 64
    },
    {
      key: 'subject',
      title: $t('page.ai.grant.columns.subject'),
      align: 'center',
      minWidth: 160,
      render: row => (
        <div class="flex-center gap-4px">
          <NTag type={row.subjectType === 'role' ? 'info' : 'success'}>{formatSubjectType(row.subjectType)}</NTag>
          <span>{row.subjectName || '-'}</span>
        </div>
      )
    },
    {
      key: 'target',
      title: $t('page.ai.grant.columns.target'),
      align: 'center',
      minWidth: 190,
      render: row => (
        <div class="flex-center gap-4px">
          <NTag type={row.targetType === 'provider' ? 'warning' : 'primary'}>{formatTargetType(row.targetType)}</NTag>
          <span>{row.targetName || '-'}</span>
          <span class="text-gray-400">({row.targetCode || '-'})</span>
        </div>
      )
    },
    {
      key: 'quotaMillionTokens',
      title: $t('page.ai.grant.columns.quota'),
      align: 'center',
      width: 110,
      render: row => formatMillionTokens(row.quotaMillionTokens)
    },
    {
      key: 'usedMillionTokens',
      title: $t('page.ai.grant.columns.used'),
      align: 'center',
      width: 100,
      render: row => `${row.usedMillionTokens} M`
    },
    {
      key: 'remaining',
      title: $t('page.ai.grant.columns.remaining'),
      align: 'center',
      width: 110,
      render: row => {
        if (row.quotaMillionTokens < 0) {
          return $t('page.ai.common.unlimited');
        }
        const remaining = Math.max(row.quotaMillionTokens - row.usedMillionTokens, 0);
        return `${Number(remaining.toFixed(4))} M`;
      }
    },
    {
      key: 'resetPolicy',
      title: $t('page.ai.grant.columns.resetPolicy'),
      align: 'center',
      width: 110,
      render: row => formatResetPolicy(row.resetPolicy)
    },
    {
      key: 'expireTime',
      title: $t('page.ai.grant.columns.expireTime'),
      align: 'center',
      width: 170,
      render: row => row.expireTime || $t('page.ai.common.permanent')
    },
    {
      key: 'status',
      title: $t('page.ai.grant.columns.status'),
      align: 'center',
      width: 80,
      render: row => (
        <NTag type={row.status === '1' ? 'success' : 'warning'}>
          {$t(row.status === '1' ? 'page.ai.common.enable' : 'page.ai.common.disable')}
        </NTag>
      )
    },
    {
      key: 'operate',
      title: $t('page.ai.grant.columns.operate'),
      align: 'center',
      width: 230,
      render: row => (
        <div class="flex-center gap-8px">
          <NButton type="primary" ghost size="small" onClick={() => edit(row)}>
            {$t('page.ai.grant.action.edit')}
          </NButton>
          <NPopconfirm onPositiveClick={() => handleReset(row)}>
            {{
              default: () => $t('page.ai.grant.resetConfirm'),
              trigger: () => (
                <NButton type="warning" ghost size="small" loading={resetLoadingStatus[row.uuid]}>
                  {$t('page.ai.grant.action.resetQuota')}
                </NButton>
              )
            }}
          </NPopconfirm>
          <NPopconfirm onPositiveClick={() => handleDelete(row)}>
            {{
              default: () => $t('page.ai.grant.revokeConfirm'),
              trigger: () => (
                <NButton type="error" ghost size="small" loading={deleteLoadingStatus[row.uuid]}>
                  {$t('page.ai.grant.action.revoke')}
                </NButton>
              )
            }}
          </NPopconfirm>
        </div>
      )
    }
  ]
});

const operateType = ref<NaiveUI.TableOperateType>('add');
const editingData = ref<Api.Ai.GrantRecord | null>(null);

const modalVisible = ref(false);

function edit(row: Api.Ai.GrantRecord) {
  editingData.value = { ...row };
  operateType.value = 'edit';
  modalVisible.value = true;
}

function handleAddGrant() {
  editingData.value = null;
  operateType.value = 'add';
  modalVisible.value = true;
}

async function handleReset(row: Api.Ai.GrantRecord) {
  resetLoadingStatus[row.uuid] = true;
  const { error } = await ResetGrant(row.uuid);
  resetLoadingStatus[row.uuid] = false;
  if (!error) {
    window.$message?.success($t('page.ai.grant.resetSuccess'));
    await getData();
  }
}

async function handleDelete(row: Api.Ai.GrantRecord) {
  deleteLoadingStatus[row.uuid] = true;
  const { error } = await DeleteGrant(row.uuid);
  deleteLoadingStatus[row.uuid] = false;
  if (!error) {
    window.$message?.success($t('page.ai.grant.revokeSuccess'));
    await getData();
  }
}

onMounted(() => {
  loadOptions();
});
</script>

<template>
  <div class="min-h-500px flex-col-stretch gap-16px overflow-hidden lt-sm:overflow-auto">
    <GrantSearch
      v-model:model="searchParams"
      :role-options="roleOptions"
      :user-options="userOptions"
      :provider-options="providerOptions"
      :model-options="modelOptions"
      @reset="resetSearchParams"
      @search="getDataByPage"
    />
    <NCard :title="$t('page.ai.grant.title')" :bordered="false" size="small" class="sm:flex-1-hidden card-wrapper">
      <template #header-extra>
        <TableHeaderOperation
          v-model:columns="columnChecks"
          :loading="loading"
          add-auth="ai:createGrant"
          @add="handleAddGrant"
          @refresh="getData"
        />
      </template>
      <NDataTable
        :columns="columns"
        :data="data"
        size="small"
        :flex-height="!appStore.isMobile"
        :scroll-x="1480"
        :loading="loading"
        remote
        :row-key="row => row.uuid"
        :pagination="mobilePagination"
        class="sm:h-full"
      />
      <GrantOperateModal
        v-model:visible="modalVisible"
        :operate-type="operateType"
        :row-data="editingData"
        :role-options="roleOptions"
        :user-options="userOptions"
        :provider-options="providerOptions"
        :model-options="modelOptions"
        @submitted="getDataByPage"
      />
    </NCard>
  </div>
</template>

<style scoped></style>
