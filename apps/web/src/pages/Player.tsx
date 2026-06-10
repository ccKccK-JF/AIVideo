import { useEffect, useRef, useState } from 'react';
import { useLocation, useNavigate, useParams } from 'react-router-dom';
import { motion, AnimatePresence } from 'framer-motion';
import { ArrowLeft, Heart, MessageCircle, Share2, Sparkles, Brain } from 'lucide-react';
import { fetchHighlights, fetchBranchPoints, interactHighlight, generateBranch, Highlight, BranchPoint, likeVideo, unlikeVideo, API_HOST, WS_HOST } from '../utils/api';
import { useStore } from '../store/useStore';
import { GlassCard } from '../components/GlassCard';
import { CommentsDrawer } from '../components/CommentsDrawer';
import { DanmakuOverlay } from '../components/DanmakuOverlay';

const parseComponentConfig = (componentJson?: string) => {
  if (!componentJson) return {};
  try {
    return JSON.parse(componentJson);
  } catch {
    return {};
  }
};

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
  const [isCommentsOpen, setIsCommentsOpen] = useState(false);
  const [isLiked, setIsLiked] = useState(false);
  const [likeCount, setLikeCount] = useState(video?.like_count || 0);
  const [showPlotSummary, setShowPlotSummary] = useState(false);
  const [interactionEffect, setInteractionEffect] = useState<{ active: boolean, type: string, emoji: string } | null>(null);
  
  const [currentTimeMs, setCurrentTimeMs] = useState(0);
  const [isPlaying, setIsPlaying] = useState(true);

  // Initialize Web Audio context for sound effects
  const playSoundEffect = (type: string) => {
    try {
      const audioCtx = new (window.AudioContext || (window as any).webkitAudioContext)();
      const oscillator = audioCtx.createOscillator();
      const gainNode = audioCtx.createGain();

      oscillator.connect(gainNode);
      gainNode.connect(audioCtx.destination);

      const now = audioCtx.currentTime;
      
      // Dynamic synth sounds based on interaction type
      if (type === 'surprise' || type === 'shock') {
        oscillator.type = 'sawtooth';
        oscillator.frequency.setValueAtTime(800, now);
        oscillator.frequency.exponentialRampToValueAtTime(100, now + 0.5);
        gainNode.gain.setValueAtTime(0.5, now);
        gainNode.gain.exponentialRampToValueAtTime(0.01, now + 0.5);
        oscillator.start(now);
        oscillator.stop(now + 0.5);
      } else if (type === 'like' || type === 'fire') {
        oscillator.type = 'sine';
        oscillator.frequency.setValueAtTime(400, now);
        oscillator.frequency.linearRampToValueAtTime(800, now + 0.1);
        gainNode.gain.setValueAtTime(0, now);
        gainNode.gain.linearRampToValueAtTime(0.5, now + 0.05);
        gainNode.gain.exponentialRampToValueAtTime(0.01, now + 0.3);
        oscillator.start(now);
        oscillator.stop(now + 0.3);
      } else {
        // Magical sparkle sound
        oscillator.type = 'triangle';
        oscillator.frequency.setValueAtTime(600, now);
        oscillator.frequency.exponentialRampToValueAtTime(1200, now + 0.2);
        gainNode.gain.setValueAtTime(0.3, now);
        gainNode.gain.exponentialRampToValueAtTime(0.01, now + 0.4);
        oscillator.start(now);
        oscillator.stop(now + 0.4);
      }
    } catch (e) {
      console.error('AudioContext error:', e);
    }
  };

  // Fetch interaction data
  useEffect(() => {
    if (!video?.episode_id) return;
    
    fetchHighlights(video.episode_id).then(res => {
      if (Array.isArray(res)) setHighlights(res);
    }).catch(console.error);
    fetchBranchPoints(video.episode_id).then(res => {
      if (Array.isArray(res)) setBranchPoints(res);
    }).catch(console.error);

    // Setup WebSocket for realtime interaction broadcasts
    const wsUrl = `${WS_HOST}/ws?episode_id=${video.episode_id}`;
    const ws = new WebSocket(wsUrl);
    ws.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data);
        if (data.type === 'count_update') {
          // Someone clicked a highlight, show a subtle background effect or floating emoji
          const emoji = data.emoji || '✨';
          
          // We can create a non-intrusive floating particle effect for other users' clicks
          const particle = document.createElement('div');
          particle.innerHTML = emoji;
          particle.className = 'pointer-events-none fixed z-[55] text-4xl animate-float-up opacity-0 drop-shadow-lg';
          
          // Random starting position near the bottom right
          const startX = window.innerWidth - 100 + (Math.random() * 60 - 30);
          particle.style.left = `${startX}px`;
          particle.style.bottom = '150px';
          
          document.body.appendChild(particle);
          
          // Remove after animation
          setTimeout(() => {
            if (document.body.contains(particle)) {
              document.body.removeChild(particle);
            }
          }, 2000);
        }
      } catch (e) {
        console.error('Failed to parse websocket message in Player:', e);
      }
    };

    return () => {
      ws.close();
    };
  }, [video]);

  const toggleLike = async () => {
    if (!video) return;
    try {
      if (isLiked) {
        await unlikeVideo(video.id, userId);
        setLikeCount(prev => prev - 1);
      } else {
        await likeVideo(video.id, userId);
        setLikeCount(prev => prev + 1);
      }
      setIsLiked(!isLiked);
    } catch (err) {
      console.error(err);
    }
  };

  // Handle time update for interactions
  const handleTimeUpdate = () => {
    if (!videoRef.current || !video?.episode_id) return;
    const currentMs = Math.floor(videoRef.current.currentTime * 1000);
    setCurrentTimeMs(currentMs);

    // Check highlights
    const hl = highlights.find(h => Math.abs(h.time_point_ms - currentMs) < 500 && !shownHighlights.has(h.id));
    if (hl) {
      setActiveHighlight(hl);
      shownHighlights.add(hl.id);
      
      // Auto-hide highlight after 4 seconds
      setTimeout(() => setActiveHighlight(null), 4000);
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
      // Trigger rich visual and speed effects based on interaction
      const hlType = activeHighlight.type;
      const componentConfig = parseComponentConfig(activeHighlight.component_json);
      const emoji = componentConfig.emoji || '✨';
      
      setInteractionEffect({ active: true, type: hlType, emoji });
      playSoundEffect(hlType);
      
      if (videoRef.current) {
        // Speed changes based on type (or default to burst speed)
        if (hlType === 'surprise' || hlType === 'shock') {
          videoRef.current.playbackRate = 0.5; // Slow motion
        } else if (hlType === 'fire' || hlType === 'burst' || hlType === 'like') {
          videoRef.current.playbackRate = 1.5; // Fast forward
        } else {
          videoRef.current.playbackRate = 1.25; // Slight fast forward
        }

        // Reset effects after 2.5 seconds
        setTimeout(() => {
          if (videoRef.current) videoRef.current.playbackRate = 1;
          setInteractionEffect(null);
        }, 2500);
      }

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
      // Show loading UI
      const res = await generateBranch(video.episode_id, activeBranch.id, choice, userId);
      if (res.video_url) {
        setVideoUrl(res.video_url);
        // Play the newly generated content
        if (videoRef.current) {
          videoRef.current.src = res.video_url.startsWith('http') ? res.video_url : `${API_HOST}${res.video_url}`;
          videoRef.current.play();
        }
      }
    } catch (err) {
      console.error(err);
      alert('生成剧情分支失败，请稍后重试');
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
      <div className="relative w-full h-full max-w-[500px] bg-black shadow-2xl overflow-hidden group">
        <video
          ref={videoRef}
          src={videoUrl.startsWith('http') ? videoUrl : `${API_HOST}${videoUrl}`}
          className={`w-full h-full object-cover transition-all duration-300 ${
            interactionEffect ? 'brightness-125 contrast-125 saturate-150 blur-[2px]' : ''
          }`}
          autoPlay
          playsInline
          controls
          controlsList="nodownload"
          loop={!branchPoints.length}
          onTimeUpdate={handleTimeUpdate}
          onPlay={() => setIsPlaying(true)}
          onPause={() => setIsPlaying(false)}
        />

        {/* Danmaku Overlay */}
        {video.episode_id && (
          <DanmakuOverlay 
            episodeId={video.episode_id} 
            currentTimeMs={currentTimeMs} 
            isPlaying={isPlaying} 
          />
        )}

        {/* Side Interactions */}
        <div className="absolute right-4 bottom-32 flex flex-col gap-6 items-center z-40 pointer-events-auto">
          <button 
            onClick={toggleLike}
            className="flex flex-col items-center gap-1 group"
          >
            <div className={`p-3 rounded-full bg-black/20 backdrop-blur-md transition-all ${isLiked ? 'bg-rose-500/20' : 'group-hover:bg-rose-gold/20'}`}>
              <Heart className={`w-7 h-7 transition-colors ${isLiked ? 'text-rose-500 fill-rose-500' : 'text-white group-hover:text-rose-gold'}`} />
            </div>
            <span className="text-sm font-medium drop-shadow-md">{likeCount}</span>
          </button>
          <button 
            onClick={() => setIsCommentsOpen(true)}
            className="flex flex-col items-center gap-1 group"
          >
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
        <div className="absolute left-4 bottom-24 right-20 z-40 pointer-events-auto">
          <motion.button
            whileHover={{ scale: 1.05 }}
            whileTap={{ scale: 0.95 }}
            onClick={() => setShowPlotSummary(!showPlotSummary)}
            className="mb-4 flex items-center gap-2 px-3 py-1.5 rounded-full bg-champagne/20 backdrop-blur-md border border-champagne/30 text-[10px] uppercase tracking-wider font-bold text-champagne"
          >
            <Brain className="w-3 h-3" />
            AI Plot Analysis
          </motion.button>
          <h2 className="text-2xl font-display font-semibold mb-2 drop-shadow-lg">{video.title}</h2>
          <AnimatePresence>
            {showPlotSummary ? (
              <motion.p
                initial={{ opacity: 0, height: 0 }}
                animate={{ opacity: 1, height: 'auto' }}
                exit={{ opacity: 0, height: 0 }}
                className="text-sm text-white/90 leading-relaxed bg-black/40 p-3 rounded-xl backdrop-blur-md border border-white/10"
              >
                {video.desc}
              </motion.p>
            ) : (
              <p className="text-sm text-white/80 line-clamp-2 drop-shadow-md">{video.desc}</p>
            )}
          </AnimatePresence>
        </div>

        {/* Interaction Visual Effect Overlay */}
        <AnimatePresence>
          {interactionEffect && (
            <motion.div
              initial={{ opacity: 0, scale: 0.8 }}
              animate={{ opacity: 1, scale: 1.2 }}
              exit={{ opacity: 0, scale: 2 }}
              className="pointer-events-none absolute inset-0 z-[60] flex items-center justify-center mix-blend-screen"
            >
              <div className="absolute inset-0 bg-gradient-to-tr from-pink-500/30 via-purple-500/30 to-yellow-500/30 animate-pulse" />
              <motion.div
                animate={{
                  scale: [1, 2.5, 4],
                  rotate: [0, -15, 15, 0],
                  opacity: [1, 0.8, 0]
                }}
                transition={{ duration: 1.2, ease: "easeOut" }}
                className="text-[150px] drop-shadow-[0_0_50px_rgba(255,255,255,0.8)]"
              >
                {interactionEffect.emoji}
              </motion.div>
            </motion.div>
          )}
        </AnimatePresence>

        {/* Highlight Overlay */}
        <AnimatePresence>
          {activeHighlight && (
            <motion.div
              initial={{ opacity: 0, x: -50, scale: 0.9 }}
              animate={{ opacity: 1, x: 0, scale: 1 }}
              exit={{ opacity: 0, x: -20, scale: 0.9 }}
              className="absolute left-4 top-1/2 -translate-y-1/2 z-50 max-w-[280px]"
            >
              <GlassCard className="p-6 border-rose-gold/30 flex flex-col gap-4 shadow-[0_0_30px_rgba(183,110,121,0.2)]">
                {(() => {
                  const componentConfig = parseComponentConfig(activeHighlight.component_json);
                  return (
                    <>
                <div className="flex flex-col gap-2">
                  <div className="flex items-center gap-2">
                    <span className="text-3xl animate-bounce">{componentConfig.emoji || '✨'}</span>
                    <span className="text-[10px] uppercase tracking-[0.2em] font-bold text-rose-gold/80">Highlight</span>
                  </div>
                  <p className="text-base font-medium leading-relaxed text-white/90">{activeHighlight.content}</p>
                </div>
                <button 
                  onClick={handleInteract}
                  className="w-full py-3 bg-gradient-to-r from-rose-gold to-rose-gold/80 hover:from-rose-gold/90 hover:to-rose-gold text-white rounded-xl text-sm font-bold transition-all shadow-lg active:scale-95"
                >
                  {componentConfig.label || 'Interact'}
                </button>
                    </>
                  );
                })()}
              </GlassCard>
            </motion.div>
          )}
        </AnimatePresence>

        {/* Comments Drawer */}
        <CommentsDrawer 
          isOpen={isCommentsOpen} 
          onClose={() => setIsCommentsOpen(false)} 
          videoId={video.id} 
          userId={userId} 
        />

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
