package com.shortvideo.app.ui.screens

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Comment
import androidx.compose.material.icons.filled.ThumbUp
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.shortvideo.app.data.model.GeneratedContent
import com.shortvideo.app.network.NetworkClient
import kotlinx.coroutines.launch
import androidx.compose.material.icons.filled.PlayCircleFilled
import androidx.compose.ui.platform.LocalUriHandler
import android.content.Intent
import android.net.Uri
import android.widget.Toast

@Composable
fun GeneratedFeedScreen(episodeId: Long) {
    var items by remember { mutableStateOf<List<GeneratedContent>>(emptyList()) }
    var isLoading by remember { mutableStateOf(true) }

    LaunchedEffect(episodeId) {
        try {
            val response = NetworkClient.apiService.listGenerated(episodeId)
            if (response.code == 200) {
                items = response.data ?: emptyList()
            }
        } catch (e: Exception) {
            e.printStackTrace()
        } finally {
            isLoading = false
        }
    }

    Column(modifier = Modifier.fillMaxSize().padding(16.dp)) {
        Text("大家续写的精彩剧情", fontSize = 20.sp, fontWeight = FontWeight.Bold, color = Color.White)
        Spacer(modifier = Modifier.height(16.dp))

        if (isLoading) {
            CircularProgressIndicator(modifier = Modifier.align(Alignment.CenterHorizontally))
        } else if (items.isEmpty()) {
            Text("还没有人续写这段剧情，快来试试吧！", color = Color.Gray)
        } else {
            LazyColumn {
                items(items) { item ->
                    GeneratedItemCard(item)
                }
            }
        }
    }
}

@Composable
fun GeneratedItemCard(item: GeneratedContent) {
    val scope = rememberCoroutineScope()
    val context = LocalContext.current
    var likeCount by remember { mutableIntStateOf(item.like_count) }
    var commentCount by remember { mutableIntStateOf(item.comment_count) }

    var showCommentDialog by remember { mutableStateOf(false) }
    var commentText by remember { mutableStateOf("") }

    Card(
        modifier = Modifier.fillMaxWidth().padding(vertical = 8.dp),
        colors = CardDefaults.cardColors(containerColor = Color.White.copy(alpha = 0.1f))
    ) {
        Column(modifier = Modifier.padding(16.dp)) {
            Text(item.title, fontWeight = FontWeight.Bold, color = Color.White, fontSize = 16.sp)
            Spacer(modifier = Modifier.height(8.dp))
            
            if (item.video_url.isNotEmpty()) {
                val fullUrl = if (item.video_url.startsWith("http")) item.video_url else "http://10.0.2.2:8080${item.video_url}"
                Button(
                    onClick = {
                        val intent = Intent(Intent.ACTION_VIEW, Uri.parse(fullUrl))
                        context.startActivity(intent)
                    },
                    modifier = Modifier.fillMaxWidth().padding(bottom = 8.dp),
                    colors = ButtonDefaults.buttonColors(containerColor = Color(0xFFEC4899))
                ) {
                    Icon(Icons.Default.PlayCircleFilled, contentDescription = null)
                    Spacer(modifier = Modifier.width(8.dp))
                    Text("播放专属 AI 视频")
                }
            }
            
            Text(item.content_body, color = Color.White.copy(alpha = 0.8f), fontSize = 14.sp)
            Spacer(modifier = Modifier.height(12.dp))
            Row {
                IconButton(onClick = {
                    scope.launch {
                        try {
                            val res = NetworkClient.apiService.likeGenerated(item.id)
                            if (res.code == 200) {
                                likeCount = res.data?.get("likes") ?: (likeCount + 1)
                                Toast.makeText(context, "点赞成功", Toast.LENGTH_SHORT).show()
                            }
                        } catch (e: Exception) {
                            e.printStackTrace()
                        }
                    }
                }) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Icon(Icons.Default.ThumbUp, contentDescription = null, tint = Color.Gray, modifier = Modifier.size(20.dp))
                        Spacer(modifier = Modifier.width(4.dp))
                        Text(likeCount.toString(), color = Color.Gray, fontSize = 12.sp)
                    }
                }
                Spacer(modifier = Modifier.width(16.dp))
                IconButton(onClick = { showCommentDialog = true }) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Icon(Icons.Default.Comment, contentDescription = null, tint = Color.Gray, modifier = Modifier.size(20.dp))
                        Spacer(modifier = Modifier.width(4.dp))
                        Text(commentCount.toString(), color = Color.Gray, fontSize = 12.sp)
                    }
                }
            }
        }
    }

    if (showCommentDialog) {
        AlertDialog(
            onDismissRequest = { showCommentDialog = false },
            title = { Text("发表评论") },
            text = {
                OutlinedTextField(
                    value = commentText,
                    onValueChange = { commentText = it },
                    placeholder = { Text("说点什么吧...") },
                    modifier = Modifier.fillMaxWidth()
                )
            },
            confirmButton = {
                TextButton(
                    onClick = {
                        if (commentText.isNotBlank()) {
                            scope.launch {
                                try {
                                    val user = com.shortvideo.app.data.UserManager.getUser(context)
                                    val userId = user?.id?.toString() ?: "android_user"
                                    val res = NetworkClient.apiService.commentGenerated(
                                        item.id,
                                        mapOf("content" to commentText, "user_id" to userId)
                                    )
                                    if (res.code == 200) {
                                        commentCount = res.data?.get("comments") ?: (commentCount + 1)
                                        Toast.makeText(context, "评论成功", Toast.LENGTH_SHORT).show()
                                        showCommentDialog = false
                                        commentText = ""
                                    }
                                } catch (e: Exception) {
                                    e.printStackTrace()
                                }
                            }
                        }
                    }
                ) {
                    Text("发送")
                }
            },
            dismissButton = {
                TextButton(onClick = { showCommentDialog = false }) {
                    Text("取消")
                }
            }
        )
    }
}
