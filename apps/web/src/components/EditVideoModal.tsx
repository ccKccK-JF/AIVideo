import React, { useState } from 'react';
import { motion, AnimatePresence } from 'framer-motion';
import { X, Loader2 } from 'lucide-react';
import { updateVideo } from '../utils/api';
import type { Video } from '../utils/api';

interface EditVideoModalProps {
  isOpen: boolean;
  video: Video | null;
  onClose: () => void;
  onSuccess: () => void;
}

export const EditVideoModal: React.FC<EditVideoModalProps> = ({
  isOpen,
  video,
  onClose,
  onSuccess,
}) => {
  const [title, setTitle] = useState(video?.title || '');
  const [desc, setDesc] = useState(video?.desc || '');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  // Update state when video changes
  React.useEffect(() => {
    if (video) {
      setTitle(video.title || '');
      setDesc(video.desc || '');
    }
  }, [video]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!video) return;
    
    if (!title.trim()) {
      setError('Title is required');
      return;
    }

    setLoading(true);
    setError('');

    try {
      await updateVideo(video.id, title, desc);
      onSuccess();
      onClose();
    } catch (err: any) {
      setError(err.response?.data?.msg || err.message || 'Failed to update video');
    } finally {
      setLoading(false);
    }
  };

  if (!isOpen || !video) return null;

  return (
    <AnimatePresence>
      <div className="fixed inset-0 z-50 flex items-center justify-center p-4 sm:p-6">
        <motion.div
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          exit={{ opacity: 0 }}
          onClick={onClose}
          className="absolute inset-0 bg-black/80 backdrop-blur-sm"
        />

        <motion.div
          initial={{ opacity: 0, scale: 0.95, y: 20 }}
          animate={{ opacity: 1, scale: 1, y: 0 }}
          exit={{ opacity: 0, scale: 0.95, y: 20 }}
          className="relative w-full max-w-lg overflow-hidden rounded-3xl bg-zinc-900/90 border border-white/10 shadow-2xl p-6 sm:p-8 backdrop-blur-xl"
        >
          <button
            onClick={onClose}
            className="absolute right-6 top-6 text-white/50 hover:text-white transition-colors"
          >
            <X className="w-6 h-6" />
          </button>

          <div className="mb-8">
            <h2 className="text-2xl font-display font-semibold text-champagne mb-2">Edit Drama</h2>
            <p className="text-white/60">Update your video details</p>
          </div>

          <form onSubmit={handleSubmit} className="space-y-6">
            <div>
              <label className="block text-sm font-medium text-white/80 mb-2">
                Title
              </label>
              <input
                type="text"
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                className="w-full px-4 py-3 bg-black/50 border border-white/10 rounded-xl text-white focus:outline-none focus:border-champagne/50 focus:ring-1 focus:ring-champagne/50 transition-all placeholder:text-white/30"
                placeholder="Enter an engaging title"
                disabled={loading}
              />
            </div>

            <div>
              <label className="block text-sm font-medium text-white/80 mb-2">
                Description
              </label>
              <textarea
                value={desc}
                onChange={(e) => setDesc(e.target.value)}
                rows={4}
                className="w-full px-4 py-3 bg-black/50 border border-white/10 rounded-xl text-white focus:outline-none focus:border-champagne/50 focus:ring-1 focus:ring-champagne/50 transition-all placeholder:text-white/30 resize-none"
                placeholder="Describe your story..."
                disabled={loading}
              />
            </div>

            {error && (
              <div className="p-4 bg-red-500/10 border border-red-500/20 rounded-xl">
                <p className="text-sm text-red-400">{error}</p>
              </div>
            )}

            <button
              type="submit"
              disabled={loading}
              className="w-full py-4 bg-gradient-to-r from-rose-gold to-champagne text-onyx font-bold rounded-xl shadow-lg hover:shadow-xl hover:opacity-90 transition-all disabled:opacity-50 disabled:cursor-not-allowed flex justify-center items-center gap-2"
            >
              {loading ? (
                <>
                  <Loader2 className="w-5 h-5 animate-spin" />
                  Saving...
                </>
              ) : (
                'Save Changes'
              )}
            </button>
          </form>
        </motion.div>
      </div>
    </AnimatePresence>
  );
};
