<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue';
import { useLoading } from '@sa/hooks';
import { $t } from '@/locales';
import { useFormRules, useNaiveForm } from '@/hooks/common/form';
import { CreateAgent, GetAvailableModels, UpdateAgent } from '@/service/api';

defineOptions({
  name: 'AgentOperateModal'
});

interface Props {
  operateType: NaiveUI.TableOperateType;
  rowData?: Api.Ai.AiAgentRecord | null;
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
  props.operateType === 'add' ? $t('page.ai.agent.form.createTitle') : $t('page.ai.agent.form.editTitle')
);

type Model = {
  name: string;
  description: string;
  systemPrompt: string;
  icon: string;
  defaultModelCode: string | null;
};

const model: Model = reactive(createDefaultModel());

function createDefaultModel(): Model {
  return {
    name: '',
    description: '',
    systemPrompt: '',
    icon: '',
    defaultModelCode: null
  };
}

type RuleKey = Extract<keyof Model, 'name' | 'systemPrompt'>;

const rules: Record<RuleKey, App.Global.FormRule> = {
  name: defaultRequiredRule,
  systemPrompt: defaultRequiredRule
};

const isEdit = computed(() => props.operateType === 'edit');

// 可用模型下拉 (定义时只能绑定管理端已配置且当前用户可用的模型)
const modelOptions = ref<CommonType.Option<string>[]>([]);
const modelsLoading = ref(false);

async function loadModelOptions() {
  modelsLoading.value = true;
  const { error, data } = await GetAvailableModels();
  modelsLoading.value = false;
  if (!error && data) {
    modelOptions.value = (data.models || [])
      .filter(m => m.isAvailable === 1)
      .map(m => ({ label: `${m.modelName} (${m.modelCode})`, value: m.modelCode }));
  }
}

function handleInitModel() {
  Object.assign(model, createDefaultModel());

  if (props.operateType === 'edit' && props.rowData) {
    Object.assign(model, {
      name: props.rowData.name,
      description: props.rowData.description,
      systemPrompt: props.rowData.systemPrompt,
      icon: props.rowData.icon,
      defaultModelCode: props.rowData.defaultModelCode || null
    });
  }
}

function closeModal() {
  visible.value = false;
}

async function handleSubmit() {
  await validate();

  const payload = {
    name: model.name,
    description: model.description,
    systemPrompt: model.systemPrompt,
    icon: model.icon,
    defaultModelCode: model.defaultModelCode || ''
  };

  startLoading();
  const { error } = isEdit.value
    ? await UpdateAgent({ uuid: props.rowData!.uuid, ...payload })
    : await CreateAgent(payload);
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
    loadModelOptions();
  }
});
</script>

<template>
  <NModal v-model:show="visible" :title="title" preset="card" class="w-640px">
    <NScrollbar class="h-480px pr-20px">
      <NForm ref="formRef" :model="model" :rules="rules" label-placement="left" :label-width="100">
        <NFormItem :label="$t('page.ai.agent.form.name')" path="name">
          <NInput v-model:value="model.name" :placeholder="$t('page.ai.agent.form.namePlaceholder')" />
        </NFormItem>
        <NFormItem :label="$t('page.ai.agent.form.description')" path="description">
          <NInput
            v-model:value="model.description"
            type="textarea"
            :rows="2"
            :placeholder="$t('page.ai.agent.form.descriptionPlaceholder')"
          />
        </NFormItem>
        <NFormItem :label="$t('page.ai.agent.form.systemPrompt')" path="systemPrompt">
          <NInput
            v-model:value="model.systemPrompt"
            type="textarea"
            :rows="8"
            :placeholder="$t('page.ai.agent.form.systemPromptPlaceholder')"
          />
        </NFormItem>
        <NFormItem :label="$t('page.ai.agent.form.icon')" path="icon">
          <NInput v-model:value="model.icon" :placeholder="$t('page.ai.agent.form.iconPlaceholder')" />
        </NFormItem>
        <NFormItem :label="$t('page.ai.agent.form.defaultModel')" path="defaultModelCode">
          <NSelect
            v-model:value="model.defaultModelCode"
            :options="modelOptions"
            :loading="modelsLoading"
            :placeholder="$t('page.ai.agent.form.defaultModelPlaceholder')"
            clearable
          />
        </NFormItem>
      </NForm>
    </NScrollbar>
    <template #footer>
      <NSpace justify="end" :size="16">
        <NButton @click="closeModal">{{ $t('common.cancel') }}</NButton>
        <NButton type="primary" :loading="confirmLoading" @click="handleSubmit">{{ $t('common.confirm') }}</NButton>
      </NSpace>
    </template>
  </NModal>
</template>

<style scoped></style>
