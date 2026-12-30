package com.papacs.snaptrans.core

import com.google.android.gms.tasks.Task
import com.google.mlkit.common.model.RemoteModelManager
import com.google.mlkit.nl.translate.TranslateLanguage
import com.google.mlkit.nl.translate.TranslateRemoteModel
import com.google.mlkit.nl.translate.Translation
import com.google.mlkit.nl.translate.TranslatorOptions
import kotlin.coroutines.resume
import kotlin.coroutines.resumeWithException
import kotlinx.coroutines.suspendCancellableCoroutine

private suspend fun <T> Task<T>.resultOrThrow(): T = suspendCancellableCoroutine { pending ->
    addOnCompleteListener { task ->
        if (pending.isActive) {
            if (task.isSuccessful) pending.resume(task.result)
            else pending.resumeWithException(task.exception ?: IllegalStateException("模型未就绪"))
        }
    }
}

/** Only the setup screen can initiate a model download. */
internal class Offline : AutoCloseable {
    private val client = Translation.getClient(TranslatorOptions.Builder()
        .setSourceLanguage(TranslateLanguage.ENGLISH).setTargetLanguage(TranslateLanguage.CHINESE).build())

    suspend fun prepare() {
        client.downloadModelIfNeeded().resultOrThrow()
    }

    suspend fun translate(text: String): String = client.translate(text).resultOrThrow()
    override fun close() = client.close()

    companion object {
        suspend fun available(): Boolean {
            val model = TranslateRemoteModel.Builder(TranslateLanguage.CHINESE).build()
            return RemoteModelManager.getInstance().isModelDownloaded(model).resultOrThrow()
        }
    }
}
