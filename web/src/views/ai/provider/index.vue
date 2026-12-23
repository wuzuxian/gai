<script setup lang="tsx">
import { reactive, ref } from 'vue';
import { NButton, NPopconfirm, NTag } from 'naive-ui';
import { DeleteProvider, GetProviderList, UpdateProviderStatus } from '@/service/api';
import { $t } from '@/locales';
import { useAppStore } from '@/store/modules/app';
import { useTable } from '@/hooks/common/table';
import ProviderOperateModal from './modules/provider-operate-modal.vue';
import ProviderSearch from './modules/provider-search.vue';

defineOptions({
  name: 'AiProviderPage'
});

const appStore = useAppStore();

const deleteLoadingStatus = reactive<Record<number, boolean>>({});
const statusLoadingStatus = reactive<Record<number, boolean>>({});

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
  apiFn: GetProviderList,
  showTotal: true,
  apiParams: {
    current: 1,
    size: 10,
    code: null,
    name: null,
    driver: null,
    status: null
  } as Api.Ai.ProviderSearchParams,
  columns: () => [
    {
      key: 'index',
      title: $t('page.ai.provider.columns.index'),
      align: 'center',
      width: 64
    },
    {
      key: 'code',
      title: $t('page.ai.provider.columns.code'),
      align: 'center',
      minWidth: 130
    },
    {
      key: 'name',
      title: $t('page.ai.provider.columns.name'),
      align: 'center',
      minWidth: 140
    },
    {
      key: 'driver',
      title: $t('page.ai.provider.columns.driver'),
      align: 'center',
      width: 100,
      render: row => <NTag type="info">{row.driver}</NTag>
    },
    {
      key: 'baseUrl',
      title: $t('page.ai.provider.columns.baseUrl'),
      align: 'center',
      minWidth: 180,
      render: row => row.baseUrl || '-'
    },
    {
      key: 'apiKey',
      title: $t('page.ai.provider.columns.apiKey'),
      align: 'center',
      minWidth: 140,
      render: row => row.apiKey || '-'
    },
    {
      key: 'timeoutSec',
      title: $t('page.ai.provider.columns.timeoutSec'),
      align: 'center',
      width: 90
    },
    {
      key: 'modelCount',
      title: $t('page.ai.provider.columns.modelCount'),
      align: 'center',
      width: 90
    },
    {
      key: 'status',
      title: $t('page.ai.provider.columns.status'),
      align: 'center',
      width: 90,
      render: row => (
        <NTag type={row.status === 1 ? 'success' : 'warning'}>
          {$t(row.status === 1 ? 'page.ai.common.enable' : 'page.ai.common.disable')}
        </NTag>
      )
    },
    {
      key: 'updateTime',
      title: $t('page.ai.provider.columns.updateTime'),
      align: 'center',
      width: 170
    },
    {
      key: 'operate',
      title: $t('page.ai.provider.columns.operate'),
      align: 'center',
      width: 230,
      render: row => (
        <div class="flex-center gap-8px">
          <NButton type="primary" ghost size="small" onClick={() => edit(row)}>
            {$t('page.ai.provider.action.edit')}
          </NButton>
          <NButton
            type={row.status === 1 ? 'warning' : 'success'}
            ghost
            size="small"
            loading={statusLoadingStatus[row.id]}
            onClick={() => toggleStatus(row)}
          >
            {row.status === 1 ? $t('page.ai.provider.action.disable') : $t('page.ai.provider.action.enable')}
          </NButton>
          <NPopconfirm onPositiveClick={() => handleDelete(row)}>
            {{
              default: () => (row.modelCount ? $t('page.ai.provider.deleteWithModels') : $t('common.confirmDelete')),
              trigger: () => (
                <NButton
                  loading={deleteLoadingStatus[row.id]}
                  disabled={Boolean(row.modelCount)}
                  type="error"
                  ghost
                  size="small"
                >
                  {$t('page.ai.provider.action.delete')}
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
const editingData = ref<Api.Ai.ProviderRecord | null>(null);
const modalVisible = ref(false);

function edit(row: Api.Ai.ProviderRecord) {
  editingData.value = { ...row };
  operateType.value = 'edit';
  modalVisible.value = true;
}

function handleAddProvider() {
  editingData.value = null;
  operateType.value = 'add';
  modalVisible.value = true;
}

async function toggleStatus(row: Api.Ai.ProviderRecord) {
  statusLoadingStatus[row.id] = true;
  const { error } = await UpdateProviderStatus({ id: row.id, status: row.status === 1 ? 0 : 1 });
  statusLoadingStatus[row.id] = false;
  if (!error) {
    window.$message?.success($t('page.ai.provider.statusUpdateSuccess'));
    await getData();
  }
}

async function handleDelete(row: Api.Ai.ProviderRecord) {
  deleteLoadingStatus[row.id] = true;
  const { error } = await DeleteProvider(row.id);
  deleteLoadingStatus[row.id] = false;
  if (!error) {
    window.$message?.success($t('common.deleteSuccess'));
    await getData();
  }
}
</script>

<template>
  <div class="min-h-500px flex-col-stretch gap-16px overflow-hidden lt-sm:overflow-auto">
    <ProviderSearch v-model:model="searchParams" @reset="resetSearchParams" @search="getDataByPage" />
    <NCard :title="$t('page.ai.provider.title')" :bordered="false" size="small" class="sm:flex-1-hidden card-wrapper">
      <template #header-extra>
        <TableHeaderOperation
          v-model:columns="columnChecks"
          :loading="loading"
          add-auth="ai:createProvider"
          @add="handleAddProvider"
          @refresh="getData"
        />
      </template>
      <NDataTable
        :columns="columns"
        :data="data"
        size="small"
        :flex-height="!appStore.isMobile"
        :scroll-x="1280"
        :loading="loading"
        remote
        :row-key="row => row.id"
        :pagination="mobilePagination"
        class="sm:h-full"
      />
      <ProviderOperateModal
        v-model:visible="modalVisible"
        :operate-type="operateType"
        :row-data="editingData"
        @submitted="getDataByPage"
      />
    </NCard>
  </div>
</template>

<style scoped></style>
