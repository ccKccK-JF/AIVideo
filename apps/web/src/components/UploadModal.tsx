import React, { useState } from 'react';
import { motion, AnimatePresence } from 'framer-motion';
import { X, Upload, Film, CheckCircle2, Loader2 } from 'lucide-react';
import { GlassCard } from './GlassCard';
import { clearStoredAuth, ensureAuthenticated, uploadVideo } from '../utils/api';

import { useStore } from '../store/useStore';

interface UploadModalProps {
  isOpen: boolean;
  onClose: () => void;
  onSuccess: () => void;
  onRequireAuth: () => void;
}

export const UploadModal: React.FC<UploadModalProps> = ({ isOpen, onClose, onSuccess, onRequireAuth }) => {
  const { user, logout } = useStore();
  const [title, setTitle] = useState('');
  const [desc, setDesc] = useState('');
  const [file, setFile] = useState<File | null>(null);
  const [status, setStatus] = useState<'idle' | 'uploading' | 'success' | 'error'>('idle');
  const [error, setError] = useState('');

  const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    if (e.target.files && e.target.files[0]) {
      setFile(e.target.files[0]);
    }
  };

  const handleUpload = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!title || !desc || !file) return;

    if (!user) {
      setError('Please login first to upload videos.');
      return;
    }

    setStatus('uploading');
    setError('');

    try {
      await ensureAuthenticated();
      await uploadVideo(title, desc, file);
      setStatus('success');
      setTimeout(() => {
        onSuccess();
        onClose();
        reset();
      }, 2000);
    } catch (err: any) {
      console.error(err);
      setStatus('error');
      const message = err.message || 'Upload failed. Please check backend connection.';
      if (message.toLowerCase().includes('unauthorized')) {
        clearStoredAuth();
        logout();
        onRequireAuth();
        setError('登录状态已失效，请重新登录后再上传。大文件尚未开始上传。');
        return;
      }
      setError(message);
    }
  };

  const reset = () => {
    setTitle('');
    setDesc('');
    setFile(null);
    setStatus('idle');
    setError('');
  };

  return (
    <AnimatePresence>
      {isOpen && (
        <>
          <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            onClick={onClose}
            className="fixed inset-0 bg-black/80 backdrop-blur-md z-[100]"
          />
          <motion.div
            initial={{ opacity: 0, scale: 0.9, y: 20 }}
            animate={{ opacity: 1, scale: 1, y: 0 }}
            exit={{ opacity: 0, scale: 0.9, y: 20 }}
            className="fixed inset-0 m-auto w-full max-w-lg h-fit z-[110] p-6"
          >
            <GlassCard className="border-white/20 p-8 shadow-2xl">
              <div className="flex justify-between items-center mb-8">
                <h3 className="text-2xl font-display font-semibold text-champagne">Upload New Drama</h3>
                <button onClick={onClose} className="p-2 hover:bg-white/10 rounded-full transition-colors">
                  <X className="w-6 h-6" />
                </button>
              </div>

              {status === 'success' ? (
                <div className="py-12 flex flex-col items-center gap-6 text-center">
                  <motion.div
                    initial={{ scale: 0 }}
                    animate={{ scale: 1 }}
                    className="w-20 h-20 bg-green-500/20 rounded-full flex items-center justify-center"
                  >
                    <CheckCircle2 className="w-10 h-10 text-green-500" />
                  </motion.div>
                  <div>
                    <h4 className="text-xl font-medium mb-2">Upload Successful!</h4>
                    <p className="text-white/60">AI is now analyzing your masterpiece...</p>
                  </div>
                </div>
              ) : (
                <form onSubmit={handleUpload} className="space-y-6">
                  <div className="space-y-2">
                    <label className="text-sm font-medium text-white/60 ml-1">Drama Title</label>
                    <input
                      type="text"
                      required
                      value={title}
                      onChange={(e) => setTitle(e.target.value)}
                      placeholder="e.g., The Silent Echo"
                      className="w-full bg-white/5 border border-white/10 rounded-xl px-4 py-3 focus:outline-none focus:border-rose-gold/50 transition-colors"
                    />
                  </div>

                  <div className="space-y-2">
                    <label className="text-sm font-medium text-white/60 ml-1">Plot Summary (For AI Analysis)</label>
                    <textarea
                      required
                      value={desc}
                      onChange={(e) => setDesc(e.target.value)}
                      placeholder="Describe the story briefly so AI can generate accurate highlights and branches..."
                      rows={3}
                      className="w-full bg-white/5 border border-white/10 rounded-xl px-4 py-3 focus:outline-none focus:border-rose-gold/50 transition-colors resize-none"
                    />
                  </div>

                  <div className="space-y-2">
                    <label className="text-sm font-medium text-white/60 ml-1">Video File</label>
                    <div className="relative group">
                      <input
                        type="file"
                        required
                        accept="video/*"
                        onChange={handleFileChange}
                        className="absolute inset-0 w-full h-full opacity-0 cursor-pointer z-10"
                      />
                      <div className="border-2 border-dashed border-white/10 group-hover:border-rose-gold/30 rounded-2xl p-10 flex flex-col items-center gap-4 transition-all bg-white/5">
                        <div className="p-4 rounded-full bg-white/5 group-hover:bg-rose-gold/10 transition-colors">
                          {file ? <Film className="w-8 h-8 text-rose-gold" /> : <Upload className="w-8 h-8 text-white/40" />}
                        </div>
                        <div className="text-center">
                          <p className="text-sm font-medium">{file ? file.name : 'Click or drag to upload video'}</p>
                          <p className="text-xs text-white/40 mt-1">MP4, MOV up to 100MB</p>
                        </div>
                      </div>
                    </div>
                  </div>

                  {error && (
                    <p className="text-rose-500 text-xs bg-rose-500/10 p-3 rounded-lg border border-rose-500/20">
                      {error}
                    </p>
                  )}

                  <button
                    type="submit"
                    disabled={status === 'uploading' || !title || !desc || !file}
                    className="w-full py-4 bg-gradient-to-r from-rose-gold to-champagne hover:opacity-90 text-onyx font-bold rounded-xl transition-all shadow-lg flex items-center justify-center gap-2 disabled:opacity-50"
                  >
                    {status === 'uploading' ? (
                      <>
                        <Loader2 className="w-5 h-5 animate-spin" />
                        Uploading & Processing...
                      </>
                    ) : (
                      'Publish Drama'
                    )}
                  </button>
                </form>
              )}
            </GlassCard>
          </motion.div>
        </>
      )}
    </AnimatePresence>
  );
};
