import CoreText
import SwiftUI
import UIKit

/// The bundled typefaces, and the one place a font is built from them.
///
/// UX-DR2: the three families and the Phosphor Light icon font are **self-hosted bundled
/// assets** — no runtime font service, no network call for a typeface. See
/// `Fonts/README.md` for provenance and licences.
///
/// Two things this type exists to prevent, both of which fail silently otherwise:
///
/// 1. **A wrong family name.** `Font.custom` falls back to the system font without
///    complaint. Every family name here was read out of the file itself with CoreText,
///    not guessed from the filename, and `verify()` asserts they still resolve.
/// 2. **A default variable instance.** Fraunces defaults to Black at 9pt optical size and
///    Source Sans 3 defaults to ExtraLight; taking the default would render a design
///    nobody drew. Every role sets its axes explicitly through `resolve(_:)`.
enum FontAssets {

    // MARK: - Families

    /// Family names as CoreText reports them from the bundled files. Changing one of
    /// these to a plausible-looking guess is a silent regression to the system font.
    enum Family {
        static let fraunces = "Fraunces"
        static let sourceSerif4 = "Source Serif 4 Variable"
        static let sourceSans3 = "SourceSans3VF"
        static let phosphorLight = "Phosphor-Light"

        static let all = [fraunces, sourceSerif4, sourceSans3, phosphorLight]
    }

    // MARK: - Variation axes

    /// OpenType variation axis tags, as the four-character codes CoreText keys on.
    ///
    /// Fraunces also carries `SOFT` (softness) and `WONK` (its quirked alternates). Both
    /// are left at their defaults deliberately: DESIGN.md specifies optical sizing and
    /// weight and says nothing about either, and inventing a value for an axis the
    /// contract is silent on would be inventing design.
    private enum Axis {
        static let weight = tag("wght")
        static let opticalSize = tag("opsz")

        private static func tag(_ code: String) -> Int {
            code.utf8.reduce(0) { ($0 << 8) | Int($1) }
        }
    }

    /// One typographic role's font, before dynamic type scales it.
    struct Descriptor {
        let family: String
        let size: CGFloat
        let weight: CGFloat?
        /// `nil` means "track the point size", which is what optical sizing is for.
        /// A face without an `opsz` axis simply ignores it.
        let opticalSizeTracksPointSize: Bool

        init(
            family: String,
            size: CGFloat,
            weight: CGFloat? = nil,
            opticalSizeTracksPointSize: Bool = true
        ) {
            self.family = family
            self.size = size
            self.weight = weight
            self.opticalSizeTracksPointSize = opticalSizeTracksPointSize
        }
    }

    // MARK: - Resolution

    /// Builds a `UIFont` for a role, applying the variation axes and then dynamic type.
    ///
    /// Dynamic type is honoured here rather than at each call site (NFR-14, UX-DR31): a
    /// member who has enlarged their text sees it enlarged everywhere, because there is
    /// no path to a font in this app that skips this function.
    static func uiFont(_ descriptor: Descriptor, relativeTo style: UIFont.TextStyle) -> UIFont {
        var variations: [Int: CGFloat] = [:]
        if let weight = descriptor.weight { variations[Axis.weight] = weight }
        if descriptor.opticalSizeTracksPointSize { variations[Axis.opticalSize] = descriptor.size }

        var attributes: [UIFontDescriptor.AttributeName: Any] = [.family: descriptor.family]
        if !variations.isEmpty {
            attributes[kCTFontVariationAttribute as UIFontDescriptor.AttributeName] = variations
        }

        let base = UIFont(
            descriptor: UIFontDescriptor(fontAttributes: attributes),
            size: descriptor.size
        )
        return UIFontMetrics(forTextStyle: style).scaledFont(for: base)
    }

    /// The SwiftUI face of the same thing.
    static func font(_ descriptor: Descriptor, relativeTo style: UIFont.TextStyle) -> Font {
        Font(uiFont(descriptor, relativeTo: style))
    }

    // MARK: - Verification

    /// Checks that every bundled family actually resolves, and traps in debug if one does
    /// not.
    ///
    /// This is the guard against the failure that already happened once: the token layer
    /// named families that were not in the bundle, `Font.custom` fell back to the system
    /// font without a word, and the screen looked plausible enough that nothing caught it.
    /// A missing font is a design regression, so it fails at launch rather than shipping
    /// quietly.
    ///
    /// Returns the families that failed to resolve, so a test can assert on it once a
    /// test target exists (Task Group C's timer tests bring one).
    @discardableResult
    static func verify() -> [String] {
        let unresolved = Family.all.filter { family in
            let font = UIFont(
                descriptor: UIFontDescriptor(fontAttributes: [.family: family]),
                size: 17
            )
            return font.familyName != family
        }
        assert(
            unresolved.isEmpty,
            """
            Bundled fonts did not resolve: \(unresolved.joined(separator: ", ")).
            The files are in DesignSystem/Fonts and must be listed under UIAppFonts in \
            Info.plist. A family name here must match what CoreText reads out of the file, \
            not the filename.
            """
        )
        return unresolved
    }
}

// MARK: - Icons

extension Tokens {
    /// Phosphor Icons, **Light weight only**, self-hosted (UX-DR2).
    ///
    /// The icon font is used rather than a vector set because it is one file, it scales
    /// with dynamic type for free, and it cannot reach the network.
    ///
    /// Only the glyphs a built surface needs are named. The full font carries some 1,500;
    /// naming them all would be inventing an interface for screens that do not exist.
    enum Icon: String {
        case microphone = "\u{e326}"
        case question = "\u{e3e8}"
        case user = "\u{e4c2}"
        /// The settings gear on the live screen (story 1.9).
        case gear = "\u{e270}"

        /// The bottom-nav size (DESIGN.md `components.bottom-nav`: "Phosphor Light 23px").
        static let navSize: CGFloat = 23
        /// Row-list icons (DESIGN.md "Row lists": "Phosphor Light 20px").
        static let rowSize: CGFloat = 20
    }
}

/// Renders one Phosphor Light glyph.
///
/// An icon is decoration over a label everywhere it is used here, so it is hidden from
/// VoiceOver by default and the accompanying text carries the meaning. The session
/// surface must be usable with eyes shut (EXPERIENCE.md) — an icon that
/// announced itself alongside its own label would make that worse, not better.
struct PhosphorIcon: View {
    let glyph: Tokens.Icon
    var size: CGFloat = Tokens.Icon.navSize

    var body: some View {
        Text(verbatim: glyph.rawValue)
            .font(
                FontAssets.font(
                    .init(family: FontAssets.Family.phosphorLight, size: size),
                    relativeTo: .body
                )
            )
            .accessibilityHidden(true)
    }
}
