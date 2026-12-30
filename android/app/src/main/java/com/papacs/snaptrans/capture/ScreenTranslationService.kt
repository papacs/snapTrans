package com.papacs.snaptrans.capture

import android.app.Activity
import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.Service
import android.content.Intent
import android.content.pm.ServiceInfo
import android.content.res.Configuration
import android.graphics.Bitmap
import android.os.Build
import android.os.IBinder
import android.provider.Settings
import androidx.core.app.NotificationCompat
import androidx.core.content.getSystemService
import com.papacs.snaptrans.MainActivity
import com.papacs.snaptrans.R
import com.papacs.snaptrans.config.SettingsRepository
import com.papacs.snaptrans.core.ReaderEngine
import com.papacs.snaptrans.core.ReaderSession
import com.papacs.snaptrans.core.ResourceLease
import android.os.SystemClock
import android.util.Log
import com.papacs.snaptrans.overlay.OverlayController
import java.util.concurrent.atomic.AtomicLong
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.TimeoutCancellationException
import kotlinx.coroutines.cancel
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withTimeout
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow

class ScreenTranslationService : Service() {
    // State and overlay changes share the main queue; stale callbacks cannot
    // pass a generation check and then race a newer clear on another thread.
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Main.immediate)
    private lateinit var settingsRepository: SettingsRepository
    private lateinit var overlay: OverlayController
    private lateinit var engine: ReaderEngine
    private var reader: ReaderSession? = null
    private var released: Long? = null
    private var drag: Float? = null
    private var captureSession: ScreenCaptureSession? = null
    private var task: Job? = null
    private val requestGeneration = AtomicLong(0)
    private val projectionGeneration = AtomicLong(0)

    override fun onCreate() {
        super.onCreate()
        createNotificationChannel()
        settingsRepository = SettingsRepository(this)
        engine = ReaderEngine(scope)
        overlay = OverlayController(this, settingsRepository, { beginRead() }, ::select, ::release, ::cancelAndClear) { reader?.request(it) }
    }

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        when (intent?.action) {
            ACTION_START -> startProjection(intent)
            ACTION_TOGGLE -> if (captureSession == null) { openSetup(); stopSelf() }
                else if (task != null || reader != null) cancelAndClear()
                else { beginRead(fromTile = true); release(SystemClock.elapsedRealtime()) }
            ACTION_REPOSITION -> if (captureSession != null) overlay.reposition(settingsRepository.load().leftHand) else stopSelf()
            ACTION_STOP -> stopSelf()
        }
        return START_NOT_STICKY
    }

    private fun startProjection(intent: Intent) {
        if (!Settings.canDrawOverlays(this)) {
            openSetup()
            stopSelf()
            return
        }
        startAsForeground("悬浮按钮已就绪")
        val resultCode = intent.getIntExtra(EXTRA_RESULT_CODE, Activity.RESULT_CANCELED)
        val resultData = if (Build.VERSION.SDK_INT >= 33) {
            intent.getParcelableExtra(EXTRA_RESULT_DATA, Intent::class.java)
        } else {
            @Suppress("DEPRECATION") intent.getParcelableExtra(EXTRA_RESULT_DATA)
        }
        if (resultCode != Activity.RESULT_OK || resultData == null) {
            stopSelf()
            return
        }
        runCatching {
            cancelAndClear()
            val projectionId = projectionGeneration.incrementAndGet()
            captureSession?.close()
            captureSession = ScreenCaptureSession(this, resultCode, resultData) {
                scope.launch {
                    if (projectionGeneration.get() == projectionId) stopSelf()
                }
            }
            overlay.attach(settingsRepository.load().leftHand)
            running.value = true
            notifyStatus("轻点翻整屏，拖动换位置，长按后滑动选段")
        }.onFailure {
            notifyStatus("无法启动屏幕捕获：${it.userMessage()}")
            stopSelf()
        }
    }

    private fun beginRead(fromTile: Boolean = false) {
        val capture = captureSession ?: return
        val settings = settingsRepository.load()
        val generation = requestGeneration.incrementAndGet()
        drag = null
        released = null
        overlay.hideForCapture()
        task = scope.launch {
            var source: ResourceLease<Bitmap>? = null
            try {
                // A quick settings panel takes longer to collapse than the small trigger.
                delay(if (fromTile) 360 else 55)
                withTimeout(2600) { source = capture.capture() }
                if (generation != requestGeneration.get()) return@launch
                val view = overlay.show()
                val next = ReaderSession(scope,engine,settings,view)
                reader = next
                drag?.let(next::select)
                released?.let(next::release)
                val lease = requireNotNull(source)
                source = null
                next.start(lease, capture.frameKey)
                released?.let { Log.i("snapTrans","frame_after_release_ms=${SystemClock.elapsedRealtime()-it}") }
            } catch (_: TimeoutCancellationException) {
                if (requestGeneration.get() == generation) fail("截屏超时，请重试")
            } catch (cancel: CancellationException) {
                throw cancel
            } catch (_: Exception) {
                if (requestGeneration.get() == generation) fail("无法读取画面，请检查截屏授权")
            } finally {
                source?.close()
                if (requestGeneration.get() == generation) task = null
            }
        }
    }

    private fun select(dp: Float) {
        drag = dp
        reader?.select(dp)
    }

    private fun release(at: Long) {
        released = at
        reader?.release(at)
    }

    private fun fail(message: String) {
        cancelAndClear()
        overlay.error(message)
    }

    private fun cancelAndClear() {
        requestGeneration.incrementAndGet()
        task?.cancel()
        task = null
        overlay.clear()
        reader?.close()
        reader = null
        released = null
        drag = null
    }

    private fun startAsForeground(text: String) {
        val notification = notification(text)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
            startForeground(NOTIFICATION_ID, notification, ServiceInfo.FOREGROUND_SERVICE_TYPE_MEDIA_PROJECTION)
        } else {
            startForeground(NOTIFICATION_ID, notification)
        }
    }

    private fun notifyStatus(text: String) {
        getSystemService<NotificationManager>()?.notify(NOTIFICATION_ID, notification(text))
    }

    private fun notification(text: String): Notification {
        val openIntent = PendingIntent.getActivity(
            this, 1, Intent(this, MainActivity::class.java),
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
        )
        val stopIntent = PendingIntent.getService(
            this, 2, Intent(this, ScreenTranslationService::class.java).setAction(ACTION_STOP),
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
        )
        return NotificationCompat.Builder(this, CHANNEL_ID)
            .setSmallIcon(R.drawable.ic_translate)
            .setContentTitle("snapTrans 屏幕翻译")
            .setContentText(text)
            .setContentIntent(openIntent)
            .setOngoing(true)
            .setSilent(true)
            .setOnlyAlertOnce(true)
            .addAction(0, "停止", stopIntent)
            .build()
    }

    private fun createNotificationChannel() {
        val channel = NotificationChannel(
            CHANNEL_ID,
            "屏幕翻译服务",
            NotificationManager.IMPORTANCE_LOW,
        ).apply { description = "屏幕捕获运行状态和停止入口" }
        getSystemService<NotificationManager>()?.createNotificationChannel(channel)
    }

    private fun openSetup() {
        val pending = PendingIntent.getActivity(
            this,
            3,
            Intent(this, MainActivity::class.java).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK),
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
        )
        runCatching { pending.send() }
    }

    override fun onDestroy() {
        running.value = false
        projectionGeneration.incrementAndGet()
        requestGeneration.incrementAndGet()
        task?.cancel()
        overlay.detach()
        reader?.close()
        captureSession?.close()
        captureSession = null
        engine.close()
        scope.cancel()
        super.onDestroy()
    }

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onConfigurationChanged(newConfig: Configuration) {
        super.onConfigurationChanged(newConfig)
        cancelAndClear()
        captureSession?.onDisplayChanged()
        overlay.reposition(settingsRepository.load().leftHand)
    }

    private fun Throwable.userMessage(): String = message?.takeIf { it.isNotBlank() } ?: "未知错误"

    companion object {
        const val ACTION_START = "com.papacs.snaptrans.action.START"
        const val ACTION_REPOSITION = "com.papacs.snaptrans.action.REPOSITION"
        const val ACTION_TOGGLE = "com.papacs.snaptrans.action.TOGGLE"
        const val ACTION_STOP = "com.papacs.snaptrans.action.STOP"
        const val EXTRA_RESULT_CODE = "projection_result_code"
        const val EXTRA_RESULT_DATA = "projection_result_data"
        private const val CHANNEL_ID = "screen_translation"
        private const val NOTIFICATION_ID = 4102
        private val running = MutableStateFlow(false)
        val isRunning = running.asStateFlow()
    }
}
