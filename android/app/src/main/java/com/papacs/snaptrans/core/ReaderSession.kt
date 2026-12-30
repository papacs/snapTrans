package com.papacs.snaptrans.core

import android.graphics.Bitmap
import android.os.SystemClock
import android.util.Log
import com.papacs.snaptrans.config.AppSettings
import com.papacs.snaptrans.network.OpenAITranslationClient
import com.papacs.snaptrans.ocr.BitmapOptimizer
import com.papacs.snaptrans.ocr.MlKitOcrEngine
import com.papacs.snaptrans.ocr.OcrBitmap
import com.papacs.snaptrans.overlay.ReaderView
import kotlinx.coroutines.*

/** One warmed engine per service. The two providers never share cached answers. */
internal class ReaderEngine(scope:CoroutineScope) : AutoCloseable {
    val ocr = MlKitOcrEngine()
    val cache = TranslationCache()
    var lastPage: Pair<String, List<ScreenRegion>>? = null
    val cloud = TranslationCoordinator(OpenAITranslationClient())
    private val client = Offline()
    private val warming = scope.launch {
        launch {
            // Pay the recognizer's first-use cost before the user taps.
            val warm = ResourceLease(Bitmap.createBitmap(160,64,Bitmap.Config.ARGB_8888)) { it.recycle() }
            try { ocr.recognize(OcrBitmap(warm,1f)) }
            catch (e: CancellationException) { throw e }
            catch (_: Exception) { }
            finally { warm.close() }
        }
        launch {
            try { if(Offline.available()) client.translate("Welcome") }
            catch (e: CancellationException) { throw e }
            catch (_: Exception) { }
        }
    }

    suspend fun translate(text:String) = client.translate(text)

    override fun close() {
        lastPage = null
        warming.cancel()
        ocr.close()
        client.close()
    }
}

/** Main-thread owner of a single frozen image. Cancelling the session
 * invalidates both decoders and all later results for that image. */
internal class ReaderSession(
    private val owner:CoroutineScope,
    private val engine:ReaderEngine,
    private val settings:AppSettings,
    private val view:ReaderView,
) : AutoCloseable {
    private val job = SupervisorJob(owner.coroutineContext[Job])
    private val scope = CoroutineScope(owner.coroutineContext + job)
    private var frame:ResourceLease<Bitmap>?=null
    private var rows=emptyList<ReadingRow>()
    private var regions=emptyList<ScreenRegion>()
    private var released=false
    private var displacement:Float?=null
    private var decoding:Job?=null
    private var generation=0

    fun start(source: ResourceLease<Bitmap>, key: String? = null) {
        frame = source
        view.freeze(source.value, emptyList())
        view.showStatus("识别中")
        scope.launch {
            val started = SystemClock.elapsedRealtime()
            try {
                val cached = engine.lastPage?.takeIf { it.first == key }?.second
                val page = cached ?: withTimeout(12_000) { scan(source) }
                ensureActive()
                if (key != null && page.isNotEmpty()) engine.lastPage = key to page
                Log.i("snapTrans","ocr_ms=${SystemClock.elapsedRealtime()-started} regions=${page.size} hit=${cached!=null}")
                if (page.isEmpty()) {
                    view.showStatus("未发现英文")
                    return@launch
                }
                regions = page
                rows = page.map(::ReadingRow)
                view.freeze(source.value, rows)
                if (released) request(selected())
                else displacement?.let(::select)
            } catch (_: TimeoutCancellationException) {
                view.showStatus("识别超时")
            } catch (cancel: CancellationException) { throw cancel }
            catch (_: Exception) { view.showStatus("未能识别") }
        }
    }

    // One pass keeps neighbouring lines together and avoids paying the
    // recognizer startup cost twice. Cancellation must not free SDK pixels.
    private suspend fun scan(source: ResourceLease<Bitmap>): List<ScreenRegion> {
        val held = source.retain()
        var input: OcrBitmap? = null
        try {
            withContext(Dispatchers.Default) { input = BitmapOptimizer.forOcr(held, 1440) }
            return readingOrder(engine.ocr.recognize(requireNotNull(input)))
        } finally {
            input?.pixels?.close()
            held.close()
        }
    }

    private fun selected() = displacement?.let { selectedIndex(regions,it) }

    fun select(dp:Float) {
        displacement=dp
        selected()?.takeIf { it in rows.indices }?.let(view::highlight)
    }
    fun release(at:Long) {
        if(released) return
        released=true
        view.startTimer(at)
        if(rows.isNotEmpty()) request(selected())
    }

    fun request(only: Int?) {
        if(!job.isActive || rows.isEmpty() || only!=null && only !in rows.indices) return
        val id=++generation
        decoding?.cancel()
        view.reading(only)
        val targets=if(only==null) rows.indices.toList() else listOf(only)
        val cloud=settings.cloud && settings.isConfigured
        view.showStatus("翻译中")
        fun submit(i:Int, value:String, final:Boolean) {
            if(!job.isActive || generation!=id) return
            val row=rows[i]
            if(row.offer(value,final)) {
                view.changed(i)
                if(!final) view.showStatus(if(cloud) "快译 · 精译中" else "本地快译")
            } else if (row.rejected) {
                view.changed(i)
            }
        }
        for(i in targets) {
            if (rows[i].text != null) continue
            val source=regions[i].source
            val hit=engine.cache.get(source) ?: LocalTranslations.find(source)
            if(hit!=null) submit(i,hit,false)
        }
        decoding=scope.launch {
            var offline=false
            var failed=false
            val localJob=launch {
                try {
                    offline=Offline.available()
                    if(!offline) return@launch
                    // First meaningful paragraph before peripheral controls.
                    val order=translationOrder(regions,targets)
                    for(i in order) {
                        ensureActive()
                        if(rows[i].text!=null) continue
                        val src=regions[i].source
                        val draft=engine.cache.get(src) ?: engine.translate(src)
                        ensureActive()
                        engine.cache.put(src,draft)
                        submit(i,draft,false)
                    }
                } catch (e:CancellationException) { throw e }
                catch (_:Exception) { offline=false }
            }
            val cloudJob=if(cloud) launch {
                try {
                    // Only publish settled lines. SSE fragments never replace
                    // a readable draft or trigger a resize.
                    val missing=targets.filterNot { rows[it].precise }.map { regions[it] }
                    if(missing.isNotEmpty()) {
                        val result=engine.cloud.translate(settings,missing) { _,_,_-> }
                        ensureActive()
                        for(item in result) submit(item.region.id-1,item.translation,true)
                    }
                } catch(e:CancellationException){ throw e }
                catch(_:Exception){ failed=true }
            } else null
            localJob.join()
            if(id==generation) view.revealOverflow()
            if(cloud && cloudJob?.isActive==true) view.showStatus(if(targets.any {rows[it].text!=null}) "快译 · 精译中" else "精译中")
            cloudJob?.join()
            ensureActive()
            if(id==generation) view.complete(when {
                failed && targets.none { rows[it].text!=null } -> "精译失败"
                failed -> "保留快译"
                cloud -> "精译完成"
                !offline && targets.any { rows[it].text==null } -> "请下载离线包"
                else -> "本地快译"
            })
        }
    }

    override fun close() {
        generation++
        job.cancel()
        view.release()
        frame?.close()
        frame=null
    }
}
