package com.papacs.snaptrans.overlay

import android.annotation.SuppressLint
import android.content.Context
import android.graphics.Color
import android.graphics.PixelFormat
import android.os.SystemClock
import android.view.*
import android.widget.ImageView
import android.os.Build
import android.graphics.Point
import com.papacs.snaptrans.R
import com.papacs.snaptrans.config.SettingsRepository
import android.widget.Toast

/** Only the small trigger is present when idle. A frozen, touchable
 * reader consumes taps until dismissed, so an underlying link cannot fire. */
@SuppressLint("ClickableViewAccessibility","SetTextI18n")
internal class OverlayController(
    private val context: Context, private val settings: SettingsRepository,
    private val start: () -> Unit,
    private val select:(Float)->Unit, private val release:(Long)->Unit,
    private val dismiss:()->Unit, private val read:(Int?)->Unit,
) {
    private val windows=context.getSystemService(WindowManager::class.java)
    private val size = context.dp(48)
    private val gesture = BubbleGesture(ViewConfiguration.get(context).scaledTouchSlop)
    private val bubble = ImageView(context).apply {
        contentDescription = "翻译当前屏幕，拖动可移动，长按后滑动可选段"
        setImageResource(R.drawable.bubble_icon)
        // The artwork is 34dp. The larger hit area stays close to the edge.
        scaleType = ImageView.ScaleType.CENTER
        alpha = REST_ALPHA
        if (Build.VERSION.SDK_INT >= 29) {
            systemGestureExclusionRects = listOf(android.graphics.Rect(0, 0, size, size))
        }
    }
    private val params = WindowManager.LayoutParams(size, size, WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY,
        WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE, PixelFormat.TRANSLUCENT).apply {
        gravity = Gravity.LEFT or Gravity.TOP
        if (Build.VERSION.SDK_INT >= 30) {
            setFitInsetsTypes(WindowInsets.Type.systemBars() or WindowInsets.Type.displayCutout())
            setFitInsetsIgnoringVisibility(true)
        }
    }
    private var reader: ReaderView? = null
    private var left = false
    private var origin = BubblePosition(0, 0)
    private var bounds = availableBounds()
    private val hold = Runnable {
        if (gesture.hold()) {
            bubble.performHapticFeedback(HapticFeedbackConstants.LONG_PRESS)
            start()
            select(0f)
        }
    }

    @Suppress("DEPRECATION")
    private fun availableBounds(): BubbleBounds {
        val pad = context.dp(8)
        if (Build.VERSION.SDK_INT >= 30) {
            val metrics = windows.maximumWindowMetrics
            val insets = metrics.windowInsets.getInsetsIgnoringVisibility(
                WindowInsets.Type.systemBars() or WindowInsets.Type.displayCutout())
            return BubbleBounds(metrics.bounds.width() - insets.left - insets.right,
                metrics.bounds.height() - insets.top - insets.bottom, size, pad)
        }
        val display = Point()
        windows.defaultDisplay.getSize(display)
        return BubbleBounds(display.x, display.y, size, pad)
    }

    fun attach(leftHand: Boolean) {
        reposition(leftHand)
        if (bubble.parent != null) return
        bubble.setOnClickListener {
            if (reader == null && bubble.alpha > 0f) {
                val at = SystemClock.elapsedRealtime()
                start()
                release(at)
            }
        }
        bubble.setOnTouchListener { _, event ->
            when (event.actionMasked) {
                MotionEvent.ACTION_DOWN -> {
                    if (bubble.alpha == 0f || reader != null) return@setOnTouchListener true
                    origin = BubblePosition(params.x, params.y)
                    gesture.down(event.rawX, event.rawY)
                    bubble.alpha = 1f
                    bubble.postDelayed(hold, 360L)
                }
                MotionEvent.ACTION_MOVE -> when (gesture.move(event.rawX, event.rawY)) {
                    BubbleGesture.Mode.DRAG -> {
                        bubble.removeCallbacks(hold)
                        place(bounds.move(origin, gesture.dx, gesture.dy))
                    }
                    BubbleGesture.Mode.SELECT -> select(gesture.dy / context.resources.displayMetrics.density)
                    else -> Unit
                }
                MotionEvent.ACTION_UP -> {
                    bubble.removeCallbacks(hold)
                    gesture.move(event.rawX, event.rawY)
                    when (gesture.end()) {
                        BubbleGesture.Mode.TAP -> bubble.performClick()
                        BubbleGesture.Mode.DRAG -> {
                            val point = bounds.move(origin, gesture.dx, gesture.dy)
                            val side = bounds.left(point)
                            val fraction = bounds.fraction(point)
                            settings.saveBubble(side, fraction)
                            place(bounds.dock(side, fraction))
                            bubble.alpha = REST_ALPHA
                        }
                        BubbleGesture.Mode.SELECT -> {
                            select(gesture.dy / context.resources.displayMetrics.density)
                            release(SystemClock.elapsedRealtime())
                            bubble.visibility = View.GONE
                        }
                        else -> Unit
                    }
                }
                MotionEvent.ACTION_CANCEL, MotionEvent.ACTION_POINTER_DOWN -> dismiss()
            }
            true
        }
        windows.addView(bubble, params)
    }

    private fun place(point: BubblePosition) {
        params.x = point.x
        params.y = point.y
        if (bubble.parent != null) windows.updateViewLayout(bubble, params)
    }

    fun reposition(leftHand: Boolean) {
        left = leftHand
        bounds = availableBounds()
        place(bounds.dock(settings.bubbleLeft(leftHand), settings.bubbleHeight()))
    }

    fun hideForCapture() {
        // A hold must continue receiving pointer events until the finger lifts.
        bubble.alpha = 0f
        if (gesture.mode != BubbleGesture.Mode.SELECT) bubble.visibility = View.GONE
    }

    fun show():ReaderView {
        val next=ReaderView(context,false,left,dismiss,read)
        val lp=WindowManager.LayoutParams(-1,-1,WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY,
            WindowManager.LayoutParams.FLAG_LAYOUT_IN_SCREEN or WindowManager.LayoutParams.FLAG_SECURE,
            PixelFormat.TRANSLUCENT)
        lp.gravity=Gravity.TOP or Gravity.START
        windows.addView(next,lp)
        reader=next
        if (gesture.mode != BubbleGesture.Mode.SELECT) bubble.visibility = View.GONE
        return next
    }

    fun clear() {
        if (gesture.end() == BubbleGesture.Mode.DRAG) place(origin)
        bubble.removeCallbacks(hold)
        reader?.let { if(it.parent!=null) runCatching {windows.removeViewImmediate(it)} }
        reader=null
        bubble.visibility=View.VISIBLE
        bubble.alpha = REST_ALPHA
    }
    fun error(message:String) {
        clear()
        Toast.makeText(context,message,Toast.LENGTH_SHORT).show()
    }
    fun detach() {
        clear()
        if(bubble.parent!=null) runCatching {windows.removeViewImmediate(bubble)}
    }

    private companion object { const val REST_ALPHA = .8f }
}
