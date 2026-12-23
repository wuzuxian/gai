import { computed } from 'vue';
import { $t } from '@/locales';

export const aiDriverOptions: CommonType.Option<Api.Ai.Driver>[] = [
  { label: 'Ark', value: 'ark' },
  { label: 'Claude', value: 'claude' },
  { label: 'DeepSeek', value: 'deepseek' },
  { label: 'Gemini', value: 'gemini' },
  { label: 'OpenAI', value: 'openai' },
  { label: 'Qwen', value: 'qwen' }
];

export const aiStatusOptions = computed<CommonType.Option<number>[]>(() => [
  { label: $t('page.ai.common.enable'), value: 1 },
  { label: $t('page.ai.common.disable'), value: 0 }
]);

export const aiSupportOptions = computed<CommonType.Option<number>[]>(() => [
  { label: $t('page.ai.common.supported'), value: 1 },
  { label: $t('page.ai.common.unsupported'), value: 0 }
]);

export const aiResetPolicyOptions = computed<CommonType.Option<Api.Ai.ResetPolicy>[]>(() => [
  { label: $t('page.ai.common.resetPolicy.never'), value: 'never' },
  { label: $t('page.ai.common.resetPolicy.monthly'), value: 'monthly' },
  { label: $t('page.ai.common.resetPolicy.daily'), value: 'daily' }
]);

export const aiSubjectTypeOptions = computed<CommonType.Option<Api.Ai.SubjectType>[]>(() => [
  { label: $t('page.ai.common.subjectType.role'), value: 'role' },
  { label: $t('page.ai.common.subjectType.user'), value: 'user' }
]);

export const aiTargetTypeOptions = computed<CommonType.Option<Api.Ai.TargetType>[]>(() => [
  { label: $t('page.ai.common.targetType.provider'), value: 'provider' },
  { label: $t('page.ai.common.targetType.model'), value: 'model' }
]);

export const aiCallStatusOptions = computed<CommonType.Option<Api.Ai.CallStatus>[]>(() => [
  { label: $t('page.ai.common.callStatus.success'), value: 'success' },
  { label: $t('page.ai.common.callStatus.failed'), value: 'failed' },
  { label: $t('page.ai.common.callStatus.quotaExceeded'), value: 'quota_exceeded' }
]);

export const aiStreamOptions = computed<CommonType.Option<number>[]>(() => [
  { label: $t('page.ai.common.stream.streaming'), value: 1 },
  { label: $t('page.ai.common.stream.sync'), value: 0 }
]);

export const aiProtocolOptions = computed<CommonType.Option<Api.Ai.ApiProtocol>[]>(() => [
  { label: $t('page.ai.common.protocol.default'), value: 'default' },
  { label: $t('page.ai.common.protocol.responses'), value: 'responses' },
  { label: $t('page.ai.common.protocol.chat'), value: 'chat' }
]);

const driverProtocolMap: Record<Api.Ai.Driver, Api.Ai.ApiProtocol[]> = {
  ark: ['default', 'responses'],
  claude: ['default'],
  deepseek: ['default'],
  gemini: ['default'],
  openai: ['responses', 'chat'],
  qwen: ['default']
};

/** 获取指定 driver 允许的 apiProtocol 列表 */
export function getProtocolOptions(driver?: Api.Ai.Driver) {
  const protocols = driver ? driverProtocolMap[driver] : ['default', 'responses', 'chat'];
  return aiProtocolOptions.value.filter(item => (protocols as string[]).includes(item.value));
}

/** 校验字符串是否为合法的 JSON 对象 */
export function isJsonObjectString(value: string) {
  if (!value.trim()) {
    return true;
  }
  try {
    const parsed = JSON.parse(value);
    return Boolean(parsed) && typeof parsed === 'object' && !Array.isArray(parsed);
  } catch {
    return false;
  }
}

/** 规范化 JSON 对象字符串，空字符串按 {} 处理 */
export function normalizeJsonObjectString(value: string) {
  if (!value.trim()) {
    return '{}';
  }
  return JSON.stringify(JSON.parse(value));
}

/** 校验时间格式 yyyy-MM-dd HH:mm:ss */
export function isValidDateTime(value: string) {
  if (!value) {
    return true;
  }
  if (!/^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}$/.test(value)) {
    return false;
  }
  const date = new Date(value.replace(' ', 'T'));
  return !Number.isNaN(date.getTime());
}

/** 格式化百万 Token 数，-1 表示不限制 */
export function formatMillionTokens(value: number) {
  if (value < 0) {
    return $t('page.ai.common.unlimited');
  }
  return `${value} M`;
}

/** 格式化剩余额度 */
export function formatRemainingMillionTokens(quota: number, used: number) {
  if (quota < 0) {
    return $t('page.ai.common.unlimited');
  }
  const remaining = Math.max(quota - used, 0);
  return `${Number(remaining.toFixed(4))} M`;
}

export function formatResetPolicy(policy: string) {
  const map: Record<string, string> = {
    never: $t('page.ai.common.resetPolicy.never'),
    monthly: $t('page.ai.common.resetPolicy.monthly'),
    daily: $t('page.ai.common.resetPolicy.daily')
  };
  return map[policy] || policy;
}

export function formatSubjectType(type: string) {
  const map: Record<string, string> = {
    role: $t('page.ai.common.subjectType.role'),
    user: $t('page.ai.common.subjectType.user')
  };
  return map[type] || type;
}

export function formatTargetType(type: string) {
  const map: Record<string, string> = {
    provider: $t('page.ai.common.targetType.provider'),
    model: $t('page.ai.common.targetType.model')
  };
  return map[type] || type;
}
