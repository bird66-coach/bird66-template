package example.mentor.designsystem

import androidx.compose.animation.core.CubicBezierEasing
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

/**
 * The design tokens, ported from DESIGN.md's frontmatter under neutral identifiers. DESIGN.md
 * is the scaffold's UX contract, `_bmad-output/planning-artifacts/ux-designs/ux-mentor-scaffold-2026-09-27/DESIGN.md`.
 *
 * UX-DR1: values are **ported, never imported**. Nothing here comes from the design
 * handoff bundle. The handoff was a source to read, not a dependency to link.
 *
 * **How this stays in lockstep with iOS (TK-A2's explicit ask).** It is not held in step
 * by discipline. `TokenParityTest` reads DESIGN.md's frontmatter and `Tokens.swift` and
 * fails if any of the three disagree, so DESIGN.md remains the single source of every
 * value and drift on either client is a red build rather than a slow divergence. A
 * shared source of *values* is the whole cross-platform story here; there is no shared UI
 * code and no client framework, which would be seam inflation.
 */
object Tokens {

    /**
     * The palette. Two surface-bound grounds and one accent ramp.
     *
     * **No red anywhere** (UX-DR3), no colour-coded status, no semantic green/red system.
     * Even the safety pointer is calm rosewood. There is also no pure black and no pure
     * white — a value of `0xFF000000` or `0xFFFFFFFF` in this app is a bug.
     *
     * There is deliberately **no `values-night` resource variant anywhere in this
     * project**: the grounds are bound to the SURFACE (session versus administrative),
     * not to the system theme, and there is no user-selectable theme.
     */
    object Colour {
        // Accent ramp.
        val accent50 = Color(0xFFF4E6D6)
        val accent100 = Color(0xFFDEC0A2)
        val accent200 = Color(0xFFC29878)
        val accent300 = Color(0xFFA87868)
        val accent400 = Color(0xFF8E5E4E)
        val accent500 = Color(0xFF6E4242)
        val accent600 = Color(0xFF4A2E30)
        val accent700 = Color(0xFF2E1C1E)

        // Warm neutrals — the light, administrative surfaces.
        val surfacePage = Color(0xFFFDF9F1)
        val surfaceAlt = Color(0xFFF9F3E8)
        val surfaceCard = Color(0xFFF3ECDD)
        val borderHairline = Color(0xFFE7DECB)
        val inkPrimary = Color(0xFF3A2D22)
        val inkSecondary = Color(0xFF54473A)
        val inkMuted = Color(0xFF7D6F60)
        val inkHeading = Color(0xFF4A2E30)

        // Dark — the session surfaces.
        val groundDark = Color(0xFF4A2E30)
        val groundDeepest = Color(0xFF2E1C1E)
        val surfaceAltDark = Color(0xFF3A2326)
        val surfaceCardDark = Color(0xFF5A3A3C)
        val inkMutedDark = Color(0xFFB8A999)

        /**
         * Named so that reaching for [Color.Black] or [Color.White] reads as the mistake
         * it would be. The system's darkest and lightest values are these (UX-DR3).
         */
        val deepestInk = groundDeepest
        val lightestPaper = surfacePage
    }

    /**
     * The 8px spacing scale. [step1] is the half-step at 4px; everything above is on the
     * scale. Spaciousness is a brand behaviour: when in doubt, take the larger step.
     */
    object Space {
        val step1: Dp = 4.dp
        val step2: Dp = 8.dp
        val step3: Dp = 12.dp
        val step4: Dp = 16.dp
        val step5: Dp = 24.dp
        val step6: Dp = 32.dp
        val step7: Dp = 48.dp
        val step8: Dp = 64.dp
        val step9: Dp = 96.dp
        val step10: Dp = 128.dp
    }

    /** Native layout constants (DESIGN.md "Layout & Spacing"). */
    object Layout {
        /**
         * The reference width the design is drawn against. Layout scales fluidly from it
         * rather than pinning to it (UX-DR32).
         */
        val referenceWidth: Dp = 390.dp

        /**
         * Side padding on content surfaces. **Deliberately not on the 8px scale**, which
         * is why it is named here rather than written as a multiple of [Space].
         */
        val sidePadding: Dp = 26.dp

        /**
         * The fixed statements' measure (DESIGN.md: the statement role is centred at a
         * 300px max width).
         *
         * A measure rather than a truncation. The text equivalent must be
         * readable in full — a referral cut off mid-sentence is worse than none — so this
         * bounds the line length and the text wraps beyond it.
         */
        val statementMaxWidth: Dp = 300.dp

        /** The session button's diameter. */
        val sessionButtonDiameter: Dp = 112.dp

        /**
         * The minimum tap target anywhere in the app (NFR-14, UX-DR31).
         *
         * The contract says 44; Android's own platform convention is 48, and the larger
         * of the two is what ships — [minimumTapTargetPlatform] is the value to use.
         *
         * **Geometry is not touch area.** On iOS a live session button drawn as a stroked
         * circle had no interior to hit-test, so a correctly-measured 112pt button was
         * almost untappable, and every render assertion passed throughout (1.2, 25 Aug).
         * The Android twin is a `Modifier.clickable` on a stroked `Canvas` or `Border`
         * with no explicit touch target. Nothing about "the button is 112dp" says it can
         * be pressed.
         */
        val minimumTapTarget: Dp = 44.dp
        val minimumTapTargetPlatform: Dp = 48.dp

    }

    /**
     * Corner radii. **Pills are for buttons** — never for cards, fields or sheets
     * (DESIGN.md "Shapes"; UX-DR3). 8px to 16px rounding on cards and inputs is ruled out;
     * the near-square 2px corner is a signature.
     *
     * *Note for whoever builds a toggle.* DESIGN.md's Shapes rule names buttons only and
     * states no toggle component, while the toggle that ships ([Toggle]) is pill-shaped.
     * [full] stays a general token rather than a button-only one; Epic 10 re-derives the
     * toggle (UX-DR1, UX-DR18).
     */
    object Radius {
        val sm: Dp = 2.dp
        val md: Dp = 4.dp
        val sheet: Dp = 12.dp
        val full: Dp = 999.dp
    }

    /**
     * The toggle (story 1.9): the track colours, the size, the knob inset and the pill
     * radius. "No colour other than the ramp." Added when the first toggle shipped — the
     * "show transcript" switch on the settings sheet, the owner's ruling on the handset,
     * 8 September 2026 — and mirrored in `Tokens.swift`; `TokenParityTest` holds the two
     * clients to each other. The scaffold contract states no toggle block; Epic 10 re-derives
     * these values (UX-DR1, UX-DR18). The off track is the toggle's edge, so it is DESIGN.md's
     * `border-control` (`accent-300`, 3.6:1 on cream), never `borderHairline`, which is for
     * dividers and card edges only; iOS's `ColourContractTests` holds it to 3:1.
     */
    object Toggle {
        val trackOff: Color get() = Colour.accent300
        val trackOn: Color get() = Colour.accent500
        val width: Dp = 34.dp
        val height: Dp = 20.dp
        val knobInset: Dp = 2.dp
    }

    /**
     * Fades and soft slides only.
     *
     * Banned outright and **absent from this object on purpose**: bounces, springs,
     * parallax, waveforms, VU meters, badges, counts, carousels and hero animations
     * (UX-DR4). There is no spring here because a spring is one autocomplete away from
     * being used, and the ban is easier to hold if the tool is not in the drawer.
     *
     * Equally absent, and for stronger reasons than taste: streak affordances,
     * progress bars, scores and levels, share controls and any member-to-member
     * affordance.
     */
    object Motion {
        /** The default duration. Nothing in the system is faster than [MINIMUM_MS]. */
        const val STANDARD_MS: Int = 400
        const val MINIMUM_MS: Int = 200

        /** The live ring's opacity breathing cycle. */
        const val BREATHE_MS: Int = 600

        /** Press feedback: scale to this, over this long. */
        const val PRESS_SCALE: Float = 0.98f
        const val PRESS_MS: Int = 80

        /** `cubic-bezier(0.2, 0, 0.2, 1)`. */
        val curve = CubicBezierEasing(0.2f, 0f, 0.2f, 1f)

        /**
         * Reduced motion collapses an animation to an immediate change rather than a
         * faster one (UX-DR4, NFR-14). A duration of zero is that change; callers read
         * the platform's own remove-animations setting and pass it here.
         */
        fun durationMs(reduceMotion: Boolean, base: Int = STANDARD_MS): Int =
            if (reduceMotion) 0 else base
    }

    /**
     * Line heights from DESIGN.md, as multipliers of the font size. Compose takes an
     * absolute line height, so each type role multiplies its own size by these.
     */
    object LineHeight {
        const val DISPLAY = 1.08f
        const val HEADING = 1.18f
        const val BODY = 1.65f
        const val STATEMENT = 1.50f
        const val UI = 1.40f
    }

    /**
     * Type sizes, in **sp** so the system font scale is honoured (NFR-14, UX-DR31,
     * TK-B6). Nothing in this app sets a text size in `dp`.
     *
     * `1rem` is 16px at DESIGN.md's root, so `1.125rem` is 18 and `0.9375rem` is 15.
     */
    object TextSize {
        val display = 34.sp
        val heading = 24.sp
        val body = 18.sp
        val statement = 21.sp
        val ui = 15.sp
        val caption = 14.sp
        val eyebrow = 12.sp

        /** The AI-disclosure eyebrow's own size (`components.disclosure-eyebrow`). */
        val disclosureEyebrow = 10.5.sp

        /**
         * The bottom nav's label size. `components.bottom-nav` sets 11px while DESIGN.md's
         * own colour guidance puts a 13px floor under muted inks — the two disagree, the
         * component spec is followed (1.2's resolution, mirrored here rather than
         * re-decided), and the system font scale still scales it for anyone who needs
         * larger text.
         */
        val navLabel = 11.sp
    }

    /** Tracking for the eyebrow role: `0.18em`, so it scales with whatever size is set. */
    const val EYEBROW_TRACKING_EM: Float = 0.18f
}
