package com.shortvideo.app.data.model

data class BaseResponse<T>(
    val code: Int,
    val msg: String,
    val data: T?
)

data class Video(
    val id: Long,
    val user_id: Long,
    val title: String,
    val cover: String,
    val desc: String,
    val episodes: Int,
    val video_url: String,
    val like_count: Int = 0,
    val comment_count: Int = 0,
    val created_at: String,
    val episode_id: Long? = null,
    val analysis_status: String? = null
)

data class Episode(
    val id: Long,
    val video_id: Long,
    val number: Int,
    val duration: Int,
    val url: String,
    val title: String,
    val analysis_status: String,
    val plot_summary: String? = null
)

data class Highlight(
    val id: Long,
    val episode_id: Long,
    val time_point_ms: Long,
    val type: String,
    val content: String,
    val component_json: String?,
    val total_count: Long = 0
)

data class BranchPoint(
    val id: Long,
    val episode_id: Long,
    val trigger_type: String,
    val time_point_ms: Long,
    val options: List<String>,
    val prompt_hint: String?
)

data class GeneratedContent(
    val id: Long,
    val user_id: String,
    val episode_id: Long,
    val title: String,
    val content_body: String,
    val video_url: String = "",
    val like_count: Int,
    val comment_count: Int
)

data class VideoComment(
    val id: Long,
    val video_id: Long,
    val user_id: String,
    val body: String,
    val created_at: String
)

data class User(
    val id: Long,
    val username: String,
    val nickname: String,
    val token: String? = null
)

data class AuthData(
    val token: String,
    val user: User
)
