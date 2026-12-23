<script setup lang="tsx">
import { computed, onMounted, reactive, ref } from 'vue';
import { NButton, NPopconfirm, NTag } from 'naive-ui';
import { DeleteModel, GetModelList, GetProviderList, TestModel } from '@/service/api';
import { $t } from '@/locales';
import { useAppStore } from '@/store/modules/app';
import { useTable } from '@/hooks/common/table';
import ModelOperateModal from './modules/model-operate-modal.vue';
import ModelSearch from './modules/model-search.vue';

defineOptions({
  name: 'AiModelPage'
});

const appStore = useAppStore();

const deleteLoadingStatus = reactive<Record<number, boolean>>({});
const testLoadingStatus = reactive<Record<number, boolean>>({});

const providerOptions = ref<CommonType.Option<number>[]>([]);
const providerDriverMap = ref<Record<number, Api.Ai.Driver>>({});

async function loadProviders() {
  const { error, data } = await GetProviderList({ current: 1, size: 100 });
  if (!error && data) {
    providerOptions.value = data.records.map(item => ({
      label: `${item.name} (${item.code})`,
      value: item.id
    }));
    const driverMap: Record<number, Api.Ai.Driver> = {};
    data.records.forEach(item => {
      driverMap[item.id] = item.driver;
    });
    providerDriverMap.value = driverMap;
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
  apiFn: GetModelList,
  showTotal: true,
  apiParams: {
    current: 1,
    size: 10,
    providerId: null,
    code: null,
    name: null,
    apiProtocol: null,
    supportFunctionCall: null,
    supportThinking: null,
    supportVision: null,
    supportPrefixCache: null,
    status: null
  } as Api.Ai.ModelSearchParams,
  columns: () => [
    {
      key: 'index',
      title: $t('page.ai.model.columns.index'),
      align: 'center',
      width: 64
    },
    {
      key: 'name',
      title: $t('page.ai.model.columns.name'),
      align: 'center',
      minWidth: 140
    },
    {
      key: 'code',
      title: $t('page.ai.model.columns.code'),
      align: 'center',
      minWidth: 140
    },
    {
      key: 'providerName',
      title: $t('page.ai.model.columns.provider'),
      align: 'center',
      minWidth: 130,
      render: row => row.providerName || row.providerCode || '-'
    },
    {
      key: 'modelName',
      title: $t('page.ai.model.columns.modelName'),
      align: 'center',
      minWidth: 150
    },
    {
      key: 'apiProtocol',
      title: $t('page.ai.model.columns.protocol'),
      align: 'center',
      width: 90,
      render: row => <NTag type="info">{row.apiProtocol}</NTag>
    },
    {
      key: 'contextWindow',
      title: $t('page.ai.model.columns.contextWindow'),
      align: 'center',
      width: 110
    },
    {
      key: 'capabilities',
      title: $t('page.ai.model.columns.capabilities'),
      align: 'center',
      minWidth: 190,
      render: row => (
        <div class="flex-center flex-wrap gap-4px">
          {row.supportFunctionCall === 1 && <NTag type="primary">FC</NTag>}
          {row.supportThinking === 1 && <NTag type="success">Thinking</NTag>}
          {row.supportVision === 1 && <NTag type="warning">Vision</NTag>}
          {row.supportPrefixCache === 1 && <NTag type="info">Cache</NTag>}
          {row.serverTools?.length > 0 && <NTag type="default">{row.serverTools.join(',')}</NTag>}
        </div>
      )
    },
    {
      key: 'status',
      title: $t('page.ai.model.columns.status'),
      align: 'center',
      width: 80,
      render: row => (
        <NTag type={row.status === 1 ? 'success' : 'warning'}>
          {$t(row.status === 1 ? 'page.ai.common.enable' : 'page.ai.common.disable')}
        </NTag>
      )
    },
    {
      key: 'updateTime',
      title: $t('page.ai.model.columns.updateTime'),
      align: 'center',
      width: 170
    },
    {
      key: 'operate',
      title: $t('page.ai.model.columns.operate'),
      align: 'center',
      width: 250,
      render: row => (
        <div class="flex-center gap-8px">
          <NButton type="info" ghost size="small" loading={testLoadingStatus[row.id]} onClick={() => handleTest(row)}>
            {$t('page.ai.model.action.test')}
          </NButton>
          <NButton type="primary" ghost size="small" onClick={() => edit(row)}>
            {$t('page.ai.model.action.edit')}
          </NButton>
          <NPopconfirm onPositiveClick={() => handleDelete(row)}>
            {{
              default: () => $t('page.ai.model.deleteConfirm'),
              trigger: () => (
                <NButton loading={deleteLoadingStatus[row.id]} type="error" ghost size="small">
                  {$t('page.ai.model.action.delete')}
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
const editingData = ref<Api.Ai.ModelRecord | null>(null);

const modalVisible = ref(false);

function edit(row: Api.Ai.ModelRecord) {
  editingData.value = { ...row };
  operateType.value = 'edit';
  modalVisible.value = true;
}

function handleAddModel() {
  editingData.value = null;
  operateType.value = 'add';
  modalVisible.value = true;
}

async function handleDelete(row: Api.Ai.ModelRecord) {
  deleteLoadingStatus[row.id] = true;
  const { error } = await DeleteModel(row.id);
  deleteLoadingStatus[row.id] = false;
  if (!error) {
    window.$message?.success($t('page.ai.model.deleteSuccess'));
    await getData();
  }
}

async function handleTest(row: Api.Ai.ModelRecord) {
  testLoadingStatus[row.id] = true;
  const { error, data: result } = await TestModel(row.id);
  testLoadingStatus[row.id] = false;
  if (error || !result) return;

  if (result.success) {
    window.$message?.success(
      result.requestId
        ? $t('page.ai.model.testSuccessWithRequestId', { latency: result.latencyMs, requestId: result.requestId })
        : $t('page.ai.model.testSuccess', { latency: result.latencyMs })
    );
  } else {
    window.$dialog?.error({
      title: $t('page.ai.model.testFailedTitle'),
      content: result.errorMessage || $t('page.ai.model.unknownError'),
      positiveText: $t('common.confirm')
    });
  }
}

const cardTitle = computed(() => $t('page.ai.model.title'));

onMounted(() => {
  loadProviders();
});
</script>

<template>
  <div class="min-h-500px flex-col-stretch gap-16px overflow-hidden lt-sm:overflow-auto">
    <ModelSearch
      v-model:model="searchParams"
      :provider-options="providerOptions"
      @reset="resetSearchParams"
      @search="getDataByPage"
    />
    <NCard :title="cardTitle" :bordered="false" size="small" class="sm:flex-1-hidden card-wrapper">
      <template #header-extra>
        <TableHeaderOperation
          v-model:columns="columnChecks"
          :loading="loading"
          add-auth="ai:createModel"
          @add="handleAddModel"
          @refresh="getData"
        />
      </template>
      <NDataTable
        :columns="columns"
        :data="data"
        size="small"
        :flex-height="!appStore.isMobile"
        :scroll-x="1420"
        :loading="loading"
        remote
        :row-key="row => row.id"
        :pagination="mobilePagination"
        class="sm:h-full"
      />
      <ModelOperateModal
        v-model:visible="modalVisible"
        :operate-type="operateType"
        :row-data="editingData"
        :provider-options="providerOptions"
        :provider-driver-map="providerDriverMap"
        @submitted="getDataByPage"
      />
    </NCard>
  </div>
</template>

<style scoped></style>
