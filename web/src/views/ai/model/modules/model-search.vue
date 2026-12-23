<script setup lang="ts">
import { $t } from '@/locales';
import { aiDriverOptions, aiStatusOptions, aiSupportOptions, getProtocolOptions } from '../../shared';

defineOptions({
  name: 'ModelSearch'
});

interface Props {
  providerOptions?: CommonType.Option<number>[];
}

withDefaults(defineProps<Props>(), {
  providerOptions: () => []
});

interface Emits {
  (e: 'reset'): void;
  (e: 'search'): void;
}

const emit = defineEmits<Emits>();

const model = defineModel<Api.Ai.ModelSearchParams>('model', { required: true });

const protocolOptions = () => getProtocolOptions();

function reset() {
  emit('reset');
}

function search() {
  emit('search');
}
</script>

<template>
  <NCard :bordered="false" size="small" class="card-wrapper">
    <NCollapse :default-expanded-names="['model-search']">
      <NCollapseItem :title="$t('common.search')" name="model-search">
        <NForm :model="model" label-placement="left" :label-width="90">
          <NGrid responsive="screen" item-responsive>
            <NFormItemGi
              span="24 s:12 m:6"
              :label="$t('page.ai.model.search.provider')"
              path="providerId"
              class="pr-24px"
            >
              <NSelect
                v-model:value="model.providerId"
                :options="providerOptions"
                :placeholder="$t('page.ai.model.search.providerPlaceholder')"
                clearable
              />
            </NFormItemGi>
            <NFormItemGi span="24 s:12 m:6" :label="$t('page.ai.model.search.code')" path="code" class="pr-24px">
              <NInput v-model:value="model.code" :placeholder="$t('page.ai.model.search.codePlaceholder')" />
            </NFormItemGi>
            <NFormItemGi span="24 s:12 m:6" :label="$t('page.ai.model.search.name')" path="name" class="pr-24px">
              <NInput v-model:value="model.name" :placeholder="$t('page.ai.model.search.namePlaceholder')" />
            </NFormItemGi>
            <NFormItemGi
              span="24 s:12 m:6"
              :label="$t('page.ai.model.search.protocol')"
              path="apiProtocol"
              class="pr-24px"
            >
              <NSelect
                v-model:value="model.apiProtocol"
                :options="protocolOptions()"
                :placeholder="$t('page.ai.model.search.protocolPlaceholder')"
                clearable
              />
            </NFormItemGi>
            <NFormItemGi
              span="24 s:12 m:6"
              :label="$t('page.ai.model.search.function')"
              path="supportFunctionCall"
              class="pr-24px"
            >
              <NSelect
                v-model:value="model.supportFunctionCall"
                :options="aiSupportOptions"
                :placeholder="$t('page.ai.model.search.functionPlaceholder')"
                clearable
              />
            </NFormItemGi>
            <NFormItemGi
              span="24 s:12 m:6"
              :label="$t('page.ai.model.search.thinking')"
              path="supportThinking"
              class="pr-24px"
            >
              <NSelect
                v-model:value="model.supportThinking"
                :options="aiSupportOptions"
                :placeholder="$t('page.ai.model.search.thinkingPlaceholder')"
                clearable
              />
            </NFormItemGi>
            <NFormItemGi
              span="24 s:12 m:6"
              :label="$t('page.ai.model.search.vision')"
              path="supportVision"
              class="pr-24px"
            >
              <NSelect
                v-model:value="model.supportVision"
                :options="aiSupportOptions"
                :placeholder="$t('page.ai.model.search.visionPlaceholder')"
                clearable
              />
            </NFormItemGi>
            <NFormItemGi
              span="24 s:12 m:6"
              :label="$t('page.ai.model.search.prefixCache')"
              path="supportPrefixCache"
              class="pr-24px"
            >
              <NSelect
                v-model:value="model.supportPrefixCache"
                :options="aiSupportOptions"
                :placeholder="$t('page.ai.model.search.prefixCachePlaceholder')"
                clearable
              />
            </NFormItemGi>
            <NFormItemGi span="24 s:12 m:6" :label="$t('page.ai.model.search.status')" path="status" class="pr-24px">
              <NSelect
                v-model:value="model.status"
                :options="aiStatusOptions"
                :placeholder="$t('page.ai.model.search.statusPlaceholder')"
                clearable
              />
            </NFormItemGi>
            <NFormItemGi span="24 s:12 m:6" :label="$t('page.ai.model.search.driver')" class="pr-24px">
              <NSelect
                :options="aiDriverOptions"
                disabled
                :placeholder="$t('page.ai.model.search.driverPlaceholder')"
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
