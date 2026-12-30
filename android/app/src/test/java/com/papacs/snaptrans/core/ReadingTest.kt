package com.papacs.snaptrans.core

import org.junit.Assert.*
import org.junit.Test

class ReadingTest {
    private fun line(text: String, x: Int, y: Int, group: Int) =
        ScreenRegion(0, text, IntRect(x, y, x + 180, y + 22), group)

    @Test fun mergesOnlyWrappedLinesInsideOneColumn() {
        val result = readingOrder(listOf(
            line("Your train will arrive", 10, 15, 1), line("at the station.", 10, 42, 1),
            line("View ticket", 10, 80, 2), line("Help", 210, 80, 2)
        ))
        assertEquals(listOf("Your train will arrive at the station.", "View ticket", "Help"), result.map { it.source })
        assertEquals(IntRect(10,15,190,64), result.first().bounds)
        assertEquals(2,result.first().lines)
        assertEquals(22,result.first().lineHeight)
    }

    @Test fun draggingAtTheBottomCanReachBothEnds() {
        val regions = (0..4).map { line("Test",1,60*it, it) }
        assertEquals(2, selectedIndex(regions, 0f))
        assertEquals(0, selectedIndex(regions, -90f))
        assertEquals(4, selectedIndex(regions, 90f))
        assertEquals(0, selectedIndex(regions.take(1), 99f))
    }

    @Test fun firstBodyIsPrioritizedWithinTheRequestedScope() {
        val list = listOf(line("Settings",1,1,0),line("Your train is ready.",1,38,1),line("Save",1,78,2))
        assertFalse(list.first().isBody())
        assertTrue(list[1].isBody())
        assertEquals(listOf(1,0,2), translationOrder(list,list.indices.toList()))
        assertEquals(listOf(2), translationOrder(list,listOf(2)))
    }

    @Test fun finalCannotShiftOrBeReplacedByASlowDraft() {
        val source = line("Train 15 at 10:20",1,1,0)
        val row = ReadingRow(source)
        assertTrue(row.offer("列车 15 在 10:20", false))
        assertFalse(row.offer("列车 18 在 10:20",true))
        assertEquals("列车 15 在 10:20",row.text)
        assertTrue(row.offer("15 次列车于 10:20 到达", true))
        assertFalse(row.offer("列车 15 在 10:20",false))
        assertSame(source,row.region)
        assertEquals("15 次列车于 10:20 到达",row.text)
    }

    @Test fun invalidEarlyRefinementStillAllowsAUsableLocalAnswer() {
        val row = ReadingRow(line("Arrives at platform 5.", 0, 0, 0))
        assertFalse(row.offer("即将到达", true))
        assertFalse(row.precise)
        assertTrue(row.offer("到达 5 号站台", false))
        assertFalse(row.rejected)
    }
}
