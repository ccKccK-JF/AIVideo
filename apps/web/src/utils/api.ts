import axios from 'axios';

const api = axios.create({
  baseURL: 'http://localhost:8080/api/v1',
  timeout: 10000,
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

export const fetchVideos = async (): Promise<Video[]> => {
  const res = await api.get('/videos');
  return res.data.data;
};

export const fetchHighlights = async (episodeId: number): Promise<Highlight[]> => {
  const res = await api.get(`/episodes/${episodeId}/highlights`);
  return res.data.data;
};

export const fetchBranchPoints = async (episodeId: number): Promise<BranchPoint[]> => {
  const res = await api.get(`/episodes/${episodeId}/branch_points`);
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
  const res = await api.post('/branch/generate', {
    episode_id: episodeId,
    branch_point_id: branchPointId,
    choice,
    user_id: userId,
  });
  return res.data.data;
};

export default api;
