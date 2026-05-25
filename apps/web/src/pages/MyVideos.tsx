import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { Play, Edit2, Trash2, ArrowLeft } from 'lucide-react';
import { motion } from 'framer-motion';
import { fetchMyVideos, deleteVideo } from '../utils/api';
import type { Video } from '../utils/api';
import { useStore } from '../store/useStore';
import { GlassCard } from '../components/GlassCard';
import { EditVideoModal } from '../components/EditVideoModal';

export const MyVideos = () => {
  const { user } = useStore();
  const navigate = useNavigate();
  const [videos, setVideos] = useState<Video[]>([]);
  const [loading, setLoading] = useState(true);
  const [editingVideo, setEditingVideo] = useState<Video | null>(null);

  const loadMyVideos = () => {
    setLoading(true);
    fetchMyVideos()
      .then((data) => {
        setVideos(data || []);
        setLoading(false);
      })
      .catch((err) => {
        console.error(err);
        setLoading(false);
      });
  };

  useEffect(() => {
    if (!user) {
      navigate('/');
      return;
    }
    loadMyVideos();
  }, [user, navigate]);

  const handleDelete = async (e: React.MouseEvent, id: number) => {
    e.stopPropagation();
    if (window.confirm('Are you sure you want to delete this video? This action cannot be undone.')) {
      try {
        await deleteVideo(id);
        setVideos(videos.filter(v => v.id !== id));
      } catch (err) {
        console.error('Failed to delete video', err);
        alert('Failed to delete video. Please try again.');
      }
    }
  };

  const handleEdit = (e: React.MouseEvent, video: Video) => {
    e.stopPropagation();
    setEditingVideo(video);
  };

  return (
    <div className="min-h-screen pt-24 pb-12 px-6 md:px-12 lg:px-24">
      <header className="mb-12">
        <button 
          onClick={() => navigate('/')}
          className="flex items-center gap-2 text-white/60 hover:text-white mb-6 transition-colors"
        >
          <ArrowLeft className="w-5 h-5" />
          Back to Home
        </button>
        <motion.h1 
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          className="text-4xl md:text-5xl font-display font-semibold mb-4 text-champagne"
        >
          My Works
        </motion.h1>
        <motion.p 
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.1 }}
          className="text-white/60 text-lg"
        >
          Manage your uploaded interactive dramas.
        </motion.p>
      </header>

      {loading ? (
        <div className="flex justify-center items-center h-64">
          <div className="animate-spin rounded-full h-12 w-12 border-t-2 border-b-2 border-champagne"></div>
        </div>
      ) : videos.length === 0 ? (
        <div className="flex flex-col items-center justify-center h-64 text-center">
          <p className="text-xl text-white/50 mb-4">You haven't uploaded any videos yet.</p>
          <button 
            onClick={() => navigate('/')}
            className="px-6 py-3 bg-white/10 hover:bg-white/20 rounded-xl transition-colors"
          >
            Go upload one
          </button>
        </div>
      ) : (
        <div className="columns-1 sm:columns-2 lg:columns-3 xl:columns-4 gap-6 space-y-6">
          {videos.map((video, idx) => (
            <motion.div
              key={video.id}
              initial={{ opacity: 0, scale: 0.9 }}
              animate={{ opacity: 1, scale: 1 }}
              transition={{ delay: idx * 0.1 }}
              className="break-inside-avoid"
            >
              <GlassCard 
                className="group relative overflow-hidden p-0 cursor-pointer"
                onClick={() => {
                  if (video.analysis_status !== 'processing') {
                    navigate(`/video/${video.id}`, { state: { video } })
                  }
                }}
              >
                <div className="aspect-[9/16] w-full overflow-hidden bg-zinc-900">
                  <img 
                    src={video.cover || 'https://images.unsplash.com/photo-1618005182384-a83a8bd57fbe?q=80&w=2564&auto=format&fit=crop'} 
                    alt={video.title}
                    className="w-full h-full object-cover transition-transform duration-700 group-hover:scale-105 opacity-80 group-hover:opacity-100"
                  />
                </div>
                <div className="absolute inset-0 bg-gradient-to-t from-black/90 via-black/30 to-transparent flex flex-col justify-between p-6">
                  <div className="flex justify-end gap-2 opacity-0 group-hover:opacity-100 transition-opacity">
                    <button 
                      onClick={(e) => handleEdit(e, video)}
                      className="p-2 bg-white/20 backdrop-blur-md rounded-full hover:bg-white/40 transition-colors"
                      title="Edit"
                    >
                      <Edit2 className="w-4 h-4 text-white" />
                    </button>
                    <button 
                      onClick={(e) => handleDelete(e, video.id)}
                      className="p-2 bg-red-500/50 backdrop-blur-md rounded-full hover:bg-red-500/80 transition-colors"
                      title="Delete"
                    >
                      <Trash2 className="w-4 h-4 text-white" />
                    </button>
                  </div>
                  
                  <div>
                    <h3 className="text-xl font-medium mb-2 font-display">{video.title}</h3>
                    <p className="text-sm text-white/70 line-clamp-2">{video.desc || 'No description'}</p>
                  </div>
                </div>
                
                {video.analysis_status === 'processing' ? (
                  <div className="absolute top-4 left-4 px-3 py-1.5 bg-black/50 backdrop-blur-md rounded-full border border-champagne/30 flex items-center gap-2">
                    <div className="w-2 h-2 rounded-full bg-champagne animate-pulse"></div>
                    <span className="text-xs text-champagne font-medium tracking-wider uppercase">AI Processing</span>
                  </div>
                ) : (
                  <div className="absolute inset-0 flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity duration-300 pointer-events-none">
                    <div className="w-16 h-16 rounded-full bg-white/20 backdrop-blur-md flex items-center justify-center">
                      <Play className="w-6 h-6 text-white fill-white ml-1" />
                    </div>
                  </div>
                )}
              </GlassCard>
            </motion.div>
          ))}
        </div>
      )}

      <EditVideoModal
        isOpen={!!editingVideo}
        video={editingVideo}
        onClose={() => setEditingVideo(null)}
        onSuccess={loadMyVideos}
      />
    </div>
  );
};
