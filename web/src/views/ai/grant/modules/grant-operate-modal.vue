<script setup lang="ts">
import { computed, reactive, watch } from 'vue';
import { useLoading } from '@sa/hooks';
import { $t } from '@/locales';
import { useFormRules, useNaiveForm } from '@/hooks/common/form';
import { CreateGrant, UpdateGrant } from '@/service/api';
import {
  aiResetPolicyOptions,
  aiSubjectTypeOptions,
  aiTargetTypeOptions,
  formatResetPolicy,
  formatSubjectType,
  formatTargetType,
  isValidDateTime
} from '../../shared';

defineOptions({
  name: 'GrantOperateModal'
});

interface Props {
  operateType: NaiveUI.TableOperateType;
  rowData?: Api.Ai.GrantRecord | null;
  roleOptions: CommonType.Option<string>[];
  userOptions: CommonType.Option<string>[];
  providerOptions: CommonType.Option<number>[];
  modelOptions: CommonType.Option<number>[];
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
  props.operateType === 'add' ? $t('page.ai.grant.form.createTitle') : $t('page.ai.grant.form.editTitle')
);

type Model = {
  subjectType: Api.Ai.SubjectType;
  subjectUuid: string | null;
  targetType: Api.Ai.TargetType;
  targetId: number | null;
  quotaMillionTokens: number;
  resetPolicy: Api.Ai.ResetPolicy;
  expireTime: string;
  status: Api.Ai.GrantStatus;
};

const model: Model = reactive(createDefaultModel());

function createDefaultModel(): Model {
  return {
    subjectType: 'role',
    subjectUuid: null,
    targetType: 'model',
    targetId: null,
    quotaMillionTokens: -1,
    resetPolicy: 'never',
    expireTime: '',
    status: '1'
  };
}

const isEdit = computed(() => props.operateType === 'edit');

const subjectOptions = computed(() => {
  if (model.subjectType === 'role') {
    return props.roleOptions;
  }
  return props.userOptions;
});

const targetOptions = computed(() => {
  if (model.targetType === 'provider') {
    return props.providerOptions;
  }
  return props.modelOptions;
});

const rules: Record<string, App.Global.FormRule> = {
  subjectType: defaultRequiredRule,
  subjectUuid: defaultRequiredRule,
  targetType: defaultRequiredRule,
  targetId: defaultRequiredRule,
  quotaMillionTokens: {
    required: true,
    type: 'number',
    trigger: 'change',
    validator: (_rule, value) => {
      if (value === null || value === undefined || Number.isNaN(value)) {
        return new Error($t('page.ai.grant.form.quotaRequired'));
      }
      if (value < -1) {
        return new Error($t('page.ai.grant.form.quotaInvalid'));
      }
      return true;
    }
  },
  expireTime: {
    validator: (_rule, value) => {
      if (!isValidDateTime(value || '')) {
        return new Error($t('page.ai.grant.form.expireTimeInvalid'));
      }
      return true;
    },
    trigger: ['blur', 'input']
  }
};

watch(
  () => model.subjectType,
  () => {
    model.subjectUuid = null;
  }
);

watch(
  () => model.targetType,
  () => {
    model.targetId = null;
  }
);

function handleInitModel() {
  Object.assign(model, createDefaultModel());

  if (props.operateType === 'edit' && props.rowData) {
    Object.assign(model, {
      subjectType: props.rowData.subjectType,
      subjectUuid: null,
      targetType: props.rowData.targetType,
      targetId: null,
      quotaMillionTokens: props.rowData.quotaMillionTokens,
      resetPolicy: props.rowData.resetPolicy,
      expireTime: props.rowData.expireTime || '',
      status: props.rowData.status
    });
  }
}

function closeModal() {
  visible.value = false;
}

async function handleSubmit() {
  await validate();

  startLoading();
  let error: unknown = null;
  if (isEdit.value) {
    const { error: updateError } = await UpdateGrant({
      uuid: props.rowData!.uuid,
      quotaMillionTokens: model.quotaMillionTokens,
      resetPolicy: model.resetPolicy,
      expireTime: model.expireTime.trim(),
      status: model.status
    });
    error = updateError;
  } else {
    const { error: createError } = await CreateGrant({
      subjectType: model.subjectType,
      subjectUuid: model.subjectUuid!,
      targetType: model.targetType,
      targetId: model.targetId!,
      quotaMillionTokens: model.quotaMillionTokens,
      resetPolicy: model.resetPolicy,
      expireTime: model.expireTime.trim(),
      status: model.status
    });
    error = createError;
  }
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
    <NScrollbar class="h-500px pr-20px">
      <NForm ref="formRef" :model="model" :rules="rules" label-placement="left" :label-width="120">
        <NGrid responsive="screen" item-responsive>
          <NFormItemGi span="24 m:12" :label="$t('page.ai.grant.form.subjectType')" path="subjectType">
            <NSelect
              v-model:value="model.subjectType"
              :options="aiSubjectTypeOptions"
              :disabled="isEdit"
              :placeholder="$t('page.ai.grant.form.subjectTypePlaceholder')"
            />
          </NFormItemGi>
          <NFormItemGi span="24 m:12" :label="$t('page.ai.grant.form.subject')" path="subjectUuid">
            <NSelect
              v-if="!isEdit"
              v-model:value="model.subjectUuid"
              :options="subjectOptions"
              filterable
              :placeholder="$t('page.ai.grant.form.subjectPlaceholder')"
            />
            <NInput
              v-else
              :value="`${formatSubjectType(rowData?.subjectType || '')} - ${rowData?.subjectName || '-'}`"
              disabled
            />
          </NFormItemGi>
          <NFormItemGi span="24 m:12" :label="$t('page.ai.grant.form.targetType')" path="targetType">
            <NSelect
              v-model:value="model.targetType"
              :options="aiTargetTypeOptions"
              :disabled="isEdit"
              :placeholder="$t('page.ai.grant.form.targetTypePlaceholder')"
            />
          </NFormItemGi>
          <NFormItemGi span="24 m:12" :label="$t('page.ai.grant.form.target')" path="targetId">
            <NSelect
              v-if="!isEdit"
              v-model:value="model.targetId"
              :options="targetOptions"
              filterable
              :placeholder="$t('page.ai.grant.form.targetPlaceholder')"
            />
            <NInput
              v-else
              :value="`${formatTargetType(rowData?.targetType || '')} - ${rowData?.targetName || '-'} (${rowData?.targetCode || '-'})`"
              disabled
            />
          </NFormItemGi>
          <NFormItemGi span="24 m:12" :label="$t('page.ai.grant.form.quota')" path="quotaMillionTokens">
            <NInputNumber
              v-model:value="model.quotaMillionTokens"
              class="w-full"
              :step="1"
              :placeholder="$t('page.ai.grant.form.quotaPlaceholder')"
            />
          </NFormItemGi>
          <NFormItemGi span="24 m:12" :label="$t('page.ai.grant.form.resetPolicy')" path="resetPolicy">
            <NSelect
              v-model:value="model.resetPolicy"
              :options="aiResetPolicyOptions"
              :placeholder="$t('page.ai.grant.form.resetPolicyPlaceholder')"
            />
          </NFormItemGi>
          <NFormItemGi span="24 m:12" :label="$t('page.ai.grant.form.expireTime')" path="expireTime">
            <NInput
              v-model:value="model.expireTime"
              clearable
              :placeholder="$t('page.ai.grant.form.expireTimePlaceholder')"
            />
          </NFormItemGi>
          <NFormItemGi span="24 m:12" :label="$t('page.ai.grant.form.status')" path="status">
            <NRadioGroup v-model:value="model.status">
              <NRadio value="1" :label="$t('page.ai.common.enable')" />
              <NRadio value="0" :label="$t('page.ai.common.disable')" />
            </NRadioGroup>
          </NFormItemGi>
          <NFormItemGi v-if="isEdit" span="24" :label="$t('page.ai.grant.form.currentStrategy')">
            <span class="text-gray-500">
              {{
                $t('page.ai.grant.form.currentStrategy', {
                  policy: formatResetPolicy(rowData?.resetPolicy || 'never'),
                  used: rowData?.usedMillionTokens ?? 0
                })
              }}
            </span>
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
