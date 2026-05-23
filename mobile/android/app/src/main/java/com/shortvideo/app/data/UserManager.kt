package com.shortvideo.app.data

import android.content.Context
import com.google.gson.Gson
import com.shortvideo.app.data.model.User

object UserManager {
    private const val PREF_NAME = "user_prefs"
    private const val KEY_USER = "user_data"

    fun saveUser(context: Context, user: User) {
        val prefs = context.getSharedPreferences(PREF_NAME, Context.MODE_PRIVATE)
        prefs.edit().putString(KEY_USER, Gson().toJson(user)).apply()
    }

    fun getUser(context: Context): User? {
        val prefs = context.getSharedPreferences(PREF_NAME, Context.MODE_PRIVATE)
        val json = prefs.getString(KEY_USER, null) ?: return null
        return try {
            Gson().fromJson(json, User::class.java)
        } catch (e: Exception) {
            null
        }
    }

    fun logout(context: Context) {
        val prefs = context.getSharedPreferences(PREF_NAME, Context.MODE_PRIVATE)
        prefs.edit().remove(KEY_USER).apply()
    }

    fun isLoggedIn(context: Context): Boolean {
        return getUser(context) != null
    }
}
