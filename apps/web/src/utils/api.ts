import axios from 'axios';

export const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api/v1';
export const API_HOST = import.meta.env.VITE_API_HOST || 'http://localhost:8080';
export const WS_HOST = import.meta.env.VITE_WS_HOST || 'ws://localhost:8080';

const api = axios.create({
  baseURL: API_BASE_URL,
  timeout: 30000,
});

const sanitizeToken = (token: string | null) => {
  if (!token) return '';
  if (token.startsWith('"') && token.endsWith('"')) {
    return token.slice(1, -1);
  }
  return token;
};

export const clearStoredAuth = () => {
  localStorage.removeItem('user');
  localStorage.removeItem('token');
};

export const getStoredToken = () => sanitizeToken(localStorage.getItem('token'));

const parseJsonResponse = async (res: Response) => {
  const contentType = res.headers.get('content-type') || '';
  if (contentType.includes('application/json')) {
    return res.json();
  }

  const text = await res.text();
  const preview = text.replace(/\s+/g, ' ').trim().slice(0, 120);
  throw new Error(`接口未返回 JSON，实际返回: ${preview || 'empty response'}`);
};

// Add a request interceptor to include the token
api.interceptors.request.use((config) => {
  const token = getStoredToken();
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
    config.headers.Token = token; // Support both Token and Authorization headers
  }
  return config;
}, (error) => {
  return Promise.reject(error);
});

export interface Video {
  id: number;
  title: string;
  cover: string;
  desc: string;
  video_url: string;
  like_count: number;
  comment_count: number;
  episode_id?: number;
  analysis_status?: string;
}

export interface Highlight {
  id: number;
  time_point_ms: number;
  type: string;
  content: string;
  component_json: string;
  total_count: number;
}

export interface BranchPoint {
  id: number;
  time_point_ms: number;
  options: string[];
  prompt_hint?: string;
}

export interface VideoComment {
  id: number;
  user_id: string;
  body: string;
  created_at: string;
}

export const fetchVideos = async (): Promise<Video[]> => {
  const res = await api.get('/videos');
  return res.data.data;
};

export const fetchMyVideos = async (): Promise<Video[]> => {
  const res = await api.get('/videos/mine');
  return res.data.data;
};

export const deleteVideo = async (videoId: number) => {
  const res = await api.delete(`/videos/${videoId}`);
  return res.data;
};

export const updateVideo = async (videoId: number, title: string, desc: string) => {
  const res = await api.put(`/videos/${videoId}`, { title, desc });
  return res.data;
};

export const likeVideo = async (videoId: number, userId: string) => {
  const res = await api.post(`/videos/${videoId}/like?user_id=${userId}`);
  return res.data;
};

export const unlikeVideo = async (videoId: number, userId: string) => {
  const res = await api.delete(`/videos/${videoId}/like?user_id=${userId}`);
  return res.data;
};

export const fetchComments = async (videoId: number): Promise<VideoComment[]> => {
  const res = await api.get(`/videos/${videoId}/comments`);
  return res.data.data;
};

export const addComment = async (videoId: number, userId: string, body: string) => {
  const res = await api.post(`/videos/${videoId}/comments`, {
    user_id: userId,
    body,
  });
  return res.data;
};

export const ensureAuthenticated = async () => {
  const token = getStoredToken();
  if (!token) {
    throw new Error('请先重新登录，再上传大文件。');
  }

  const res = await api.get('/auth/me');
  const data = res.data;
  if (!data || (data.code !== 0 && data.code !== 200)) {
    throw new Error(data?.msg || '登录状态已失效，请重新登录。');
  }
  return data.data;
};

export const uploadVideo = async (title: string, desc: string, file: File) => {
  const formData = new FormData();
  formData.append('title', title);
  formData.append('desc', desc);
  formData.append('video', file);
  
  const token = getStoredToken();

  const res = await fetch(`${API_BASE_URL}/videos/upload`, {
    method: 'POST',
    headers: {
      'Authorization': `Bearer ${token}`,
      'Token': token
    },
    body: formData
  });
  
  const data = await parseJsonResponse(res);
  if (!res.ok || (data.code !== 0 && data.code !== 200)) {
    if ((data.msg || '').toLowerCase().includes('unauthorized')) {
      clearStoredAuth();
    }
    throw new Error(data.msg || 'Upload failed');
  }
  return data;
};

export const fetchHighlights = async (episodeId: number): Promise<Highlight[]> => {
  const res = await api.get(`/episodes/${episodeId}/highlights`);
  return res.data.data;
};

export const fetchBranchPoints = async (episodeId: number): Promise<BranchPoint[]> => {
  const res = await api.get(`/episodes/${episodeId}/branch-points`);
  return res.data.data;
};

export const interactHighlight = async (episodeId: number, highlightId: number, userId: string) => {
  const res = await api.post('/interact', {
    episode_id: episodeId,
    highlight_id: highlightId,
    user_id: userId,
  });
  return res.data;
};

export const generateBranch = async (episodeId: number, branchPointId: number, choice: string, userId: string) => {
  const res = await api.post('/branches/generate', {
    episode_id: episodeId,
    branch_point_id: branchPointId,
    choice,
    user_id: userId,
  });
  return res.data.data;
};

export interface Danmaku {
  id?: number;
  user_id: string;
  content: string;
  time_point_ms: number;
  color?: string;
  type?: number;
}

export const fetchDanmakus = async (episodeId: number, startMs: number, endMs: number): Promise<Danmaku[]> => {
  const res = await api.get(`/episodes/${episodeId}/danmakus`, {
    params: { start_ms: startMs, end_ms: endMs }
  });
  return res.data.data;
};

export const sendDanmaku = async (episodeId: number, danmaku: Danmaku) => {
  const res = await api.post(`/episodes/${episodeId}/danmakus`, danmaku);
  return res.data;
};

export default api;
