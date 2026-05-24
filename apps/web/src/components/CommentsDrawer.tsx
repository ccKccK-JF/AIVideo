import React, { useState, useEffect } from 'react';
import { motion, AnimatePresence } from 'framer-motion';
import { X, Send } from 'lucide-react';
import { fetchComments, addComment, VideoComment } from '../utils/api';
import { GlassCard } from './GlassCard';

interface CommentsDrawerProps {
  isOpen: boolean;
  onClose: () => void;
  videoId: number;
  userId: string;
}

export const CommentsDrawer: React.FC<CommentsDrawerProps> = ({ isOpen, onClose, videoId, userId }) => {
  const [comments, setComments] = useState<VideoComment[]>([]);
  const [newComment, setNewComment] = useState('');
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    if (isOpen && videoId) {
      loadComments();
    }
  }, [isOpen, videoId]);

  const loadComments = async () => {
    try {
      const data = await fetchComments(videoId);
      setComments(data || []);
    } catch (err) {
      console.error('Failed to load comments', err);
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!newComment.trim() || loading) return;

    setLoading(true);
    try {
      await addComment(videoId, userId, newComment);
      setNewComment('');
      await loadComments();
    } catch (err) {
      console.error('Failed to add comment', err);
    } finally {
      setLoading(false);
    }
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
            className="fixed inset-0 bg-black/60 backdrop-blur-sm z-[60]"
          />
          <motion.div
            initial={{ y: '100%' }}
            animate={{ y: 0 }}
            exit={{ y: '100%' }}
            transition={{ type: 'spring', damping: 25, stiffness: 200 }}
            className="fixed bottom-0 left-0 right-0 h-[70vh] z-[70] px-4 pb-4"
          >
            <GlassCard className="h-full flex flex-col p-0 overflow-hidden border-white/20">
              <div className="flex items-center justify-between p-6 border-b border-white/10">
                <h3 className="text-xl font-display font-semibold">Comments</h3>
                <button onClick={onClose} className="p-2 hover:bg-white/10 rounded-full transition-colors">
                  <X className="w-6 h-6" />
                </button>
              </div>

              <div className="flex-1 overflow-y-auto p-6 space-y-6">
                {comments.length === 0 ? (
                  <div className="h-full flex flex-col items-center justify-center text-white/40 gap-2">
                    <p>No comments yet</p>
                    <p className="text-xs">Be the first to share your thoughts!</p>
                  </div>
                ) : (
                  comments.map((comment) => (
                    <div key={comment.id} className="flex gap-4">
                      <div className="w-10 h-10 rounded-full bg-gradient-to-br from-rose-gold/40 to-champagne/40 flex-shrink-0 flex items-center justify-center text-xs font-bold border border-white/10">
                        {comment.user_id.substring(0, 2).toUpperCase()}
                      </div>
                      <div className="flex-1">
                        <div className="flex items-baseline gap-2 mb-1">
                          <span className="font-medium text-sm text-champagne">{comment.user_id}</span>
                          <span className="text-[10px] text-white/40">
                            {new Date(comment.created_at).toLocaleDateString()}
                          </span>
                        </div>
                        <p className="text-sm text-white/80 leading-relaxed">{comment.body}</p>
                      </div>
                    </div>
                  ))
                )}
              </div>

              <form onSubmit={handleSubmit} className="p-6 border-t border-white/10 bg-black/20">
                <div className="relative flex items-center gap-3">
                  <input
                    type="text"
                    value={newComment}
                    onChange={(e) => setNewComment(e.target.value)}
                    placeholder="Add a comment..."
                    className="flex-1 bg-white/10 border border-white/10 rounded-xl px-4 py-3 text-sm focus:outline-none focus:border-rose-gold/50 transition-colors"
                  />
                  <button
                    type="submit"
                    disabled={!newComment.trim() || loading}
                    className="p-3 bg-rose-gold text-white rounded-xl disabled:opacity-50 disabled:cursor-not-allowed hover:bg-rose-gold/80 transition-all"
                  >
                    <Send className="w-5 h-5" />
                  </button>
                </div>
              </form>
            </GlassCard>
          </motion.div>
        </>
      )}
    </AnimatePresence>
  );
};
