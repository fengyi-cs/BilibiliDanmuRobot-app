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
} from 'naive-ui';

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
  <n-card :title="title" size="small" class="gift-thanks-editor">
    <n-grid :x-gap="12" :y-gap="8" :cols="1">
      <!-- Timeouts & Cost -->
      <n-grid-item>
        <n-grid :x-gap="12" :cols="3">
          <n-grid-item>
            <n-form-item label="Gift Timeout (s)" :show-feedback="false">
              <n-input-number v-model:value="localModel.ThanksGiftTimeout" :min="0" />
            </n-form-item>
          </n-grid-item>
          <n-grid-item>
            <n-form-item label="BlindBox Timeout (s)" :show-feedback="false">
              <n-input-number v-model:value="localModel.ThanksBlindBoxTimeout" :min="0" />
            </n-form-item>
          </n-grid-item>
          <n-grid-item>
            <n-form-item label="Min Cost (Battery)" :show-feedback="false">
              <n-input-number v-model:value="localModel.ThanksMinCost" :min="0" />
            </n-form-item>
          </n-grid-item>
        </n-grid>
      </n-grid-item>

      <!-- Switches -->
      <n-grid-item>
        <n-grid :x-gap="12" :cols="2">
          <n-grid-item>
            <n-form-item label="Use @ User" :show-feedback="false" label-placement="left">
              <n-switch v-model:value="localModel.ThanksGiftUseAt" />
            </n-form-item>
          </n-grid-item>
          <n-grid-item>
            <n-form-item label="BlindBox P/L Stat" :show-feedback="false" label-placement="left">
              <n-switch v-model:value="localModel.BlindBoxProfitLossStat" />
            </n-form-item>
          </n-grid-item>
        </n-grid>
      </n-grid-item>

      <!-- Templates -->
      <n-grid-item>
        <n-form-item label="Standard Gift Template" :show-feedback="false">
          <n-input
            v-model:value="localModel.ThanksGiftTemplate"
            type="textarea"
            :autosize="{ minRows: 1, maxRows: 3 }"
            placeholder="{user} thanks for {gift} x{num}"
          />
        </n-form-item>
      </n-grid-item>
      
      <n-grid-item>
        <n-form-item label="Guard/Boss Gift Template" :show-feedback="false">
          <n-input
            v-model:value="localModel.ThanksGiftBossTemplate"
            type="textarea"
            :autosize="{ minRows: 1, maxRows: 3 }"
            placeholder="Special thanks to {user}..."
          />
        </n-form-item>
      </n-grid-item>

      <n-grid-item>
        <n-form-item label="Gift @ Template (when Use @ is on)" :show-feedback="false">
          <n-input v-model:value="localModel.ThanksGiftAtTemplate" placeholder=" @{user} " />
        </n-form-item>
      </n-grid-item>
    </n-grid>
  </n-card>
</template>

<style scoped>
.gift-thanks-editor {
  width: 100%;
}
</style>
