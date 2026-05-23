package com.shortvideo.app.data

import android.content.Context
import com.google.gson.Gson
import com.google.gson.reflect.TypeToken
import com.shortvideo.app.data.model.Video

object HistoryManager {
    private const val PREF_NAME = "history_prefs"
    private const val KEY_HISTORY_PREFIX = "watch_history_"

    private fun getHistoryKey(context: Context): String {
        val user = UserManager.getUser(context)
        return if (user != null) {
            KEY_HISTORY_PREFIX + user.id
        } else {
            KEY_HISTORY_PREFIX + "guest"
        }
    }

    fun addHistory(context: Context, video: Video) {
        val history = getHistory(context).toMutableList()
        history.removeAll { it.id == video.id }
        history.add(0, video)
        if (history.size > 20) {
            history.removeAt(history.size - 1)
        }
        val prefs = context.getSharedPreferences(PREF_NAME, Context.MODE_PRIVATE)
        prefs.edit().putString(getHistoryKey(context), Gson().toJson(history)).apply()
    }

    fun getHistory(context: Context): List<Video> {
        val prefs = context.getSharedPreferences(PREF_NAME, Context.MODE_PRIVATE)
        val json = prefs.getString(getHistoryKey(context), null) ?: return emptyList()
        val type = object : TypeToken<List<Video>>() {}.type
        return try {
            Gson().fromJson(json, type)
        } catch (e: Exception) {
            emptyList()
        }
    }
}
