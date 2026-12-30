package com.papacs.snaptrans.overlay

import android.view.HapticFeedbackConstants
import android.view.MotionEvent
import android.view.View
import android.view.ViewConfiguration

/** A short tap still clicks ×. Once held, the finger owns the bar until lift. */
internal class ToolbarHandle(
    private val button: View,
    private val barTop: () -> Float,
    private val moveTo: (Float) -> Unit,
) : View.OnTouchListener {
    private val slop = ViewConfiguration.get(button.context).scaledTouchSlop
    private var x = 0f
    private var y = 0f
    private var origin = 0f
    private var dragging = false
    var tracking = false
        private set

    private val hold = Runnable {
        if (button.isPressed && !dragging) {
            dragging = true
            button.performHapticFeedback(HapticFeedbackConstants.LONG_PRESS)
        }
    }

    override fun onTouch(v: View, event: MotionEvent): Boolean {
        when (event.actionMasked) {
            MotionEvent.ACTION_DOWN -> {
                x = event.rawX
                y = event.rawY
                origin = barTop()
                tracking = true
                button.isPressed = true
                button.postDelayed(hold, HOLD_MS)
            }
            MotionEvent.ACTION_MOVE, MotionEvent.ACTION_UP -> {
                val dx = event.rawX - x
                val dy = event.rawY - y
                // A busy main thread can deliver the move before the hold callback.
                if (!dragging && event.eventTime - event.downTime >= HOLD_MS) hold.run()
                if (dragging) {
                    moveTo(origin + dy)
                } else if (dx * dx + dy * dy > slop * slop) {
                    // A swipe before the hold cancels the tap without closing the reader.
                    button.removeCallbacks(hold)
                    button.isPressed = false
                }
                if (event.actionMasked == MotionEvent.ACTION_UP) {
                    val click = button.isPressed && !dragging
                    cancel()
                    if (click) button.performClick()
                }
            }
            MotionEvent.ACTION_POINTER_DOWN -> {
                // Keep consuming this stream, including its final UP.
                button.removeCallbacks(hold)
                dragging = false
                button.isPressed = false
            }
            MotionEvent.ACTION_CANCEL -> cancel()
        }
        return true
    }

    fun cancel() {
        button.removeCallbacks(hold)
        button.isPressed = false
        tracking = false
        dragging = false
    }

    private companion object { const val HOLD_MS = 360L }
}
