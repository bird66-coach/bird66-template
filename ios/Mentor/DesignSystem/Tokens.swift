import SwiftUI

/// The design tokens, ported from DESIGN.md's frontmatter under neutral identifiers. DESIGN.md
/// is the scaffold's UX contract, `_bmad-output/planning-artifacts/ux-designs/ux-mentor-scaffold-2026-09-27/DESIGN.md`.
///
/// UX-DR1: values are **ported, never imported**. Nothing here comes from the handoff
/// bundle. The handoff was a source to read, not a dependency to link.
///
/// AC #7's closing clause: the same token set is reused by every later client and web
/// story, so it is structured as plain values with no dependency on any screen.
enum Tokens {}

// MARK: - Colour

extension Tokens {
    /// The palette. Two surface-bound grounds and one accent ramp; no user-selectable
    /// theme, and **no red anywhere** (UX-DR3).
    enum Colour {
        // Accent ramp.
        static let accent50 = Color(hex: 0xF4E6D6)
        static let accent100 = Color(hex: 0xDEC0A2)
        static let accent200 = Color(hex: 0xC29878)
        static let accent300 = Color(hex: 0xA87868)
        static let accent400 = Color(hex: 0x8E5E4E)
        static let accent500 = Color(hex: 0x6E4242)
        static let accent600 = Color(hex: 0x4A2E30)
        static let accent700 = Color(hex: 0x2E1C1E)

        // Warm neutrals — the light, administrative surfaces.
        static let surfacePage = Color(hex: 0xFDF9F1)
        static let surfaceAlt = Color(hex: 0xF9F3E8)
        static let surfaceCard = Color(hex: 0xF3ECDD)
        static let borderHairline = Color(hex: 0xE7DECB)
        static let inkPrimary = Color(hex: 0x3A2D22)
        static let inkSecondary = Color(hex: 0x54473A)
        static let inkMuted = Color(hex: 0x7D6F60)
        static let inkHeading = Color(hex: 0x4A2E30)

        // Dark — the session surfaces.
        static let groundDark = Color(hex: 0x4A2E30)
        static let groundDeepest = Color(hex: 0x2E1C1E)
        static let surfaceAltDark = Color(hex: 0x3A2326)
        static let surfaceCardDark = Color(hex: 0x5A3A3C)
        static let inkMutedDark = Color(hex: 0xB8A999)

        /// There is no pure black and no pure white in the system, and nothing here
        /// returns one. Named so that reaching for `.black` or `.white` reads as the
        /// mistake it would be (UX-DR3).
        static let deepestInk = groundDeepest
        static let lightestPaper = surfacePage
    }
}

// MARK: - Typography

extension Tokens {
    /// The seven type roles. Sentence case everywhere; uppercase only in `eyebrow`
    /// (UX-DR2, DESIGN.md typography).
    ///
    /// Families are self-hosted bundled assets — no runtime font service, no network call
    /// fetches a typeface. Every role goes through `FontAssets`, which sets the variable
    /// axes explicitly and applies dynamic type; see `Fonts/README.md` for why taking a
    /// default instance would render a design nobody drew.
    ///
    /// Weights are DESIGN.md's own numbers on the `wght` axis, not the nearest
    /// `Font.Weight` case: 340 for display and 380 for heading sit between ExtraLight and
    /// Light, and 450 for statement sits between Regular and Medium. Rounding them to the
    /// nearest named weight is exactly the approximation a variable font makes
    /// unnecessary.
    enum Typography {
        enum Family {
            static let display = FontAssets.Family.fraunces
            static let heading = FontAssets.Family.fraunces
            static let serif = FontAssets.Family.sourceSerif4
            static let sans = FontAssets.Family.sourceSans3
        }

        /// Display. Fraunces with optical sizing on, weight 340.
        static func display(_ size: CGFloat = 34) -> Font {
            FontAssets.font(
                .init(family: Family.display, size: size, weight: 340),
                relativeTo: .largeTitle
            )
        }

        /// The heading role's default size, named so a layout can estimate a heading's
        /// height from the tokens before it is measured.
        static let headingSize: CGFloat = 24

        /// Headings. Fraunces with optical sizing on, weight 380.
        static func heading(_ size: CGFloat = headingSize) -> Font {
            FontAssets.font(
                .init(family: Family.heading, size: size, weight: 380),
                relativeTo: .title2
            )
        }

        /// Body copy. 1.125rem at DESIGN.md's 16px root.
        static var body: Font {
            FontAssets.font(
                .init(family: Family.serif, size: 18, weight: 400),
                relativeTo: .body
            )
        }

        /// The statement role: the fixed safety statements and anything of that weight.
        static var statement: Font {
            FontAssets.font(
                .init(family: Family.serif, size: 21, weight: 450),
                relativeTo: .title3
            )
        }

        /// Interface labels. 0.9375rem.
        static var ui: Font { ui(15) }

        /// Interface labels at a stated size — the bottom nav sets 11px (see the note on
        /// that in the Dev Agent Record; the component spec and the 13px muted-ink floor
        /// disagree, and the component spec is followed).
        static func ui(_ size: CGFloat) -> Font {
            FontAssets.font(
                .init(family: Family.sans, size: size, weight: 400),
                relativeTo: .subheadline
            )
        }

        /// Captions. 0.875rem — note this is 14px, comfortably above the 13px floor.
        static var caption: Font {
            FontAssets.font(
                .init(family: Family.sans, size: 14, weight: 400),
                relativeTo: .caption1
            )
        }

        /// The eyebrow. The only uppercase role in the system, and the role the
        /// AI disclosure uses (UX-DR7). Source Sans 3 at weight 500.
        static var eyebrow: Font { eyebrow(12) }

        /// The eyebrow at a stated size. The disclosure eyebrow sets 10.5px
        /// (DESIGN.md `components.disclosure-eyebrow`).
        static func eyebrow(_ size: CGFloat) -> Font {
            FontAssets.font(
                .init(family: Family.sans, size: size, weight: 500),
                relativeTo: .caption2
            )
        }

        /// Tracking for the eyebrow role: 0.18em, so it scales with the size given.
        static let eyebrowTrackingRatio: CGFloat = 0.18

        static func eyebrowTracking(_ size: CGFloat = 12) -> CGFloat {
            size * eyebrowTrackingRatio
        }

        /// Line heights from DESIGN.md, expressed as multipliers.
        enum LineHeight {
            static let display: CGFloat = 1.08
            static let heading: CGFloat = 1.18
            static let body: CGFloat = 1.65
            static let statement: CGFloat = 1.5
            static let ui: CGFloat = 1.4
        }
    }
}

// MARK: - Space and shape

extension Tokens {
    /// The 8px spacing scale. `step1` is the half-step at 4px; everything above is on
    /// the scale.
    enum Space {
        static let step1: CGFloat = 4
        static let step2: CGFloat = 8
        static let step3: CGFloat = 12
        static let step4: CGFloat = 16
        static let step5: CGFloat = 24
        static let step6: CGFloat = 32
        static let step7: CGFloat = 48
        static let step8: CGFloat = 64
        static let step9: CGFloat = 96
        static let step10: CGFloat = 128
    }

    /// Native layout constants (DESIGN.md "Layout & Spacing").
    enum Layout {
        /// The reference width the design is drawn against. Layout scales fluidly from
        /// it rather than pinning to it.
        static let referenceWidth: CGFloat = 390

        /// Side padding on content surfaces. **Deliberately not on the 8px scale**, which
        /// is why it is named here rather than expressed as a multiple of `Space`.
        static let sidePadding: CGFloat = 26

        /// The fixed statements' measure (DESIGN.md: the statement role is centred at a
        /// 300px max width).
        ///
        /// A measure rather than a truncation. The text equivalent must be
        /// readable in full — a referral cut off mid-sentence is worse than none — so this
        /// bounds the line length and the text wraps beyond it.
        static let statementMaxWidth: CGFloat = 300

        /// The session button's diameter.
        static let sessionButtonDiameter: CGFloat = 112

        /// The minimum tap target anywhere in the app (NFR-14, UX-DR31).
        static let minimumTapTarget: CGFloat = 44

    }

    /// Corner radii. Pills are for buttons only — never for cards, fields or sheets
    /// (UX-DR3).
    enum Radius {
        static let sm: CGFloat = 2
        static let md: CGFloat = 4
        static let sheet: CGFloat = 12
        static let full: CGFloat = 999
    }

    /// The toggle (story 1.9): the track colours, the size and the pill radius. "No colour
    /// other than the ramp." Added when the first toggle shipped — the "show transcript"
    /// switch on the gear's settings sheet, the owner's ruling on the handset, 8 September
    /// 2026 — and mirrored in `Tokens.kt`; `TokenParityTest` holds the two clients to each
    /// other. The scaffold contract states no toggle block; Epic 10 re-derives these values
    /// (UX-DR1, UX-DR18). The off track is the toggle's edge, so it is DESIGN.md's
    /// `border-control` (`accent-300`, 3.6:1 on cream), never the hairline, which is for
    /// dividers and card edges only; `ColourContractTests` holds it to 3:1.
    enum Toggle {
        static let trackOff = Colour.accent300
        static let trackOn = Colour.accent500
        static let width: CGFloat = 34
        static let height: CGFloat = 20
        static let knobInset: CGFloat = 2
    }
}

// MARK: - Motion

extension Tokens {
    /// Fades and soft slides only. Banned outright and absent from this type: bounces,
    /// springs, parallax, and anything that draws attention to itself (UX-DR4).
    ///
    /// There is no spring animation in this enum on purpose. A spring is one autocomplete
    /// away from being used, and the ban is easier to hold if the tool is not here.
    enum Motion {
        /// The default duration. Nothing in the system is faster than `minimum`.
        static let standard: TimeInterval = 0.4
        static let minimum: TimeInterval = 0.2

        /// The live ring's opacity breathing cycle.
        static let breathe: TimeInterval = 0.6

        /// Press feedback: scale to this, over this long.
        static let pressScale: CGFloat = 0.98
        static let pressDuration: TimeInterval = 0.08

        static let curve = UnitCurve.bezier(
            startControlPoint: .init(x: 0.2, y: 0),
            endControlPoint: .init(x: 0.2, y: 1)
        )

        /// The system's one animation. Honours reduced motion by collapsing to an
        /// immediate change rather than a faster one (UX-DR4, NFR-14).
        static func standardAnimation(reduceMotion: Bool) -> Animation? {
            reduceMotion ? nil : .timingCurve(0.2, 0, 0.2, 1, duration: standard)
        }
    }
}

// MARK: - Colour helper

extension Color {
    /// Builds a colour from a 24-bit RGB literal, so the token table above reads as the
    /// same hex values DESIGN.md specifies and can be diffed against it by eye.
    init(hex: UInt32) {
        self.init(
            .sRGB,
            red: Double((hex >> 16) & 0xFF) / 255,
            green: Double((hex >> 8) & 0xFF) / 255,
            blue: Double(hex & 0xFF) / 255,
            opacity: 1
        )
    }
}
