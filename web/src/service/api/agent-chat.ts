import { getServiceBaseURL } from '@/utils/service';
import { getAuthorization } from '@/service/request/shared';

/** SSE 事件处理回调 */
interface AgentChatHandlers {
  /** 增量文本 */
  onDelta: (content: string) => void;
  /** 思维链增量 (仅深度思考模型输出) */
  onReasoning: (reasoning: string) => void;
  /** 结束 */
  onDone: (messageId: number) => void;
  /** 错误 */
  onError: (message: string) => void;
}

/** 对话请求参数 */
interface AgentChatOptions {
  /** 会话 UUID */
  sessionUuid: string;
  /** 用户消息 */
  message: string;
  /** 模型 code (可选, 传入即切换会话模型) */
  modelCode?: string;
  /** 事件回调 */
  handlers: AgentChatHandlers;
}

/**
 * 智能体对话 SSE 流式请求 (POST + fetch ReadableStream, 原生 EventSource 仅支持 GET)
 *
 * 事件协议 (docs/需求文档/智能体管理/2.接口定义.md 附录 B):
 *
 * - delta: 增量文本 { content }
 * - reasoning: 思维链增量 { reasoning } (深度思考模型)
 * - done: 结束 { messageId }
 * - error: 错误 { message }
 *
 * @returns AbortController (可中断流)
 */
export function streamAgentChat(options: AgentChatOptions) {
  const { sessionUuid, message, modelCode, handlers } = options;
  const isHttpProxy = import.meta.env.DEV && import.meta.env.VITE_HTTP_PROXY === 'Y';
  const { baseURL } = getServiceBaseURL(import.meta.env, isHttpProxy);
  const controller = new AbortController();

  (async () => {
    try {
      const response = await fetch(`${baseURL}/api/v1/ai/sessions/${sessionUuid}/chat`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          Authorization: getAuthorization() || ''
        },
        body: JSON.stringify({ message, modelCode }),
        signal: controller.signal
      });

      if (!response.ok) {
        handlers.onError(await resolveErrorMessage(response));
        return;
      }
      await consumeEventStream(response, handlers);
    } catch (err) {
      if ((err as Error).name !== 'AbortError') {
        handlers.onError((err as Error).message || 'network error');
      }
    }
  })();

  return controller;
}

/** 同步阶段错误: 从 JSON 错误响应中解析 msg (400/403/404/409/429...) */
async function resolveErrorMessage(response: Response) {
  let msg = `HTTP ${response.status}`;
  try {
    const body = await response.json();
    msg = body?.msg || body?.error || msg;
  } catch {
    // 保留默认错误信息
  }
  return msg;
}

/** 解析 SSE 流: 按 "\n\n" 分帧, 每帧 "data: <json>", 逐事件分发到 handlers */
async function consumeEventStream(response: Response, handlers: AgentChatHandlers) {
  const reader = response.body?.getReader();
  if (!reader) {
    handlers.onError('stream not supported');
    return;
  }
  const decoder = new TextDecoder();
  let buffer = '';

  for (;;) {
    // 流式读取必须按帧顺序逐个 await
    // eslint-disable-next-line no-await-in-loop
    const { done, value } = await reader.read();
    if (done) break;
    buffer += decoder.decode(value, { stream: true });

    let idx: number;
    // eslint-disable-next-line no-cond-assign
    while ((idx = buffer.indexOf('\n\n')) >= 0) {
      const frame = buffer.slice(0, idx);
      buffer = buffer.slice(idx + 2);
      for (const line of frame.split('\n')) {
        if (line.startsWith('data: ')) {
          dispatchEvent(line.slice(6), handlers);
        }
      }
    }
  }
}

/** 单个 SSE 事件 JSON -> 分发到对应回调 (损坏帧静默跳过) */
function dispatchEvent(raw: string, handlers: AgentChatHandlers) {
  try {
    const event = JSON.parse(raw) as Api.Ai.ChatEvent;
    switch (event.type) {
      case 'delta':
        handlers.onDelta(event.content || '');
        break;
      case 'reasoning':
        handlers.onReasoning(event.reasoning || '');
        break;
      case 'done':
        handlers.onDone(event.messageId || 0);
        break;
      case 'error':
        handlers.onError(event.message || 'unknown error');
        break;
      default:
        break;
    }
  } catch {
    // 跳过损坏帧
  }
}
