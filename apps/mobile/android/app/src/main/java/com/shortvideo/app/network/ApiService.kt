package com.shortvideo.app.network

import com.shortvideo.app.data.model.*
import okhttp3.MultipartBody
import okhttp3.RequestBody
import retrofit2.http.*

interface ApiService {
    @POST("api/v1/auth/register")
    suspend fun register(@Body body: Map<String, String>): BaseResponse<AuthData>

    @POST("api/v1/auth/login")
    suspend fun login(@Body body: Map<String, String>): BaseResponse<AuthData>

    @GET("api/v1/videos")
    suspend fun getVideos(): BaseResponse<List<Video>>

    @GET("api/v1/videos/mine")
    suspend fun getMyVideos(): BaseResponse<List<Video>>

    @DELETE("api/v1/videos/{id}")
    suspend fun deleteVideo(@Path("id") id: Long): BaseResponse<Map<String, Any>>

    @POST("api/v1/videos/{id}/like")
    suspend fun likeVideo(@Path("id") id: Long, @Query("user_id") userId: String): BaseResponse<Map<String, Int>>

    @DELETE("api/v1/videos/{id}/like")
    suspend fun unlikeVideo(@Path("id") id: Long, @Query("user_id") userId: String): BaseResponse<Map<String, Int>>

    @GET("api/v1/videos/{id}/comments")
    suspend fun getVideoComments(@Path("id") id: Long): BaseResponse<List<VideoComment>>

    @POST("api/v1/videos/{id}/comments")
    suspend fun addVideoComment(@Path("id") id: Long, @Body body: Map<String, String>): BaseResponse<VideoComment>

    @GET("api/v1/episodes/{id}")
    suspend fun getEpisode(@Path("id") id: Long): BaseResponse<Episode>

    @GET("api/v1/episodes/{id}/highlights")
    suspend fun getHighlights(@Path("id") id: Long): BaseResponse<List<Highlight>>

    @GET("api/v1/episodes/{id}/branch-points")
    suspend fun getBranchPoints(@Path("id") id: Long): BaseResponse<List<BranchPoint>>

    @POST("api/v1/interact")
    suspend fun interact(@Body body: Map<String, Any>): BaseResponse<Map<String, Long>>

    @POST("api/v1/branches/generate")
    suspend fun generateBranch(@Body body: Map<String, Any>): BaseResponse<GeneratedContent>

    @GET("api/v1/generated")
    suspend fun listGenerated(@Query("episode_id") episodeId: Long): BaseResponse<List<GeneratedContent>>

    @POST("api/v1/generated/{id}/like")
    suspend fun likeGenerated(@Path("id") id: Long): BaseResponse<Map<String, Int>>

    @POST("api/v1/generated/{id}/comment")
    suspend fun commentGenerated(@Path("id") id: Long, @Body body: Map<String, String>): BaseResponse<Map<String, Int>>

    @Multipart
    @POST("api/v1/videos/upload")
    suspend fun uploadVideo(
        @Part("title") title: RequestBody,
        @Part video: MultipartBody.Part
    ): BaseResponse<Video>
}
