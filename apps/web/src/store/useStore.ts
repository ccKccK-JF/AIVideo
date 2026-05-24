import { create } from 'zustand';
import { Video } from '../utils/api';

interface User {
  id: number;
  username: string;
  nickname: string;
}

interface StoreState {
  userId: string;
  user: User | null;
  token: string | null;
  videos: Video[];
  setVideos: (videos: Video[]) => void;
  setUserId: (id: string) => void;
  setAuth: (user: User, token: string) => void;
  logout: () => void;
}

export const useStore = create<StoreState>((set) => ({
  userId: localStorage.getItem('userId') || 'web_user_' + Math.random().toString(36).substr(2, 9),
  user: JSON.parse(localStorage.getItem('user') || 'null'),
  token: localStorage.getItem('token'),
  videos: [],
  setVideos: (videos) => set({ videos }),
  setUserId: (userId) => {
    localStorage.setItem('userId', userId);
    set({ userId });
  },
  setAuth: (user, token) => {
    localStorage.setItem('user', JSON.stringify(user));
    localStorage.setItem('token', token);
    set({ user, token });
  },
  logout: () => {
    localStorage.removeItem('user');
    localStorage.removeItem('token');
    set({ user: null, token: null });
  },
}));
