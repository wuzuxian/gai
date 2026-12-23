<script setup lang="tsx">
import { reactive, ref } from 'vue';
import { useRouter } from 'vue-router';
import { NButton, NPopconfirm, NTag } from 'naive-ui';
import { DeleteAgent, GetAgentList } from '@/service/api';
import { $t } from '@/locales';
import { useAuth } from '@/hooks/business/auth';
import { useAppStore } from '@/store/modules/app';
import { useTable } from '@/hooks/common/table';
import AgentOperateModal from './modules/agent-operate-modal.vue';
import AgentSearch from './modules/agent-search.vue';

defineOptions({
  name: 'AiAgentPage'
});

const appStore = useAppStore();
const router = useRouter();
const { hasAuth } = useAuth();

const deleteLoadingStatus = reactive<Record<string, boolean>>({});
const chatLoadingStatus = reactive<Record<string, boolean>>({});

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
  apiFn: GetAgentList,
  showTotal: true,
  apiParams: {
    current: 1,
    size: 10,
    name: null,
    description: null
  } as Api.Ai.AiAgentSearchParams,
  columns: () => [
    {
      key: 'index',
      title: $t('page.ai.agent.columns.index'),
      align: 'center',
      width: 64
    },
    {
      key: 'name',
      title: $t('page.ai.agent.columns.name'),
      align: 'center',
      minWidth: 140
    },
    {
      key: 'description',
      title: $t('page.ai.agent.columns.description'),
      align: 'center',
      minWidth: 180,
      render: row => row.description || '-'
    },
    {
      key: 'defaultModel',
      title: $t('page.ai.agent.columns.defaultModel'),
      align: 'center',
      minWidth: 160,
      render: row => {
        if (!row.defaultModelCode) {
          return <span class="text-gray-400">{$t('page.ai.agent.notBound')}</span>;
        }
        if (!row.defaultModelValid) {
          return (
            <NTag type="error" size="small">
              {row.defaultModelCode} · {$t('page.ai.agent.modelInvalid')}
            </NTag>
          );
        }
        return (
          <NTag type="info" size="small">
            {row.defaultModelName || row.defaultModelCode}
          </NTag>
        );
      }
    },
    {
      key: 'sessionCount',
      title: $t('page.ai.agent.columns.sessionCount'),
      align: 'center',
      width: 90
    },
    {
      key: 'updateTime',
      title: $t('page.ai.agent.columns.updateTime'),
      align: 'center',
      width: 170
    },
    {
      key: 'operate',
      title: $t('page.ai.agent.columns.operate'),
      align: 'center',
      width: 260,
      render: row => (
        <div class="flex-center gap-8px">
          <NButton type="primary" ghost size="small" loading={chatLoadingStatus[row.uuid]} onClick={() => goChat(row)}>
            {$t('page.ai.agent.action.chat')}
          </NButton>
          <NButton type="primary" ghost size="small" onClick={() => edit(row)}>
            {$t('page.ai.agent.action.edit')}
          </NButton>
          <NPopconfirm onPositiveClick={() => handleDelete(row)}>
            {{
              default: () => (row.sessionCount ? $t('page.ai.agent.deleteWithSessions') : $t('common.confirmDelete')),
              trigger: () => (
                <NButton
                  v-if={hasAuth('ai:deleteAgent')}
                  loading={deleteLoadingStatus[row.uuid]}
                  type="error"
                  ghost
                  size="small"
                >
                  {$t('page.ai.agent.action.delete')}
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
const editingData = ref<Api.Ai.AiAgentRecord | null>(null);
const modalVisible = ref(false);

function edit(row: Api.Ai.AiAgentRecord) {
  editingData.value = { ...row };
  operateType.value = 'edit';
  modalVisible.value = true;
}

function handleAddAgent() {
  editingData.value = null;
  operateType.value = 'add';
  modalVisible.value = true;
}

// 前往对话页 (chat 页左侧 agent 列表选中该 agent)
function goChat(row: Api.Ai.AiAgentRecord) {
  router.push({ name: 'ai_chat', query: { agentUuid: row.uuid } });
}

async function handleDelete(row: Api.Ai.AiAgentRecord) {
  deleteLoadingStatus[row.uuid] = true;
  const { error } = await DeleteAgent(row.uuid);
  deleteLoadingStatus[row.uuid] = false;
  if (!error) {
    window.$message?.success($t('common.deleteSuccess'));
    await getData();
  }
}
</script>

<template>
  <div class="min-h-500px flex-col-stretch gap-16px overflow-hidden lt-sm:overflow-auto">
    <AgentSearch v-model:model="searchParams" @reset="resetSearchParams" @search="getDataByPage" />
    <NCard :title="$t('page.ai.agent.title')" :bordered="false" size="small" class="sm:flex-1-hidden card-wrapper">
      <template #header-extra>
        <TableHeaderOperation
          v-model:columns="columnChecks"
          :loading="loading"
          add-auth="ai:createAgent"
          @add="handleAddAgent"
          @refresh="getData"
        />
      </template>
      <NDataTable
        :columns="columns"
        :data="data"
        size="small"
        :flex-height="!appStore.isMobile"
        :scroll-x="1100"
        :loading="loading"
        remote
        :row-key="row => row.uuid"
        :pagination="mobilePagination"
        class="sm:h-full"
      />
      <AgentOperateModal
        v-model:visible="modalVisible"
        :operate-type="operateType"
        :row-data="editingData"
        @submitted="getDataByPage"
      />
    </NCard>
  </div>
</template>
