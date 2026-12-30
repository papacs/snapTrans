package com.papacs.snaptrans.ocr

import android.graphics.Bitmap
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.Paint
import android.os.SystemClock
import android.util.Log
import androidx.test.ext.junit.runners.AndroidJUnit4
import com.papacs.snaptrans.core.ResourceLease
import com.papacs.snaptrans.core.readingOrder
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

/** Synthetic layout only. Log the cost and detected region count on each
 * device so that a resolution change can be compared against readability. */
@RunWith(AndroidJUnit4::class)
class RecognitionTimingTest {
    @Test fun measurePageAndCheckCoordinates() = runBlocking {
        val page = Bitmap.createBitmap(900, 1800, Bitmap.Config.ARGB_8888)
        val brush = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = Color.BLACK }
        Canvas(page).apply {
            drawColor(Color.WHITE)
            brush.textSize = 42f
            drawText("Trip status", 72f, 192f, brush)
            brush.textSize = 34f
            drawText("Your train will arrive at platform 5.", 120f, 372f, brush)
            drawText("Please have your ticket ready.", 120f, 446f, brush)
            drawText("You can change your booking online.", 70f, 688f, brush)
            drawText("No other action is required.", 70f, 742f, brush)
            drawText("Continue", 380f, 938f, brush)
            drawText("Settings", 77f, 1350f, brush)
            drawText("Cancel", 574f, 1350f, brush)
        }
        ResourceLease(page) { it.recycle() }.use { source ->
            MlKitOcrEngine().use { ocr ->
                for (limit in listOf(1280, 1600, 1280, 1024, 900, 1440, 1280)) {
                    val started = SystemClock.elapsedRealtime()
                    val input = BitmapOptimizer.forOcr(source, limit)
                    val rows = try { readingOrder(ocr.recognize(input)) }
                        finally { input.pixels.close() }
                    val elapsed = SystemClock.elapsedRealtime() - started
                    val train = rows.find { it.source.contains("platform") }
                    Log.i("snapTransTest", "limit=$limit ocr_ms=$elapsed regions=${rows.size} matched=${train != null}")
                    if (limit == 1280) {
                        assertTrue(train != null && train.bounds.left in 105..140 && train.bounds.top in 318..370)
                    }
                }
            }
        }
    }
}
