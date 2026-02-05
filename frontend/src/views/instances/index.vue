<script setup lang="ts">
import { onMounted, reactive } from "vue";
import { useRouter } from "vue-router";
import {
  listInstances,
  startAll,
  stopAll,
  startInstance,
  stopInstance,
  restartInstance,
  addInstanceIndex,
  updateInstanceIndex,
  removeInstanceIndex,
  exportDiagnostics
} from "@/api/control";
import { clearControlToken } from "@/utils/controlToken";
import { ElMessage, ElMessageBox } from "element-plus";

const router = useRouter();
const data = reactive({
  loading: false,
  items: [] as Array<any>
});

const dialog = reactive({
  visible: false,
  mode: "add" as "add" | "edit",
  form: {
    roomId: 0,
    alias: "",
    enabled: true
  }
});

async function refresh() {
  data.loading = true;
  try {
    const res = await listInstances();
    if (!res.code) {
      ElMessage.error(res.msg || "实例列表获取失败");
      return;
    }
    data.items = res.data || [];
  } catch (err: any) {
    const status = err?.response?.status;
    if (status === 401 || status === 403) {
      clearControlToken();
      window.localStorage.removeItem("userInfo");
      ElMessage.error("未授权：请检查 BDR_API_TOKEN 是否输入正确");
      router.push("/login");
      return;
    }
    ElMessage.error(err?.message || "实例列表获取失败");
  } finally {
    data.loading = false;
  }
}

async function handleStartAll() {
  try {
    await ElMessageBox.confirm("确认启动所有实例？", "批量启动", {
      type: "warning"
    });
  } catch {
    return;
  }
  try {
    const res = await startAll();
    if (!res.code) {
      ElMessage.error(res.msg || "启动失败");
      return;
    }
    await refresh();
  } catch (err: any) {
    const status = err?.response?.status;
    if (status === 401 || status === 403) {
      clearControlToken();
      window.localStorage.removeItem("userInfo");
      ElMessage.error("未授权：请检查 BDR_API_TOKEN 是否输入正确");
      router.push("/login");
      return;
    }
    ElMessage.error(err?.message || "启动失败");
  }
}

async function handleStopAll() {
  try {
    await ElMessageBox.confirm("确认停止所有实例？", "批量停止", {
      type: "warning"
    });
  } catch {
    return;
  }
  try {
    const res = await stopAll();
    if (!res.code) {
      ElMessage.error(res.msg || "停止失败");
      return;
    }
    await refresh();
  } catch (err: any) {
    const status = err?.response?.status;
    if (status === 401 || status === 403) {
      clearControlToken();
      window.localStorage.removeItem("userInfo");
      ElMessage.error("未授权：请检查 BDR_API_TOKEN 是否输入正确");
      router.push("/login");
      return;
    }
    ElMessage.error(err?.message || "停止失败");
  }
}

async function handleStart(roomId: number) {
  try {
    const res = await startInstance(roomId);
    if (!res.code) {
      ElMessage.error(res.msg || "启动失败");
      return;
    }
    await refresh();
  } catch (err: any) {
    const status = err?.response?.status;
    if (status === 401 || status === 403) {
      clearControlToken();
      window.localStorage.removeItem("userInfo");
      ElMessage.error("未授权：请检查 BDR_API_TOKEN 是否输入正确");
      router.push("/login");
      return;
    }
    ElMessage.error(err?.message || "启动失败");
  }
}

async function handleStop(roomId: number) {
  try {
    const res = await stopInstance(roomId);
    if (!res.code) {
      ElMessage.error(res.msg || "停止失败");
      return;
    }
    await refresh();
  } catch (err: any) {
    const status = err?.response?.status;
    if (status === 401 || status === 403) {
      clearControlToken();
      window.localStorage.removeItem("userInfo");
      ElMessage.error("未授权：请检查 BDR_API_TOKEN 是否输入正确");
      router.push("/login");
      return;
    }
    ElMessage.error(err?.message || "停止失败");
  }
}

async function handleRestart(roomId: number) {
  try {
    const res = await restartInstance(roomId);
    if (!res.code) {
      ElMessage.error(res.msg || "重启失败");
      return;
    }
    await refresh();
  } catch (err: any) {
    const status = err?.response?.status;
    if (status === 401 || status === 403) {
      clearControlToken();
      window.localStorage.removeItem("userInfo");
      ElMessage.error("未授权：请检查 BDR_API_TOKEN 是否输入正确");
      router.push("/login");
      return;
    }
    ElMessage.error(err?.message || "重启失败");
  }
}

function openAddDialog() {
  dialog.mode = "add";
  dialog.form.roomId = 0;
  dialog.form.alias = "";
  dialog.form.enabled = true;
  dialog.visible = true;
}

function openEditDialog(row: any) {
  dialog.mode = "edit";
  dialog.form.roomId = row.roomId;
  dialog.form.alias = row.alias || "";
  dialog.form.enabled = !!row.enabled;
  dialog.visible = true;
}

async function handleSubmit() {
  if (!dialog.form.roomId) {
    ElMessage.error("房间号不能为空");
    return;
  }
  const payload = {
    roomId: dialog.form.roomId,
    alias: dialog.form.alias,
    enabled: dialog.form.enabled
  };
  const res =
    dialog.mode === "add"
      ? await addInstanceIndex(payload)
      : await updateInstanceIndex(payload);
  if (!res.code) {
    ElMessage.error(res.msg || "保存失败");
    return;
  }
  dialog.visible = false;
  await refresh();
}

async function handleToggleEnabled(row: any, enabled: boolean) {
  try {
    const res = await updateInstanceIndex({
      roomId: row.roomId,
      alias: row.alias || "",
      enabled
    });
    if (!res.code) {
      ElMessage.error(res.msg || "更新失败");
      return;
    }
    await refresh();
  } catch (err: any) {
    const status = err?.response?.status;
    if (status === 401 || status === 403) {
      clearControlToken();
      window.localStorage.removeItem("userInfo");
      ElMessage.error("未授权：请检查 BDR_API_TOKEN 是否输入正确");
      router.push("/login");
      return;
    }
    ElMessage.error(err?.message || "更新失败");
  }
}

async function handleRemove(roomId: number) {
  try {
    await ElMessageBox.confirm(`确认移除实例 ${roomId}？`, "移除实例", {
      type: "warning"
    });
  } catch {
    return;
  }
  try {
    const res = await removeInstanceIndex(roomId);
    if (!res.code) {
      ElMessage.error(res.msg || "移除失败");
      return;
    }
    await refresh();
  } catch (err: any) {
    const status = err?.response?.status;
    if (status === 401 || status === 403) {
      clearControlToken();
      window.localStorage.removeItem("userInfo");
      ElMessage.error("未授权：请检查 BDR_API_TOKEN 是否输入正确");
      router.push("/login");
      return;
    }
    ElMessage.error(err?.message || "移除失败");
  }
}

function goDetail(roomId: number) {
  router.push({ name: "InstanceDetail", params: { roomId } });
}

async function handleExport() {
  try {
    await exportDiagnostics();
  } catch (err: any) {
    const status = err?.response?.status;
    if (status === 401 || status === 403) {
      clearControlToken();
      window.localStorage.removeItem("userInfo");
      ElMessage.error("未授权：请检查 BDR_API_TOKEN 是否输入正确");
      router.push("/login");
      return;
    }
    ElMessage.error(err?.message || "导出失败");
  }
}

onMounted(() => {
  refresh();
});
</script>

<template>
  <div class="p-4">
    <div class="flex items-center justify-between mb-4">
      <div class="text-lg font-medium">实例管理</div>
      <div class="flex gap-2">
        <el-button type="primary" plain @click="openAddDialog">新增实例</el-button>
        <el-button type="primary" plain @click="refresh">刷新</el-button>
        <el-button type="success" plain @click="handleStartAll">启动全部</el-button>
        <el-button type="warning" plain @click="handleStopAll">停止全部</el-button>
        <el-button type="info" plain @click="handleExport">导出诊断</el-button>
      </div>
    </div>
    <el-table :data="data.items" v-loading="data.loading" size="small">
      <el-table-column prop="roomId" label="房间号" width="120" />
      <el-table-column prop="alias" label="别名" min-width="140" />
      <el-table-column label="启用" width="90">
        <template #default="scope">
          <el-switch
            :model-value="scope.row.enabled"
            @change="val => handleToggleEnabled(scope.row, val)"
          />
        </template>
      </el-table-column>
      <el-table-column prop="state" label="状态" width="120" />
      <el-table-column prop="restartCount" label="重试" width="80" />
      <el-table-column prop="backoffSecs" label="退避(s)" width="100" />
      <el-table-column prop="lastError" label="最近错误" min-width="220" />
      <el-table-column label="操作" width="360">
        <template #default="scope">
          <el-button size="small" type="primary" @click="goDetail(scope.row.roomId)">
            详情
          </el-button>
          <el-button size="small" @click="openEditDialog(scope.row)">编辑</el-button>
          <el-button size="small" type="warning" @click="handleRestart(scope.row.roomId)">
            重启
          </el-button>
          <el-button size="small" type="success" @click="handleStart(scope.row.roomId)">
            启动
          </el-button>
          <el-button size="small" type="danger" @click="handleStop(scope.row.roomId)">
            停止
          </el-button>
          <el-button size="small" type="danger" plain @click="handleRemove(scope.row.roomId)">
            移除
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog
      v-model="dialog.visible"
      :title="dialog.mode === 'add' ? '新增实例' : '编辑实例'"
      width="420"
    >
      <el-form label-width="80">
        <el-form-item label="房间号">
          <el-input-number
            v-model="dialog.form.roomId"
            :min="1"
            :disabled="dialog.mode === 'edit'"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="别名">
          <el-input v-model="dialog.form.alias" placeholder="可选" />
        </el-form-item>
        <el-form-item label="启用">
          <el-switch v-model="dialog.form.enabled" />
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="flex justify-end gap-2">
          <el-button @click="dialog.visible = false">取消</el-button>
          <el-button type="primary" @click="handleSubmit">保存</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>
