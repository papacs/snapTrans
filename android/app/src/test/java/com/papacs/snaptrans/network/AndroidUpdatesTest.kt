package com.papacs.snaptrans.network

import org.junit.Assert.*
import org.junit.Test

class AndroidUpdatesTest {
    private val manifest = """{"packageName":"com.papacs.snaptrans","versionCode":3,"versionName":"0.2.1"}"""

    @Test fun onlyNewerBuildsAreOffered() {
        assertEquals("0.2.1", AndroidUpdates.parse(manifest, 2))
        assertNull(AndroidUpdates.parse(manifest, 3))
        assertNull(AndroidUpdates.parse(manifest, 4))
    }

    @Test fun invalidOrUnrelatedManifestsCannotPromptAnUpgrade() {
        listOf("{}", "x".repeat(4097), manifest.replace("snaptrans", "other"),
            manifest.replace("0.2.1", "file:///update")).forEach {
            assertTrue(runCatching { AndroidUpdates.parse(it, 2) }.isFailure)
        }
    }
}
