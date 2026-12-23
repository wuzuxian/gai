import { request } from '../request';

// ========== 模型组 (Provider) ==========
export function GetProviderList(params?: Api.Ai.ProviderSearchParams) {
  return request<Api.Ai.ProviderList>({
    url: '/api/v1/admin/ai/providers',
    method: 'get',
    params
  });
}

export function CreateProvider(data: Api.Ai.ProviderCreateRequest) {
  return request<Api.Ai.ProviderRecord>({
    url: '/api/v1/admin/ai/providers',
    method: 'post',
    data
  });
}

export function UpdateProvider(data: Api.Ai.ProviderUpdateRequest) {
  const { id, ...payload } = data;
  return request<Api.Ai.ProviderRecord>({
    url: `/api/v1/admin/ai/providers/${id}`,
    method: 'put',
    data: payload
  });
}

export function UpdateProviderStatus(data: Api.Ai.ProviderUpdateStatusRequest) {
  return request<Api.Ai.ProviderUpdateStatusResponse>({
    url: `/api/v1/admin/ai/providers/${data.id}/status`,
    method: 'patch',
    data: { status: data.status }
  });
}

export function DeleteProvider(id: number) {
  return request<Api.Common.Empty>({
    url: `/api/v1/admin/ai/providers/${id}`,
    method: 'delete'
  });
}

// ========== 具体模型 (Model) ==========
export function GetModelList(params?: Api.Ai.ModelSearchParams) {
  return request<Api.Ai.ModelList>({
    url: '/api/v1/admin/ai/models',
    method: 'get',
    params
  });
}

export function CreateModel(data: Api.Ai.ModelCreateRequest) {
  return request<Api.Ai.ModelRecord>({
    url: '/api/v1/admin/ai/models',
    method: 'post',
    data
  });
}

export function UpdateModel(data: Api.Ai.ModelUpdateRequest) {
  const { id, ...payload } = data;
  return request<Api.Ai.ModelRecord>({
    url: `/api/v1/admin/ai/models/${id}`,
    method: 'put',
    data: payload
  });
}

export function TestModel(id: number) {
  return request<Api.Ai.ModelTestResponse>({
    url: `/api/v1/admin/ai/models/${id}/test`,
    method: 'post',
    data: {}
  });
}

export function DeleteModel(id: number) {
  return request<Api.Common.Empty>({
    url: `/api/v1/admin/ai/models/${id}`,
    method: 'delete'
  });
}

// ========== 权限与百万 Token 配额 (Grant) ==========
export function GetGrantList(params?: Api.Ai.GrantSearchParams) {
  return request<Api.Ai.GrantList>({
    url: '/api/v1/admin/ai/grants',
    method: 'get',
    params
  });
}

export function CreateGrant(data: Api.Ai.GrantCreateRequest) {
  return request<Api.Ai.GrantRecord>({
    url: '/api/v1/admin/ai/grants',
    method: 'post',
    data
  });
}

export function UpdateGrant(data: Api.Ai.GrantUpdateRequest) {
  const { uuid, ...payload } = data;
  return request<Api.Ai.GrantRecord>({
    url: `/api/v1/admin/ai/grants/${uuid}`,
    method: 'put',
    data: payload
  });
}

export function ResetGrant(uuid: string) {
  return request<Api.Ai.GrantResetResponse>({
    url: `/api/v1/admin/ai/grants/${uuid}/reset`,
    method: 'post'
  });
}

export function DeleteGrant(uuid: string) {
  return request<Api.Common.Empty>({
    url: `/api/v1/admin/ai/grants/${uuid}`,
    method: 'delete'
  });
}

// ========== 用户与运行时侧 ==========
export function GetAvailableModels() {
  return request<Api.Ai.AvailableModelsResponse>({
    url: '/api/v1/ai/available-models',
    method: 'get'
  });
}

export function GetUsageLogs(params?: Api.Ai.UsageLogsSearchParams) {
  return request<Api.Ai.UsageLogsResponse>({
    url: '/api/v1/ai/usage-logs',
    method: 'get',
    params
  });
}
