import SwiftUI
import Testing
@testable import Mentor

/// The colour half of task F5: the WCAG 2.2 AA floor on the load-bearing pairs, and
/// **no red anywhere** (UX-DR3).
///
/// Both are asserted against the values the app actually renders — `Color` resolved to
/// its linear components — rather than against the hex table in a document. A screenshot
/// proves a ratio on the day it was taken; a computed ratio proves it on the day someone
/// warms the accent ramp by one step and does not think to look.
struct ColourContractTests {

    // MARK: - WCAG 2.2 contrast

    /// WCAG 2.2's relative luminance and contrast ratio, computed from the colour's own
    /// linear components. `Color.Resolved` supplies them already linearised, so the
    /// sRGB transfer function is the framework's rather than a second implementation of
    /// it here that could be wrong in the same direction as the code under test.
    private static func contrast(_ a: Color, _ b: Color) -> Double {
        func luminance(_ colour: Color) -> Double {
            let resolved = colour.resolve(in: EnvironmentValues())
            return 0.2126 * Double(resolved.linearRed)
                + 0.7152 * Double(resolved.linearGreen)
                + 0.0722 * Double(resolved.linearBlue)
        }
        let (first, second) = (luminance(a), luminance(b))
        return (max(first, second) + 0.05) / (min(first, second) + 0.05)
    }

    /// DESIGN.md "Colors": "`{colors.ink-primary}` on the cream stack and
    /// `{colors.accent-50}` on `{colors.ground-dark}` are the load-bearing pairs."
    ///
    /// All of it is normal-size text, so the floor is 4.5:1 (WCAG 2.2 SC 1.4.3). The
    /// large-text 3:1 allowance is deliberately not used anywhere: nothing on these
    /// surfaces is reading text set large.
    @Test(
        "the load-bearing pairs meet the WCAG 2.2 AA 4.5:1 floor",
        arguments: [
            ("ink-primary on surface-page", Tokens.Colour.inkPrimary, Tokens.Colour.surfacePage),
            ("ink-primary on surface-alt", Tokens.Colour.inkPrimary, Tokens.Colour.surfaceAlt),
            ("ink-primary on surface-card", Tokens.Colour.inkPrimary, Tokens.Colour.surfaceCard),
            ("accent-50 on ground-dark", Tokens.Colour.accent50, Tokens.Colour.groundDark),
        ]
    )
    func loadBearingPairs(pair: (name: String, ink: Color, ground: Color)) {
        let ratio = Self.contrast(pair.ink, pair.ground)
        #expect(ratio >= 4.5, "\(pair.name) is \(String(format: "%.2f", ratio)):1 — below the WCAG 2.2 AA floor")
    }

    /// Everything else this story actually renders on the dark session ground.
    ///
    /// The eyebrow is the one to watch. It is safety-bearing, it is the
    /// smallest text in the app at 10.5px, and `accent-200` on `ground-dark` clears the
    /// floor by about 0.17 — thin enough that a one-step change to either token would
    /// break it silently. That margin is the reason this test exists rather than a note.
    @Test(
        "every ink this story puts on the session ground clears 4.5:1",
        arguments: [
            ("the disclosure eyebrow, accent-200", Tokens.Colour.accent200),
            ("the idle caption, accent-100", Tokens.Colour.accent100),
            ("the live caption, the band's controls and the quiet notices, ink-muted-dark", Tokens.Colour.inkMutedDark),
            ("the active nav item, accent-50", Tokens.Colour.accent50),
        ]
    )
    func inksOnTheSessionGround(ink: (name: String, colour: Color)) {
        let ratio = Self.contrast(ink.colour, Tokens.Colour.groundDark)
        #expect(ratio >= 4.5, "\(ink.name) is \(String(format: "%.2f", ratio)):1 on ground-dark")
    }

    @Test("the inactive nav item clears 4.5:1 on the cream ground")
    func mutedInkOnCream() {
        #expect(Self.contrast(Tokens.Colour.inkMuted, Tokens.Colour.surfacePage) >= 4.5)
    }

    /// DESIGN.md's third contrast delta: "Input, toggle and checkbox edges use
    /// `border-control` (`accent-300`, 3.6:1). `neutral-border` is for dividers and card
    /// edges only, which carry no state."
    ///
    /// The toggle has no stroke, so the off track's fill *is* its edge, and the knob is
    /// cream. Both are non-text UI that conveys state, so the floor is 3:1 (WCAG 2.2
    /// SC 1.4.11) against every light ground a toggle can sit on. The hairline managed
    /// 1.27:1 on cream and shipped as the off track until this test was written.
    @Test(
        "the toggle's off track clears 3:1 on every light ground",
        arguments: [
            ("surface-page", Tokens.Colour.surfacePage),
            ("surface-alt", Tokens.Colour.surfaceAlt),
            ("surface-card", Tokens.Colour.surfaceCard),
        ]
    )
    func toggleTrackOnLightGrounds(ground: (name: String, colour: Color)) {
        for (state, track) in [("off", Tokens.Toggle.trackOff), ("on", Tokens.Toggle.trackOn)] {
            let ratio = Self.contrast(track, ground.colour)
            #expect(ratio >= 3, "the \(state) track is \(String(format: "%.2f", ratio)):1 on \(ground.name) — below the 3:1 non-text floor")
        }
    }

    @Test("the toggle's cream knob clears 3:1 on both tracks")
    func toggleKnobOnTrack() {
        for (state, track) in [("off", Tokens.Toggle.trackOff), ("on", Tokens.Toggle.trackOn)] {
            let ratio = Self.contrast(Tokens.Colour.surfacePage, track)
            #expect(ratio >= 3, "the knob is \(String(format: "%.2f", ratio)):1 on the \(state) track")
        }
    }

    // MARK: - No red anywhere

    /// The whole palette, as DESIGN.md's frontmatter gives it.
    ///
    /// "No red anywhere" (UX-DR3) cannot be tested as a hue: the ramp *is* rosewood, and
    /// `ground-dark` sits at hue 356°. Any hue rule would either pass everything or fail
    /// the brand. So the rule is closure instead — these are the colours, there are no
    /// others, and a red introduced anywhere would have to be a colour that is not in
    /// this table. Paired with `theColourTokensAreClosed` below, which fails if a token
    /// is added without landing here, that is the real guarantee.
    private static let palette: [(name: String, hex: UInt32, token: Color)] = [
        ("accent-50", 0xF4E6D6, Tokens.Colour.accent50),
        ("accent-100", 0xDEC0A2, Tokens.Colour.accent100),
        ("accent-200", 0xC29878, Tokens.Colour.accent200),
        ("accent-300", 0xA87868, Tokens.Colour.accent300),
        ("accent-400", 0x8E5E4E, Tokens.Colour.accent400),
        ("accent-500", 0x6E4242, Tokens.Colour.accent500),
        ("accent-600", 0x4A2E30, Tokens.Colour.accent600),
        ("accent-700", 0x2E1C1E, Tokens.Colour.accent700),
        ("surface-page", 0xFDF9F1, Tokens.Colour.surfacePage),
        ("surface-alt", 0xF9F3E8, Tokens.Colour.surfaceAlt),
        ("surface-card", 0xF3ECDD, Tokens.Colour.surfaceCard),
        ("border-hairline", 0xE7DECB, Tokens.Colour.borderHairline),
        ("ink-primary", 0x3A2D22, Tokens.Colour.inkPrimary),
        ("ink-secondary", 0x54473A, Tokens.Colour.inkSecondary),
        ("ink-muted", 0x7D6F60, Tokens.Colour.inkMuted),
        ("ink-heading", 0x4A2E30, Tokens.Colour.inkHeading),
        ("ground-dark", 0x4A2E30, Tokens.Colour.groundDark),
        ("ground-deepest", 0x2E1C1E, Tokens.Colour.groundDeepest),
        ("surface-alt-dark", 0x3A2326, Tokens.Colour.surfaceAltDark),
        ("surface-card-dark", 0x5A3A3C, Tokens.Colour.surfaceCardDark),
        ("ink-muted-dark", 0xB8A999, Tokens.Colour.inkMutedDark),
    ]

    @Test("every colour token is the value DESIGN.md specifies")
    func paletteMatchesTheContract() {
        for (name, hex, token) in Self.palette {
            let resolved = token.resolve(in: EnvironmentValues())
            let expected = Color(hex: hex).resolve(in: EnvironmentValues())
            #expect(resolved.red == expected.red && resolved.green == expected.green && resolved.blue == expected.blue,
                    "\(name) has drifted from DESIGN.md's #\(String(hex, radix: 16, uppercase: true))")
            #expect(resolved.opacity == 1, "\(name) is not opaque")
        }
    }

    /// The table above is only a guarantee if it is complete.
    ///
    /// `Tokens.Colour` is an enum of static constants, so nothing in Swift can enumerate
    /// it. The declaration is counted in the source instead: a twenty-second colour
    /// arrives with a failing test rather than silently outside the check that says
    /// there is no red.
    @Test("the colour tokens are closed — no colour exists outside the checked palette")
    func theColourTokensAreClosed() throws {
        let tokens = try ClientSource.file("Tokens.swift", under: "DesignSystem")
        guard
            let start = tokens.code.range(of: "enum Colour {"),
            let end = tokens.code.range(of: "enum Typography {")
        else {
            Issue.record("cannot find the Colour token block in Tokens.swift")
            return
        }
        let block = tokens.code[start.upperBound..<end.lowerBound]
        let declared = block.components(separatedBy: "static let ").count - 1

        // `deepestInk` and `lightestPaper` are aliases of tokens already in the table.
        let aliases = 2
        #expect(declared - aliases == Self.palette.count,
                "Tokens.Colour declares \(declared - aliases) colours but \(Self.palette.count) are checked — add the new token to `palette`, and check that it is not a red (UX-DR3)")
    }

    /// The other way a red could arrive: not as a token, but as a system colour reached
    /// for at a call site.
    ///
    /// Pure white and pure black are on the list too. Neither exists in the system —
    /// `Tokens.Colour` says so where it names `lightestPaper` and `deepestInk` — and
    /// `.foregroundStyle(.white)` on a pill label is the exact smell that note was written
    /// against. It was found on the permission sheet at the 7 September 2026 review.
    @Test("no system red, and no colour outside the token layer, appears in the client")
    func noSystemRed() throws {
        let forbidden = [
            "Color.red", "Color.pink", "Color.orange",
            ".systemRed", "UIColor.red", "UIColor.systemRed",
            "Color(red:", "Color(.sRGB, red:",
            ".white", ".black", "UIColor.white", "UIColor.black",
        ]
        for file in try ClientSource.files() where file.path != "DesignSystem/Tokens.swift" {
            for needle in forbidden {
                let offends = file.code.contains(needle)
                #expect(!offends,
                        "\(file.path) reaches for \(needle) — every colour comes from Tokens.Colour, and there is no red anywhere (UX-DR3)")
            }
        }
    }
}
