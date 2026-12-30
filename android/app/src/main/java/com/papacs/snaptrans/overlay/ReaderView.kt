package com.papacs.snaptrans.overlay

import android.annotation.SuppressLint
import android.content.Context
import android.graphics.Bitmap
import android.graphics.Color
import android.graphics.Typeface
import android.graphics.drawable.GradientDrawable
import android.os.Build
import android.os.SystemClock
import android.util.Log
import android.view.*
import android.widget.*
import com.papacs.snaptrans.core.ReadingRow
import com.papacs.snaptrans.core.isBody
import kotlin.math.roundToInt

internal fun Context.dp(n:Int) = (n * resources.displayMetrics.density).roundToInt()
internal val teal = Color.rgb(9,107,92)
internal val navy = Color.rgb(21,47,64)
internal fun rounded(color:Int,radius:Int) = GradientDrawable().apply {
    setColor(color)
    cornerRadius=radius.toFloat()
}

/** Shared by the capture window and the screenshot share target. */
@SuppressLint("ViewConstructor","SetTextI18n","ClickableViewAccessibility")
internal class ReaderView(
    context: Context, fit: Boolean, left: Boolean,
    private val dismiss: ()->Unit, private val request: (Int?)->Unit,
) : FrameLayout(context) {
    private val ink = TranslationOverlayView(context,fit,::inspect,::firstDraw)
    private val actions = LinearLayout(context)
    private val panel = LinearLayout(context)
    private val sheet = LinearLayout(context)
    private val compare = action("原文","按住对照原文，轻点切换原文") { original(!ink.original) }
    private val more = action("逐段","逐段") {
        if (detail) fold() else if (single) request(null) else inspect(0)
    }
    private val status = action("识别中","移动工具栏到另一侧") {
        val toTop = barTop() + actions.height / 2f >= height / 2f
        dragTop = null
        moveBar(toTop)
    }
    private val exit = action("×","轻点收起译文，长按上下拖动工具栏") { dismiss() }
    private var dragTop: Float? = null
    private val handle = ToolbarHandle(exit, ::barTop) { dragTop = placeBar(it) }
    private val sourceLine = label(14,Color.rgb(70,88,105))
    // The service overlay uses a platform theme without an AppCompat activity.
    @SuppressLint("AppCompatCustomView")
    private val targetLine = object : TextView(context) {
        override fun onDraw(canvas: android.graphics.Canvas) {
            super.onDraw(canvas)
            val row = rows.getOrNull(index) ?: return
            if (row.text != null && !row.rejected && !ink.original) firstDraw(index)
        }
    }.apply {
        textSize = 17f
        setTextColor(navy)
        setLineSpacing(0f, 1.14f)
    }
    private val position = label(14,teal)
    private val previous = action("↑","上一段") { inspect(index-1) }
    private val next = action("↓","下一段") { inspect(index+1) }
    private val scroll = ScrollView(context)
    private var rows = emptyList<ReadingRow>()
    private var detail = false
    private var index = 0
    private var single = false
    private var atTop = false
    private var starting = 0L
    private var first = -1L
    private var bodyExpected = false
    private var anyInk = false
    private var caption = "识别中"
    private var pressY = 0f
    private var pressTime = 0L
    private var prior = false

    init {
        isClickable = true
        isFocusableInTouchMode = true
        if(fit) setBackgroundColor(navy)
        addView(ink,LayoutParams(-1,-1))
        panel.orientation = LinearLayout.VERTICAL
        sheet.orientation = LinearLayout.VERTICAL
        sheet.background = rounded(Color.WHITE,context.dp(20))
        sheet.setPadding(context.dp(14),0,context.dp(14),context.dp(10))
        sheet.elevation=context.dp(5).toFloat()
        sheet.isClickable=true
        val nav = LinearLayout(context).apply { gravity=Gravity.CENTER_VERTICAL }
        nav.addView(position,LinearLayout.LayoutParams(0,-2,1f))
        nav.addView(previous,touchSize())
        nav.addView(next,touchSize())
        sheet.addView(nav)
        val content=LinearLayout(context).apply {
            orientation=LinearLayout.VERTICAL
            addView(sourceLine)
            targetLine.setPadding(0,context.dp(9),0,context.dp(6))
            addView(targetLine)
        }
        scroll.addView(content)
        sheet.addView(scroll, LinearLayout.LayoutParams(-1,context.dp(148)))
        sheet.visibility=GONE
        actions.gravity=Gravity.CENTER_VERTICAL
        actions.background=rounded(Color.rgb(243,248,249),context.dp(30))
        actions.elevation=context.dp(5).toFloat()
        actions.setPadding(context.dp(5),context.dp(5),context.dp(5),context.dp(5))
        actions.isClickable=true
        status.textSize=12f
        status.maxLines=2
        status.setTextColor(teal)
        exit.background=rounded(navy,context.dp(24))
        exit.setTextColor(Color.WHITE)
        exit.textSize=25f
        exit.setOnTouchListener(handle)
        val controls=listOf(status,compare,more,exit)
        for(c in if(left) controls.reversed() else controls) {
            actions.addView(c,if(c===status) LinearLayout.LayoutParams(0,context.dp(48),1f) else touchSize())
        }
        moveBar(false)
        val pad=context.dp(12)
        addView(panel,LayoutParams(-1,-2,Gravity.BOTTOM).apply { setMargins(pad,pad,pad,pad) })
        setOnApplyWindowInsetsListener { _, insets ->
            @Suppress("DEPRECATION")
            val top=if(Build.VERSION.SDK_INT>=30) insets.getInsets(WindowInsets.Type.systemBars() or WindowInsets.Type.displayCutout()).top else insets.systemWindowInsetTop
            @Suppress("DEPRECATION")
            val bottom=if(Build.VERSION.SDK_INT>=30) insets.getInsets(WindowInsets.Type.systemBars() or WindowInsets.Type.displayCutout()).bottom else insets.systemWindowInsetBottom
            val lp=panel.layoutParams as LayoutParams
            lp.topMargin=top+pad
            lp.bottomMargin=bottom+pad
            panel.layoutParams=lp
            insets
        }
        compare.setOnTouchListener { v,event ->
            when(event.actionMasked) {
                MotionEvent.ACTION_DOWN -> {
                    prior=ink.original
                    pressTime=event.eventTime
                    original(!prior)
                    v.isPressed=true
                }
                MotionEvent.ACTION_CANCEL,MotionEvent.ACTION_UP -> {
                    v.isPressed=false
                    if(event.actionMasked==MotionEvent.ACTION_CANCEL || event.eventTime-pressTime>=250L) original(prior)
                }
            }
            true
        }
        compare.isEnabled=false
        more.isEnabled=false
    }

    private fun label(size:Int,color:Int)=TextView(context).apply {
        textSize=size.toFloat()
        setTextColor(color)
        setLineSpacing(0f,1.14f)
    }
    private fun action(name:String,description:String,run:()->Unit)=label(14,navy).apply {
        text=name
        contentDescription=description
        gravity=Gravity.CENTER
        minHeight=context.dp(48)
        typeface=Typeface.DEFAULT_BOLD
        setOnClickListener { run() }
    }
    private fun touchSize()=LinearLayout.LayoutParams(context.dp(48),context.dp(48))

    private fun barTop() = panel.y + actions.top

    // Anchor the controls, not the top of the optional paragraph sheet.
    private fun placeBar(top: Float): Float {
        val lp = panel.layoutParams as LayoutParams
        val minY = lp.topMargin.toFloat()
        val maxY = (height - lp.bottomMargin - panel.height).toFloat().coerceAtLeast(minY)
        panel.y = (top - actions.top).coerceIn(minY, maxY)
        return barTop()
    }

    override fun onLayout(changed: Boolean, l: Int, t: Int, r: Int, b: Int) {
        super.onLayout(changed, l, t, r, b)
        val top = dragTop
        if (top == null) panel.translationY = 0f else placeBar(top)
    }

    private fun moveBar(top:Boolean) {
        atTop=top
        panel.removeAllViews()
        if(top) panel.addView(actions,LinearLayout.LayoutParams(-1,-2))
        panel.addView(sheet,LinearLayout.LayoutParams(-1,-2).apply {
            topMargin=context.dp(6);bottomMargin=context.dp(6)
        })
        if(!top) panel.addView(actions,LinearLayout.LayoutParams(-1,-2))
        if(panel.parent!=null) {
            val lp=panel.layoutParams as LayoutParams
            lp.gravity=if(top) Gravity.TOP else Gravity.BOTTOM
            panel.layoutParams=lp
        }
    }

    fun startTimer(ms:Long) { starting=ms }
    fun freeze(bitmap: Bitmap, list:List<ReadingRow>) {
        rows=list
        ink.freeze(bitmap,list)
        if(detail && index in list.indices) refreshDetail()
        if(list.isNotEmpty()) {
            compare.isEnabled=true
            more.isEnabled=true
        }
    }
    fun highlight(i:Int) {
        ink.focus=i
        showStatus("松开翻译第 ${i+1} 段")
    }
    fun reading(only:Int?) {
        single=only!=null
        bodyExpected=only==null && rows.any { it.region.isBody() }
        if(only!=null) index=only
        ink.focus=only ?: -1
        original(false)
        if(!detail) {
            more.text=if(single) "整屏" else "逐段"
            more.contentDescription=more.text
        }
    }
    fun changed(i:Int) {
        ink.show(i)
        if(detail && index==i) refreshDetail()
    }
    fun showStatus(value:String) {
        caption=value
        status.text=if(first<0) value else value+"\n"+first+" ms"
        status.contentDescription="${status.text}，点按移动工具栏"
    }
    private fun firstDraw(i:Int) {
        if(starting<=0 || first>=0) return
        if(!anyInk) {
            anyInk=true
            Log.i("snapTrans","first_any_ms=${SystemClock.elapsedRealtime()-starting}")
        }
        if(bodyExpected && rows.getOrNull(i)?.region?.isBody()!=true) return
        first=SystemClock.elapsedRealtime()-starting
        Log.i("snapTrans","first_visible_ms=$first body=$bodyExpected regions=${rows.size}")
        post { showStatus(caption) }
    }
    fun complete(message:String) {
        val failed = rows.indexOfFirst { it.rejected }
        showStatus(when {
            failed>=0 -> "部分需核对"
            ink.hasOverflow() -> "橙点看全文"
            else -> message
        })
        revealOverflow()
    }
    fun revealOverflow() {
        val skipped = rows.indexOfFirst { it.text != null && (!bodyExpected || it.region.isBody()) }
        // No fitting block: show a complete, readable translation without
        // ever shrinking an existing line or painting over its neighbours.
        if(!detail && !ink.original && first<0 && skipped>=0 && ink.hasOverflow() && !ink.hasInline(bodyExpected)) {
            inspect(skipped)
        }
    }
    private fun original(on:Boolean) {
        ink.original=on
        sheet.visibility=if(detail && !on) VISIBLE else GONE
        compare.text=if(on) "译文" else "原文"
        compare.setTextColor(if(on) teal else navy)
    }
    private fun inspect(i:Int) {
        if(detail && i<0) { fold();return }
        if(i<0) { dismiss();return }
        if(i !in rows.indices) return
        if (!detail && dragTop != null && !handle.tracking) {
            val below = barTop() + actions.height / 2f < height / 2f
            if (below != atTop) moveBar(below)
        }
        detail=true
        index=i
        if(single && ink.focus!=i) request(i)
        original(false)
        ink.focus=i
        more.text="收起"
        more.contentDescription="收起逐段对照"
        scroll.scrollTo(0,0)
        refreshDetail()
    }
    private fun refreshDetail() {
        val row=rows[index]
        position.text="逐段对照  ${index+1}/${rows.size}"
        sourceLine.text=row.region.source
        targetLine.text=when {
            row.rejected && row.text != null -> "精译需核对，保留快译。\n${row.text}"
            row.rejected -> "数字或内容需核对，已保留原文。"
            row.text!=null -> row.text
            else -> "暂无译文"
        }
        previous.isEnabled=index>0
        next.isEnabled=index<rows.lastIndex
        previous.alpha=if(previous.isEnabled) 1f else .3f
        next.alpha=if(next.isEnabled) 1f else .3f
    }
    private fun fold() {
        detail=false
        sheet.visibility=GONE
        ink.focus=if(single) index else -1
        more.text=if(single) "整屏" else "逐段"
        more.contentDescription=more.text
    }
    override fun dispatchKeyEvent(event: KeyEvent): Boolean {
        if(event.keyCode==KeyEvent.KEYCODE_BACK || event.keyCode==KeyEvent.KEYCODE_ESCAPE) {
            if(event.action==KeyEvent.ACTION_UP) { if(detail) fold() else dismiss() }
            return true
        }
        return super.dispatchKeyEvent(event)
    }
    override fun dispatchTouchEvent(e:MotionEvent):Boolean {
        if(e.actionMasked==MotionEvent.ACTION_DOWN) pressY=e.y
        if(e.actionMasked==MotionEvent.ACTION_UP && !handle.tracking && e.y-pressY>context.dp(54) && !detail) {
            dismiss()
            return true
        }
        return super.dispatchTouchEvent(e)
    }
    fun release() { handle.cancel(); ink.release(); rows=emptyList() }
}
