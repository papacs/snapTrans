package com.papacs.snaptrans.overlay

import android.graphics.Bitmap
import android.os.SystemClock
import android.view.MotionEvent
import android.view.View
import android.view.View.MeasureSpec
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry.getInstrumentation
import com.papacs.snaptrans.core.IntRect
import com.papacs.snaptrans.core.ReadingRow
import com.papacs.snaptrans.core.ScreenRegion
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith

@RunWith(AndroidJUnit4::class)
class ReaderToolbarTest {
    @Test fun dragBothWaysWithoutDismissingOrMovingOnRefinement() {
        val runner = getInstrumentation()
        runner.runOnMainSync {
            val context = runner.targetContext
            val width = context.dp(380)
            val height = context.dp(780)
            val step = context.dp(120)
            var closes = 0
            val reader = ReaderView(context, false, false, { closes++ }, {})
            fun layout() {
                reader.measure(MeasureSpec.makeMeasureSpec(width, MeasureSpec.EXACTLY),
                    MeasureSpec.makeMeasureSpec(height, MeasureSpec.EXACTLY))
                reader.layout(0, 0, width, height)
            }
            fun button(text: String) = ArrayList<View>().also {
                reader.findViewsWithText(it, text, View.FIND_VIEWS_WITH_TEXT)
            }.single()
            val row = ReadingRow(ScreenRegion(1, "Your train arrives soon.", IntRect(30, 40, 460, 100)))
            reader.freeze(Bitmap.createBitmap(510, 200, Bitmap.Config.ARGB_8888), listOf(row))
            row.offer("列车即将抵达", false)
            reader.changed(0)
            layout()
            val exit = button("×")
            fun center(vertical: Boolean): Float {
                var value = (if (vertical) exit.height else exit.width) / 2f
                var v = exit
                while (v !== reader) {
                    value += if (vertical) v.y else v.x
                    v = v.parent as View
                }
                return value
            }
            fun gesture(dy: Int, hold: Long = 500L, end: Int = MotionEvent.ACTION_UP) {
                val start = SystemClock.uptimeMillis() - hold - 40
                val x = center(false)
                val y = center(true)
                fun send(action: Int, ms: Long, offset: Int) {
                    val event = MotionEvent.obtain(start, start + ms, action, x, y + offset, 0)
                    reader.dispatchTouchEvent(event)
                    event.recycle()
                }
                send(MotionEvent.ACTION_DOWN, 0, 0)
                send(MotionEvent.ACTION_MOVE, hold, dy)
                send(end, hold + 40, dy)
                layout()
            }
            val bottom = center(true)
            gesture(-step * 2)
            assertEquals(bottom - 2 * step, center(true), 1f)
            gesture(step)
            val moved = bottom - step
            assertEquals(moved, center(true), 1f)
            button("逐段").performClick()
            layout()
            assertEquals(moved, center(true), 1f)
            gesture(-step)
            row.offer("您的列车即将进站", true)
            reader.changed(0)
            reader.complete("精译完成")
            layout()
            assertEquals(moved - step, center(true), 1f)
            button("收起").performClick()
            layout()
            assertEquals(moved - step, center(true), 1f)
            gesture(-height)
            val top = center(true)
            assertTrue(top in exit.height / 2f..step.toFloat())
            button("逐段").performClick()
            layout()
            assertEquals(top, center(true), 1f)
            button("收起").performClick()
            layout()
            reader.showStatus("就绪")
            button("就绪").performClick()
            layout()
            assertEquals(bottom, center(true), 1f)
            button("就绪").performClick()
            layout()
            assertEquals(top, center(true), 1f)
            gesture(height)
            assertEquals(bottom, center(true), 1f)
            gesture(0)
            gesture(0, 10L, MotionEvent.ACTION_CANCEL)
            gesture(-step, 10L)
            assertEquals(0, closes)
            gesture(0, 10L)
            assertEquals(1, closes)
            reader.release()
        }
    }
}
