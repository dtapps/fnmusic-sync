// 飞牛音乐 Scrobble 代理 - API 封装
import type {
  VersionInfo,
  AppConfig,
  StateData,
  UserAccount,
  LogData,
  ActiveUserList,
  SocketOverview,
  PlaylistData,
  SyncLogData,
} from './types';

// 从 Go 模板注入的 window.BaseURL 获取前缀路径
const BASE_URL = window.BaseURL || '/app/fnmusic-sync';
const API = `${BASE_URL}/api`;

/**
 * 通用 API 调用函数
 */
export async function apiCall<T = unknown>(path: string, method: string = 'GET', body?: unknown): Promise<T> {
  const opts: RequestInit = { method, headers: {} };
  if (body) {
    opts.headers = { 'Content-Type': 'application/json' };
    opts.body = JSON.stringify(body);
  }
  const resp = await fetch(`${API}${path}`, opts);
  const data = await resp.json();
  if (!resp.ok) {
    throw new Error(data.error || `HTTP ${resp.status}`);
  }
  return data as T;
}

// ===== API 方法 =====

export function getVersion() {
  return apiCall<VersionInfo>('/version');
}

export function getCurrentUser() {
  return apiCall<{ uid: string; username: string; isAdmin: boolean }>('/me');
}

export function getConfig() {
  return apiCall<AppConfig>('/config');
}

export function getState() {
  return apiCall<StateData>('/state');
}

export function getLogs() {
  return apiCall<LogData>('/logs');
}

// 返回两个固定 socket（监听 / 上游）的状态与是否正常判断
export function getSockets() {
  return apiCall<SocketOverview>('/sockets');
}

// 返回当前通过 token 识别的活跃用户列表（仅管理员可访问）
export function getActiveUsers() {
  return apiCall<ActiveUserList>('/users');
}

// 返回播放记录（通过代理检测、关联用户的播放历史）。
// user 为空时返回全部用户最近记录（仅管理员）；limit 为条数上限。
export function getPlaylist(user?: string, limit: number = 100) {
  const params = new URLSearchParams();
  if (user) params.set('user', user);
  if (limit > 0) params.set('limit', String(limit));
  const qs = params.toString();
  return apiCall<PlaylistData>(`/playlist${qs ? `?${qs}` : ''}`);
}

// 返回同步记录（每次 ListenBrainz / Last.fm 歌单同步的成功/失败记录）。
// user 为空时返回全部用户最近记录（仅管理员）；limit 为条数上限。
export function getSyncLog(user?: string, limit: number = 200) {
  const params = new URLSearchParams();
  if (user) params.set('user', user);
  if (limit > 0) params.set('limit', String(limit));
  const qs = params.toString();
  return apiCall<SyncLogData>(`/synclog${qs ? `?${qs}` : ''}`);
}

export function saveUser(name: string, data: UserAccount) {
  return apiCall(`/user/${encodeURIComponent(name)}`, 'POST', data);
}

export function deleteUser(name: string) {
  return apiCall(`/user/${encodeURIComponent(name)}`, 'DELETE');
}

export function saveSettings(settings: AppConfig) {
  return apiCall('/settings', 'PUT', settings);
}

// 返回本地音乐目录列表（仅管理员可访问）
export function getLibrary() {
  return apiCall<{ directories: string[]; scan_interval?: string; mbid_online_lookup?: boolean }>('/library');
}

// 保存本地音乐目录列表（仅管理员可访问）
export function saveLibrary(directories: string[], scanInterval: string, mbidOnlineLookup: boolean) {
  return apiCall<{ ok: boolean; directories: string[]; scan_interval?: string; mbid_online_lookup?: boolean }>(
    '/library',
    'PUT',
    {
      directories,
      scan_interval: scanInterval,
      mbid_online_lookup: mbidOnlineLookup,
    },
  );
}

export function startLastFmAuth(apiKey: string, apiSecret: string, username: string) {
  return apiCall<{ auth_url: string; token: string }>('/lastfm/auth', 'POST', {
    api_key: apiKey,
    api_secret: apiSecret,
    username,
  });
}

export function pollLastFmAuth(apiKey: string, apiSecret: string, username: string) {
  return apiCall<{
    authorized: boolean;
    expired?: boolean;
    error?: string;
    session_key?: string;
    lastfm_username?: string;
  }>('/lastfm/poll', 'POST', {
    api_key: apiKey,
    api_secret: apiSecret,
    username,
  });
}

// ===== 升级相关 API =====

export function checkUpgrade() {
  return apiCall<{
    current_version: string;
    latest_version: string;
    has_update: boolean;
    repo_source: string;
    upgrade_allowed: boolean;
  }>('/upgrade/check');
}

export function doUpgrade() {
  return apiCall<{ ok: boolean; latest_version: string; message: string }>('/upgrade', 'POST');
}

export { BASE_URL };
