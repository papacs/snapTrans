package com.papacs.snaptrans.overlay

import android.annotation.SuppressLint
import android.content.Context
import android.graphics.*
import android.text.Layout
import android.text.StaticLayout
import android.text.TextPaint
import android.view.MotionEvent
import android.view.View
import com.papacs.snaptrans.core.*
import kotlin.math.*

/** The frozen frame, sampling and layout all use physical image coordinates.
 * Fit is computed once per size. Refinement cannot change the drawing slots. */
internal class TranslationOverlayView(
    context: Context, private val fit: Boolean, private val inspect: (Int) -> Unit,
    private val onInk: (Int) -> Unit,
) : View(context) {
    private val paint = Paint(Paint.ANTI_ALIAS_FLAG or Paint.FILTER_BITMAP_FLAG)
    private val imageBounds = Rect()
    private val offset = IntArray(2)
    private val frame = Matrix()
    private val inverse = Matrix()
    private val point = FloatArray(2)
    private var bitmap: Bitmap? = null
    private var slots = emptyList<Slot>()
    var original = false
        set(value) {field=value;invalidate()}
    var focus = -1
        set(value) {field=value;invalidate()}

    fun freeze(image: Bitmap, rows: List<ReadingRow>) {
        bitmap = image
        imageBounds.set(0, 0, image.width, image.height)
        slots = rows.map { Slot(it, image) }
        invalidate()
    }
    fun show(index: Int) {
        slots.getOrNull(index)?.update()
        invalidate()
    }
    fun hasOverflow() = slots.any { it.overflow }
    fun hasInline(bodyOnly: Boolean) = slots.any { it.inline && (!bodyOnly || it.row.region.isBody()) }
    fun release() { bitmap = null; slots = emptyList() }

    private fun transform(image: Bitmap) {
        if (fit || abs(image.width-width) > 4 || image.height < height - 4) {
            frame.setRectToRect(RectF(0f,0f,image.width.toFloat(),image.height.toFloat()),
                RectF(0f,0f,width.toFloat(),height.toFloat()),Matrix.ScaleToFit.CENTER)
        } else {
            getLocationOnScreen(offset)
            frame.setTranslate(-offset[0].toFloat(),-offset[1].toFloat())
        }
        frame.invert(inverse)
    }

    override fun onDraw(canvas: Canvas) {
        val image = bitmap ?: return
        transform(image)
        canvas.save()
        canvas.concat(frame)
        canvas.drawBitmap(image, null, imageBounds, paint)
        if (!original) {
            for ((i,s) in slots.withIndex()) {
                if (s.draw(canvas)) onInk(i)
                if (i == focus) {
                    paint.color = Color.rgb(12,179,143)
                    paint.style = Paint.Style.STROKE
                    paint.strokeWidth = max(2f,s.box.height()*.05f)
                    canvas.drawRoundRect(s.box,6f,6f,paint)
                    paint.style = Paint.Style.FILL
                }
            }
        }
        canvas.restore()
    }

    @SuppressLint("ClickableViewAccessibility")
    override fun onTouchEvent(event: MotionEvent): Boolean {
        if (event.actionMasked == MotionEvent.ACTION_UP && !original) {
            point[0]=event.x
            point[1]=event.y
            inverse.mapPoints(point)
            val hit = slots.indexOfFirst { it.box.contains(point[0],point[1]) }
            inspect(hit)
        }
        return true
    }

    private inner class Slot(val row: ReadingRow, image: Bitmap) {
        private val r = row.region
        private val rect = r.bounds
        val box = RectF(rect.left.toFloat(),rect.top.toFloat(),rect.right.toFloat(),rect.bottom.toFloat())
        private val background: Int
        private val simple: Boolean
        private val text = TextPaint(Paint.ANTI_ALIAS_FLAG or Paint.SUBPIXEL_TEXT_FLAG)
        private val centered: Boolean
        private var layout: StaticLayout? = null
        val inline get() = layout != null
        var overflow = false
            private set

        init {
            // Sample the inner rim, not an adjacent button or the whole selection.
            fun pixel(x:Int,y:Int) = image.getPixel(x.coerceIn(0,image.width-1),y.coerceIn(0,image.height-1))
            val rim = IntArray(48) { i ->
                val x=rect.left + (rect.width-1)*(i/2)/23
                pixel(x, if (i%2==0) rect.top else rect.bottom-1)
            }
            fun light(c:Int)=(Color.red(c)*299+Color.green(c)*587+Color.blue(c)*114)/1000
            rim.sort()
            val bg = rim[rim.size/2]
            background = Color.rgb(Color.red(bg),Color.green(bg),Color.blue(bg))
            val lum = light(bg)
            simple = rim.count { abs(light(it)-lum)<28 } >= 32 &&
                r.lines.let { n -> (0 until n).all { k ->
                    val y=rect.top+k*rect.height/n
                    abs(light(pixel(rect.left,y))-lum)<48 || abs(light(pixel(rect.right-1,y))-lum)<48
                } }
            var fg=bg
            var diff=0
            for (i in 0..26) for (j in 1..6) {
                val c=pixel(rect.left+i*(rect.width-1)/26,rect.top+j*min(rect.height-1,r.lineHeight)/7)
                val d=abs(light(c)-lum)
                if(d>diff) {diff=d;fg=c}
            }
            text.color = if (diff>=108) Color.rgb(Color.red(fg),Color.green(fg),Color.blue(fg))
                else if(lum>138) Color.rgb(22,32,44) else Color.WHITE
            text.textSize = (r.lineHeight * .79f).coerceAtLeast(8f)
            centered = r.lines==1 && lum < 156 && Color.blue(bg)-Color.red(bg)>45 && rect.width<image.width*.76
        }
        fun update() {
            val value = row.text ?: return
            val next = StaticLayout.Builder.obtain(value,0,value.length,text,rect.width)
                .setAlignment(if(centered) Layout.Alignment.ALIGN_CENTER else Layout.Alignment.ALIGN_NORMAL)
                .setIncludePad(false)
                .setLineSpacing(0f,1.0f)
                .build()
            val changedLines = layout?.let { it.lineCount != next.lineCount } ?: false
            overflow = changedLines || !simple || next.lineCount > r.lines || next.height > rect.height ||
                (0 until next.lineCount).any { next.getLineWidth(it)>rect.width+.1f }
            // Retain the last fitting draft, even when the full refined text is longer.
            if(!overflow) layout=next
        }
        fun draw(canvas:Canvas):Boolean {
            val label=layout
            if(label!=null) {
                paint.color=background
                canvas.drawRect(box,paint)
                canvas.save()
                canvas.clipRect(box)
                val top=if(r.lines==1) (box.height()-label.height)*.5f else 0f
                canvas.translate(box.left,box.top+top)
                label.draw(canvas)
                canvas.restore()
            }
            if(overflow || row.rejected) {
                paint.color=Color.rgb(240,151,36)
                canvas.drawCircle(box.right-3f,box.top+3f,max(3f,r.lineHeight*.09f),paint)
            }
            return label!=null
        }
    }
}
