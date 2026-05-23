package com.shortvideo.app.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Delete
import androidx.compose.material.icons.filled.History
import androidx.compose.material.icons.filled.Logout
import androidx.compose.material.icons.filled.Person
import androidx.compose.material.icons.filled.VideoLibrary
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.shortvideo.app.data.HistoryManager
import com.shortvideo.app.data.UserManager
import com.shortvideo.app.data.model.Video
import com.shortvideo.app.network.NetworkClient
import coil.compose.AsyncImage
import androidx.compose.ui.layout.ContentScale
import kotlinx.coroutines.launch
import android.widget.Toast

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun ProfileScreen(
    onLogout: () -> Unit
) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    val user = remember { UserManager.getUser(context) }
    val history = remember { HistoryManager.getHistory(context) }
    var myVideos by remember { mutableStateOf<List<Video>>(emptyList()) }
    var isLoading by remember { mutableStateOf(false) }

    LaunchedEffect(Unit) {
        isLoading = true
        try {
            val res = NetworkClient.apiService.getMyVideos()
            if (res.code == 200) {
                myVideos = res.data ?: emptyList()
            }
        } catch (e: Exception) {
            e.printStackTrace()
        } finally {
            isLoading = false
        }
    }

    fun deleteVideo(video: Video) {
        scope.launch {
            try {
                val res = NetworkClient.apiService.deleteVideo(video.id)
                if (res.code == 200) {
                    myVideos = myVideos.filter { it.id != video.id }
                    Toast.makeText(context, "删除成功", Toast.LENGTH_SHORT).show()
                } else {
                    Toast.makeText(context, "删除失败: ${res.msg}", Toast.LENGTH_SHORT).show()
                }
            } catch (e: Exception) {
                Toast.makeText(context, "请求失败: ${e.message}", Toast.LENGTH_SHORT).show()
            }
        }
    }

    Scaffold(
        topBar = {
            TopAppBar(title = { Text("个人中心") })
        }
    ) { padding ->
        LazyColumn(
            modifier = Modifier
                .padding(padding)
                .fillMaxSize()
                .padding(16.dp),
            horizontalAlignment = Alignment.CenterHorizontally
        ) {
            item {
                // Avatar Placeholder
                Box(
                    modifier = Modifier
                        .size(100.dp)
                        .clip(CircleShape)
                        .background(MaterialTheme.colorScheme.primaryContainer),
                    contentAlignment = Alignment.Center
                ) {
                    Icon(
                        Icons.Default.Person,
                        contentDescription = null,
                        modifier = Modifier.size(60.dp),
                        tint = MaterialTheme.colorScheme.primary
                    )
                }

                Spacer(modifier = Modifier.height(16.dp))

                Text(
                    text = user?.nickname ?: "未设置昵称",
                    fontSize = 24.sp,
                    fontWeight = FontWeight.Bold
                )
                Text(
                    text = "@${user?.username ?: "unknown"}",
                    fontSize = 14.sp,
                    color = Color.Gray
                )

                Spacer(modifier = Modifier.height(32.dp))
            }

            item {
                Text(
                    "我的视频",
                    modifier = Modifier.fillMaxWidth().padding(bottom = 8.dp),
                    fontWeight = FontWeight.Bold,
                    fontSize = 18.sp
                )
            }

            if (isLoading) {
                item { CircularProgressIndicator(modifier = Modifier.padding(16.dp)) }
            } else if (myVideos.isEmpty()) {
                item {
                    Text("你还没有上传过视频", color = Color.Gray, modifier = Modifier.padding(vertical = 16.dp))
                }
            } else {
                items(myVideos.size) { index ->
                    MyVideoItem(myVideos[index], onDelete = { deleteVideo(myVideos[index]) })
                }
            }

            item {
                Spacer(modifier = Modifier.height(24.dp))
                Text(
                    "最近观看",
                    modifier = Modifier.fillMaxWidth().padding(bottom = 8.dp),
                    fontWeight = FontWeight.Bold,
                    fontSize = 18.sp
                )
            }

            if (history.isEmpty()) {
                item {
                    Text("暂无记录", color = Color.Gray, modifier = Modifier.padding(vertical = 16.dp))
                }
            } else {
                items(history.size) { index ->
                    HistoryItem(history[index])
                }
            }

            item {
                Spacer(modifier = Modifier.height(32.dp))
                // Menu Items
                Card(
                    modifier = Modifier.fillMaxWidth(),
                    colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surfaceVariant)
                ) {
                    Column {
                        ListItem(
                            headlineContent = { Text("退出登录") },
                            leadingContent = { Icon(Icons.Default.Logout, contentDescription = null, tint = Color.Red) },
                            modifier = Modifier.background(Color.Transparent),
                            onClick = {
                                UserManager.logout(context)
                                onLogout()
                            }
                        )
                    }
                }

                Spacer(modifier = Modifier.height(32.dp))
                Text("版本 1.0.0", color = Color.Gray, fontSize = 12.sp, modifier = Modifier.padding(bottom = 16.dp))
            }
        }
    }
}

@Composable
fun MyVideoItem(video: Video, onDelete: () -> Unit) {
    var showConfirm by remember { mutableStateOf(false) }

    if (showConfirm) {
        AlertDialog(
            onDismissRequest = { showConfirm = false },
            title = { Text("确认删除") },
            text = { Text("确定要删除视频《${video.title}》吗？此操作不可撤销。") },
            confirmButton = {
                TextButton(onClick = {
                    onDelete()
                    showConfirm = false
                }) {
                    Text("删除", color = Color.Red)
                }
            },
            dismissButton = {
                TextButton(onClick = { showConfirm = false }) {
                    Text("取消")
                }
            }
        )
    }

    Row(
        modifier = Modifier
            .fillMaxWidth()
            .padding(vertical = 8.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        AsyncImage(
            model = video.cover,
            contentDescription = null,
            modifier = Modifier
                .size(60.dp, 80.dp)
                .clip(MaterialTheme.shapes.small),
            contentScale = ContentScale.Crop
        )
        Spacer(modifier = Modifier.width(16.dp))
        Column(modifier = Modifier.weight(1f)) {
            Text(video.title, fontWeight = FontWeight.Bold, fontSize = 16.sp)
            Text("${video.like_count} 点赞 · ${video.comment_count} 评论", color = Color.Gray, fontSize = 12.sp)
        }
        IconButton(onClick = { showConfirm = true }) {
            Icon(Icons.Default.Delete, contentDescription = "Delete", tint = Color.Gray)
        }
    }
}

@Composable
fun HistoryItem(video: Video) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .padding(vertical = 8.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        AsyncImage(
            model = video.cover,
            contentDescription = null,
            modifier = Modifier
                .size(60.dp, 80.dp)
                .clip(MaterialTheme.shapes.small),
            contentScale = ContentScale.Crop
        )
        Spacer(modifier = Modifier.width(16.dp))
        Column {
            Text(video.title, fontWeight = FontWeight.Bold, fontSize = 16.sp)
            Text(video.desc, color = Color.Gray, fontSize = 12.sp, maxLines = 1)
        }
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun ListItem(
    headlineContent: @Composable () -> Unit,
    leadingContent: @Composable () -> Unit,
    modifier: Modifier = Modifier,
    onClick: (() -> Unit)? = null
) {
    Surface(
        onClick = { onClick?.invoke() },
        enabled = onClick != null,
        color = Color.Transparent,
        modifier = modifier
    ) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(16.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            leadingContent()
            Spacer(modifier = Modifier.width(16.dp))
            headlineContent()
        }
    }
}
