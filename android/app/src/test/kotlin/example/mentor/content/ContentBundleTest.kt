package example.mentor.content

import android.app.Application
import android.content.res.AssetManager
import androidx.test.core.app.ApplicationProvider
import org.json.JSONObject
import org.json.JSONTokener
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

/**
 * No client bundles a content snapshot (AD-6).
 *
 * Until Story 1.4 the app carried `assets/content-draft.json`, whose `statements` block held
 * the crisis statements' text. The client now holds only the contract's labels, in code, and
 * the statements arrive from the instance. This fails if any JSON asset with a top-level
 * `statements` key comes back, at any depth under `assets/`, whatever it is called. The app
 * ships no assets today, so the walk finds nothing by design, and the guard fires when one
 * appears. The iOS counterpart is `ContentBundleTests.swift`.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34])
class ContentBundleTest {

    private val context = ApplicationProvider.getApplicationContext<Application>()

    /** Every file under [dir] in the asset tree, at any depth. */
    private fun AssetManager.walk(dir: String = ""): List<String> =
        list(dir).orEmpty().flatMap { name ->
            val path = if (dir.isEmpty()) name else "$dir/$name"
            val children = list(path).orEmpty()
            if (children.isEmpty()) listOf(path) else walk(path)
        }

    @Test
    fun `no bundled asset carries a statements block`() {
        val assets = context.assets
        for (path in assets.walk().filter { it.endsWith(".json") }) {
            val document = JSONTokener(assets.open(path).bufferedReader().use { it.readText() }).nextValue()
            assertTrue(
                "assets/$path carries a top-level `statements` block — crisis text is never bundled (AD-6)",
                !(document is JSONObject && document.has("statements")),
            )
        }
    }

    /**
     * The store the app runs holds the contract's labels and nothing else: every other key
     * resolves to "" and no statement slot resolves. It is the runtime half of
     * `ContractLabelsTest`, which reads the table's source.
     */
    @Test
    fun `the running store holds only the contract labels`() {
        val store = ContentStore.from(context)
        for (key in ContentKey.entries) {
            assertEquals(
                "${key.id}: the running store is not the contract table",
                ContentStore.CONTRACT_LABELS[key.id]?.text ?: "",
                store[key],
            )
        }
        for (slot in FixtureContent.slots) {
            assertEquals("slot $slot resolves in the running store", null, store.statement(slot))
        }
    }
}
