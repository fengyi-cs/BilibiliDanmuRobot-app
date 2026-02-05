<script setup lang="ts">
import { onMounted, reactive } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  getInstanceStatus,
  getInstanceConfig,
  saveInstanceConfig,
  validateInstanceConfig,
  listInstanceHistory,
  rollbackInstanceConfig
} from "@/api/control";
import { clearControlToken } from "@/utils/controlToken";
import { ElMessage, ElMessageBox } from "element-plus";

const route = useRoute();
const router = useRouter();
const roomId = Number(route.params.roomId);
const data = reactive({
  loading: false,
  status: null as any,
  configText: "",
  history: [] as Array<{ name: string; time: string }>
});

function handleUnauthorized() {
  clearControlToken();
  window.localStorage.removeItem("userInfo");
  ElMessage.error("未授权：请检查 BDR_API_TOKEN 是否输入正确");
  router.push("/login");
}

async function refreshStatus() {
  try {
    const res = await getInstanceStatus(roomId);
    if (res.code) {
      data.status = res.data;
      return;
    }
    ElMessage.error(res.msg || "获取状态失败");
  } catch (err: any) {
    const status = err?.response?.status;
    if (status === 401 || status === 403) {
      handleUnauthorized();
      return;
    }
    ElMessage.error(err?.message || "获取状态失败");
  }
}

async function refreshConfig() {
  data.loading = true;
  try {
    const res = await getInstanceConfig(roomId);
    if (!res.code) {
      ElMessage.error(res.msg || "获取配置失败");
      return;
    }
    data.configText = JSON.stringify(res.data || {}, null, 2);
  } catch (err: any) {
    const status = err?.response?.status;
    if (status === 401 || status === 403) {
      handleUnauthorized();
      return;
    }
    ElMessage.error(err?.message || "获取配置失败");
  } finally {
    data.loading = false;
  }
}

async function refreshHistory() {
  try {
    const res = await listInstanceHistory(roomId);
    if (res.code) {
      data.history = res.data || [];
      return;
    }
    ElMessage.error(res.msg || "获取历史失败");
  } catch (err: any) {
    const status = err?.response?.status;
    if (status === 401 || status === 403) {
      handleUnauthorized();
      return;
    }
    ElMessage.error(err?.message || "获取历史失败");
  }
}

async function handleValidate() {
  try {
    const payload = JSON.parse(data.configText || "{}");
    const res = await validateInstanceConfig(roomId, payload);
    if (res.code) {
      ElMessage.success("配置校验通过");
    } else {
      ElMessage.error(res.msg || "配置校验失败");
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
    const res = await saveInstanceConfig(roomId, payload);
    if (res.code) {
      ElMessage.success("配置已保存");
      await refreshHistory();
    } else {
      ElMessage.error(res.msg || "配置保存失败");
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

async function handleRollback(name: string) {
  try {
    await ElMessageBox.confirm(`确认回滚到 ${name}？`, "回滚配置", {
      type: "warning"
    });
  } catch {
    return;
  }
  try {
    const res = await rollbackInstanceConfig(roomId, name);
    if (res.code) {
      ElMessage.success("回滚成功");
      await refreshConfig();
      await refreshHistory();
    } else {
      ElMessage.error(res.msg || "回滚失败");
    }
  } catch (err: any) {
    const status = err?.response?.status;
    if (status === 401 || status === 403) {
      handleUnauthorized();
      return;
    }
    ElMessage.error(err?.message || "回滚失败");
  }
}

onMounted(async () => {
  if (!roomId) {
    router.push({ name: "Instances" });
    return;
  }
  await refreshStatus();
  await refreshConfig();
  await refreshHistory();
});
</script>

<template>
  <div class="p-4">
    <div class="flex items-center justify-between mb-4">
      <div class="text-lg font-medium">实例 {{ roomId }}</div>
      <div class="flex gap-2">
        <el-button type="primary" plain @click="refreshStatus">刷新状态</el-button>
        <el-button type="info" plain @click="refreshConfig">刷新配置</el-button>
      </div>
    </div>

    <el-card class="mb-4" v-if="data.status">
      <div class="grid grid-cols-2 gap-2 text-sm">
        <div>状态：{{ data.status.state }}</div>
        <div>重试次数：{{ data.status.restartCount }}</div>
        <div>退避秒数：{{ data.status.backoffSecs }}</div>
        <div>最近心跳：{{ data.status.lastHeartbeat || "-" }}</div>
        <div class="col-span-2">最近错误：{{ data.status.lastError || "-" }}</div>
      </div>
    </el-card>

    <el-card class="mb-4">
      <div class="flex items-center justify-between mb-2">
        <div class="font-medium">配置（JSON）</div>
        <div class="flex gap-2">
          <el-button type="success" plain @click="handleValidate">校验</el-button>
          <el-button type="primary" plain @click="handleSave">保存</el-button>
        </div>
      </div>
      <el-input
        v-model="data.configText"
        type="textarea"
        :rows="20"
        v-loading="data.loading"
      />
    </el-card>

    <el-card>
      <div class="font-medium mb-2">配置历史</div>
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
    </el-card>
  </div>
</template>
