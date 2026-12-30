package com.papacs.snaptrans.overlay

import com.papacs.snaptrans.overlay.BubbleGesture.Mode
import org.junit.Assert.*
import org.junit.Test

class BubbleGestureTest {
    private val gesture = BubbleGesture(8)
    private val bounds = BubbleBounds(400, 800, 48, 8)

    @Test fun tapToleratesJitterAndReleasesOnce() {
        gesture.down(380f, 640f)
        gesture.move(379f, 634f)
        assertEquals(Mode.TAP, gesture.end())
        assertEquals(Mode.IDLE, gesture.end())
        assertFalse(gesture.hold())
    }

    @Test fun immediateVerticalDragNeverSelectsOrTurnsIntoTap() {
        gesture.down(380f, 640f)
        assertEquals(Mode.DRAG, gesture.move(380f, 624f))
        assertFalse(gesture.hold())
        gesture.move(380f, 640f)
        assertEquals(Mode.DRAG, gesture.end())
    }

    @Test fun holdKeepsSelectingEvenWhenCrossingTheScreen() {
        gesture.down(380f, 640f)
        assertTrue(gesture.hold())
        assertEquals(Mode.SELECT, gesture.move(10f, 600f))
        assertEquals(-40f, gesture.dy, 0f)
        assertEquals(Mode.SELECT, gesture.end())
    }

    @Test fun cancelledDragDoesNotAffectTheNextPress() {
        gesture.down(13f, 290f)
        gesture.move(95f, 540f)
        gesture.end()
        gesture.down(13f, 290f)
        assertEquals(Mode.TAP, gesture.end())
        assertEquals(0f, gesture.dx, 0f)
    }

    @Test fun dockUsesNearestSideAndProportionalHeightAfterRotation() {
        val initial = bounds.dock(false, .5f)
        assertEquals(BubblePosition(352, 376), initial)
        val moved = bounds.move(initial, -220f, -184f)
        assertTrue(bounds.left(moved))
        val portrait = bounds.dock(true, bounds.fraction(moved))
        assertEquals(BubblePosition(0, 192), portrait)
        val landscape = BubbleBounds(800, 400, 48, 8)
        assertEquals(BubblePosition(0, 92), landscape.dock(true, bounds.fraction(moved)))
    }

    @Test fun staysOnScreenAtBothExtremesAndInTinyWindows() {
        val initial = bounds.dock(true, 0f)
        assertEquals(BubblePosition(0, 8), bounds.move(initial, -300f, -1f))
        val moved = bounds.move(initial, 900f, 900f)
        assertEquals(BubblePosition(352, 744), moved)
        assertFalse(bounds.left(moved))
        assertEquals(BubblePosition(0, 0), BubbleBounds(32, 30, 48, 8).dock(false, 1f))
    }
}
