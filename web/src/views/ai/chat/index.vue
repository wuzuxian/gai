<script setup lang="tsx">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue';
import { useRoute } from 'vue-router';
import { useLoading } from '@sa/hooks';
import { $t } from '@/locales';
import {
  CreateSession,
  DeleteSession,
  GetAgentList,
  GetAvailableModels,
  GetSessionList,
  GetSessionMessages,
  RenameSession,
  streamAgentChat
} from '@/service/api';
import { looksLikeMarkdown, renderMarkdown } from './markdown';

defineOptions({
  name: 'AiChatPage'
});

const route = useRoute();

// ========== 类型 ==========
interface ChatMessage {
  id: number | null;
  role: 'user' | 'assistant';
  text: string;
  /** 思维链 (reasoning 块, 深度思考模型输出) */
  reasoning: string;
  /** 思维链面板展开 */
  reasoningExpanded?: boolean;
  /** 流式生成中 */
  streaming?: boolean;
  /** 失败标记 (允许重发) */
  failed?: boolean;
}

// ========== 状态 ==========
const agents = ref<Api.Ai.AiAgentRecord[]>([]);
const agentsLoading = ref(false);
const currentAgentUuid = ref<string>('');

const sessions = ref<Api.Ai.AiSessionRecord[]>([]);
const sessionsLoading = ref(false);
const currentSessionUuid = ref<string>('');

const messages = ref<ChatMessage[]>([]);
const messagesLoading = ref(false);

const availableModels = ref<Api.Ai.AvailableModelRecord[]>([]);
const currentModelCode = ref<string>('');

const inputText = ref('');
const generating = ref(false);
const messagesRef = ref<HTMLElement | null>(null);
// 打字机动画帧队列: SSE 到达速率高于渲染帧率时按帧平滑输出
const typewriterQueue = ref<{ msg: ChatMessage; chars: string[] }[]>([]);
let typewriterTimer: number | undefined;

let abortController: AbortController | null = null;

// ========== 计算属性 ==========
const currentAgent = computed(() => agents.value.find(a => a.uuid === currentAgentUuid.value) || null);
const currentSession = computed(() => sessions.value.find(s => s.uuid === currentSessionUuid.value) || null);
const isSessionReadOnly = computed(() => !currentSession.value || currentSession.value.status !== 1);

const modelOptions = computed(() =>
  availableModels.value.map(m => ({
    label: `${m.modelName} (${m.modelCode})`,
    value: m.modelCode,
    disabled: m.isAvailable !== 1
  }))
);

// ========== 数据加载 ==========
async function loadAgents() {
  agentsLoading.value = true;
  const { error, data } = await GetAgentList({ current: 1, size: 100 });
  agentsLoading.value = false;
  if (!error && data) {
    agents.value = data.records || [];
    const queryUuid = (route.query.agentUuid as string) || '';
    if (queryUuid && agents.value.some(a => a.uuid === queryUuid)) {
      currentAgentUuid.value = queryUuid;
    } else if (agents.value.length && !agents.value.some(a => a.uuid === currentAgentUuid.value)) {
      currentAgentUuid.value = agents.value[0].uuid;
    }
  }
}

async function loadSessions() {
  if (!currentAgentUuid.value) {
    sessions.value = [];
    return;
  }
  sessionsLoading.value = true;
  const { error, data } = await GetSessionList(currentAgentUuid.value, { current: 1, size: 100 });
  sessionsLoading.value = false;
  if (!error && data) {
    sessions.value = data.records || [];
    if (sessions.value.length && !sessions.value.some(s => s.uuid === currentSessionUuid.value)) {
      selectSession(sessions.value[0].uuid);
    } else if (!sessions.value.length) {
      currentSessionUuid.value = '';
      messages.value = [];
    }
  }
}

async function selectSession(uuid: string) {
  if (generating.value) stopGenerating();
  currentSessionUuid.value = uuid;
  const session = sessions.value.find(s => s.uuid === uuid);
  if (session) currentModelCode.value = session.modelCode;
  messagesLoading.value = true;
  const { error, data } = await GetSessionMessages(uuid);
  messagesLoading.value = false;
  if (!error && data) {
    messages.value = (data.records || []).map(m => ({
      id: m.id,
      role: m.role,
      text: m.content?.[0]?.assistantGenText?.text ?? m.content?.[0]?.userInputText?.text ?? '',
      reasoning: ''
    }));
    scrollToBottom(true);
  }
}

async function loadAvailableModels() {
  const { error, data } = await GetAvailableModels();
  if (!error && data) {
    availableModels.value = data.models || [];
  }
}

// ========== 会话操作 ==========
const { loading: creatingSession, startLoading: startCreate, endLoading: endCreate } = useLoading();

async function handleCreateSession() {
  if (!currentAgentUuid.value) return;
  startCreate();
  const { error, data } = await CreateSession({ agentUuid: currentAgentUuid.value });
  endCreate();
  if (!error && data) {
    sessions.value.unshift(data);
    selectSession(data.uuid);
  }
}

const renamingUuid = ref('');
const renameValue = ref('');

function startRename(session: Api.Ai.AiSessionRecord) {
  renamingUuid.value = session.uuid;
  renameValue.value = session.title;
}

async function confirmRename() {
  if (!renamingUuid.value || !renameValue.value.trim()) return;
  const { error } = await RenameSession(renamingUuid.value, renameValue.value.trim());
  if (!error) {
    const session = sessions.value.find(s => s.uuid === renamingUuid.value);
    if (session) session.title = renameValue.value.trim();
    renamingUuid.value = '';
  }
}

const deleteLoadingStatus = reactive<Record<string, boolean>>({});

async function handleDeleteSession(session: Api.Ai.AiSessionRecord) {
  deleteLoadingStatus[session.uuid] = true;
  const { error } = await DeleteSession(session.uuid);
  deleteLoadingStatus[session.uuid] = false;
  if (!error) {
    sessions.value = sessions.value.filter(s => s.uuid !== session.uuid);
    if (currentSessionUuid.value === session.uuid) {
      currentSessionUuid.value = '';
      messages.value = [];
      if (sessions.value.length) selectSession(sessions.value[0].uuid);
    }
  }
}

// ========== 打字机效果 (渲染帧率平滑输出) ==========
function startTypewriter() {
  if (typewriterTimer !== undefined) return;
  typewriterTimer = window.setInterval(() => {
    let dirty = false;
    for (const item of typewriterQueue.value) {
      if (item.chars.length) {
        // 每帧输出一批字符 (按积压量自适应, 长文本加速)
        const backlog = item.chars.length;
        let batch = 2;
        if (backlog > 400) batch = 8;
        else if (backlog > 120) batch = 4;
        item.msg.text += item.chars.splice(0, batch).join('');
        dirty = true;
      }
    }
    typewriterQueue.value = typewriterQueue.value.filter(item => item.chars.length || item.msg.streaming);
    if (dirty) scrollToBottom();
    if (!typewriterQueue.value.some(item => item.chars.length)) {
      window.clearInterval(typewriterTimer);
      typewriterTimer = undefined;
    }
  }, 24);
}

function enqueueTypewriter(msg: ChatMessage, chars: string) {
  let item = typewriterQueue.value.find(i => i.msg === msg);
  if (!item) {
    item = { msg, chars: [] };
    typewriterQueue.value.push(item);
  }
  item.chars.push(...chars);
  startTypewriter();
}

function flushTypewriter(msg: ChatMessage) {
  const item = typewriterQueue.value.find(i => i.msg === msg);
  if (item) {
    msg.text += item.chars.join('');
    item.chars = [];
  }
  if (!typewriterQueue.value.some(i => i.chars.length)) {
    window.clearInterval(typewriterTimer);
    typewriterTimer = undefined;
  }
}

// ========== 对话 (SSE 流式) ==========
function scrollToBottom(force = false) {
  nextTick(() => {
    if (!messagesRef.value) return;
    // 用户上滚阅读时不再强制吸底 (非 force 场景)
    const el = messagesRef.value;
    const nearBottom = el.scrollHeight - el.scrollTop - el.clientHeight < 120;
    if (force || nearBottom) {
      el.scrollTop = el.scrollHeight;
    }
  });
}

function stopGenerating() {
  abortController?.abort();
  abortController = null;
  generating.value = false;
  const last = messages.value[messages.value.length - 1];
  if (last?.streaming) {
    flushTypewriter(last);
    last.streaming = false;
  }
}

function handleSend() {
  const text = inputText.value.trim();
  if (!text || !currentSessionUuid.value || generating.value || isSessionReadOnly.value) return;

  inputText.value = '';
  generating.value = true;
  messages.value.push({ id: null, role: 'user', text, reasoning: '' });
  const assistantMsg: ChatMessage = reactive({ id: null, role: 'assistant', text: '', reasoning: '', streaming: true });
  messages.value.push(assistantMsg);
  scrollToBottom(true);

  abortController = streamAgentChat({
    sessionUuid: currentSessionUuid.value,
    message: text,
    modelCode: currentModelCode.value || undefined,
    handlers: {
      onDelta: content => {
        enqueueTypewriter(assistantMsg, content);
      },
      onReasoning: reasoning => {
        assistantMsg.reasoning += reasoning;
        if (assistantMsg.reasoningExpanded === undefined) assistantMsg.reasoningExpanded = true;
        scrollToBottom();
      },
      onDone: messageId => {
        flushTypewriter(assistantMsg);
        assistantMsg.streaming = false;
        assistantMsg.id = messageId;
        generating.value = false;
        abortController = null;
        loadSessions();
      },
      onError: message => {
        flushTypewriter(assistantMsg);
        assistantMsg.streaming = false;
        assistantMsg.failed = true;
        assistantMsg.text ||= message;
        generating.value = false;
        abortController = null;
        window.$message?.error(message);
      }
    }
  });
}

// 重发失败消息 (用户消息已落库, 仅重新请求一轮回复)
function handleRetry() {
  const lastUser = [...messages.value].reverse().find(m => m.role === 'user');
  if (lastUser) {
    messages.value = messages.value.filter(m => !(m.role === 'assistant' && m.failed));
    inputText.value = lastUser.text;
    nextTick(() => handleSend());
  }
}

// 切换模型 (下一条消息起生效)
function handleModelChange(code: string) {
  if (!code) return;
  currentModelCode.value = code;
}

// 代码块复制 (事件委托)
function handleCopyClick(e: MouseEvent) {
  const target = e.target as HTMLElement;
  if (!target.classList.contains('md-code-copy')) return;
  const code = decodeURIComponent(target.dataset.code || '');
  navigator.clipboard.writeText(code).then(() => {
    target.textContent = 'copied';
    window.setTimeout(() => {
      target.textContent = 'copy';
    }, 1200);
  });
}

// ========== 初始化与联动 ==========
onMounted(async () => {
  await Promise.all([loadAgents(), loadAvailableModels()]);
});

onBeforeUnmount(() => {
  if (typewriterTimer !== undefined) window.clearInterval(typewriterTimer);
  abortController?.abort();
});

watch(currentAgentUuid, () => {
  currentSessionUuid.value = '';
  messages.value = [];
  loadSessions();
});
</script>

<template>
  <div class="h-full min-h-500px">
    <NGrid :cols="4" item-responsive responsive="screen" class="h-full">
      <!-- 左栏: Agent + 会话列表 -->
      <NGi span="4 m:1" class="h-full">
        <NCard
          :title="$t('page.ai.chat.agentList')"
          :bordered="false"
          size="small"
          class="h-full card-wrapper"
          :content-style="{ padding: '8px', height: '100%', overflow: 'auto' }"
        >
          <NSpin :show="agentsLoading">
            <div class="flex flex-col gap-4px">
              <div
                v-for="agent in agents"
                :key="agent.uuid"
                class="cursor-pointer rounded-8px px-12px py-8px transition-colors"
                :class="
                  agent.uuid === currentAgentUuid
                    ? 'bg-[--n-color-embedded] font-medium shadow-sm'
                    : 'hover:bg-[--n-color-embedded]'
                "
                @click="currentAgentUuid = agent.uuid"
              >
                <div class="text-14px">{{ agent.name }}</div>
                <div class="truncate text-12px text-gray-400">
                  {{ agent.description || agent.defaultModelName || $t('page.ai.agent.notBound') }}
                </div>
              </div>
              <NEmpty v-if="!agents.length && !agentsLoading" :description="$t('page.ai.chat.noAgent')" />
            </div>
          </NSpin>

          <NDivider class="!my-8px" />

          <div class="mb-8px flex items-center justify-between">
            <span class="text-13px font-medium">{{ $t('page.ai.chat.sessionList') }}</span>
            <NButton
              size="tiny"
              type="primary"
              ghost
              :disabled="!currentAgentUuid"
              :loading="creatingSession"
              @click="handleCreateSession"
            >
              {{ $t('page.ai.chat.newSession') }}
            </NButton>
          </div>
          <NSpin :show="sessionsLoading">
            <div class="flex flex-col gap-4px">
              <div
                v-for="session in sessions"
                :key="session.uuid"
                class="group cursor-pointer rounded-8px px-12px py-8px transition-colors"
                :class="
                  session.uuid === currentSessionUuid ? 'bg-[--n-color-embedded]' : 'hover:bg-[--n-color-embedded]'
                "
                @click="selectSession(session.uuid)"
              >
                <div class="flex items-center justify-between gap-4px">
                  <template v-if="renamingUuid === session.uuid">
                    <NInput
                      v-model:value="renameValue"
                      size="tiny"
                      @keyup.enter="confirmRename"
                      @blur="confirmRename"
                    />
                  </template>
                  <template v-else>
                    <span class="truncate text-13px">
                      {{ session.title }}
                      <NTag v-if="session.status !== 1" type="warning" size="tiny" class="ml-4px">
                        {{ $t('page.ai.chat.readOnly') }}
                      </NTag>
                    </span>
                    <NSpace :size="0" class="opacity-0 transition-opacity group-hover:opacity-100">
                      <NButton quaternary size="tiny" @click.stop="startRename(session)">
                        <icon-ic:round-edit class="text-icon" />
                      </NButton>
                      <NPopconfirm @positive-click="handleDeleteSession(session)">
                        <template #trigger>
                          <NButton quaternary size="tiny" type="error" @click.stop>
                            <icon-ic:round-delete class="text-icon" />
                          </NButton>
                        </template>
                        {{ $t('common.confirmDelete') }}
                      </NPopconfirm>
                    </NSpace>
                  </template>
                </div>
              </div>
              <NEmpty v-if="!sessions.length && !sessionsLoading" :description="$t('page.ai.chat.noSession')" />
            </div>
          </NSpin>
        </NCard>
      </NGi>

      <!-- 右侧: 对话区 (ZCode 风格: 内容流消息 + 吸底输入) -->
      <NGi span="4 m:3" class="h-full">
        <NCard
          :bordered="false"
          size="small"
          class="h-full card-wrapper"
          :content-style="{ display: 'flex', flexDirection: 'column', height: '100%', padding: '0' }"
        >
          <!-- 顶栏: 当前 Agent + 模型选择 -->
          <div class="flex items-center justify-between border-b border-gray-100 px-20px py-10px dark:border-gray-800">
            <div class="flex items-center gap-10px">
              <span class="text-15px font-medium">{{ currentAgent?.name || $t('page.ai.chat.title') }}</span>
              <NTag v-if="isSessionReadOnly" type="warning" size="small">{{ $t('page.ai.chat.readOnlyTip') }}</NTag>
            </div>
            <NSelect
              :value="currentModelCode || undefined"
              :options="modelOptions"
              size="small"
              class="w-240px"
              :placeholder="$t('page.ai.chat.selectModel')"
              @update:value="handleModelChange"
            />
          </div>

          <!-- 消息流 -->
          <div ref="messagesRef" class="chat-messages flex-1 overflow-y-auto px-16px py-16px">
            <NSpin :show="messagesLoading">
              <div class="mx-auto max-w-860px flex flex-col gap-24px">
                <template v-for="(msg, idx) in messages" :key="msg.id ?? `tmp-${idx}`">
                  <!-- user: 右侧气泡 -->
                  <div v-if="msg.role === 'user'" class="flex justify-end">
                    <div
                      class="user-bubble max-w-75% whitespace-pre-wrap break-words rounded-16px rounded-br-4px px-16px py-10px text-14px leading-relaxed"
                    >
                      {{ msg.text }}
                    </div>
                  </div>

                  <!-- assistant: ZCode 风格全宽内容流 (无气泡) -->
                  <div v-else class="flex flex-col gap-8px">
                    <!-- 思维链折叠面板 -->
                    <NCollapse v-if="msg.reasoning" class="reasoning-panel">
                      <NCollapseItem name="reasoning">
                        <template #header>
                          <span class="text-12px text-gray-400">{{ $t('page.ai.chat.reasoningTitle') }}</span>
                          <icon-ic:round-sync
                            v-if="msg.streaming && !msg.text"
                            class="ml-6px inline-block animate-spin text-12px text-gray-400"
                          />
                        </template>
                        <div class="reasoning-content text-13px text-gray-500 leading-relaxed dark:text-gray-400">
                          {{ msg.reasoning }}
                        </div>
                      </NCollapseItem>
                    </NCollapse>

                    <div class="assistant-content">
                      <template v-if="msg.text">
                        <div
                          v-if="looksLikeMarkdown(msg.text)"
                          class="md-render text-14px leading-relaxed"
                          @click="handleCopyClick"
                          v-html="renderMarkdown(msg.text)"
                        ></div>
                        <div v-else class="whitespace-pre-wrap break-words text-14px leading-relaxed">
                          {{ msg.text }}
                        </div>
                      </template>
                      <div
                        v-else-if="msg.streaming && !msg.reasoning"
                        class="flex items-center gap-6px text-13px text-gray-400"
                      >
                        <icon-ic:round-sync class="inline-block animate-spin" />
                        {{ $t('page.ai.chat.thinking') }}
                      </div>
                      <span v-if="msg.streaming && msg.text" class="type-caret" />
                    </div>

                    <div v-if="msg.failed" class="flex items-center gap-8px">
                      <NTag type="error" size="small">{{ $t('page.ai.chat.replyFailed') }}</NTag>
                      <NButton v-if="!generating" size="tiny" type="primary" ghost @click="handleRetry">
                        {{ $t('page.ai.chat.retry') }}
                      </NButton>
                    </div>
                  </div>
                </template>

                <NEmpty
                  v-if="!messages.length && !messagesLoading && currentSessionUuid"
                  :description="$t('page.ai.chat.emptyMessages')"
                />
                <NEmpty v-if="!currentSessionUuid" :description="$t('page.ai.chat.selectSession')" />
              </div>
            </NSpin>
          </div>

          <!-- 输入区 (吸底) -->
          <div class="border-t border-gray-100 px-16px py-12px dark:border-gray-800">
            <div class="mx-auto max-w-860px">
              <NInput
                v-model:value="inputText"
                type="textarea"
                :rows="3"
                :placeholder="isSessionReadOnly ? $t('page.ai.chat.readOnlyTip') : $t('page.ai.chat.inputPlaceholder')"
                :disabled="isSessionReadOnly"
                @keydown.enter.exact.prevent="handleSend"
              />
              <div class="mt-8px flex items-center justify-end gap-8px">
                <span class="mr-auto text-12px text-gray-400">{{ $t('page.ai.chat.modelEffectTip') }}</span>
                <NButton v-if="generating" size="small" type="warning" ghost @click="stopGenerating">
                  <template #icon><icon-ic:round-stop class="text-icon" /></template>
                  {{ $t('page.ai.chat.stop') }}
                </NButton>
                <NButton
                  type="primary"
                  size="small"
                  :disabled="isSessionReadOnly || !currentSessionUuid || !inputText.trim()"
                  :loading="generating"
                  @click="handleSend"
                >
                  <template #icon><icon-ic:round-send class="text-icon" /></template>
                  {{ $t('page.ai.chat.send') }}
                </NButton>
              </div>
            </div>
          </div>
        </NCard>
      </NGi>
    </NGrid>
  </div>
</template>

<style scoped>
/* ---------- 消息气泡 ---------- */
.user-bubble {
  background-color: rgb(var(--primary-color));
  color: #fff;
}

.assistant-content {
  padding-left: 4px;
}

/* 打字机光标 */
.type-caret {
  display: inline-block;
  width: 2px;
  height: 1em;
  margin-left: 2px;
  vertical-align: text-bottom;
  background-color: currentColor;
  animation: caret-blink 0.9s step-end infinite;
}

@keyframes caret-blink {
  50% {
    opacity: 0;
  }
}

/* ---------- 思维链折叠面板 ---------- */
.reasoning-panel :deep(.n-collapse-item__header) {
  height: 28px;
}

.reasoning-content {
  padding: 8px 12px;
  white-space: pre-wrap;
  background-color: rgba(128, 128, 128, 0.06);
  border-left: 2px solid rgba(128, 128, 128, 0.25);
  border-radius: 4px;
}

/* ---------- Markdown 渲染 ---------- */
.md-render :deep(p) {
  margin: 0 0 8px;
}

.md-render :deep(p:last-child) {
  margin-bottom: 0;
}

.md-render :deep(h1),
.md-render :deep(h2),
.md-render :deep(h3),
.md-render :deep(h4) {
  margin: 16px 0 8px;
  font-weight: 600;
  line-height: 1.4;
}

.md-render :deep(h1) {
  font-size: 1.25em;
}

.md-render :deep(h2) {
  font-size: 1.15em;
}

.md-render :deep(ul),
.md-render :deep(ol) {
  margin: 8px 0;
  padding-left: 24px;
}

.md-render :deep(li) {
  margin: 4px 0;
}

.md-render :deep(blockquote) {
  margin: 8px 0;
  padding: 4px 12px;
  border-left: 3px solid rgb(var(--primary-color));
  background-color: rgba(128, 128, 128, 0.06);
  color: var(--n-text-color-muted, #666);
}

.md-render :deep(table) {
  margin: 8px 0;
  border-collapse: collapse;
  width: 100%;
}

.md-render :deep(th),
.md-render :deep(td) {
  padding: 6px 12px;
  border: 1px solid rgba(128, 128, 128, 0.25);
  text-align: left;
}

.md-render :deep(th) {
  background-color: rgba(128, 128, 128, 0.08);
  font-weight: 600;
}

.md-render :deep(code:not(.hljs)) {
  padding: 2px 6px;
  border-radius: 4px;
  font-size: 0.9em;
  background-color: rgba(128, 128, 128, 0.12);
}

/* 代码块容器 */
.md-render :deep(.md-code-block) {
  margin: 10px 0;
  overflow: hidden;
  border: 1px solid rgba(128, 128, 128, 0.2);
  border-radius: 8px;
}

.md-render :deep(.md-code-header) {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 6px 12px;
  font-size: 12px;
  color: var(--n-text-color-muted, #888);
  background-color: rgba(128, 128, 128, 0.08);
}

.md-render :deep(.md-code-copy) {
  color: inherit;
  cursor: pointer;
  background: none;
  border: none;
  font-size: 12px;
}

.md-render :deep(.md-code-copy:hover) {
  color: rgb(var(--primary-color));
}

.md-render :deep(.md-code-block pre) {
  margin: 0;
  padding: 12px;
  overflow-x: auto;
}

.md-render :deep(.md-code-block code.hljs) {
  padding: 0;
  background: transparent;
}
</style>
