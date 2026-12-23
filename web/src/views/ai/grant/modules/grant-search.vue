<script setup lang="ts">
import { computed, watch } from 'vue';
import { $t } from '@/locales';
import { aiStatusOptions, aiSubjectTypeOptions, aiTargetTypeOptions } from '../../shared';

defineOptions({
  name: 'GrantSearch'
});

interface Props {
  roleOptions?: CommonType.Option<string>[];
  userOptions?: CommonType.Option<string>[];
  providerOptions?: CommonType.Option<number>[];
  modelOptions?: CommonType.Option<number>[];
}

const props = withDefaults(defineProps<Props>(), {
  roleOptions: () => [],
  userOptions: () => [],
  providerOptions: () => [],
  modelOptions: () => []
});

interface Emits {
  (e: 'reset'): void;
  (e: 'search'): void;
}

const emit = defineEmits<Emits>();

const model = defineModel<Api.Ai.GrantSearchParams>('model', { required: true });

const subjectOptions = computed(() => {
  if (model.value.subjectType === 'role') return props.roleOptions;
  if (model.value.subjectType === 'user') return props.userOptions;
  return [...props.roleOptions, ...props.userOptions];
});

const targetOptions = computed(() => {
  if (model.value.targetType === 'provider') return props.providerOptions;
  if (model.value.targetType === 'model') return props.modelOptions;
  return [...props.providerOptions, ...props.modelOptions];
});

const statusOptions = computed(() => aiStatusOptions.value.map(item => ({ ...item, value: String(item.value) })));

watch(
  () => model.value.subjectType,
  () => {
    model.value.subjectUuid = null;
  }
);

watch(
  () => model.value.targetType,
  () => {
    model.value.targetId = null;
  }
);

function reset() {
  emit('reset');
}

function search() {
  emit('search');
}
</script>

<template>
  <NCard :bordered="false" size="small" class="card-wrapper">
    <NCollapse :default-expanded-names="['grant-search']">
      <NCollapseItem :title="$t('common.search')" name="grant-search">
        <NForm :model="model" label-placement="left" :label-width="90">
          <NGrid responsive="screen" item-responsive>
            <NFormItemGi
              span="24 s:12 m:6"
              :label="$t('page.ai.grant.search.subjectType')"
              path="subjectType"
              class="pr-24px"
            >
              <NSelect
                v-model:value="model.subjectType"
                :options="aiSubjectTypeOptions"
                :placeholder="$t('page.ai.grant.search.subjectTypePlaceholder')"
                clearable
              />
            </NFormItemGi>
            <NFormItemGi
              span="24 s:12 m:6"
              :label="$t('page.ai.grant.search.subject')"
              path="subjectUuid"
              class="pr-24px"
            >
              <NSelect
                v-model:value="model.subjectUuid"
                :options="subjectOptions"
                :placeholder="$t('page.ai.grant.search.subjectPlaceholder')"
                filterable
                clearable
              />
            </NFormItemGi>
            <NFormItemGi
              span="24 s:12 m:6"
              :label="$t('page.ai.grant.search.targetType')"
              path="targetType"
              class="pr-24px"
            >
              <NSelect
                v-model:value="model.targetType"
                :options="aiTargetTypeOptions"
                :placeholder="$t('page.ai.grant.search.targetTypePlaceholder')"
                clearable
              />
            </NFormItemGi>
            <NFormItemGi span="24 s:12 m:6" :label="$t('page.ai.grant.search.target')" path="targetId" class="pr-24px">
              <NSelect
                v-model:value="model.targetId"
                :options="targetOptions"
                :placeholder="$t('page.ai.grant.search.targetPlaceholder')"
                filterable
                clearable
              />
            </NFormItemGi>
            <NFormItemGi span="24 s:12 m:6" :label="$t('page.ai.grant.search.status')" path="status" class="pr-24px">
              <NSelect
                v-model:value="model.status"
                :options="statusOptions"
                :placeholder="$t('page.ai.grant.search.statusPlaceholder')"
                clearable
              />
            </NFormItemGi>
            <NFormItemGi span="24 m:12" class="pr-24px">
              <NSpace class="w-full" justify="end">
                <NButton @click="reset">
                  <template #icon>
                    <icon-ic-round-refresh class="text-icon" />
                  </template>
                  {{ $t('common.reset') }}
                </NButton>
                <NButton type="primary" ghost @click="search">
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
</template>

<style scoped></style>
