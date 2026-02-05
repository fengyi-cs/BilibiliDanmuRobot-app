<script setup lang="ts">
import { onMounted, reactive } from "vue";
import {
  getDefaultConfig,
  saveDefaultConfig,
  validateDefaultConfig,
  listDefaultHistory,
  rollbackDefaultConfig
} from "@/api/control";
import { clearControlToken } from "@/utils/controlToken";
import { ElMessage, ElMessageBox } from "element-plus";
import { useRouter } from "vue-router";

const router = useRouter();

function handleUnauthorized() {
  clearControlToken();
  window.localStorage.removeItem("userInfo");
  ElMessage.error("未授权：请检查 BDR_API_TOKEN 是否输入正确");
  router.push("/login");
}

const data = reactive({
  loading: false,
  configText: "",
  history: [] as Array<{ name: string; time: string }>
});

async function refreshConfig() {
  data.loading = true;
  try {
    const res = await getDefaultConfig();
    if (!res.code) {
      ElMessage.error(res.msg || "获取默认配置失败");
      return;
    }
    data.configText = JSON.stringify(res.data || {}, null, 2);
  } catch (err: any) {
    const status = err?.response?.status;
    if (status === 401 || status === 403) {
      handleUnauthorized();
      return;
    }
    ElMessage.error(err?.message || "获取默认配置失败");
  } finally {
    data.loading = false;
  }
}

async function handleValidate() {
  try {
    const payload = JSON.parse(data.configText || "{}");
    const res = await validateDefaultConfig(payload);
    if (res.code) {
      ElMessage.success("默认配置校验通过");
    } else {
      ElMessage.error(res.msg || "默认配置校验失败");
    }
  } catch (err: any) {
    const status = err?.response?.status;
    if (status === 401 || status === 403) {
      handleUnauthorized();
      return;
    }
    ElMessage.error(err?.message || "配置解析失败");
  }
}

async function handleSave() {
  try {
    const payload = JSON.parse(data.configText || "{}");
    const res = await saveDefaultConfig(payload);
    if (res.code) {
      ElMessage.success("默认配置已保存");
      await refresh();
    } else {
      ElMessage.error(res.msg || "默认配置保存失败");
    }
  } catch (err: any) {
    const status = err?.response?.status;
    if (status === 401 || status === 403) {
      handleUnauthorized();
      return;
    }
    ElMessage.error(err?.message || "配置解析失败");
  }
}

async function refresh() {
  try {
    const res = await listDefaultHistory();
    if (res.code) {
      data.history = res.data || [];
      return;
    }
    ElMessage.error(res.msg || "获取默认配置历史失败");
  } catch (err: any) {
    const status = err?.response?.status;
    if (status === 401 || status === 403) {
      handleUnauthorized();
      return;
    }
    ElMessage.error(err?.message || "获取默认配置历史失败");
  }
}

async function handleRollback(name: string) {
  try {
    await ElMessageBox.confirm(`确认回滚默认配置到 ${name}？`, "回滚默认配置", {
      type: "warning"
    });
  } catch {
    return;
  }
  try {
    const res = await rollbackDefaultConfig(name);
    if (res.code) {
      ElMessage.success("默认配置回滚成功");
      await refreshConfig();
      await refresh();
    } else {
      ElMessage.error(res.msg || "默认配置回滚失败");
    }
  } catch (err: any) {
    const status = err?.response?.status;
    if (status === 401 || status === 403) {
      handleUnauthorized();
      return;
    }
    ElMessage.error(err?.message || "默认配置回滚失败");
  }
}

onMounted(() => {
  refreshConfig();
  refresh();
});
</script>

<template>
  <div class="p-4">
    <el-card class="mb-4">
      <div class="flex items-center justify-between mb-2">
        <div class="font-medium">默认配置（JSON）</div>
        <div class="flex gap-2">
          <el-button type="success" plain @click="handleValidate">校验</el-button>
          <el-button type="primary" plain @click="handleSave">保存</el-button>
        </div>
      </div>
      <el-input
        v-model="data.configText"
        type="textarea"
        :rows="16"
        v-loading="data.loading"
      />
    </el-card>
    <div class="text-lg font-medium mb-4">默认配置历史</div>
    <el-table :data="data.history" size="small">
      <el-table-column prop="name" label="版本" />
      <el-table-column prop="time" label="时间" width="200" />
      <el-table-column label="操作" width="120">
        <template #default="scope">
          <el-button size="small" type="danger" @click="handleRollback(scope.row.name)">
            回滚
          </el-button>
        </template>
      </el-table-column>
    </el-table>
  </div>
</template>
