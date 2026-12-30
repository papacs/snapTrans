package com.papacs.snaptrans.core

import kotlin.math.abs
import kotlin.math.roundToInt

/** ML Kit blocks are a hint. Do not join buttons, columns or distinct items. */
internal fun readingOrder(lines: List<ScreenRegion>): List<ScreenRegion> {
    val selected = EnglishTextSelector.select(lines)
    val output = mutableListOf<ScreenRegion>()
    for (b in selected) {
        val a = output.lastOrNull()
        if (a != null && a.paragraph >= 0 && a.paragraph == b.paragraph && a.lines < 5 &&
            a.source.length + b.source.length < 300 && a.source.length >= 14 &&
            b.bounds.top - a.bounds.bottom in (-a.lineHeight / 4)..(a.lineHeight * 3 / 4) &&
            abs(a.bounds.left - b.bounds.left) < a.lineHeight &&
            abs(a.lineHeight - b.lineHeight) <= a.lineHeight / 3 &&
            !b.source.startsWith("•") && !b.source.startsWith("- ") &&
            !(a.source.last() in ".!?:;" && a.bounds.width < b.bounds.width * .8)) {
            output[output.lastIndex] = a.copy(
                source = a.source + " " + b.source, lines = a.lines + 1,
                bounds = IntRect(minOf(a.bounds.left,b.bounds.left), a.bounds.top,
                    maxOf(a.bounds.right,b.bounds.right),b.bounds.bottom),
            )
        } else output.add(b)
    }
    return output.mapIndexed { index, r -> r.copy(id = index+1) }
}

internal fun selectedIndex(regions: List<ScreenRegion>, displacementDp: Float): Int {
    if (regions.isEmpty()) return 0
    val middle = regions.size / 2
    val step = (180f / regions.size).coerceIn(7f, 26f)
    return (middle + (displacementDp / step).roundToInt()).coerceIn(regions.indices)
}

private val numbers = Regex("[0-9]+")
private fun fields(s: String) = numbers.findAll(s).map { it.value }.sorted().toList()

// Measure prose separately so an instant dictionary hit on "OK" cannot
// mask waiting for the first sentence. Short selections still get a timer.
internal fun ScreenRegion.isBody() = source.length >= 14 && source.any { it.isWhitespace() }

internal fun translationOrder(regions: List<ScreenRegion>, targets: List<Int>): List<Int> {
    val first = targets.firstOrNull { regions[it].isBody() && regions[it].source.length <= 110 }
        ?: targets.firstOrNull { regions[it].isBody() } ?: return targets
    return listOf(first) + (targets - first)
}

/** Mutated only on the UI thread. The renderer also checks actual pixel fit. */
internal class ReadingRow(val region: ScreenRegion) {
    var text: String? = null
        private set
    var precise = false
        private set
    var rejected = false
        private set

    fun offer(value: String, final: Boolean): Boolean {
        if (precise) return false
        val clean = value.trim()
        if (clean.isEmpty() || clean == region.source || fields(clean) != fields(region.source)) {
            rejected = true
            return false
        }
        text = clean
        precise = final
        rejected = false
        return true
    }
}
