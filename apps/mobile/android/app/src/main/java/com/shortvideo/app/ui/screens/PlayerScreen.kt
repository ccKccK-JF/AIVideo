package com.shortvideo.app.ui.screens

import android.media.AudioManager
import android.media.ToneGenerator
import android.view.ViewGroup
import android.widget.FrameLayout
import android.widget.Toast
import androidx.compose.ui.ExperimentalComposeUiApi
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.ArrowBack
import androidx.compose.material.icons.filled.ChatBubble
import androidx.compose.material.icons.filled.Favorite
import androidx.compose.material.icons.filled.FavoriteBorder
import androidx.compose.material.icons.filled.Pause
import androidx.compose.animation.core.*
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.material.icons.filled.Star
import androidx.compose.ui.draw.rotate
import androidx.compose.material.icons.filled.PlayArrow
import androidx.compose.material.icons.filled.Close
import androidx.compose.material.icons.filled.Send
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.viewinterop.AndroidView
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver
import androidx.compose.ui.platform.LocalLifecycleOwner
import androidx.media3.common.MediaItem
import androidx.media3.common.Player
import androidx.media3.common.util.UnstableApi
import androidx.media3.exoplayer.ExoPlayer
import androidx.media3.ui.PlayerView
import com.shortvideo.app.data.UserManager
import com.shortvideo.app.data.model.BranchPoint
import com.shortvideo.app.data.model.GeneratedContent
import com.shortvideo.app.data.model.Highlight
import com.shortvideo.app.network.NetworkClient
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import okhttp3.*
import org.json.JSONObject

data class FloatingHeart(
    val id: Long, 
    val startX: Float, 
    val startY: Float,
    val targetX: Float,
    val targetY: Float,
    val emoji: String,
    val rotation: Float
)

@kotlin.OptIn(androidx.media3.common.util.UnstableApi::class)
@Composable
fun PlayerScreen(
    videoId: Long,
    episodeId: Long,
    initialVideoUrl: String,
    initialTitle: String,
    onBack: () -> Unit
) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()

    var likeCount by remember { mutableIntStateOf(0) }
    var commentCount by remember { mutableIntStateOf(0) }
    var isLiked by remember { mutableStateOf(false) }
    var showComments by remember { mutableStateOf(false) }

    val exoPlayer = remember {
        ExoPlayer.Builder(context).build().apply {
            val url = if (initialVideoUrl.startsWith("http")) initialVideoUrl else "http://10.0.2.2:8080$initialVideoUrl"
            setMediaItem(MediaItem.fromUri(url))
            prepare()
            playWhenReady = true
            repeatMode = Player.REPEAT_MODE_ONE
        }
    }

    var highlights by remember { mutableStateOf<List<Highlight>>(emptyList()) }
    var branchPoints by remember { mutableStateOf<List<BranchPoint>>(emptyList()) }
    var activeHighlight by remember { mutableStateOf<Highlight?>(null) }
    var activeBranchPoint by remember { mutableStateOf<BranchPoint?>(null) }
    var shownHighlights = remember { mutableSetOf<Long>() }
    var shownBranches = remember { mutableSetOf<Long>() }
    var isGenerating by remember { mutableStateOf(false) }
    var liveCount by remember { mutableIntStateOf((50..250).random()) }
    val floatingHearts = remember { mutableStateListOf<FloatingHeart>() }

    val toneGenerator = remember { ToneGenerator(AudioManager.STREAM_MUSIC, 100) }

    DisposableEffect(Unit) {
        onDispose {
            toneGenerator.release()
        }
    }

    fun triggerHeartEffect(customEmoji: String? = null) {
        val emojis = listOf("❤️", "🔥", "✨", "🎉", "👍", "🚀")
        val targetEmoji = customEmoji ?: emojis.random()
        toneGenerator.startTone(ToneGenerator.TONE_PROP_BEEP, 150)
        
        repeat(15) {
            val angle = Math.random() * 2 * Math.PI
            val distance = 300 + Math.random() * 500
            val targetX = (Math.cos(angle) * distance).toFloat()
            val targetY = (Math.sin(angle) * distance).toFloat()
            val rotation = (-45..45).random().toFloat()
            
            floatingHearts.add(
                FloatingHeart(
                    id = System.currentTimeMillis() + (0..10000).random(),
                    startX = 0f,
                    startY = 0f,
                    targetX = targetX,
                    targetY = targetY,
                    emoji = targetEmoji,
                    rotation = rotation
                )
            )
        }
        // Clean up old hearts
        while (floatingHearts.size > 50) {
            floatingHearts.removeAt(0)
        }
    }

    // WebSocket for live updates
    LaunchedEffect(episodeId) {
        val user = UserManager.getUser(context)
        val userId = user?.id?.toString() ?: "android_user"
        val request = Request.Builder()
            .url("ws://10.0.2.2:8080/ws?episode_id=$episodeId&user_id=$userId")
            .build()
        val client = OkHttpClient()
        val webSocket = client.newWebSocket(request, object : WebSocketListener() {
            override fun onMessage(webSocket: WebSocket, text: String) {
                try {
                    val json = JSONObject(text)
                    val type = json.optString("type")
                    if (type == "count_update") {
                            val content = json.optString("highlight_content", "高光时刻")
                            val specificEmoji = json.optString("emoji", "🔥")
                            scope.launch(kotlinx.coroutines.Dispatchers.Main) {
                                triggerHeartEffect(specificEmoji)
                                Toast.makeText(context, "有人针对[$content]进行了互动", Toast.LENGTH_SHORT).show()
                            }
                        }
                } catch (e: Exception) {
                    e.printStackTrace()
                }
            }
        })
    }

    // Fetch highlights and branch points
    LaunchedEffect(episodeId) {
        try {
            val vResponse = NetworkClient.apiService.getVideos() // Refresh counts
            vResponse.data?.find { it.id == videoId }?.let {
                likeCount = it.like_count
                commentCount = it.comment_count
            }

            val hResponse = NetworkClient.apiService.getHighlights(episodeId)
            if (hResponse.code == 200) {
                highlights = hResponse.data ?: emptyList()
            }
            val bResponse = NetworkClient.apiService.getBranchPoints(episodeId)
            if (bResponse.code == 200) {
                branchPoints = bResponse.data ?: emptyList()
            }
        } catch (e: Exception) {
            e.printStackTrace()
        }
    }

    // Monitor time for highlights and branch points
    LaunchedEffect(Unit) {
        while (true) {
            val currentPos = exoPlayer.currentPosition
            
            // Check highlights
            val hlMatch = highlights.find {
                val diff = Math.abs(it.time_point_ms - currentPos)
                diff < 500 && !shownHighlights.contains(it.id)
            }
            if (hlMatch != null) {
                activeHighlight = hlMatch
                shownHighlights.add(hlMatch.id)
                
                // 增加动态播放倍速特效
                when (hlMatch.type) {
                    "surprise" -> {
                        // 震惊时刻：先慢动作 0.5x 持续 2秒，增加夸张感
                        exoPlayer.setPlaybackSpeed(0.5f)
                        scope.launch {
                            delay(2000)
                            exoPlayer.setPlaybackSpeed(1.0f)
                        }
                    }
                    "love" -> {
                        // 浪漫时刻：轻微放慢 0.8x，增加氛围
                        exoPlayer.setPlaybackSpeed(0.8f)
                        scope.launch {
                            delay(2500)
                            exoPlayer.setPlaybackSpeed(1.0f)
                        }
                    }
                    "hot", "fire" -> {
                        // 紧张刺激时刻：小幅度加速 1.2x，增加节奏感
                        exoPlayer.setPlaybackSpeed(1.25f)
                        scope.launch {
                            delay(1500)
                            exoPlayer.setPlaybackSpeed(1.0f)
                        }
                    }
                }
            }

            // Check branch points
            val bpMatch = branchPoints.find {
                val diff = Math.abs(it.time_point_ms - currentPos)
                diff < 500 && !shownBranches.contains(it.id)
            }
            if (bpMatch != null) {
                activeBranchPoint = bpMatch
                shownBranches.add(bpMatch.id)
                exoPlayer.pause() // Pause for user choice
            }
            
            delay(200)
        }
    }

    var isPlaying by remember { mutableStateOf(true) }
    var showControls by remember { mutableStateOf(false) }

    val infiniteTransition = rememberInfiniteTransition(label = "video_glitch")
    val shakeX by infiniteTransition.animateFloat(
        initialValue = -15f, targetValue = 15f,
        animationSpec = infiniteRepeatable(
            animation = tween(40, easing = LinearEasing),
            repeatMode = RepeatMode.Reverse
        ),
        label = "shakeX"
    )
    val shakeY by infiniteTransition.animateFloat(
        initialValue = -10f, targetValue = 10f,
        animationSpec = infiniteRepeatable(
            animation = tween(50, easing = LinearEasing),
            repeatMode = RepeatMode.Reverse
        ),
        label = "shakeY"
    )
    val videoScale by animateFloatAsState(
        targetValue = if (isGenerating) 1.08f else 1f,
        animationSpec = tween(500),
        label = "videoScale"
    )

    val lifecycleOwner = LocalLifecycleOwner.current
    DisposableEffect(lifecycleOwner) {
        val observer = LifecycleEventObserver { _, event ->
            when (event) {
                Lifecycle.Event.ON_PAUSE -> {
                    exoPlayer.pause()
                }
                Lifecycle.Event.ON_RESUME -> {
                    if (isPlaying) {
                        exoPlayer.play()
                    }
                }
                else -> {}
            }
        }
        lifecycleOwner.lifecycle.addObserver(observer)
        onDispose {
            lifecycleOwner.lifecycle.removeObserver(observer)
            exoPlayer.release()
        }
    }

    Box(modifier = Modifier
        .fillMaxSize()
        .background(Color.Black)
        .pointerInput(Unit) {
            detectTapGestures(
                onTap = {
                    showControls = !showControls
                },
                onDoubleTap = {
                    // Quick interaction on double tap
                    val emoji = activeHighlight?.let { hl ->
                        try {
                            if (!hl.component_json.isNullOrEmpty()) {
                                JSONObject(hl.component_json).optString("emoji", "👍")
                            } else "👍"
                        } catch(e: Exception) { "👍" }
                    } ?: "❤️"
                    triggerHeartEffect(emoji)
                    scope.launch {
                        try {
                            val user = UserManager.getUser(context)
                            val userId = user?.id?.toString() ?: "android_user"
                            NetworkClient.apiService.interact(mapOf(
                                "user_id" to userId,
                                "highlight_id" to (activeHighlight?.id ?: 1L),
                                "episode_id" to episodeId
                            ))
                            Toast.makeText(context, "已点赞 ❤️", Toast.LENGTH_SHORT).show()
                        } catch (e: Exception) {
                            e.printStackTrace()
                        }
                    }
                }
            )
        }
    ) {
        AndroidView(
            factory = {
                PlayerView(it).apply {
                    player = exoPlayer
                    useController = false
                    layoutParams = FrameLayout.LayoutParams(
                        ViewGroup.LayoutParams.MATCH_PARENT,
                        ViewGroup.LayoutParams.MATCH_PARENT
                    )
                }
            },
            modifier = Modifier
                .fillMaxSize()
                .graphicsLayer {
                    if (isGenerating) {
                        translationX = shakeX
                        translationY = shakeY
                        scaleX = videoScale
                        scaleY = videoScale
                    }
                }
        )

        // Overlay UI
        Box(
            modifier = Modifier
                .fillMaxSize()
                .background(
                    Brush.verticalGradient(
                        colors = listOf(Color.Black.copy(alpha = 0.4f), Color.Transparent, Color.Black.copy(alpha = 0.4f)),
                        startY = 0f,
                        endY = Float.POSITIVE_INFINITY
                    )
                )
        ) {
            // Center Play/Pause Icon
            if (!isPlaying || showControls) {
                IconButton(
                    onClick = {
                        isPlaying = !isPlaying
                        if (isPlaying) exoPlayer.play() else exoPlayer.pause()
                    },
                    modifier = Modifier
                        .size(80.dp)
                        .align(Alignment.Center)
                        .background(Color.Black.copy(alpha = 0.3f), CircleShape)
                ) {
                    Icon(
                        if (isPlaying) Icons.Default.Pause else Icons.Default.PlayArrow,
                        contentDescription = null,
                        tint = Color.White,
                        modifier = Modifier.size(48.dp)
                    )
                }
            }

            // Bottom Progress Bar (Custom)
            var progress by remember { mutableFloatStateOf(0f) }
            LaunchedEffect(Unit) {
                while (true) {
                    if (exoPlayer.duration > 0) {
                        progress = exoPlayer.currentPosition.toFloat() / exoPlayer.duration
                    }
                    delay(500)
                }
            }
            
            Slider(
                value = progress,
                onValueChange = { 
                    progress = it
                    exoPlayer.seekTo((it * exoPlayer.duration).toLong())
                },
                modifier = Modifier
                    .align(Alignment.BottomCenter)
                    .padding(bottom = 20.dp, start = 16.dp, end = 16.dp)
                    .fillMaxWidth(),
                colors = SliderDefaults.colors(
                    thumbColor = Color(0xFFEC4899),
                    activeTrackColor = Color(0xFFEC4899),
                    inactiveTrackColor = Color.White.copy(alpha = 0.3f)
                )
            )
            // Header
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(top = 48.dp, start = 16.dp, end = 16.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                IconButton(onClick = onBack) {
                    Icon(Icons.Default.ArrowBack, contentDescription = "Back", tint = Color.White)
                }
                Column(modifier = Modifier.weight(1f)) {
                    Text(initialTitle, color = Color.White, fontWeight = FontWeight.Bold, fontSize = 18.sp)
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Box(
                            modifier = Modifier
                                .size(8.dp)
                                .background(Color(0xFFEC4899), CircleShape)
                        )
                        Spacer(modifier = Modifier.width(4.dp))
                        Text("$liveCount 人正在观看", color = Color.White.copy(alpha = 0.8f), fontSize = 12.sp)
                    }
                }
            }

            // Right Side Interaction Buttons
            Column(
                modifier = Modifier
                    .align(Alignment.CenterEnd)
                    .padding(end = 16.dp),
                horizontalAlignment = Alignment.CenterHorizontally
            ) {
                // Like Button
                IconButton(
                    onClick = {
                        scope.launch {
                            try {
                                val user = UserManager.getUser(context)
                                val userId = user?.id?.toString() ?: "android_user"
                                if (isLiked) {
                                    val res = NetworkClient.apiService.unlikeVideo(videoId, userId)
                                    if (res.code == 200) {
                                        isLiked = false
                                        likeCount = res.data?.get("like_count") ?: (likeCount - 1)
                                    }
                                } else {
                                    val res = NetworkClient.apiService.likeVideo(videoId, userId)
                                    if (res.code == 200) {
                                        isLiked = true
                                        likeCount = res.data?.get("like_count") ?: (likeCount + 1)
                                        triggerHeartEffect("❤️")
                                    } else if (res.msg == "已点赞") {
                                        isLiked = true
                                    }
                                }
                            } catch (e: Exception) {
                                e.printStackTrace()
                            }
                        }
                    },
                    modifier = Modifier.size(56.dp)
                ) {
                    Column(horizontalAlignment = Alignment.CenterHorizontally) {
                        Icon(
                            if (isLiked) Icons.Default.Favorite else Icons.Default.FavoriteBorder,
                            contentDescription = "Like",
                            tint = if (isLiked) Color.Red else Color.White,
                            modifier = Modifier.size(32.dp)
                        )
                        Text(
                            text = likeCount.toString(),
                            color = Color.White,
                            fontSize = 12.sp,
                            fontWeight = FontWeight.Bold
                        )
                    }
                }

                Spacer(modifier = Modifier.height(20.dp))

                // Comment Button
                IconButton(
                    onClick = { showComments = true },
                    modifier = Modifier.size(56.dp)
                ) {
                    Column(horizontalAlignment = Alignment.CenterHorizontally) {
                        Icon(
                            Icons.Default.ChatBubble,
                            contentDescription = "Comment",
                            tint = Color.White,
                            modifier = Modifier.size(32.dp)
                        )
                        Text(
                            text = commentCount.toString(),
                            color = Color.White,
                            fontSize = 12.sp,
                            fontWeight = FontWeight.Bold
                        )
                    }
                }
            }

            // Flying Hearts Overlay
            Box(modifier = Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                floatingHearts.forEach { heart ->
                    key(heart.id) {
                        AnimatedHeart(heart)
                    }
                }
            }

            // Interaction Overlay
            activeHighlight?.let { hl ->
                HighlightInteractionCard(hl, episodeId, scope, context) {
                    val emoji = try {
                        if (!hl.component_json.isNullOrEmpty()) {
                            JSONObject(hl.component_json).optString("emoji", "👍")
                        } else "👍"
                    } catch(e: Exception) { "👍" }
                    triggerHeartEffect(emoji)
                    activeHighlight = null
                }
            }

            // Branch Point Overlay
            activeBranchPoint?.let { bp ->
                BranchChoiceOverlay(bp, isGenerating, onChoice = { choice ->
                    scope.launch {
                        isGenerating = true
                        toneGenerator.startTone(ToneGenerator.TONE_SUP_INTERCEPT, 1500)
                        try {
                            val user = UserManager.getUser(context)
                            val userId = user?.id?.toString() ?: "android_user"
                            val res = NetworkClient.apiService.generateBranch(mapOf(
                                "episode_id" to episodeId,
                                "user_id" to userId,
                                "branch_point_id" to bp.id,
                                "choice" to choice
                            ))
                            if (res.code == 200 && res.data != null) {
                                val generatedUrl = res.data.video_url
                                if (generatedUrl.isNotEmpty()) {
                                    val fullUrl = if (generatedUrl.startsWith("http")) generatedUrl else "http://10.0.2.2:8080$generatedUrl"
                                    exoPlayer.setMediaItem(MediaItem.fromUri(fullUrl))
                                    exoPlayer.prepare()
                                    exoPlayer.play()
                                    Toast.makeText(context, "正在播放 AI 生成的专属视频", Toast.LENGTH_LONG).show()
                                } else {
                                    Toast.makeText(context, "AI 剧情生成成功！请前往发现页查看", Toast.LENGTH_LONG).show()
                                }
                            }
                        } catch (e: Exception) {
                            Toast.makeText(context, "生成失败: ${e.message}", Toast.LENGTH_SHORT).show()
                        } finally {
                            isGenerating = false
                            activeBranchPoint = null
                        }
                    }
                })
            }

            // Video Comments Overlay
            if (showComments) {
                VideoCommentOverlay(
                    videoId = videoId,
                    onDismiss = { showComments = false },
                    onCommentAdded = {
                        commentCount++
                    }
                )
            }
        }
    }
}

@kotlin.OptIn(ExperimentalComposeUiApi::class, ExperimentalMaterial3Api::class)
@Composable
fun VideoCommentOverlay(
    videoId: Long,
    onDismiss: () -> Unit,
    onCommentAdded: () -> Unit
) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    val focusRequester = remember { FocusRequester() }
    val keyboardController = LocalSoftwareKeyboardController.current
    var comments by remember { mutableStateOf<List<com.shortvideo.app.data.model.VideoComment>>(emptyList()) }
    var newComment by remember { mutableStateOf("") }
    var isLoading by remember { mutableStateOf(true) }

    LaunchedEffect(videoId) {
        try {
            val res = NetworkClient.apiService.getVideoComments(videoId)
            if (res.code == 200) {
                comments = res.data ?: emptyList()
            }
        } catch (e: Exception) {
            e.printStackTrace()
        } finally {
            isLoading = false
        }
    }

    // Auto-focus the input field when opened
    LaunchedEffect(Unit) {
        delay(300)
        focusRequester.requestFocus()
    }

    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(Color.Black.copy(alpha = 0.5f))
            .clickable(
                interactionSource = remember { MutableInteractionSource() },
                indication = null
            ) { 
                keyboardController?.hide()
                onDismiss() 
            },
        contentAlignment = Alignment.BottomCenter
    ) {
        Card(
            modifier = Modifier
                .fillMaxWidth()
                .fillMaxHeight(0.7f) // Slightly taller to give more room for keyboard
                .clickable(enabled = false, onClick = {}),
            shape = MaterialTheme.shapes.large,
            colors = CardDefaults.cardColors(containerColor = Color(0xFF1F2937))
        ) {
            Column(
                modifier = Modifier
                    .fillMaxSize()
                    .imePadding() // Ensure card resizes for keyboard
            ) {
                // Header
                Row(
                    modifier = Modifier
                        .fillMaxWidth()
                        .padding(16.dp),
                    horizontalArrangement = Arrangement.SpaceBetween,
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Text("评论 (${comments.size})", color = Color.White, fontWeight = FontWeight.Bold)
                    IconButton(onClick = {
                        keyboardController?.hide()
                        onDismiss()
                    }) {
                        Icon(Icons.Default.Close, contentDescription = "Close", tint = Color.White)
                    }
                }

                // List
                LazyColumn(
                    modifier = Modifier
                        .weight(1f)
                        .fillMaxWidth()
                        .padding(horizontal = 16.dp)
                ) {
                    if (isLoading) {
                        item { Box(modifier = Modifier.fillMaxWidth(), contentAlignment = Alignment.Center) { CircularProgressIndicator() } }
                    } else if (comments.isEmpty()) {
                        item { Text("暂无评论，快来抢沙发吧~", color = Color.Gray, modifier = Modifier.padding(16.dp)) }
                    } else {
                        items(comments) { comment ->
                            Column(modifier = Modifier.padding(vertical = 8.dp)) {
                                Text(comment.user_id, color = Color(0xFF9CA3AF), fontSize = 12.sp)
                                Text(comment.body, color = Color.White, fontSize = 14.sp)
                                Divider(modifier = Modifier.padding(top = 8.dp), color = Color.White.copy(alpha = 0.1f))
                            }
                        }
                    }
                }

                // Input
                Surface(
                    modifier = Modifier.fillMaxWidth(),
                    color = Color(0xFF374151)
                ) {
                    Row(
                        modifier = Modifier
                            .fillMaxWidth()
                            .padding(12.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        TextField(
                            value = newComment,
                            onValueChange = { newComment = it },
                            modifier = Modifier
                                .weight(1f)
                                .focusRequester(focusRequester),
                            placeholder = { Text("说点什么吧...", color = Color.Gray) },
                            colors = TextFieldDefaults.colors(
                                focusedTextColor = Color.White,
                                unfocusedTextColor = Color.White,
                                focusedContainerColor = Color.White.copy(alpha = 0.05f),
                                unfocusedContainerColor = Color.White.copy(alpha = 0.05f),
                                focusedIndicatorColor = Color.Transparent,
                                unfocusedIndicatorColor = Color.Transparent
                            ),
                            shape = CircleShape,
                            singleLine = false,
                            maxLines = 3
                        )
                        Spacer(modifier = Modifier.width(8.dp))
                        IconButton(
                            onClick = {
                                if (newComment.isNotBlank()) {
                                    scope.launch {
                                        try {
                                            val user = UserManager.getUser(context)
                                            val userId = user?.id?.toString() ?: "android_user"
                                            val res = NetworkClient.apiService.addVideoComment(videoId, mapOf(
                                                "user_id" to userId,
                                                "body" to newComment
                                            ))
                                            if (res.code == 200) {
                                                newComment = ""
                                                val updatedRes = NetworkClient.apiService.getVideoComments(videoId)
                                                if (updatedRes.code == 200) {
                                                    comments = updatedRes.data ?: emptyList()
                                                }
                                                onCommentAdded()
                                            } else {
                                                Toast.makeText(context, "评论失败: ${res.msg}", Toast.LENGTH_SHORT).show()
                                            }
                                        } catch (e: Exception) {
                                            Toast.makeText(context, "网络错误: ${e.message}", Toast.LENGTH_SHORT).show()
                                            e.printStackTrace()
                                        }
                                    }
                                }
                            },
                            enabled = newComment.isNotBlank()
                        ) {
                            Icon(Icons.Default.Send, contentDescription = "Send", tint = if (newComment.isNotBlank()) Color(0xFFEC4899) else Color.Gray)
                        }
                    }
                }
            }
        }
    }
}

@Composable
fun AnimatedHeart(heart: FloatingHeart) {
    var isAnimating by remember { mutableStateOf(false) }
    
    val transition = updateTransition(targetState = isAnimating, label = "heart_burst")
    
    val xOffset by transition.animateFloat(
        transitionSpec = { tween(durationMillis = 800, easing = FastOutSlowInEasing) },
        label = "xOffset"
    ) { animating ->
        if (animating) heart.targetX else heart.startX
    }

    val yOffset by transition.animateFloat(
        transitionSpec = { tween(durationMillis = 800, easing = FastOutSlowInEasing) },
        label = "yOffset"
    ) { animating ->
        if (animating) heart.targetY else heart.startY
    }
    
    val alpha by transition.animateFloat(
        transitionSpec = { tween(durationMillis = 800, easing = LinearEasing) },
        label = "alpha"
    ) { animating ->
        if (animating) 0f else 1f
    }

    val scale by transition.animateFloat(
        transitionSpec = { tween(durationMillis = 300, easing = FastOutLinearInEasing) },
        label = "scale"
    ) { animating ->
        if (animating) 1.5f else 0f
    }

    LaunchedEffect(Unit) {
        isAnimating = true
    }

    Text(
        text = heart.emoji,
        fontSize = 40.sp,
        modifier = Modifier
            .offset(x = xOffset.dp, y = yOffset.dp)
            .alpha(alpha)
            .graphicsLayer(
                scaleX = scale, 
                scaleY = scale,
                rotationZ = heart.rotation
            )
    )
}

@Composable
fun AIGeneratingEffect() {
    val infiniteTransition = rememberInfiniteTransition(label = "ai")
    val alpha by infiniteTransition.animateFloat(
        initialValue = 0.3f,
        targetValue = 1f,
        animationSpec = infiniteRepeatable(
            animation = tween(1000, easing = LinearEasing),
            repeatMode = RepeatMode.Reverse
        ),
        label = "alpha"
    )
    val rotate by infiniteTransition.animateFloat(
        initialValue = 0f,
        targetValue = 360f,
        animationSpec = infiniteRepeatable(
            animation = tween(2000, easing = LinearEasing),
            repeatMode = RepeatMode.Restart
        ),
        label = "rotate"
    )

    Column(horizontalAlignment = Alignment.CenterHorizontally) {
        Icon(
            imageVector = Icons.Default.Star,
            contentDescription = null,
            tint = Color(0xFFEC4899),
            modifier = Modifier
                .size(64.dp)
                .rotate(rotate)
                .alpha(alpha)
        )
        Spacer(modifier = Modifier.height(16.dp))
        Text(
            "🧠 AI 引擎正在全力推演...",
            color = Color(0xFFEC4899),
            fontSize = 18.sp,
            fontWeight = FontWeight.Bold,
            modifier = Modifier.alpha(alpha)
        )
        Text(
            "根据你的选择，正在生成独一无二的专属剧情",
            color = Color.White.copy(alpha = 0.7f),
            fontSize = 14.sp,
            modifier = Modifier.padding(top = 8.dp)
        )
    }
}

@Composable
fun HighlightInteractionCard(
    hl: Highlight,
    episodeId: Long,
    scope: kotlinx.coroutines.CoroutineScope,
    context: android.content.Context,
    onDismiss: () -> Unit
) {
    Box(
        modifier = Modifier
            .fillMaxSize()
            .padding(bottom = 120.dp, start = 20.dp, end = 20.dp),
        contentAlignment = Alignment.BottomCenter
    ) {
        Card(
            colors = CardDefaults.cardColors(containerColor = Color.White.copy(alpha = 0.15f)),
            shape = MaterialTheme.shapes.large,
            modifier = Modifier.fillMaxWidth()
        ) {
            Column(
                modifier = Modifier.padding(16.dp),
                horizontalAlignment = Alignment.CenterHorizontally
            ) {
                Text(hl.content, color = Color.White, fontSize = 16.sp)
                Spacer(modifier = Modifier.height(12.dp))
                Button(
                    onClick = {
                        scope.launch {
                            try {
                                val user = UserManager.getUser(context)
                                val userId = user?.id?.toString() ?: "android_user"
                                NetworkClient.apiService.interact(mapOf(
                                    "user_id" to userId,
                                    "highlight_id" to hl.id,
                                    "episode_id" to episodeId
                                ))
                                Toast.makeText(context, "互动成功", Toast.LENGTH_SHORT).show()
                            } catch (e: Exception) {
                                e.printStackTrace()
                            }
                        }
                        onDismiss()
                    },
                    colors = ButtonDefaults.buttonColors(containerColor = Color(0xFF8B5CF6))
                ) {
                    Icon(Icons.Default.Favorite, contentDescription = null)
                    Spacer(modifier = Modifier.width(8.dp))
                    Text("立即互动")
                }
                TextButton(onClick = onDismiss) {
                    Text("稍后再说", color = Color.White.copy(alpha = 0.6f))
                }
            }
        }
    }
}

@Composable
fun BranchChoiceOverlay(
    branchPoint: BranchPoint,
    isGenerating: Boolean,
    onChoice: (String) -> Unit
) {
    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(Color.Black.copy(alpha = 0.7f)),
        contentAlignment = Alignment.Center
    ) {
        Column(
            modifier = Modifier.padding(32.dp),
            horizontalAlignment = Alignment.CenterHorizontally
        ) {
            Text(
                "剧情关键点：请做出你的选择",
                color = Color.White,
                fontSize = 20.sp,
                fontWeight = FontWeight.Bold
            )
            if (branchPoint.prompt_hint != null) {
                Text(
                    branchPoint.prompt_hint,
                    color = Color.White.copy(alpha = 0.7f),
                    fontSize = 14.sp,
                    modifier = Modifier.padding(top = 8.dp)
                )
            }
            Spacer(modifier = Modifier.height(32.dp))

            if (isGenerating) {
                    AIGeneratingEffect()
                } else {
                branchPoint.options.forEach { option ->
                    Button(
                        onClick = { onChoice(option) },
                        modifier = Modifier
                            .fillMaxWidth()
                            .padding(vertical = 8.dp)
                            .height(56.dp),
                        colors = ButtonDefaults.buttonColors(containerColor = Color(0xFF4F46E5)),
                        shape = MaterialTheme.shapes.medium
                    ) {
                        Text(option, fontSize = 16.sp)
                    }
                }
            }
        }
    }
}
