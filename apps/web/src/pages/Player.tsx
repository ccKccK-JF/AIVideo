import { useEffect, useRef, useState } from 'react';
import { useLocation, useNavigate, useParams } from 'react-router-dom';
import { motion, AnimatePresence } from 'framer-motion';
import { ArrowLeft, Heart, MessageCircle, Share2, Sparkles } from 'lucide-react';
import { fetchHighlights, fetchBranchPoints, interactHighlight, generateBranch, Highlight, BranchPoint } from '../utils/api';
import { useStore } from '../store/useStore';
import { GlassCard } from '../components/GlassCard';

export const Player = () => {
  const { id } = useParams();
  const location = useLocation();
  const navigate = useNavigate();
  const video = location.state?.video;
  const { userId } = useStore();
  
  const videoRef = useRef<HTMLVideoElement>(null);
  const [highlights, setHighlights] = useState<Highlight[]>([]);
  const [branchPoints, setBranchPoints] = useState<BranchPoint[]>([]);
  
  const [activeHighlight, setActiveHighlight] = useState<Highlight | null>(null);
  const [activeBranch, setActiveBranch] = useState<BranchPoint | null>(null);
  const [shownHighlights] = useState<Set<number>>(new Set());
  const [shownBranches] = useState<Set<number>>(new Set());
  const [isGenerating, setIsGenerating] = useState(false);
  const [videoUrl, setVideoUrl] = useState(video?.video_url || '');

  // Fetch interaction data
  useEffect(() => {
    if (!video?.episode_id) return;
    
    fetchHighlights(video.episode_id).then(setHighlights).catch(console.error);
    fetchBranchPoints(video.episode_id).then(setBranchPoints).catch(console.error);
  }, [video]);

  // Handle time update for interactions
  const handleTimeUpdate = () => {
    if (!videoRef.current || !video?.episode_id) return;
    const currentMs = videoRef.current.currentTime * 1000;

    // Check highlights
    const hl = highlights.find(h => Math.abs(h.time_point_ms - currentMs) < 500 && !shownHighlights.has(h.id));
    if (hl) {
      setActiveHighlight(hl);
      shownHighlights.add(hl.id);
      
      // Dynamic speed effects based on type
      if (hl.type === 'surprise') {
        videoRef.current.playbackRate = 0.5;
        setTimeout(() => { if (videoRef.current) videoRef.current.playbackRate = 1; }, 2000);
      } else if (hl.type === 'love') {
        videoRef.current.playbackRate = 0.8;
        setTimeout(() => { if (videoRef.current) videoRef.current.playbackRate = 1; }, 2500);
      } else if (hl.type === 'fire') {
        videoRef.current.playbackRate = 1.25;
        setTimeout(() => { if (videoRef.current) videoRef.current.playbackRate = 1; }, 1500);
      }
      
      // Auto-hide highlight after 3 seconds
      setTimeout(() => setActiveHighlight(null), 3000);
    }

    // Check branch points
    const bp = branchPoints.find(b => Math.abs(b.time_point_ms - currentMs) < 500 && !shownBranches.has(b.id));
    if (bp) {
      setActiveBranch(bp);
      shownBranches.add(bp.id);
      videoRef.current.pause();
    }
  };

  const handleInteract = async () => {
    if (!activeHighlight || !video?.episode_id) return;
    try {
      await interactHighlight(video.episode_id, activeHighlight.id, userId);
      setActiveHighlight(null);
    } catch (err) {
      console.error(err);
    }
  };

  const handleBranchChoice = async (choice: string) => {
    if (!activeBranch || !video?.episode_id) return;
    setIsGenerating(true);
    try {
      const res = await generateBranch(video.episode_id, activeBranch.id, choice, userId);
      if (res.video_url) {
        setVideoUrl(res.video_url);
        if (videoRef.current) {
          videoRef.current.src = 'http://localhost:8080' + res.video_url;
          videoRef.current.play();
        }
      }
    } catch (err) {
      console.error(err);
    } finally {
      setIsGenerating(false);
      setActiveBranch(null);
    }
  };

  if (!video) return <div className="p-12">Video not found.</div>;

  return (
    <div className="fixed inset-0 bg-onyx text-white flex items-center justify-center overflow-hidden">
      {/* Back Button */}
      <button 
        onClick={() => navigate(-1)}
        className="absolute top-8 left-8 z-50 p-4 rounded-full bg-black/20 backdrop-blur-md hover:bg-white/10 transition-colors"
      >
        <ArrowLeft className="w-6 h-6" />
      </button>

      {/* Main Video Container */}
      <div className="relative w-full h-full max-w-[500px] bg-black shadow-2xl overflow-hidden">
        <video
          ref={videoRef}
          src={videoUrl.startsWith('http') ? videoUrl : `http://localhost:8080${videoUrl}`}
          className="w-full h-full object-cover"
          autoPlay
          playsInline
          loop={!branchPoints.length}
          onTimeUpdate={handleTimeUpdate}
        />

        {/* Side Interactions */}
        <div className="absolute right-4 bottom-32 flex flex-col gap-6 items-center z-40">
          <button className="flex flex-col items-center gap-1 group">
            <div className="p-3 rounded-full bg-black/20 backdrop-blur-md group-hover:bg-rose-gold/20 transition-all">
              <Heart className="w-7 h-7 text-white group-hover:text-rose-gold transition-colors" />
            </div>
            <span className="text-sm font-medium drop-shadow-md">{video.like_count}</span>
          </button>
          <button className="flex flex-col items-center gap-1 group">
            <div className="p-3 rounded-full bg-black/20 backdrop-blur-md group-hover:bg-white/20 transition-all">
              <MessageCircle className="w-7 h-7 text-white" />
            </div>
            <span className="text-sm font-medium drop-shadow-md">{video.comment_count}</span>
          </button>
          <button className="flex flex-col items-center gap-1 group">
            <div className="p-3 rounded-full bg-black/20 backdrop-blur-md group-hover:bg-white/20 transition-all">
              <Share2 className="w-7 h-7 text-white" />
            </div>
          </button>
        </div>

        {/* Bottom Info */}
        <div className="absolute left-4 bottom-8 right-20 z-40">
          <h2 className="text-2xl font-display font-semibold mb-2 drop-shadow-lg">{video.title}</h2>
          <p className="text-sm text-white/80 line-clamp-2 drop-shadow-md">{video.desc}</p>
        </div>

        {/* Highlight Overlay */}
        <AnimatePresence>
          {activeHighlight && (
            <motion.div
              initial={{ opacity: 0, y: 50, scale: 0.9 }}
              animate={{ opacity: 1, y: 0, scale: 1 }}
              exit={{ opacity: 0, y: 20, scale: 0.9 }}
              className="absolute left-4 bottom-32 z-50 max-w-[280px]"
            >
              <GlassCard className="p-4 border-rose-gold/30 flex flex-col gap-3">
                <div className="flex items-start gap-3">
                  <span className="text-2xl">{JSON.parse(activeHighlight.component_json || '{}').emoji || '✨'}</span>
                  <p className="text-sm leading-snug">{activeHighlight.content}</p>
                </div>
                <button 
                  onClick={handleInteract}
                  className="w-full py-2 bg-rose-gold/80 hover:bg-rose-gold text-white rounded-lg text-sm font-medium transition-colors backdrop-blur-md"
                >
                  {JSON.parse(activeHighlight.component_json || '{}').label || 'Interact'}
                </button>
              </GlassCard>
            </motion.div>
          )}
        </AnimatePresence>

        {/* Branch Point Overlay */}
        <AnimatePresence>
          {activeBranch && (
            <motion.div
              initial={{ opacity: 0, backdropFilter: 'blur(0px)' }}
              animate={{ opacity: 1, backdropFilter: 'blur(16px)' }}
              exit={{ opacity: 0, backdropFilter: 'blur(0px)' }}
              className="absolute inset-0 z-50 flex items-center justify-center bg-black/40 p-6"
            >
              <GlassCard className="w-full max-w-sm p-8 flex flex-col items-center text-center">
                {isGenerating ? (
                  <div className="flex flex-col items-center gap-6 py-8">
                    <motion.div
                      animate={{ rotate: 360 }}
                      transition={{ duration: 3, repeat: Infinity, ease: "linear" }}
                    >
                      <Sparkles className="w-12 h-12 text-champagne" />
                    </motion.div>
                    <div>
                      <h3 className="text-xl font-display text-champagne mb-2">AI Engine Weaving...</h3>
                      <p className="text-sm text-white/60">Crafting your unique storyline</p>
                    </div>
                  </div>
                ) : (
                  <>
                    <h3 className="text-2xl font-display mb-2">Crossroads</h3>
                    <p className="text-white/60 text-sm mb-8">{activeBranch.prompt_hint || 'Make your choice'}</p>
                    
                    <div className="flex flex-col gap-4 w-full">
                      {activeBranch.options.map((opt, i) => (
                        <motion.button
                          key={i}
                          whileHover={{ scale: 1.02 }}
                          whileTap={{ scale: 0.98 }}
                          onClick={() => handleBranchChoice(opt)}
                          className="w-full py-4 px-6 rounded-xl bg-white/10 hover:bg-white/20 border border-white/10 transition-colors text-lg tracking-wide"
                        >
                          {opt}
                        </motion.button>
                      ))}
                    </div>
                  </>
                )}
              </GlassCard>
            </motion.div>
          )}
        </AnimatePresence>
      </div>
    </div>
  );
};
