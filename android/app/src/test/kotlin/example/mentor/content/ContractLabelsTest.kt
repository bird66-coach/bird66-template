package example.mentor.content

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import java.io.File

/**
 * The only copy either client bundles is the interface labels the scaffold's UX contract
 * states (EXPERIENCE.md principle 4). This holds each label to the contract's own words,
 * key by key, and holds the iOS table to the Android one.
 *
 * It reads EXPERIENCE.md and `ContentStore.swift` as text, for the reason
 * `TokenParityTest` reads `Tokens.swift`: a JVM test can read both with no toolchain, and
 * two clients each able to look right alone is the risk. `build.gradle.kts` declares both
 * files as test inputs, so an edit to either re-runs this suite.
 */
class ContractLabelsTest {

    /** One label: the key, the contract's text for it, and the EXPERIENCE.md line it is on. */
    private data class Label(val key: String, val text: String, val line: Int)

    private val expected = listOf(
        Label("nav.session", "session", 26),
        Label("nav.help", "help", 26),
        Label("nav.account", "account", 26),
        Label("session.idle.caption", "tap when you're ready", 61),
        Label("session.live.caption", "tap to end", 73),
        Label("session.connection.lost", "the connection was lost", 77),
        Label("aidata.title", "AI and your data", 57),
    )

    private val repoRoot: File by lazy {
        var dir = File(System.getProperty("user.dir")!!).absoluteFile
        while (dir.parentFile != null && !File(dir, "ci/forbidden-dependencies.tsv").exists()) {
            dir = dir.parentFile!!
        }
        assertTrue(
            "could not locate the repository root from ${System.getProperty("user.dir")}",
            File(dir, "ci/forbidden-dependencies.tsv").exists(),
        )
        dir
    }

    private val experienceLines: List<String> by lazy {
        val f = File(repoRoot, "_bmad-output/planning-artifacts/ux-designs/ux-mentor-scaffold-2026-09-27/EXPERIENCE.md")
        assertTrue("EXPERIENCE.md not found at $f", f.exists())
        f.readLines()
    }

    private val iosStore: String by lazy {
        val f = File(repoRoot, "ios/Mentor/Content/ContentStore.swift")
        assertTrue("iOS ContentStore.swift not found at $f", f.exists())
        f.readText()
    }

    /** EXPERIENCE.md's line [number], or a failure that names it rather than an index error. */
    private fun experienceLine(number: Int): String {
        assertTrue(
            "EXPERIENCE.md has ${experienceLines.size} lines; this test reads line $number",
            number in 1..experienceLines.size,
        )
        return experienceLines[number - 1]
    }

    @Test
    fun `every label is the contract's text for its key`() {
        assertEquals(
            "the Android table holds a key this test does not check, or lacks one it does",
            expected.map { it.key }.toSet(),
            ContentStore.CONTRACT_LABELS.keys,
        )
        // A label under a key no screen reads would never be shown: the screen would read
        // its own key and find nothing.
        val keys = ContentKey.entries.map { it.id }.toSet()
        for (label in expected) {
            assertTrue("${label.key} is not a ContentKey id, so no Android screen reads it", label.key in keys)
        }

        // The nav items are the one unquoted form: the cell `bottom nav: session · help ·
        // account` in the surface table, read in order.
        val navLineNumber = expected.first { it.key == "nav.session" }.line
        val navLine = experienceLine(navLineNumber)
        val cell = Regex("""bottom nav: ([^|]+)""").find(navLine)
        assertTrue("EXPERIENCE.md:$navLineNumber no longer has the `bottom nav:` cell", cell != null)
        val navItems = cell!!.groupValues[1].split("·").map { it.trim() }
        assertEquals(
            "the contract's nav items, in order",
            listOf("session", "help", "account"),
            navItems,
        )

        for (label in expected) {
            val row = ContentStore.CONTRACT_LABELS[label.key]
            assertTrue("no Android row for ${label.key}", row != null)
            assertEquals("${label.key}: Android's text is not the contract's", label.text, row!!.text)
            assertEquals("${label.key} is not version 1", 1, row.version)
            assertTrue("${label.key} is not DRAFT", row.isDraft)

            val line = experienceLine(label.line)
            if (label.key.startsWith("nav.")) {
                val position = listOf("nav.session", "nav.help", "nav.account").indexOf(label.key)
                assertEquals("${label.key} is not the nav cell's item ${position + 1}", navItems[position], label.text)
            } else {
                assertTrue(
                    "${label.key}: \"${label.text}\" is not quoted on EXPERIENCE.md:${label.line}",
                    line.contains("\"${label.text}\""),
                )
            }
        }
    }

    @Test
    fun `the iOS table equals the Android table`() {
        val start = iosStore.indexOf("static let contractLabels")
        assertTrue("ContentStore.swift has no `contractLabels`", start >= 0)
        val open = iosStore.indexOf("= [", start)
        val end = iosStore.indexOf("\n    ]", start)
        assertTrue("ContentStore.swift's `contractLabels` never opens or never closes", open in start until end)

        // Every line of the literal must be a row this test can read. A row it could not
        // parse would otherwise be dropped, and iOS could ship a label the comparison never
        // saw. Comments go first, so a commented-out row does not count as shipped.
        val row = Regex(""""([^"]+)": Entry\(text: "([^"]*)", version: (\d+), state: "([A-Z]+)"\),?""")
        val lines = iosStore.substring(open + "= [".length, end).lines()
            .map { it.substringBefore("//").trim() }
            .filter { it.isNotEmpty() }
        val parsed = lines.map { it to row.matchEntire(it) }
        val unread = parsed.filter { it.second == null }.map { it.first }
        assertTrue("ContentStore.swift's `contractLabels` has lines this test cannot read: $unread", unread.isEmpty())
        val ios = parsed.mapNotNull { it.second }.associate { m ->
            m.groupValues[1] to ContentStore.Entry(m.groupValues[2], m.groupValues[3].toInt(), m.groupValues[4])
        }
        assertEquals("the iOS contract labels differ from Android's", ContentStore.CONTRACT_LABELS, ios)
        assertEquals("the iOS table has a duplicate key", parsed.size - unread.size, ios.size)

        // The table is what the app runs only if `shared` is built from it.
        assertTrue(
            "iOS `ContentStore.shared` is not built from `contractLabels` with no statement",
            iosStore.contains("static var shared = ContentStore(entries: contractLabels, statements: [:])"),
        )

        // And each key must be one the iOS screens read.
        val iosKeys = Regex("""^\s*case \w+ = "([^"]+)"""", RegexOption.MULTILINE)
            .findAll(iosStore).map { it.groupValues[1] }.toSet()
        for (key in ios.keys) {
            assertTrue("$key is not an iOS ContentKey raw value, so no iOS screen reads it", key in iosKeys)
        }
    }
}
