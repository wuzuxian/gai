<script setup lang="ts">
import { $t } from '@/locales';
import { aiDriverOptions, aiStatusOptions } from '../../shared';

defineOptions({
  name: 'ProviderSearch'
});

interface Emits {
  (e: 'reset'): void;
  (e: 'search'): void;
}

const emit = defineEmits<Emits>();

const model = defineModel<Api.Ai.ProviderSearchParams>('model', { required: true });

function reset() {
  emit('reset');
}

function search() {
  emit('search');
}
</script>

<template>
  <NCard :bordered="false" size="small" class="card-wrapper">
    <NCollapse :default-expanded-names="['provider-search']">
      <NCollapseItem :title="$t('common.search')" name="provider-search">
        <NForm :model="model" label-placement="left" :label-width="80">
          <NGrid responsive="screen" item-responsive>
            <NFormItemGi span="24 s:12 m:6" :label="$t('page.ai.provider.search.code')" path="code" class="pr-24px">
              <NInput v-model:value="model.code" :placeholder="$t('page.ai.provider.search.codePlaceholder')" />
            </NFormItemGi>
            <NFormItemGi span="24 s:12 m:6" :label="$t('page.ai.provider.search.name')" path="name" class="pr-24px">
              <NInput v-model:value="model.name" :placeholder="$t('page.ai.provider.search.namePlaceholder')" />
            </NFormItemGi>
            <NFormItemGi span="24 s:12 m:6" :label="$t('page.ai.provider.search.driver')" path="driver" class="pr-24px">
              <NSelect
                v-model:value="model.driver"
                :options="aiDriverOptions"
                :placeholder="$t('page.ai.provider.search.driverPlaceholder')"
                clearable
              />
            </NFormItemGi>
            <NFormItemGi span="24 s:12 m:6" :label="$t('page.ai.provider.search.status')" path="status" class="pr-24px">
              <NSelect
                v-model:value="model.status"
                :options="aiStatusOptions"
                :placeholder="$t('page.ai.provider.search.statusPlaceholder')"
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
