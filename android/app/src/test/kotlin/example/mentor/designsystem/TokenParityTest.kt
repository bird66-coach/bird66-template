package example.mentor.designsystem

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import java.io.File

/**
 * DESIGN.md is the single source of every token value. This asserts it — for **both**
 * clients — instead of trusting that three hand-transcribed copies stay equal.
 *
 * DESIGN.md here is the scaffold's UX contract,
 * `_bmad-output/planning-artifacts/ux-designs/ux-mentor-scaffold-2026-09-27/DESIGN.md`, and
 * the motion clause is read from `EXPERIENCE.md` beside it. The client symbols keep their
 * neutral identifiers (`surfacePage`, `inkPrimary`, …); the colour table below maps each
 * one to the name the contract gives it.
 *
 * TK-A2's ask is to record how the Android token layer stays in lockstep with the iOS
 * one. This is that mechanism rather than a paragraph promising care.
 *
 * ## Why it reads the other platform's source
 *
 * Story 1.2's costliest defect was a client asserting against itself: the iOS client sent
 * `open-mic`, the database accepted `open_mic`, every device turn 500'd for days, and the
 * client's own test asserted the client's own spelling and stayed green throughout. The
 * fix was a test on the *other* side of the boundary. A token value has the same shape of
 * risk — three copies of one number, each able to look right alone.
 *
 * A JVM test can read a Swift file and a Markdown file with no toolchain at all, while
 * the reverse needs a machine with Xcode on it, and this suite already runs on every pull
 * request on a cheap runner. That is the same reasoning that put
 * `client_wire_vocabulary_test.go` on the server side.
 *
 * **This is not a dependency between the clients.** No Android code imports anything
 * iOS, and no iOS code knows this exists. It is a test reading two files as text.
 */
class TokenParityTest {

    private companion object {
        const val UX_CONTRACT = "_bmad-output/planning-artifacts/ux-designs/ux-mentor-scaffold-2026-09-27"
    }

    private val repoRoot: File by lazy {
        // Gradle runs unit tests with the module directory as the working directory.
        var dir: File = File(System.getProperty("user.dir")!!).absoluteFile
        while (dir.parentFile != null && !File(dir, "ci/forbidden-dependencies.tsv").exists()) {
            dir = dir.parentFile!!
        }
        assertTrue(
            "could not locate the repository root from ${System.getProperty("user.dir")}",
            File(dir, "ci/forbidden-dependencies.tsv").exists(),
        )
        dir
    }

    private val designMd: String by lazy {
        val f = File(repoRoot, "$UX_CONTRACT/DESIGN.md")
        assertTrue("DESIGN.md not found at $f", f.exists())
        f.readText()
    }

    private val experienceMd: String by lazy {
        val f = File(repoRoot, "$UX_CONTRACT/EXPERIENCE.md")
        assertTrue("EXPERIENCE.md not found at $f", f.exists())
        f.readText()
    }

    private val iosTokens: String by lazy {
        val f = File(repoRoot, "ios/Mentor/DesignSystem/Tokens.swift")
        assertTrue("iOS Tokens.swift not found at $f", f.exists())
        f.readText()
    }

    /** `  accent-50: '#f4e6d6'` -> `f4e6d6`, read out of the YAML frontmatter. */
    private fun designColour(name: String): String {
        val m = Regex("""^\s*${Regex.escape(name)}:\s*'#([0-9a-fA-F]{6})'""", RegexOption.MULTILINE)
            .find(designMd)
        assertTrue("DESIGN.md frontmatter has no colour `$name`", m != null)
        return m!!.groupValues[1].lowercase()
    }

    /** `static let accent50 = Color(hex: 0xF4E6D6)` -> `f4e6d6`. */
    private fun iosColour(symbol: String): String {
        val m = Regex("""\b${Regex.escape(symbol)}\s*=\s*Color\(hex:\s*0x([0-9a-fA-F]{6})\)""")
            .find(iosTokens)
        assertTrue("iOS Tokens.swift has no colour `$symbol`", m != null)
        return m!!.groupValues[1].lowercase()
    }

    /** The Android value, as the six hex digits under its opaque alpha. */
    private fun androidColour(c: androidx.compose.ui.graphics.Color): String {
        val argb = c.value shr 32
        val rgb = (argb and 0xFFFFFFuL).toLong()
        val alpha = ((argb shr 24) and 0xFFuL).toLong()
        assertEquals("every token colour is fully opaque", 0xFFL, alpha)
        return String.format("%06x", rgb)
    }

    /**
     * Each client colour: its DESIGN.md name, its symbol on both clients, and the running
     * Android value.
     */
    private val colourTable = listOf(
        Triple("accent-50", "accent50", Tokens.Colour.accent50),
        Triple("accent-100", "accent100", Tokens.Colour.accent100),
        Triple("accent-200", "accent200", Tokens.Colour.accent200),
        Triple("accent-300", "accent300", Tokens.Colour.accent300),
        Triple("accent-400", "accent400", Tokens.Colour.accent400),
        Triple("accent-500", "accent500", Tokens.Colour.accent500),
        Triple("accent-600", "accent600", Tokens.Colour.accent600),
        Triple("accent-700", "accent700", Tokens.Colour.accent700),
        Triple("neutral-white", "surfacePage", Tokens.Colour.surfacePage),
        Triple("neutral-surface", "surfaceAlt", Tokens.Colour.surfaceAlt),
        Triple("neutral-card", "surfaceCard", Tokens.Colour.surfaceCard),
        Triple("neutral-border", "borderHairline", Tokens.Colour.borderHairline),
        Triple("neutral-primary", "inkPrimary", Tokens.Colour.inkPrimary),
        Triple("neutral-secondary", "inkSecondary", Tokens.Colour.inkSecondary),
        Triple("neutral-muted", "inkMuted", Tokens.Colour.inkMuted),
        Triple("neutral-heading", "inkHeading", Tokens.Colour.inkHeading),
        Triple("accent-600", "groundDark", Tokens.Colour.groundDark),
        Triple("accent-700", "groundDeepest", Tokens.Colour.groundDeepest),
        Triple("dark-alt", "surfaceAltDark", Tokens.Colour.surfaceAltDark),
        Triple("dark-card", "surfaceCardDark", Tokens.Colour.surfaceCardDark),
        Triple("muted-on-dark", "inkMutedDark", Tokens.Colour.inkMutedDark),
    )

    /**
     * Every colour token, on all three surfaces at once. The triple is the point: a
     * two-way check would let a shared mistake pass.
     */
    @Test
    fun `every colour matches DESIGN_md and the iOS token layer`() {
        val table = colourTable
        // Assert the table itself is complete, so adding a token to DESIGN.md without
        // adding it here is caught too. Otherwise this test's coverage could shrink
        // silently, which is the failure mode it exists to prevent.
        val declared = Regex("""^  ([a-z0-9-]+):\s*'#[0-9a-fA-F]{6}'""", RegexOption.MULTILINE)
            .findAll(designMd).map { it.groupValues[1] }.toSet()
        assertEquals(
            "DESIGN.md declares colours this test does not check",
            emptySet<String>(),
            declared - table.map { it.first }.toSet(),
        )

        for ((designName, iosSymbol, androidValue) in table) {
            val expected = designColour(designName)
            assertEquals("$designName: Android disagrees with DESIGN.md", expected, androidColour(androidValue))
            assertEquals("$designName: iOS disagrees with DESIGN.md", expected, iosColour(iosSymbol))
        }

        // The session surface's ground is DESIGN.md's `bg-dark`, which is an alias and not
        // a hex value, so the completeness check above cannot see it. Hold the alias itself:
        // repointing `bg-dark` must go red here, not leave both grounds on the old colour.
        val bgDark = Regex("""^\s*bg-dark:\s*'\{colors\.([a-z0-9-]+)\}'""", RegexOption.MULTILINE).find(designMd)
        assertTrue("DESIGN.md has no `bg-dark` alias", bgDark != null)
        assertEquals(
            "groundDark is DESIGN.md's bg-dark, which now names another colour",
            "accent-600",
            bgDark!!.groupValues[1],
        )
    }

    /** The radius set, from `rounded:` in the frontmatter. */
    @Test
    fun `radii match DESIGN_md`() {
        fun rounded(name: String): Int {
            val m = Regex("""^\s*${Regex.escape(name)}:\s*'?(\d+)px""", RegexOption.MULTILINE).find(designMd)
            assertTrue("DESIGN.md has no `rounded.$name`", m != null)
            return m!!.groupValues[1].toInt()
        }
        assertEquals(rounded("sm"), Tokens.Radius.sm.value.toInt())
        assertEquals(rounded("md"), Tokens.Radius.md.value.toInt())
        assertEquals(rounded("sheet"), Tokens.Radius.sheet.value.toInt())
        assertEquals(999, Tokens.Radius.full.value.toInt())
    }

    /** The 8px spacing scale, from `spacing:` in the frontmatter. */
    @Test
    fun `the spacing scale matches DESIGN_md`() {
        fun spacing(step: Int): Int {
            val m = Regex("""^\s*'$step':\s*'?(\d+)px""", RegexOption.MULTILINE).find(designMd)
            assertTrue("DESIGN.md has no `spacing.$step`", m != null)
            return m!!.groupValues[1].toInt()
        }
        val scale = listOf(
            Tokens.Space.step1, Tokens.Space.step2, Tokens.Space.step3, Tokens.Space.step4,
            Tokens.Space.step5, Tokens.Space.step6, Tokens.Space.step7, Tokens.Space.step8,
            Tokens.Space.step9, Tokens.Space.step10,
        )
        scale.forEachIndexed { i, dp ->
            assertEquals("spacing.${i + 1}", spacing(i + 1), dp.value.toInt())
        }
    }

    /**
     * The prose-only layout value the frontmatter does not carry — DESIGN.md states the
     * reference width in a sentence, so it is asserted against that sentence rather than
     * against a token table that does not hold it.
     */
    @Test
    fun `the prose-only native layout values match DESIGN_md`() {
        assertTrue(
            "DESIGN.md no longer states a 390pt reference width",
            designMd.contains("390pt reference width"),
        )
        // The side padding: the scaffold contract states no value here; Epic 10 re-derives
        // it (UX-DR1, UX-DR18).
        assertEquals(390, Tokens.Layout.referenceWidth.value.toInt())
        assertEquals(26, Tokens.Layout.sidePadding.value.toInt())
        assertEquals(112, Tokens.Layout.sessionButtonDiameter.value.toInt())
    }

    /**
     * No red anywhere (UX-DR3), and no pure black or white.
     *
     * "Red" is judged as a hue: every token in this palette is a warm rosewood or cream
     * and none of them is a colour a member would read as an alert. A literal `#FF0000`
     * check would pass for `#E03030`, which is the shade that would actually arrive.
     */
    @Test
    fun `no token is red, pure black or pure white`() {
        val all = mapOf(
            "accent50" to Tokens.Colour.accent50, "accent100" to Tokens.Colour.accent100,
            "accent200" to Tokens.Colour.accent200, "accent300" to Tokens.Colour.accent300,
            "accent400" to Tokens.Colour.accent400, "accent500" to Tokens.Colour.accent500,
            "accent600" to Tokens.Colour.accent600, "accent700" to Tokens.Colour.accent700,
            "surfacePage" to Tokens.Colour.surfacePage, "surfaceAlt" to Tokens.Colour.surfaceAlt,
            "surfaceCard" to Tokens.Colour.surfaceCard, "borderHairline" to Tokens.Colour.borderHairline,
            "inkPrimary" to Tokens.Colour.inkPrimary, "inkSecondary" to Tokens.Colour.inkSecondary,
            "inkMuted" to Tokens.Colour.inkMuted, "inkHeading" to Tokens.Colour.inkHeading,
            "groundDark" to Tokens.Colour.groundDark, "groundDeepest" to Tokens.Colour.groundDeepest,
            "surfaceAltDark" to Tokens.Colour.surfaceAltDark,
            "surfaceCardDark" to Tokens.Colour.surfaceCardDark,
            "inkMutedDark" to Tokens.Colour.inkMutedDark,
        )
        for ((name, colour) in all) {
            val hex = androidColour(colour)
            assertTrue("$name is pure black", hex != "000000")
            assertTrue("$name is pure white", hex != "ffffff")

            val r = hex.substring(0, 2).toInt(16)
            val g = hex.substring(2, 4).toInt(16)
            val b = hex.substring(4, 6).toInt(16)
            // A red alert is saturated and strongly red-dominant. Every colour in this
            // ramp is warm, so redness alone proves nothing; what must never appear is a
            // colour where red overwhelms both other channels.
            val saturatedRed = r > 150 && r - g > 90 && r - b > 90
            assertTrue("$name reads as a red alert (#$hex)", !saturatedRed)
        }
    }

    /**
     * The toggle (story 1.9), iOS against Android. The scaffold contract states no toggle
     * value, so nothing here holds it to DESIGN.md; Epic 10 re-derives it (UX-DR1,
     * UX-DR18). What stays is the two clients agreeing: iOS names each track colour by
     * token, and Android's running value must be that token's; the size and knob inset
     * must match.
     */
    @Test
    fun `the toggle matches across the two clients`() {
        val ios = Regex("""enum Toggle \{\n((?:.+\n)+?)    \}""").find(iosTokens)
        assertTrue("iOS Tokens.swift has no `enum Toggle`", ios != null)
        val swift = ios!!.groupValues[1]
        fun iosToken(field: String): String {
            val m = Regex("""static let ${Regex.escape(field)} = Colour\.(\w+)""").find(swift)
            assertTrue("iOS Tokens.Toggle has no `$field` by token name", m != null)
            return m!!.groupValues[1]
        }
        fun iosNumber(field: String): Int {
            val m = Regex("""static let ${Regex.escape(field)}: CGFloat = (\d+)""").find(swift)
            assertTrue("iOS Tokens.Toggle has no `$field`", m != null)
            return m!!.groupValues[1].toInt()
        }
        fun androidValueOf(symbol: String): androidx.compose.ui.graphics.Color {
            val row = colourTable.firstOrNull { it.second == symbol }
            assertTrue("iOS's toggle names `$symbol`, which is not a colour token", row != null)
            return row!!.third
        }

        assertEquals(
            "track-off: Android is not the colour iOS names",
            androidColour(androidValueOf(iosToken("trackOff"))),
            androidColour(Tokens.Toggle.trackOff),
        )
        assertEquals(
            "track-on: Android is not the colour iOS names",
            androidColour(androidValueOf(iosToken("trackOn"))),
            androidColour(Tokens.Toggle.trackOn),
        )
        assertEquals("toggle width: iOS and Android differ", iosNumber("width"), Tokens.Toggle.width.value.toInt())
        assertEquals("toggle height: iOS and Android differ", iosNumber("height"), Tokens.Toggle.height.value.toInt())
        assertEquals("toggle knob inset: iOS and Android differ", iosNumber("knobInset"), Tokens.Toggle.knobInset.value.toInt())
    }

    /** Motion: fades and soft slides only, and nothing faster than the floor. */
    @Test
    fun `motion values match EXPERIENCE_md and nothing is faster than the floor`() {
        assertEquals(400, Tokens.Motion.STANDARD_MS)
        assertEquals(200, Tokens.Motion.MINIMUM_MS)
        assertEquals(600, Tokens.Motion.BREATHE_MS)
        assertEquals(0.98f, Tokens.Motion.PRESS_SCALE, 0.0001f)
        assertEquals(80, Tokens.Motion.PRESS_MS)
        assertTrue(Tokens.Motion.STANDARD_MS >= Tokens.Motion.MINIMUM_MS)
        assertTrue(
            "EXPERIENCE.md no longer states the 400ms default and 200ms floor",
            experienceMd.contains("default 400ms, never under 200ms"),
        )
        // Reduced motion collapses to an immediate change, never to a faster one.
        assertEquals(0, Tokens.Motion.durationMs(reduceMotion = true))
        assertEquals(400, Tokens.Motion.durationMs(reduceMotion = false))
    }

    /**
     * The tap-target floor. The contract says 44; Android's convention is 48; the larger
     * ships. Story 1.2's untappable live button is why this is asserted rather than
     * assumed — though note that this checks the *token*, and a token cannot know whether
     * a stroked shape has an interior to hit-test. That check belongs with the button.
     */
    @Test
    fun `the tap target floor is the larger of the contract and the platform`() {
        assertEquals(44, Tokens.Layout.minimumTapTarget.value.toInt())
        assertEquals(48, Tokens.Layout.minimumTapTargetPlatform.value.toInt())
        assertTrue(
            Tokens.Layout.minimumTapTargetPlatform.value >= Tokens.Layout.minimumTapTarget.value,
        )
    }
}
