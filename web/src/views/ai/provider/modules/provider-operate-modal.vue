<script setup lang="ts">
import { computed, reactive, watch } from 'vue';
import { useLoading } from '@sa/hooks';
import { $t } from '@/locales';
import { useFormRules, useNaiveForm } from '@/hooks/common/form';
import { CreateProvider, UpdateProvider } from '@/service/api';
import { aiDriverOptions, aiStatusOptions, isJsonObjectString, normalizeJsonObjectString } from '../../shared';

defineOptions({
  name: 'ProviderOperateModal'
});

interface Props {
  operateType: NaiveUI.TableOperateType;
  rowData?: Api.Ai.ProviderRecord | null;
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
  props.operateType === 'add' ? $t('page.ai.provider.form.createTitle') : $t('page.ai.provider.form.editTitle')
);

type Model = {
  code: string;
  name: string;
  driver: Api.Ai.Driver;
  baseUrl: string;
  apiKey: string;
  extraAuth: string;
  timeoutSec: number;
  customHeaders: string;
  providerOptions: string;
  status: number;
};

const model: Model = reactive(createDefaultModel());

function createDefaultModel(): Model {
  return {
    code: '',
    name: '',
    driver: 'ark',
    baseUrl: '',
    apiKey: '',
    extraAuth: '{}',
    timeoutSec: 60,
    customHeaders: '{}',
    providerOptions: '{}',
    status: 1
  };
}

type RuleKey = Extract<keyof Model, 'code' | 'name' | 'driver' | 'timeoutSec'>;

const rules: Record<RuleKey, App.Global.FormRule> = {
  code: defaultRequiredRule,
  name: defaultRequiredRule,
  driver: defaultRequiredRule,
  timeoutSec: {
    required: true,
    type: 'number',
    min: 1,
    trigger: 'change',
    validator: (_rule, value) => {
      if (!value || value <= 0) {
        return new Error($t('page.ai.provider.form.timeoutPositive'));
      }
      return true;
    }
  }
};

const jsonFieldRules: Partial<Record<'extraAuth' | 'customHeaders' | 'providerOptions', App.Global.FormRule>> = {
  extraAuth: {
    validator: (_rule, value) => {
      if (!isJsonObjectString(value || '')) {
        return new Error($t('page.ai.provider.form.invalidJsonObject'));
      }
      return true;
    },
    trigger: ['blur', 'input']
  },
  customHeaders: {
    validator: (_rule, value) => {
      if (!isJsonObjectString(value || '')) {
        return new Error($t('page.ai.provider.form.invalidJsonObject'));
      }
      return true;
    },
    trigger: ['blur', 'input']
  },
  providerOptions: {
    validator: (_rule, value) => {
      if (!isJsonObjectString(value || '')) {
        return new Error($t('page.ai.provider.form.invalidJsonObject'));
      }
      return true;
    },
    trigger: ['blur', 'input']
  }
};

const isEdit = computed(() => props.operateType === 'edit');

function handleInitModel() {
  Object.assign(model, createDefaultModel());

  if (props.operateType === 'edit' && props.rowData) {
    Object.assign(model, {
      code: props.rowData.code,
      name: props.rowData.name,
      driver: props.rowData.driver,
      baseUrl: props.rowData.baseUrl,
      apiKey: props.rowData.apiKey,
      extraAuth: props.rowData.extraAuth || '{}',
      timeoutSec: props.rowData.timeoutSec,
      customHeaders: props.rowData.customHeaders || '{}',
      providerOptions: props.rowData.providerOptions || '{}',
      status: props.rowData.status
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
    baseUrl: model.baseUrl,
    apiKey: model.apiKey,
    extraAuth: normalizeJsonObjectString(model.extraAuth),
    timeoutSec: model.timeoutSec,
    customHeaders: normalizeJsonObjectString(model.customHeaders),
    providerOptions: normalizeJsonObjectString(model.providerOptions),
    status: model.status
  };

  startLoading();
  const { error } = isEdit.value
    ? await UpdateProvider({ id: props.rowData!.id, ...payload })
    : await CreateProvider({ code: model.code, driver: model.driver, ...payload });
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
  <NModal v-model:show="visible" :title="title" preset="card" class="w-700px">
    <NScrollbar class="h-520px pr-20px">
      <NForm
        ref="formRef"
        :model="model"
        :rules="{ ...rules, ...jsonFieldRules }"
        label-placement="left"
        :label-width="110"
      >
        <NGrid responsive="screen" item-responsive>
          <NFormItemGi span="24 m:12" :label="$t('page.ai.provider.form.code')" path="code">
            <NInput
              v-model:value="model.code"
              :disabled="isEdit"
              :placeholder="$t('page.ai.provider.form.codePlaceholder')"
            />
          </NFormItemGi>
          <NFormItemGi span="24 m:12" :label="$t('page.ai.provider.form.name')" path="name">
            <NInput v-model:value="model.name" :placeholder="$t('page.ai.provider.form.namePlaceholder')" />
          </NFormItemGi>
          <NFormItemGi span="24 m:12" :label="$t('page.ai.provider.form.driver')" path="driver">
            <NSelect
              v-model:value="model.driver"
              :options="aiDriverOptions"
              :disabled="isEdit"
              :placeholder="$t('page.ai.provider.form.driverPlaceholder')"
            />
          </NFormItemGi>
          <NFormItemGi span="24 m:12" :label="$t('page.ai.provider.form.baseUrl')" path="baseUrl">
            <NInput v-model:value="model.baseUrl" :placeholder="$t('page.ai.provider.form.baseUrlPlaceholder')" />
          </NFormItemGi>
          <NFormItemGi span="24 m:12" :label="$t('page.ai.provider.form.apiKey')" path="apiKey">
            <NInput
              v-model:value="model.apiKey"
              type="password"
              show-password-on="click"
              :placeholder="
                isEdit
                  ? $t('page.ai.provider.form.apiKeyEditPlaceholder')
                  : $t('page.ai.provider.form.apiKeyPlaceholder')
              "
            />
          </NFormItemGi>
          <NFormItemGi span="24 m:12" :label="$t('page.ai.provider.form.timeoutSec')" path="timeoutSec">
            <NInputNumber
              v-model:value="model.timeoutSec"
              class="w-full"
              :min="1"
              :placeholder="$t('page.ai.provider.form.timeoutSecPlaceholder')"
            />
          </NFormItemGi>
          <NFormItemGi span="24 m:12" :label="$t('page.ai.provider.form.status')" path="status">
            <NRadioGroup v-model:value="model.status">
              <NRadio v-for="item in aiStatusOptions" :key="item.value" :value="item.value" :label="item.label" />
            </NRadioGroup>
          </NFormItemGi>
          <NFormItemGi span="24" :label="$t('page.ai.provider.form.extraAuth')" path="extraAuth">
            <NInput
              v-model:value="model.extraAuth"
              type="textarea"
              :autosize="{ minRows: 2, maxRows: 5 }"
              :placeholder="$t('page.ai.provider.form.extraAuthPlaceholder')"
            />
          </NFormItemGi>
          <NFormItemGi span="24" :label="$t('page.ai.provider.form.customHeaders')" path="customHeaders">
            <NInput
              v-model:value="model.customHeaders"
              type="textarea"
              :autosize="{ minRows: 2, maxRows: 5 }"
              :placeholder="$t('page.ai.provider.form.customHeadersPlaceholder')"
            />
          </NFormItemGi>
          <NFormItemGi span="24" :label="$t('page.ai.provider.form.providerOptions')" path="providerOptions">
            <NInput
              v-model:value="model.providerOptions"
              type="textarea"
              :autosize="{ minRows: 2, maxRows: 6 }"
              :placeholder="$t('page.ai.provider.form.providerOptionsPlaceholder')"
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
