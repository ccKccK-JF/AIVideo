import { create } from 'zustand';
import { Video } from '../utils/api';

interface StoreState {
  userId: string;
  videos: Video[];
  setVideos: (videos: Video[]) => void;
  setUserId: (id: string) => void;
}

export const useStore = create<StoreState>((set) => ({
  userId: 'web_user_' + Math.random().toString(36).substr(2, 9),
  videos: [],
  setVideos: (videos) => set({ videos }),
  setUserId: (userId) => set({ userId }),
}));
