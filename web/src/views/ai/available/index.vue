<script setup lang="tsx">
import { computed, onMounted, ref } from 'vue';
import { NButton, NTag } from 'naive-ui';
import { GetAvailableModels } from '@/service/api';
import { $t } from '@/locales';
import { useAppStore } from '@/store/modules/app';
import { formatMillionTokens, formatResetPolicy, formatSubjectType, formatTargetType } from '../shared';

defineOptions({
  name: 'AiAvailableModelsPage'
});

const appStore = useAppStore();

const loading = ref(false);
const models = ref<Api.Ai.AvailableModelRecord[]>([]);

async function loadData() {
  loading.value = true;
  const { error, data } = await GetAvailableModels();
  loading.value = false;
  if (!error && data) {
    models.value = data.models || [];
  }
}

const columns = computed<NaiveUI.TableColumn<Api.Ai.AvailableModelRecord>[]>(() => [
  {
    key: 'modelName',
    title: $t('page.ai.available.columns.modelName'),
    align: 'center',
    minWidth: 150
  },
  {
    key: 'modelCode',
    title: $t('page.ai.available.columns.modelCode'),
    align: 'center',
    minWidth: 150
  },
  {
    key: 'provider',
    title: $t('page.ai.available.columns.provider'),
    align: 'center',
    minWidth: 160,
    render: row => (
      <div>
        <div>{row.providerName}</div>
        <div class="text-12px text-gray-400">{row.providerCode}</div>
      </div>
    )
  },
  {
    key: 'driver',
    title: $t('page.ai.available.columns.driverProtocol'),
    align: 'center',
    width: 130,
    render: row => (
      <div class="flex-center gap-4px">
        <NTag type="info">{row.driver}</NTag>
        <NTag type="default">{row.apiProtocol}</NTag>
      </div>
    )
  },
  {
    key: 'contextWindow',
    title: $t('page.ai.available.columns.contextWindow'),
    align: 'center',
    width: 110
  },
  {
    key: 'capabilities',
    title: $t('page.ai.available.columns.capabilities'),
    align: 'center',
    minWidth: 200,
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
    key: 'grant',
    title: $t('page.ai.available.columns.grantSource'),
    align: 'center',
    minWidth: 150,
    render: row => (
      <div class="flex-center gap-4px">
        <NTag type={row.grantSource === 'user' ? 'success' : 'info'}>{formatSubjectType(row.grantSource)}</NTag>
        <NTag type={row.targetType === 'provider' ? 'warning' : 'primary'}>{formatTargetType(row.targetType)}</NTag>
      </div>
    )
  },
  {
    key: 'quotaMillionTokens',
    title: $t('page.ai.available.columns.quota'),
    align: 'center',
    width: 110,
    render: row => formatMillionTokens(row.quotaMillionTokens)
  },
  {
    key: 'usedMillionTokens',
    title: $t('page.ai.available.columns.used'),
    align: 'center',
    width: 100,
    render: row => `${row.usedMillionTokens} M`
  },
  {
    key: 'remainingMillionTokens',
    title: $t('page.ai.available.columns.remaining'),
    align: 'center',
    width: 110,
    render: row => formatMillionTokens(row.remainingMillionTokens)
  },
  {
    key: 'isAvailable',
    title: $t('page.ai.available.columns.availableStatus'),
    align: 'center',
    width: 90,
    render: row => (
      <NTag type={row.isAvailable === 1 ? 'success' : 'error'}>
        {$t(row.isAvailable === 1 ? 'page.ai.available.available' : 'page.ai.available.exhausted')}
      </NTag>
    )
  },
  {
    key: 'resetPolicy',
    title: $t('page.ai.available.columns.resetPolicy'),
    align: 'center',
    width: 110,
    render: row => formatResetPolicy(row.resetPolicy)
  },
  {
    key: 'expireTime',
    title: $t('page.ai.available.columns.expireTime'),
    align: 'center',
    width: 170,
    render: row => row.expireTime || $t('page.ai.common.permanent')
  }
]);

onMounted(() => {
  loadData();
});
</script>

<template>
  <div class="min-h-500px flex-col-stretch gap-16px overflow-hidden lt-sm:overflow-auto">
    <NCard :title="$t('page.ai.available.title')" :bordered="false" size="small" class="sm:flex-1-hidden card-wrapper">
      <template #header-extra>
        <NButton size="small" :loading="loading" @click="loadData">
          <template #icon>
            <icon-mdi-refresh class="text-icon" :class="{ 'animate-spin': loading }" />
          </template>
          {{ $t('common.refresh') }}
        </NButton>
      </template>
      <NDataTable
        :columns="columns"
        :data="models"
        size="small"
        :flex-height="!appStore.isMobile"
        :scroll-x="1760"
        :loading="loading"
        :row-key="row => row.modelId"
        :pagination="{ pageSize: 10 }"
        class="sm:h-full"
      />
    </NCard>
  </div>
</template>

<style scoped></style>
