package com.papacs.snaptrans.overlay

import kotlin.math.roundToInt

/** Once a drag or a hold wins, it owns the gesture until UP or CANCEL. */
internal class BubbleGesture(private val slop: Int) {
    enum class Mode { IDLE, TAP, DRAG, SELECT }

    var mode = Mode.IDLE
        private set
    private var downX = 0f
    private var downY = 0f
    var dx = 0f
        private set
    var dy = 0f
        private set

    fun down(x: Float, y: Float) {
        downX = x
        downY = y
        dx = 0f
        dy = 0f
        mode = Mode.TAP
    }

    fun move(x: Float, y: Float): Mode {
        dx = x - downX
        dy = y - downY
        if (mode == Mode.TAP && dx * dx + dy * dy > slop * slop) mode = Mode.DRAG
        return mode
    }

    fun hold(): Boolean {
        if (mode != Mode.TAP) return false
        mode = Mode.SELECT
        return true
    }

    fun end(): Mode = mode.also { mode = Mode.IDLE }
}

/** Offsets are relative to the window's system-bar-safe area. */
internal data class BubblePosition(val x: Int, val y: Int)

internal class BubbleBounds(width: Int, height: Int, target: Int, padding: Int) {
    private val maxX = (width - target).coerceAtLeast(0)
    private val margin = padding.coerceAtMost((height - target).coerceAtLeast(0) / 2)
    private val travel = (height - target - margin * 2).coerceAtLeast(0)

    fun move(start: BubblePosition, dx: Float, dy: Float) = BubblePosition(
        (start.x + dx.roundToInt()).coerceIn(0, maxX),
        (start.y + dy.roundToInt()).coerceIn(margin, margin + travel),
    )

    fun left(position: BubblePosition) = position.x * 2 < maxX
    fun fraction(position: BubblePosition) =
        if (travel == 0) .85f else ((position.y - margin) / travel.toFloat()).coerceIn(0f, 1f)

    fun dock(left: Boolean, fraction: Float) = BubblePosition(
        if (left) 0 else maxX,
        margin + (travel * fraction.coerceIn(0f, 1f)).roundToInt(),
    )
}
