<script setup lang="ts">
import { ref, watch } from 'vue';
import {
  NCard,
  NFormItem,
  NGrid,
  NGridItem,
  NInput,
  NInputNumber,
  NSwitch,
  NTooltip,
  NIcon,
} from 'naive-ui';
import { useI18n } from 'vue-i18n';

const { t } = useI18n();

interface GiftThanksConfig {
  ThanksGiftTimeout: number;
  ThanksBlindBoxTimeout: number;
  ThanksMinCost: number;
  ThanksGiftTemplate: string;
  ThanksGiftAtTemplate: string;
  ThanksGiftBossTemplate: string;
  ThanksGiftUseAt: boolean;
  BlindBoxProfitLossStat: boolean;
}

const props = defineProps<{
  modelValue: GiftThanksConfig;
  title?: string;
}>();

const emit = defineEmits<{
  (e: 'update:modelValue', value: GiftThanksConfig): void;
}>();

const localModel = ref<GiftThanksConfig>({
  ThanksGiftTimeout: 0,
  ThanksBlindBoxTimeout: 0,
  ThanksMinCost: 0,
  ThanksGiftTemplate: '',
  ThanksGiftAtTemplate: '',
  ThanksGiftBossTemplate: '',
  ThanksGiftUseAt: false,
  BlindBoxProfitLossStat: false,
});

const deepClone = (val: GiftThanksConfig): GiftThanksConfig => ({ ...val });

watch(
  () => props.modelValue,
  (newVal) => {
    if (!newVal) return;
    const currentJson = JSON.stringify(localModel.value);
    const newJson = JSON.stringify(newVal);
    if (currentJson !== newJson) {
      localModel.value = deepClone(newVal);
    }
  },
  { immediate: true, deep: true }
);

watch(
  localModel,
  (newVal) => {
    emit('update:modelValue', deepClone(newVal));
  },
  { deep: true }
);
</script>

<template>
  <n-card size="small" class="gift-thanks-editor">
    <template #header>
      <div class="title-wrapper">
        <div class="title">{{ title }}</div>
        <n-tooltip trigger="hover">
          <template #trigger>
            <n-icon
              size="16"
              class="help-icon"
              data-testid="tooltip-trigger-gift-thanks"
            >
              <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512"><path d="M256 80a176 176 0 1 0 176 176A176 176 0 0 0 256 80Z" fill="none" stroke="currentColor" stroke-miterlimit="10" stroke-width="32"/><path d="M200 202.29s.84-17.5 19.5-32.52C230.23 160.77 244 158.18 256 158c10.93-.14 20.69 1.67 26.53 4.45c10 4.76 29.47 16.38 29.47 41.09c0 26-17 37.81-36.37 50.8S251 281.43 251 296" fill="none" stroke="currentColor" stroke-linecap="round" stroke-miterlimit="10" stroke-width="28"/><circle cx="250" cy="348" r="20" fill="currentColor"/></svg>
            </n-icon>
          </template>
          {{ t('components.config.tooltips.giftThanks') }}
        </n-tooltip>
      </div>
    </template>
    <n-grid :x-gap="12" :y-gap="8" :cols="1">
       <!-- Timeouts & Cost -->
       <n-grid-item>
         <n-grid :x-gap="12" :cols="3">
           <n-grid-item>
             <n-form-item :label="t('components.config.giftThanksEditor.giftTimeout')" :show-feedback="false">
               <n-input-number v-model:value="localModel.ThanksGiftTimeout" :min="0" />
             </n-form-item>
           </n-grid-item>
           <n-grid-item>
             <n-form-item :label="t('components.config.giftThanksEditor.blindBoxTimeout')" :show-feedback="false">
               <n-input-number v-model:value="localModel.ThanksBlindBoxTimeout" :min="0" />
             </n-form-item>
           </n-grid-item>
           <n-grid-item>
             <n-form-item :label="t('components.config.giftThanksEditor.minCost')" :show-feedback="false">
               <n-input-number v-model:value="localModel.ThanksMinCost" :min="0" />
             </n-form-item>
           </n-grid-item>
         </n-grid>
       </n-grid-item>

       <!-- Switches -->
       <n-grid-item>
         <n-grid :x-gap="12" :cols="2">
           <n-grid-item>
             <n-form-item :label="t('components.config.giftThanksEditor.useAtUser')" :show-feedback="false" label-placement="left">
               <n-switch v-model:value="localModel.ThanksGiftUseAt" />
             </n-form-item>
           </n-grid-item>
           <n-grid-item>
             <n-form-item :label="t('components.config.giftThanksEditor.blindBoxProfitLossStat')" :show-feedback="false" label-placement="left">
               <n-switch v-model:value="localModel.BlindBoxProfitLossStat" />
             </n-form-item>
           </n-grid-item>
         </n-grid>
       </n-grid-item>

       <!-- Templates -->
       <n-grid-item>
         <n-form-item :label="t('components.config.giftThanksEditor.standardGiftTemplate')" :show-feedback="false">
           <n-input
             v-model:value="localModel.ThanksGiftTemplate"
             type="textarea"
             :autosize="{ minRows: 1, maxRows: 3 }"
             :placeholder="t('components.config.giftThanksEditor.standardGiftPlaceholder')"
           />
         </n-form-item>
       </n-grid-item>
       
       <n-grid-item>
         <n-form-item :label="t('components.config.giftThanksEditor.guardBossGiftTemplate')" :show-feedback="false">
           <n-input
             v-model:value="localModel.ThanksGiftBossTemplate"
             type="textarea"
             :autosize="{ minRows: 1, maxRows: 3 }"
             :placeholder="t('components.config.giftThanksEditor.guardBossGiftPlaceholder')"
           />
         </n-form-item>
       </n-grid-item>

       <n-grid-item>
         <n-form-item :label="t('components.config.giftThanksEditor.giftAtTemplate')" :show-feedback="false">
           <n-input v-model:value="localModel.ThanksGiftAtTemplate" :placeholder="t('components.config.giftThanksEditor.giftAtPlaceholder')" />
         </n-form-item>
       </n-grid-item>
    </n-grid>
  </n-card>
</template>

<style scoped>
.gift-thanks-editor {
  width: 100%;
}

.title-wrapper {
  display: flex;
  align-items: center;
  gap: 6px;
}

.title {
  font-weight: 500;
}

.help-icon {
  color: var(--n-text-color-3);
  cursor: help;
  display: flex;
  align-items: center;
}
</style>
