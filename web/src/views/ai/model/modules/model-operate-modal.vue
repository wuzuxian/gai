<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue';
import { useLoading } from '@sa/hooks';
import { $t } from '@/locales';
import { useFormRules, useNaiveForm } from '@/hooks/common/form';
import { CreateModel, UpdateModel } from '@/service/api';
import {
  aiStatusOptions,
  aiSupportOptions,
  getProtocolOptions,
  isJsonObjectString,
  normalizeJsonObjectString
} from '../../shared';

defineOptions({
  name: 'ModelOperateModal'
});

interface Props {
  operateType: NaiveUI.TableOperateType;
  rowData?: Api.Ai.ModelRecord | null;
  providerOptions: CommonType.Option<number>[];
  providerDriverMap: Record<number, Api.Ai.Driver>;
}

const props = defineProps<Props>();

interface Emits {
  (e: 'submitted'): void;
}

const emit = defineEmits<Emits>();

const visible = defineModel<boolean>('visible', {
  default: false
});

const { formRef, validate, restoreValidation } = useNaiveForm();
const { defaultRequiredRule } = useFormRules();
const { loading: confirmLoading, startLoading, endLoading } = useLoading();

const title = computed(() =>
  props.operateType === 'add' ? $t('page.ai.model.form.createTitle') : $t('page.ai.model.form.editTitle')
);

type Model = {
  providerId: number | null;
  code: string;
  name: string;
  modelName: string;
  apiProtocol: Api.Ai.ApiProtocol;
  contextWindow: number;
  maxOutputTokens: number;
  supportFunctionCall: number;
  supportThinking: number;
  supportVision: number;
  supportPrefixCache: number;
  serverTools: string[];
  temperature: number;
  topP: number;
  modelOptions: string;
  status: number;
};

const model: Model = reactive(createDefaultModel());

function createDefaultModel(): Model {
  return {
    providerId: null,
    code: '',
    name: '',
    modelName: '',
    apiProtocol: 'default',
    contextWindow: 32768,
    maxOutputTokens: 0,
    supportFunctionCall: 1,
    supportThinking: 0,
    supportVision: 0,
    supportPrefixCache: 0,
    serverTools: [],
    temperature: -1,
    topP: -1,
    modelOptions: '{}',
    status: 1
  };
}

const serverToolsInput = ref('');

const selectedDriver = computed<Api.Ai.Driver | undefined>(() => {
  if (model.providerId === null) {
    return undefined;
  }
  return props.providerDriverMap[model.providerId];
});

const protocolOptions = computed(() => getProtocolOptions(selectedDriver.value));

type RuleKey = Extract<
  keyof Model,
  'providerId' | 'code' | 'name' | 'modelName' | 'apiProtocol' | 'contextWindow' | 'temperature' | 'topP'
>;

const rules: Record<RuleKey, App.Global.FormRule> = {
  providerId: defaultRequiredRule,
  code: defaultRequiredRule,
  name: defaultRequiredRule,
  modelName: defaultRequiredRule,
  apiProtocol: defaultRequiredRule,
  contextWindow: {
    required: true,
    type: 'number',
    trigger: 'change',
    validator: (_rule, value) => {
      if (!value || value <= 0) {
        return new Error($t('page.ai.model.form.contextWindowPositive'));
      }
      return true;
    }
  },
  temperature: {
    validator: (_rule, value) => {
      if (value !== -1 && (value < 0 || value > 2)) {
        return new Error($t('page.ai.model.form.temperatureInvalid'));
      }
      return true;
    },
    trigger: 'change'
  },
  topP: {
    validator: (_rule, value) => {
      if (value !== -1 && (value < 0 || value > 1)) {
        return new Error($t('page.ai.model.form.topPInvalid'));
      }
      return true;
    },
    trigger: 'change'
  }
};

const modelOptionsRule: App.Global.FormRule = {
  validator: (_rule, value) => {
    if (!isJsonObjectString(value || '')) {
      return new Error($t('page.ai.model.form.invalidJsonObject'));
    }
    return true;
  },
  trigger: ['blur', 'input']
};

const isEdit = computed(() => props.operateType === 'edit');

function handleInitModel() {
  Object.assign(model, createDefaultModel());

  if (props.operateType === 'edit' && props.rowData) {
    Object.assign(model, {
      providerId: props.rowData.providerId,
      code: props.rowData.code,
      name: props.rowData.name,
      modelName: props.rowData.modelName,
      apiProtocol: props.rowData.apiProtocol,
      contextWindow: props.rowData.contextWindow,
      maxOutputTokens: props.rowData.maxOutputTokens,
      supportFunctionCall: props.rowData.supportFunctionCall,
      supportThinking: props.rowData.supportThinking,
      supportVision: props.rowData.supportVision,
      supportPrefixCache: props.rowData.supportPrefixCache,
      serverTools: [...(props.rowData.serverTools || [])],
      temperature: props.rowData.temperature,
      topP: props.rowData.topP,
      modelOptions: props.rowData.modelOptions || '{}',
      status: props.rowData.status
    });
    serverToolsInput.value = (props.rowData.serverTools || []).join(',');
  } else {
    serverToolsInput.value = '';
    // 新增时默认选中第一个模型组并匹配其协议
    const firstProvider = props.providerOptions[0];
    if (firstProvider) {
      model.providerId = firstProvider.value;
      const options = getProtocolOptions(props.providerDriverMap[firstProvider.value]);
      model.apiProtocol = options[0]?.value || 'default';
    }
  }
}

watch(
  () => model.providerId,
  providerId => {
    if (providerId === null) return;
    const options = getProtocolOptions(props.providerDriverMap[providerId]);
    if (!options.some(item => item.value === model.apiProtocol)) {
      model.apiProtocol = options[0]?.value || 'default';
    }
  }
);

function closeModal() {
  visible.value = false;
}

function parseServerTools() {
  return serverToolsInput.value
    .split(',')
    .map(item => item.trim())
    .filter(Boolean);
}

async function handleSubmit() {
  await validate();

  const payload = {
    providerId: model.providerId!,
    name: model.name,
    modelName: model.modelName,
    apiProtocol: model.apiProtocol,
    contextWindow: model.contextWindow,
    maxOutputTokens: model.maxOutputTokens,
    supportFunctionCall: model.supportFunctionCall,
    supportThinking: model.supportThinking,
    supportVision: model.supportVision,
    supportPrefixCache: model.supportPrefixCache,
    serverTools: parseServerTools(),
    temperature: model.temperature,
    topP: model.topP,
    modelOptions: normalizeJsonObjectString(model.modelOptions),
    status: model.status
  };

  startLoading();
  const { error } = isEdit.value
    ? await UpdateModel({ id: props.rowData!.id, ...payload })
    : await CreateModel({ code: model.code, ...payload });
  endLoading();

  if (!error) {
    window.$message?.success(isEdit.value ? $t('common.updateSuccess') : $t('common.addSuccess'));
    closeModal();
    emit('submitted');
  }
}

watch(visible, () => {
  if (visible.value) {
    handleInitModel();
    restoreValidation();
  }
});
</script>

<template>
  <NModal v-model:show="visible" :title="title" preset="card" class="w-780px">
    <NScrollbar class="h-560px pr-20px">
      <NForm
        ref="formRef"
        :model="model"
        :rules="{ ...rules, modelOptions: modelOptionsRule }"
        label-placement="left"
        :label-width="120"
      >
        <NGrid responsive="screen" item-responsive>
          <NFormItemGi span="24 m:12" :label="$t('page.ai.model.form.provider')" path="providerId">
            <NSelect
              v-model:value="model.providerId"
              :options="providerOptions"
              :placeholder="$t('page.ai.model.form.providerPlaceholder')"
              filterable
            />
          </NFormItemGi>
          <NFormItemGi span="24 m:12" :label="$t('page.ai.model.form.code')" path="code">
            <NInput
              v-model:value="model.code"
              :disabled="isEdit"
              :placeholder="$t('page.ai.model.form.codePlaceholder')"
            />
          </NFormItemGi>
          <NFormItemGi span="24 m:12" :label="$t('page.ai.model.form.name')" path="name">
            <NInput v-model:value="model.name" :placeholder="$t('page.ai.model.form.namePlaceholder')" />
          </NFormItemGi>
          <NFormItemGi span="24 m:12" :label="$t('page.ai.model.form.modelName')" path="modelName">
            <NInput v-model:value="model.modelName" :placeholder="$t('page.ai.model.form.modelNamePlaceholder')" />
          </NFormItemGi>
          <NFormItemGi span="24 m:12" :label="$t('page.ai.model.form.protocol')" path="apiProtocol">
            <NSelect
              v-model:value="model.apiProtocol"
              :options="protocolOptions"
              :placeholder="$t('page.ai.model.form.protocolPlaceholder')"
            />
          </NFormItemGi>
          <NFormItemGi span="24 m:12" :label="$t('page.ai.model.form.contextWindow')" path="contextWindow">
            <NInputNumber v-model:value="model.contextWindow" class="w-full" :min="1" />
          </NFormItemGi>
          <NFormItemGi span="24 m:12" :label="$t('page.ai.model.form.maxOutputTokens')" path="maxOutputTokens">
            <NInputNumber
              v-model:value="model.maxOutputTokens"
              class="w-full"
              :min="0"
              :placeholder="$t('page.ai.model.form.maxOutputTokensPlaceholder')"
            />
          </NFormItemGi>
          <NFormItemGi span="24 m:12" :label="$t('page.ai.model.form.function')" path="supportFunctionCall">
            <NRadioGroup v-model:value="model.supportFunctionCall">
              <NRadio v-for="item in aiSupportOptions" :key="item.value" :value="item.value" :label="item.label" />
            </NRadioGroup>
          </NFormItemGi>
          <NFormItemGi span="24 m:12" :label="$t('page.ai.model.form.thinking')" path="supportThinking">
            <NRadioGroup v-model:value="model.supportThinking">
              <NRadio v-for="item in aiSupportOptions" :key="item.value" :value="item.value" :label="item.label" />
            </NRadioGroup>
          </NFormItemGi>
          <NFormItemGi span="24 m:12" :label="$t('page.ai.model.form.vision')" path="supportVision">
            <NRadioGroup v-model:value="model.supportVision">
              <NRadio v-for="item in aiSupportOptions" :key="item.value" :value="item.value" :label="item.label" />
            </NRadioGroup>
          </NFormItemGi>
          <NFormItemGi span="24 m:12" :label="$t('page.ai.model.form.prefixCache')" path="supportPrefixCache">
            <NRadioGroup v-model:value="model.supportPrefixCache">
              <NRadio v-for="item in aiSupportOptions" :key="item.value" :value="item.value" :label="item.label" />
            </NRadioGroup>
          </NFormItemGi>
          <NFormItemGi span="24 m:12" :label="$t('page.ai.model.form.temperature')" path="temperature">
            <NInputNumber
              v-model:value="model.temperature"
              class="w-full"
              :step="0.1"
              :placeholder="$t('page.ai.model.form.temperaturePlaceholder')"
            />
          </NFormItemGi>
          <NFormItemGi span="24 m:12" :label="$t('page.ai.model.form.topP')" path="topP">
            <NInputNumber
              v-model:value="model.topP"
              class="w-full"
              :step="0.1"
              :placeholder="$t('page.ai.model.form.temperaturePlaceholder')"
            />
          </NFormItemGi>
          <NFormItemGi span="24 m:12" :label="$t('page.ai.model.form.status')" path="status">
            <NRadioGroup v-model:value="model.status">
              <NRadio v-for="item in aiStatusOptions" :key="item.value" :value="item.value" :label="item.label" />
            </NRadioGroup>
          </NFormItemGi>
          <NFormItemGi span="24" :label="$t('page.ai.model.form.serverTools')" path="serverTools">
            <NInput v-model:value="serverToolsInput" :placeholder="$t('page.ai.model.form.serverToolsPlaceholder')" />
          </NFormItemGi>
          <NFormItemGi span="24" :label="$t('page.ai.model.form.modelOptions')" path="modelOptions">
            <NInput
              v-model:value="model.modelOptions"
              type="textarea"
              :autosize="{ minRows: 2, maxRows: 6 }"
              :placeholder="$t('page.ai.model.form.modelOptionsPlaceholder')"
            />
          </NFormItemGi>
        </NGrid>
      </NForm>
    </NScrollbar>
    <template #footer>
      <NSpace :size="16" justify="end">
        <NButton @click="closeModal">{{ $t('common.cancel') }}</NButton>
        <NButton type="primary" :loading="confirmLoading" @click="handleSubmit">{{ $t('common.confirm') }}</NButton>
      </NSpace>
    </template>
  </NModal>
</template>

<style scoped></style>
