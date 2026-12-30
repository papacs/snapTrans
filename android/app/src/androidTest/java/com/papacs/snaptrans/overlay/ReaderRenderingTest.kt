package com.papacs.snaptrans.overlay

import android.graphics.Bitmap
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.Paint
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry.getInstrumentation
import com.papacs.snaptrans.core.IntRect
import com.papacs.snaptrans.core.ReadingRow
import com.papacs.snaptrans.core.ScreenRegion
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith

@RunWith(AndroidJUnit4::class)
class ReaderRenderingTest {
    @Test fun refinementCannotChangeTheVisibleLineCountEvenIfItWouldFit() {
        val runner = getInstrumentation()
        runner.runOnMainSync {
            val image = Bitmap.createBitmap(420, 240, Bitmap.Config.ARGB_8888)
            image.eraseColor(Color.WHITE)
            val row = ReadingRow(ScreenRegion(1, "A two line paragraph",
                IntRect(40, 30, 260, 132), lines = 2, lineHeight = 40))
            val view = TranslationOverlayView(runner.targetContext, true, {}, {})
            view.layout(0, 0, image.width, image.height)
            view.freeze(image, listOf(row))
            row.offer("列车进站", false)
            view.show(0)
            assertTrue(view.hasInline(true))
            row.offer("您的列车即将抵达本站", true)
            view.show(0)
            assertTrue(view.hasInline(true))
            assertTrue(view.hasOverflow())
            assertEquals("您的列车即将抵达本站", row.text)
            view.release()
        }
    }

    @Test fun refinementAndOverflowStayInsideTheOriginalBlock() {
        val runner = getInstrumentation()
        runner.runOnMainSync {
            val source = Bitmap.createBitmap(720, 490, Bitmap.Config.ARGB_8888)
            val blue = Color.rgb(210, 228, 255)
            source.eraseColor(Color.WHITE)
            val p = Paint(Paint.ANTI_ALIAS_FLAG)
            val box = IntRect(100, 110, 550, 152)
            Canvas(source).apply {
                p.color = blue
                drawRoundRect(20f, 60f, 700f, 200f, 22f, 22f, p)
                p.color = Color.rgb(14, 52, 91)
                p.textSize = 32f
                drawText("Your train arrives soon.", 101f, 143f, p)
                drawCircle(65f, 130f, 13f, p)
                drawText("View ticket", 277f, 332f, p)
            }
            val row = ReadingRow(ScreenRegion(1, "Your train arrives soon.", box))
            val view = TranslationOverlayView(runner.targetContext, true, {}, {})
            view.layout(0, 0, source.width, source.height)
            view.freeze(source, listOf(row))
            fun render() = Bitmap.createBitmap(720, 490, Bitmap.Config.ARGB_8888).also {
                view.draw(Canvas(it))
            }
            assertTrue(source.sameAs(render()))
            assertTrue(row.offer("列车即将抵达", false))
            view.show(0)
            val draft = render()
            assertFalse(view.hasOverflow())
            assertFalse(source.sameAs(draft))
            assertTrue(row.offer("您的列车即将进站", true))
            view.show(0)
            val final = render()
            assertFalse(view.hasOverflow())
            assertFalse(final.sameAs(draft))
            assertEquals(blue, final.getPixel(548, 131))
            fun pixels(b: Bitmap) = IntArray(b.width * b.height).also {
                b.getPixels(it, 0, b.width, 0, 0, b.width, b.height)
            }
            val before = pixels(source)
            val after = pixels(final)
            for (i in before.indices) {
                if (i % 720 !in box.left until box.right || i / 720 !in box.top until box.bottom) {
                    assertEquals(before[i], after[i])
                }
            }
            view.original = true
            assertTrue(source.sameAs(render()))
            val other = ReadingRow(row.region)
            view.freeze(source, listOf(other))
            view.original = false
            other.offer("列车即将抵达", false)
            view.show(0)
            other.offer("这是一段明显放不进原有文字框的精译结果，请在逐段对照中查看。", true)
            view.show(0)
            assertTrue(view.hasOverflow())
            assertTrue(view.hasInline(true))
            val retained = render()
            // Exclude the orange detail indicator in the upper right corner.
            fun leftPart(b: Bitmap) = Bitmap.createBitmap(b, 0, 0, 530, 490)
            assertTrue(leftPart(draft).sameAs(leftPart(retained)))
            view.release()
        }
    }
}
