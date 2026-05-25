import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { Play, Plus, User, LogOut, Video as VideoIcon } from 'lucide-react';
import { motion, AnimatePresence } from 'framer-motion';
import { fetchVideos } from '../utils/api';
import { useStore } from '../store/useStore';
import { GlassCard } from '../components/GlassCard';
import { UploadModal } from '../components/UploadModal';
import { AuthModal } from '../components/AuthModal';

export const Home = () => {
  const { videos, setVideos, user, logout } = useStore();
  const [loading, setLoading] = useState(true);
  const [isUploadOpen, setIsUploadOpen] = useState(false);
  const [isAuthOpen, setIsAuthOpen] = useState(false);
  const [isUserMenuOpen, setIsUserMenuOpen] = useState(false);
  const navigate = useNavigate();

  const loadVideos = () => {
    setLoading(true);
    fetchVideos().then((data) => {
      // Filter videos that are ready or processing
      const validVideos = (data || []).filter(v => v.analysis_status === 'ready' || v.analysis_status === 'processing');
      setVideos(validVideos);
      setLoading(false);
    }).catch(err => {
      console.error(err);
      setLoading(false);
    });
  };

  useEffect(() => {
    loadVideos();
  }, [setVideos]);

  return (
    <div className="min-h-screen pt-24 pb-12 px-6 md:px-12 lg:px-24">
      <header className="mb-16 flex flex-col md:flex-row justify-between items-start md:items-end gap-8">
        <div>
          <motion.h1 
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            className="text-5xl md:text-7xl font-display font-semibold mb-4 text-champagne"
          >
            Cinema AI
          </motion.h1>
          <motion.p 
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ delay: 0.1 }}
            className="text-white/60 text-lg md:text-xl max-w-md"
          >
            Immersive interactive storytelling. AI-driven plots, your choices.
          </motion.p>
        </div>

        <div className="flex items-center gap-4">
          <motion.button
            whileHover={{ scale: 1.05 }}
            whileTap={{ scale: 0.95 }}
            onClick={() => setIsUploadOpen(true)}
            className="flex items-center gap-2 px-6 py-4 bg-rose-gold text-white font-bold rounded-2xl shadow-lg shadow-rose-gold/20 hover:bg-rose-gold/90 transition-all"
          >
            <Plus className="w-5 h-5" />
            Upload Drama
          </motion.button>

          <div className="relative">
            {user ? (
              <div className="flex items-center gap-4">
                <motion.button
                  whileHover={{ scale: 1.05 }}
                  whileTap={{ scale: 0.95 }}
                  onClick={() => setIsUserMenuOpen(!isUserMenuOpen)}
                  className="flex items-center gap-3 px-4 py-3 bg-white/10 rounded-2xl border border-white/10 hover:bg-white/20 transition-all"
                >
                  <div className="w-8 h-8 rounded-full bg-gradient-to-br from-rose-gold to-champagne flex items-center justify-center text-onyx font-bold text-xs">
                    {user.nickname.substring(0, 1).toUpperCase()}
                  </div>
                  <span className="text-sm font-medium hidden sm:block">{user.nickname}</span>
                </motion.button>
                
                <AnimatePresence>
                  {isUserMenuOpen && (
                    <motion.div
                      initial={{ opacity: 0, y: 10, scale: 0.95 }}
                      animate={{ opacity: 1, y: 0, scale: 1 }}
                      exit={{ opacity: 0, y: 10, scale: 0.95 }}
                      className="absolute right-0 top-full mt-2 w-48 z-50"
                    >
                      <GlassCard className="p-2 border-white/20 shadow-xl flex flex-col gap-1">
                        <button 
                          onClick={() => {
                            setIsUserMenuOpen(false);
                            navigate('/my-videos');
                          }}
                          className="w-full flex items-center gap-3 px-4 py-3 text-sm text-white/80 hover:text-white hover:bg-white/10 rounded-xl transition-colors"
                        >
                          <VideoIcon className="w-4 h-4" />
                          My Works
                        </button>
                        <div className="h-px bg-white/10 w-full my-1"></div>
                        <button 
                          onClick={() => {
                            logout();
                            setIsUserMenuOpen(false);
                          }}
                          className="w-full flex items-center gap-3 px-4 py-3 text-sm text-rose-500 hover:bg-white/5 rounded-xl transition-colors"
                        >
                          <LogOut className="w-4 h-4" />
                          Sign Out
                        </button>
                      </GlassCard>
                    </motion.div>
                  )}
                </AnimatePresence>
              </div>
            ) : (
              <motion.button
                whileHover={{ scale: 1.05 }}
                whileTap={{ scale: 0.95 }}
                onClick={() => setIsAuthOpen(true)}
                className="flex items-center gap-2 px-6 py-4 bg-white/10 text-white font-bold rounded-2xl border border-white/10 hover:bg-white/20 transition-all"
              >
                <User className="w-5 h-5" />
                Sign In
              </motion.button>
            )}
          </div>
        </div>
      </header>

      <UploadModal 
        isOpen={isUploadOpen} 
        onClose={() => setIsUploadOpen(false)} 
        onSuccess={loadVideos} 
        onRequireAuth={() => {
          setIsUploadOpen(false);
          setIsAuthOpen(true);
        }}
      />

      <AuthModal
        isOpen={isAuthOpen}
        onClose={() => setIsAuthOpen(false)}
      />

      {loading ? (
        <div className="flex justify-center items-center h-64">
          <div className="animate-spin rounded-full h-12 w-12 border-t-2 border-b-2 border-champagne"></div>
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
                className={`group relative overflow-hidden p-0 ${video.analysis_status === 'processing' ? 'cursor-not-allowed opacity-80' : 'cursor-pointer'}`}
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
                <div className="absolute inset-0 bg-gradient-to-t from-black/80 via-black/20 to-transparent flex flex-col justify-end p-6">
                  <h3 className="text-xl font-medium mb-2 font-display">{video.title}</h3>
                  <p className="text-sm text-white/70 line-clamp-2">{video.desc || 'Waiting for AI analysis...'}</p>
                </div>
                
                {video.analysis_status === 'processing' ? (
                  <div className="absolute top-4 right-4 px-3 py-1.5 bg-black/50 backdrop-blur-md rounded-full border border-champagne/30 flex items-center gap-2">
                    <div className="w-2 h-2 rounded-full bg-champagne animate-pulse"></div>
                    <span className="text-xs text-champagne font-medium tracking-wider uppercase">AI Processing</span>
                  </div>
                ) : (
                  <div className="absolute inset-0 flex items-center justify-center opacity-0 group-hover:opacity-100 transition-opacity duration-300">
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
    </div>
  );
};
