package com.papacs.snaptrans.network

import java.util.concurrent.TimeUnit
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import okhttp3.OkHttpClient
import okhttp3.Request
import org.json.JSONObject

/** Only the user-initiated check contacts the public site. The metadata
 * cannot supply a download URL or trigger an install. */
internal object AndroidUpdates {
    private const val SITE = "https://snaptrans.heyluckyme.com"
    const val DOWNLOAD = "$SITE/android"
    private val client by lazy {
        OkHttpClient.Builder().callTimeout(10, TimeUnit.SECONDS).followRedirects(false).build()
    }

    suspend fun newerThan(installedCode: Int): String? = withContext(Dispatchers.IO) {
        val request = Request.Builder().url("$SITE/android-version.json")
            .header("Cache-Control", "no-cache").build()
        client.newCall(request).execute().use { response ->
            check(response.isSuccessful)
            val data = response.peekBody(4097).string()
            parse(data, installedCode)
        }
    }

    internal fun parse(data: String, installedCode: Int): String? {
        require(data.length <= 4096)
        val metadata = JSONObject(data)
        require(metadata.getString("packageName") == "com.papacs.snaptrans")
        val code = metadata.getInt("versionCode")
        val name = metadata.getString("versionName")
        require(code > 0 && Regex("""[0-9]+\.[0-9]+\.[0-9]+""").matches(name))
        return name.takeIf { code > installedCode }
    }
}
