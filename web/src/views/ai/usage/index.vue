<script setup lang="tsx">
import { computed, reactive, ref } from 'vue';
import { NTag } from 'naive-ui';
import { GetUsageLogs } from '@/service/api';
import { $t } from '@/locales';
import { useAppStore } from '@/store/modules/app';
import { useTable } from '@/hooks/common/table';
import { aiCallStatusOptions, aiStreamOptions } from '../shared';

defineOptions({
  name: 'AiUsageLogsPage'
});

const appStore = useAppStore();

const stats = ref<Api.Ai.UsageStats>({
  callCount: 0,
  promptMillionTokens: 0,
  completionMillionTokens: 0,
  cachedMillionTokens: 0,
  reasoningMillionTokens: 0,
  totalMillionTokens: 0
});

async function fetchUsageLogs(params: Api.Ai.UsageLogsSearchParams) {
  const res = await GetUsageLogs(params);
  if (!res.error && res.data?.stats) {
    stats.value = res.data.stats;
  }
  return res;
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
  apiFn: fetchUsageLogs,
  showTotal: true,
  apiParams: {
    current: 1,
    size: 10,
    modelCode: null,
    agentCode: null,
    status: null,
    isStream: null,
    startTime: null,
    endTime: null
  } as Api.Ai.UsageLogsSearchParams,
  columns: () => [
    {
      key: 'index',
      title: $t('page.ai.usage.columns.index'),
      align: 'center',
      width: 64
    },
    {
      key: 'modelName',
      title: $t('page.ai.usage.columns.model'),
      align: 'center',
      minWidth: 150,
      render: row => (
        <div>
          <div>{row.modelName || row.modelCode}</div>
          <div class="text-12px text-gray-400">{row.modelCode}</div>
        </div>
      )
    },
    {
      key: 'agentCode',
      title: $t('page.ai.usage.columns.agent'),
      align: 'center',
      minWidth: 150,
      render: row => (
        <div>
          <div>{row.agentCode || '-'}</div>
          <div class="text-12px text-gray-400">{row.sessionId || '-'}</div>
        </div>
      )
    },
    {
      key: 'isStream',
      title: $t('page.ai.usage.columns.stream'),
      align: 'center',
      width: 90,
      render: row => (
        <NTag type={row.isStream === 1 ? 'info' : 'default'}>
          {$t(row.isStream === 1 ? 'page.ai.common.stream.streaming' : 'page.ai.common.stream.sync')}
        </NTag>
      )
    },
    {
      key: 'totalTokens',
      title: $t('page.ai.usage.columns.totalTokens'),
      align: 'center',
      minWidth: 220,
      render: row => (
        <div class="text-12px leading-18px">
          <div>{$t('page.ai.usage.total', { total: row.totalTokens })}</div>
          <div class="text-gray-400">
            {$t('page.ai.usage.inputOutput', { input: row.promptTokens, output: row.completionTokens })}
          </div>
          <div class="text-gray-400">
            {$t('page.ai.usage.cacheReasoning', { cached: row.cachedTokens, reasoning: row.reasoningTokens })}
          </div>
        </div>
      )
    },
    {
      key: 'latencyMs',
      title: $t('page.ai.usage.columns.latency'),
      align: 'center',
      width: 100
    },
    {
      key: 'status',
      title: $t('page.ai.usage.columns.status'),
      align: 'center',
      width: 110,
      render: row => {
        const tagMap: Record<Api.Ai.CallStatus, NaiveUI.ThemeColor> = {
          success: 'success',
          failed: 'error',
          quota_exceeded: 'warning'
        };
        const labelMap: Record<Api.Ai.CallStatus, string> = {
          success: $t('page.ai.common.callStatus.success'),
          failed: $t('page.ai.common.callStatus.failed'),
          quota_exceeded: $t('page.ai.common.callStatus.quotaExceeded')
        };
        return <NTag type={tagMap[row.status] || 'default'}>{labelMap[row.status] || row.status}</NTag>;
      }
    },
    {
      key: 'errorMsg',
      title: $t('page.ai.usage.columns.errorMsg'),
      align: 'center',
      minWidth: 180,
      render: row => row.errorMsg || '-'
    },
    {
      key: 'createTime',
      title: $t('page.ai.usage.columns.createTime'),
      align: 'center',
      width: 170
    }
  ]
});

const statItems = computed(() => [
  { label: $t('page.ai.usage.stats.callCount'), value: stats.value.callCount },
  { label: $t('page.ai.usage.stats.promptTokens'), value: stats.value.promptMillionTokens },
  { label: $t('page.ai.usage.stats.completionTokens'), value: stats.value.completionMillionTokens },
  { label: $t('page.ai.usage.stats.cachedTokens'), value: stats.value.cachedMillionTokens },
  { label: $t('page.ai.usage.stats.reasoningTokens'), value: stats.value.reasoningMillionTokens },
  { label: $t('page.ai.usage.stats.totalTokens'), value: stats.value.totalMillionTokens }
]);

const searchForm = reactive({
  modelCode: null as string | null,
  agentCode: null as string | null,
  status: null as Api.Ai.CallStatus | null,
  isStream: null as number | null,
  startTime: null as string | null,
  endTime: null as string | null
});

function resetSearch() {
  Object.assign(searchForm, {
    modelCode: null,
    agentCode: null,
    status: null,
    isStream: null,
    startTime: null,
    endTime: null
  });
  resetSearchParams();
  getDataByPage();
}

function handleSearch() {
  Object.assign(searchParams, searchForm);
  getDataByPage();
}
</script>

<template>
  <div class="min-h-500px flex-col-stretch gap-16px overflow-hidden lt-sm:overflow-auto">
    <NCard :bordered="false" size="small" class="card-wrapper">
      <NCollapse :default-expanded-names="['usage-search']">
        <NCollapseItem :title="$t('common.search')" name="usage-search">
          <NForm :model="searchForm" label-placement="left" :label-width="90">
            <NGrid responsive="screen" item-responsive>
              <NFormItemGi
                span="24 s:12 m:6"
                :label="$t('page.ai.usage.search.modelCode')"
                path="modelCode"
                class="pr-24px"
              >
                <NInput
                  v-model:value="searchForm.modelCode"
                  :placeholder="$t('page.ai.usage.search.modelCodePlaceholder')"
                  clearable
                />
              </NFormItemGi>
              <NFormItemGi
                span="24 s:12 m:6"
                :label="$t('page.ai.usage.search.agentCode')"
                path="agentCode"
                class="pr-24px"
              >
                <NInput
                  v-model:value="searchForm.agentCode"
                  :placeholder="$t('page.ai.usage.search.agentCodePlaceholder')"
                  clearable
                />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" :label="$t('page.ai.usage.search.status')" path="status" class="pr-24px">
                <NSelect
                  v-model:value="searchForm.status"
                  :options="aiCallStatusOptions"
                  :placeholder="$t('page.ai.usage.search.statusPlaceholder')"
                  clearable
                />
              </NFormItemGi>
              <NFormItemGi
                span="24 s:12 m:6"
                :label="$t('page.ai.usage.search.stream')"
                path="isStream"
                class="pr-24px"
              >
                <NSelect
                  v-model:value="searchForm.isStream"
                  :options="aiStreamOptions"
                  :placeholder="$t('page.ai.usage.search.streamPlaceholder')"
                  clearable
                />
              </NFormItemGi>
              <NFormItemGi
                span="24 s:12 m:6"
                :label="$t('page.ai.usage.search.startTime')"
                path="startTime"
                class="pr-24px"
              >
                <NInput
                  v-model:value="searchForm.startTime"
                  :placeholder="$t('page.ai.usage.search.timePlaceholder')"
                  clearable
                />
              </NFormItemGi>
              <NFormItemGi
                span="24 s:12 m:6"
                :label="$t('page.ai.usage.search.endTime')"
                path="endTime"
                class="pr-24px"
              >
                <NInput
                  v-model:value="searchForm.endTime"
                  :placeholder="$t('page.ai.usage.search.timePlaceholder')"
                  clearable
                />
              </NFormItemGi>
              <NFormItemGi span="24 m:12" class="pr-24px">
                <NSpace class="w-full" justify="end">
                  <NButton @click="resetSearch">
                    <template #icon>
                      <icon-ic-round-refresh class="text-icon" />
                    </template>
                    {{ $t('common.reset') }}
                  </NButton>
                  <NButton type="primary" ghost @click="handleSearch">
                    <template #icon>
                      <icon-ic-round-search class="text-icon" />
                    </template>
                    {{ $t('common.search') }}
                  </NButton>
                </NSpace>
              </NFormItemGi>
            </NGrid>
          </NForm>
        </NCollapseItem>
      </NCollapse>
    </NCard>

    <NCard :title="$t('page.ai.usage.statTitle')" :bordered="false" size="small" class="card-wrapper">
      <NGrid responsive="screen" item-responsive :x-gap="12" :y-gap="12">
        <NGi v-for="item in statItems" :key="item.label" span="12 s:8 m:4">
          <div class="rounded-8px bg-gray-100/60 p-12px dark:bg-gray-800/40">
            <div class="text-12px text-gray-400">{{ item.label }}</div>
            <div class="mt-4px text-20px font-semibold">{{ item.value }}</div>
          </div>
        </NGi>
      </NGrid>
    </NCard>

    <NCard :title="$t('page.ai.usage.logsTitle')" :bordered="false" size="small" class="sm:flex-1-hidden card-wrapper">
      <template #header-extra>
        <TableHeaderOperation v-model:columns="columnChecks" :loading="loading" @refresh="getData" />
      </template>
      <NDataTable
        :columns="columns"
        :data="data"
        size="small"
        :flex-height="!appStore.isMobile"
        :scroll-x="1280"
        :loading="loading"
        remote
        :row-key="row => row.requestUuid"
        :pagination="mobilePagination"
        class="sm:h-full"
      />
    </NCard>
  </div>
</template>

<style scoped></style>
