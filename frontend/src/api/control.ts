import { http } from "@/utils/http";
import { getControlToken } from "@/utils/controlToken";

export type ApiResponse<T> = {
  code: boolean;
  msg?: string;
  data?: T;
};

export type InstanceStatus = {
  roomId: number;
  alias?: string;
  enabled: boolean;
  state: string;
  restartCount: number;
  backoffSecs: number;
  maxRetries: number;
  lastError?: string;
  backoffUntil?: string;
  lastHeartbeat?: string;
  lastReload?: string;
  updatedAt?: string;
};

export type InstanceIndexPayload = {
  roomId: number;
  alias?: string;
  enabled?: boolean;
};

export type HistoryEntry = {
  name: string;
  time: string;
};

const withControlAuth = () => ({
  beforeRequestCallback: config => {
    const token = getControlToken();
    if (token) {
      config.headers = config.headers || {};
      config.headers["X-Auth-Token"] = token;
    }
    return config;
  }
});

export const listInstances = () =>
  http.request<ApiResponse<InstanceStatus[]>>(
    "get",
    "/api/instances",
    undefined,
    withControlAuth()
  );

export const getInstanceStatus = (roomId: number) =>
  http.request<ApiResponse<InstanceStatus>>(
    "get",
    `/api/instances/${roomId}`,
    undefined,
    withControlAuth()
  );

export const startInstance = (roomId: number) =>
  http.request<ApiResponse<InstanceStatus>>(
    "post",
    `/api/instances/${roomId}/start`,
    undefined,
    withControlAuth()
  );

export const stopInstance = (roomId: number) =>
  http.request<ApiResponse<InstanceStatus>>(
    "post",
    `/api/instances/${roomId}/stop`,
    undefined,
    withControlAuth()
  );

export const restartInstance = (roomId: number) =>
  http.request<ApiResponse<InstanceStatus>>(
    "post",
    `/api/instances/${roomId}/restart`,
    undefined,
    withControlAuth()
  );

export const startAll = () =>
  http.request<ApiResponse<InstanceStatus[]>>(
    "post",
    "/api/instances/start-all",
    undefined,
    withControlAuth()
  );

export const stopAll = () =>
  http.request<ApiResponse<InstanceStatus[]>>(
    "post",
    "/api/instances/stop-all",
    undefined,
    withControlAuth()
  );

export const addInstanceIndex = (payload: InstanceIndexPayload) =>
  http.request<ApiResponse<unknown>>(
    "post",
    "/api/instances/index",
    { data: payload },
    withControlAuth()
  );

export const updateInstanceIndex = (payload: InstanceIndexPayload) =>
  http.request<ApiResponse<unknown>>(
    "put",
    "/api/instances/index",
    { data: payload },
    withControlAuth()
  );

export const removeInstanceIndex = (roomId: number) =>
  http.request<ApiResponse<unknown>>(
    "delete",
    `/api/instances/index?roomId=${roomId}`,
    undefined,
    withControlAuth()
  );

export const getInstanceConfig = (roomId: number) =>
  http.request<ApiResponse<Record<string, unknown>>>(
    "get",
    `/api/instances/${roomId}/config`,
    undefined,
    withControlAuth()
  );

export const saveInstanceConfig = (roomId: number, payload: Record<string, unknown>) =>
  http.request<ApiResponse<unknown>>(
    "put",
    `/api/instances/${roomId}/config`,
    { data: payload },
    withControlAuth()
  );

export const validateInstanceConfig = (roomId: number, payload: Record<string, unknown>) =>
  http.request<ApiResponse<unknown>>(
    "post",
    `/api/instances/${roomId}/validate`,
    { data: payload },
    withControlAuth()
  );

export const listInstanceHistory = (roomId: number) =>
  http.request<ApiResponse<HistoryEntry[]>>(
    "get",
    `/api/instances/${roomId}/history`,
    undefined,
    withControlAuth()
  );

export const rollbackInstanceConfig = (roomId: number, name: string) =>
  http.request<ApiResponse<unknown>>(
    "post",
    `/api/instances/${roomId}/rollback`,
    { data: { name } },
    withControlAuth()
  );

export const getDefaultConfig = () =>
  http.request<ApiResponse<Record<string, unknown>>>(
    "get",
    "/api/config/default",
    undefined,
    withControlAuth()
  );

export const saveDefaultConfig = (payload: Record<string, unknown>) =>
  http.request<ApiResponse<unknown>>(
    "put",
    "/api/config/default",
    { data: payload },
    withControlAuth()
  );

export const validateDefaultConfig = (payload: Record<string, unknown>) =>
  http.request<ApiResponse<unknown>>(
    "post",
    "/api/config/default/validate",
    { data: payload },
    withControlAuth()
  );

export const listDefaultHistory = () =>
  http.request<ApiResponse<HistoryEntry[]>>(
    "get",
    "/api/config/default/history",
    undefined,
    withControlAuth()
  );

export const rollbackDefaultConfig = (name: string) =>
  http.request<ApiResponse<unknown>>(
    "post",
    "/api/config/default/rollback",
    { data: { name } },
    withControlAuth()
  );

export async function exportDiagnostics() {
  const token = getControlToken();
  const response = await fetch("/api/diag/export", {
    headers: token ? { "X-Auth-Token": token } : undefined
  });
  if (!response.ok) {
    throw new Error(`导出失败: ${response.status}`);
  }
  const blob = await response.blob();
  const url = window.URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = "diag.zip";
  link.click();
  window.URL.revokeObjectURL(url);
}
