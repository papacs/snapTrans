package com.papacs.snaptrans.config

import android.content.Context
import com.papacs.snaptrans.network.TranslationEndpoint

data class AppSettings(
    val apiKey: String = "",
    val baseUrl: String = "https://api.deepseek.com",
    val model: String = "deepseek-chat",
    val maxCharacters: Int = 2400,
    val cloud: Boolean = false,
    val leftHand: Boolean = false,
) {
    val isConfigured: Boolean
        get() = apiKey.isNotBlank() && TranslationEndpoint.isAllowedBaseUrl(baseUrl) && model.isNotBlank()
}

class SettingsRepository(context: Context) {
    private val preferences = context.getSharedPreferences("snaptrans_settings", Context.MODE_PRIVATE)
    private val secureStore = SecureStore(preferences)

    fun setCloud(value: Boolean) = preferences.edit().putBoolean("reader_cloud", value).apply()
    fun setLeftHand(value: Boolean) = preferences.edit()
        .putBoolean("reader_left", value).putBoolean("bubble_left", value).apply()

    // Dragging changes only the trigger. The explicit hand setting controls
    // the reader toolbar and also moves the trigger to the chosen side.
    internal fun bubbleLeft(leftHand: Boolean) = preferences.getBoolean("bubble_left", leftHand)
    internal fun bubbleHeight() = preferences.getFloat("bubble_y_fraction", .85f)
    internal fun saveBubble(left: Boolean, fraction: Float) = preferences.edit()
        .putBoolean("bubble_left", left).putFloat("bubble_y_fraction", fraction).apply()

    fun load(): AppSettings = AppSettings(
        apiKey = secureStore.get(KEY_API),
        baseUrl = preferences.getString(KEY_BASE_URL, null)?.trim().orEmpty()
            .ifBlank { "https://api.deepseek.com" },
        model = preferences.getString(KEY_MODEL, null)?.trim().orEmpty()
            .ifBlank { "deepseek-chat" },
        maxCharacters = preferences.getInt(KEY_MAX_CHARACTERS, 2400).coerceIn(600, 6000),
        cloud = preferences.getBoolean("reader_cloud", false),
        leftHand = preferences.getBoolean("reader_left", false),
    )

    fun save(settings: AppSettings) {
        secureStore.put(KEY_API, settings.apiKey.trim())
        preferences.edit()
            .putString(KEY_BASE_URL, settings.baseUrl.trim().trimEnd('/'))
            .putString(KEY_MODEL, settings.model.trim())
            .putInt(KEY_MAX_CHARACTERS, settings.maxCharacters.coerceIn(600, 6000))
            .putBoolean("reader_cloud", settings.cloud)
            .putBoolean("reader_left", settings.leftHand)
            .apply()
    }

    private companion object {
        const val KEY_API = "api_key_encrypted"
        const val KEY_BASE_URL = "base_url"
        const val KEY_MODEL = "model"
        const val KEY_MAX_CHARACTERS = "max_characters"
    }
}
