package com.papacs.snaptrans.ui

import android.content.Intent
import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.net.Uri
import android.os.Build
import android.os.Bundle
import android.os.SystemClock
import android.view.WindowManager
import android.widget.Toast
import androidx.activity.ComponentActivity
import androidx.lifecycle.lifecycleScope
import com.papacs.snaptrans.config.SettingsRepository
import com.papacs.snaptrans.core.*
import com.papacs.snaptrans.overlay.ReaderView
import kotlinx.coroutines.*

/** Only content grants from the picker / Android share sheet are accepted.
 * The activity never reads an arbitrary file path or stores a screenshot. */
class ImageReaderActivity : ComponentActivity() {
    private var session:ReaderSession?=null
    private var engine:ReaderEngine?=null

    override fun onCreate(state:Bundle?) {
        super.onCreate(state)
        window.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
        val uri = when {
            intent.action==Intent.ACTION_SEND && intent.type?.startsWith("image/")==true ->
                if (Build.VERSION.SDK_INT >= 33) intent.getParcelableExtra(Intent.EXTRA_STREAM,Uri::class.java)
                else @Suppress("DEPRECATION") intent.getParcelableExtra<Uri>(Intent.EXTRA_STREAM)
            else -> intent.data
        }
        if(uri==null || uri.scheme!="content" || uri.authority.isNullOrBlank()) {
            finish()
            return
        }
        val start=SystemClock.elapsedRealtime()
        val settings=SettingsRepository(this).load()
        val view=ReaderView(this,true,settings.leftHand,::finish){ session?.request(it) }
        setContentView(view)
        val worker=ReaderEngine(lifecycleScope)
        engine=worker
        val reader=ReaderSession(lifecycleScope,worker,settings,view)
        session=reader
        lifecycleScope.launch {
            var decoded:Bitmap?=null
            try {
                withContext(Dispatchers.IO) {
                    val options=BitmapFactory.Options().apply { inJustDecodeBounds=true; inSampleSize=1 }
                    // Decode the same bytes whose bounds were checked, even for a changing provider.
                    val bytes=contentResolver.openInputStream(uri)?.use { input ->
                        val output=java.io.ByteArrayOutputStream()
                        val buf=ByteArray(16384)
                        while(true) {
                            val n=input.read(buf)
                            if(n<0) break
                            check(output.size()+n<=16*1024*1024)
                            output.write(buf,0,n)
                        }
                        output.toByteArray()
                    } ?: error("无法打开")
                    BitmapFactory.decodeByteArray(bytes,0,bytes.size,options)
                    check(options.outWidth>0 && options.outHeight>0 && maxOf(options.outWidth,options.outHeight)<=65000)
                    while(maxOf(options.outWidth,options.outHeight)/options.inSampleSize>2600) options.inSampleSize*=2
                    options.inJustDecodeBounds=false
                    decoded=BitmapFactory.decodeByteArray(bytes,0,bytes.size,options)
                }
                ensureActive()
                val lease=ResourceLease(requireNotNull(decoded)){ it.recycle() }
                decoded=null
                reader.release(start)
                reader.start(lease)
            } catch (cancel:CancellationException) { throw cancel }
            catch (_:Exception) {
                Toast.makeText(this@ImageReaderActivity,"无法读取图片，请选择 16 MB 以内的截图",Toast.LENGTH_LONG).show()
                finish()
            } finally { decoded?.recycle() }
        }
    }

    override fun onDestroy() {
        session?.close()
        engine?.close()
        super.onDestroy()
    }
}
