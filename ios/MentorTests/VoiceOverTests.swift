import SwiftUI
import Testing
import UIKit
@testable import Mentor

/// The VoiceOver pass, walked rather than listened to.
///
/// The session surface must be **usable with eyes shut** (EXPERIENCE.md; architecture
/// §6b). That is the governing constraint on this screen, not a nicety, so it is asserted
/// the way VoiceOver itself works: the view is hosted in a real window and the
/// accessibility tree is walked, element by element, reading the label and traits each
/// one exposes.
///
/// Doing it here rather than by hand on the simulator is not a convenience. The live
/// state cannot be reached by tapping on the simulator at all — Apple's on-device speech
/// assets do not install there — so a hand pass could only ever cover the idle screen,
/// and it would cover it once.
///
/// # Why this suite is conditional
///
/// SwiftUI builds its accessibility tree only when the accessibility runtime is active.
/// On a simulator without it — which is what a headless CI runner is — every view in the
/// hierarchy reports itself as not an accessibility element, the walk below returns
/// nothing, and these tests fail for a reason that has nothing to do with the code.
///
/// So the suite states the environment it needs and is **skipped, visibly**, when it is
/// absent. It is not softened into passing: a suite that reported success on a runner
/// where it could not look at anything would be worse than no suite. What CI keeps
/// guarding meanwhile is in `SessionSurfaceContractTests` — that the labels are read from
/// content, that the nav leaves the accessibility tree while live, that the caption is
/// hidden so it is not announced twice — which are source facts and need no runtime.
@MainActor
@Suite(.serialized, .enabled(if: AccessibilityRuntime.isActive, "the accessibility runtime is not active on this simulator, so SwiftUI builds no accessibility tree to walk. Enable it with: xcrun simctl spawn <udid> defaults write com.apple.Accessibility ApplicationAccessibilityEnabled -int 1 && xcrun simctl shutdown <udid> && xcrun simctl boot <udid>"))
struct VoiceOverTests {

    /// A guard against the suite quietly measuring nothing: if the runtime says it is
    /// active, the walk must find elements, and every test below asserts that it did.
    private func walk(_ surface: SessionSurface) -> [VoiceOverWalk.Announced] {
        VoiceOverWalk.walk(SessionView(model: surface))
    }

    private func idleSurface() -> SessionSurface {
        SessionSurface(
            engine: CaptureEngine(source: FakeSpeechSource(), scheduler: ManualScheduler(), clock: ManualClock()),
            requestMicrophone: { .granted },
            requestSpeechRecognition: { .granted },
            activateAudio: {},
            permissionIsGranted: { _ in true }
        )
    }

    private func liveSurface() async -> SessionSurface {
        let surface = idleSurface()
        surface.toggleSession()
        for _ in 0..<8 where !surface.isLive { await Task.yield() }
        #expect(surface.isLive)
        return surface
    }

    // MARK: - The idle state

    @Test("VoiceOver reaches the disclosure, the button and the three nav items on idle", .fixtureContent)
    func idleAnnouncements() {
        let elements = walk(idleSurface())
        let labels = elements.map(\.label)

        // A disclosure only sighted members receive is not the disclosure
        // the rule asks for. It is read un-uppercased, because screen readers spell out
        // all-caps text letter by letter.
        let disclosure = ContentStore.shared(.sessionDisclosureEyebrow)
        #expect(labels.contains(disclosure),
                "VoiceOver never reaches the disclosure on the idle state. It found: \(labels)")
        #expect(!labels.contains(disclosure.uppercased()),
                "the disclosure is announced in upper case, which VoiceOver spells out letter by letter")

        // The one control in the room, announced as a button, saying what it does.
        let idleCaption = ContentStore.shared(.sessionIdleCaption)
        let button = elements.first { $0.label == idleCaption && $0.isButton }
        #expect(button != nil, "the session button is not announced as a button saying \"\(idleCaption)\". Found: \(labels)")

        // The caption below the button says the same thing. It must not be announced
        // twice: one voice, not two.
        #expect(labels.filter { $0 == idleCaption }.count == 1,
                "the session button and its caption are both announced — a member with their eyes shut hears the same sentence twice")

        for item in [ContentKey.navSession, .navHelp, .navAccount] {
            let label = ContentStore.shared(item)
            #expect(elements.contains { $0.label == label && $0.isButton },
                    "the \(label) nav item is not announced as a button")
        }
        #expect(elements.filter(\.isSelected).count == 1, "exactly one nav item is announced as selected")
    }

    // MARK: - The live state

    @Test("VoiceOver still reaches the disclosure while live, hears the state change, and finds no nav", .fixtureContent)
    func liveAnnouncements() async {
        let elements = walk(await liveSurface())
        let labels = elements.map(\.label)

        // Present on **every** session-surface state, without exception.
        #expect(labels.contains(ContentStore.shared(.sessionDisclosureEyebrow)),
                "the disclosure is not announced on the live state. Found: \(labels)")

        // The button's caption is its label, so the state change announces itself.
        let liveCaption = ContentStore.shared(.sessionLiveCaption)
        #expect(elements.contains { $0.label == liveCaption && $0.isButton },
                "the session button does not announce its live state. Found: \(labels)")
        #expect(!labels.contains(ContentStore.shared(.sessionIdleCaption)),
                "the button still announces the idle caption while the session is live")

        // The nav has faded out, so it is out of the accessibility tree too — a member
        // using VoiceOver must not find three controls that are not on the screen
        // (UX-DR9).
        for item in [ContentKey.navSession, .navHelp, .navAccount] {
            #expect(!labels.contains(ContentStore.shared(item)),
                    "the \(ContentStore.shared(item)) nav item is still in the accessibility tree while the session is live (UX-DR9)")
        }
    }

    // MARK: - Everything, on both states

    /// Nothing is announced as an empty element or as a raw content key, and no icon
    /// announces itself alongside the label it decorates.
    @Test("every element VoiceOver reaches says something, on both states", .fixtureContent)
    func nothingIsSilentOrRaw() async {
        for (name, surface) in [("idle", idleSurface()), ("live", await liveSurface())] {
            let elements = walk(surface)
            #expect(!elements.isEmpty, "the \(name) state exposes no accessibility elements at all")
            for element in elements {
                #expect(!element.label.isEmpty, "the \(name) state announces an element with no label")
                #expect(!element.label.contains("session."), "the \(name) state announces a raw content key: \(element.label)")
                #expect(!element.label.contains("nav."), "the \(name) state announces a raw content key: \(element.label)")

                // An icon is decoration over a label everywhere it is used here. A
                // Phosphor glyph is a private-use-area code point, so an icon that
                // announced itself would have VoiceOver read out nothing anyone can
                // spell — which is worse than silence on a screen meant to work with
                // eyes shut.
                let glyph = element.label.unicodeScalars.contains { (0xE000...0xF8FF).contains($0.value) }
                #expect(!glyph, "the \(name) state announces an icon glyph rather than its label")
            }
        }
    }
}


/// The walk itself, shared with the permission sheet's pass in `PermissionSheetTests`.
///
/// Hosts a view in a real window and returns what VoiceOver would find, in the order it
/// would find it — containers descended, hidden elements absent, exactly as the screen
/// reader itself resolves the tree.
@MainActor
enum VoiceOverWalk {

    /// One element as VoiceOver would meet it.
    struct Announced {
        let label: String
        /// What VoiceOver reads after the label — a switch's state, for one.
        let value: String?
        let traits: UIAccessibilityTraits
        var isButton: Bool { traits.contains(.button) }
        var isSelected: Bool { traits.contains(.selected) }
        var isHeader: Bool { traits.contains(.header) }
        var isStaticText: Bool { traits.contains(.staticText) }
        /// The toggle trait (story 1.9's "show transcript" switch).
        var isToggle: Bool { traits.contains(.toggleButton) }
    }

    static func walk(_ view: some View) -> [Announced] {
        let host = UIHostingController(rootView: view)
        let window = UIWindow(frame: CGRect(x: 0, y: 0, width: 390, height: 844))
        window.rootViewController = host
        window.isHidden = false
        host.view.frame = window.bounds
        host.view.layoutIfNeeded()

        var found: [Announced] = []
        func visit(_ object: NSObject) {
            if let container = object.accessibilityElements, !container.isEmpty {
                for child in container { visit(child as! NSObject) }
                return
            }
            if let view = object as? UIView, !view.subviews.isEmpty, !view.isAccessibilityElement {
                for child in view.subviews { visit(child) }
                return
            }
            guard object.isAccessibilityElement else { return }
            found.append(Announced(label: object.accessibilityLabel ?? "",
                                   value: object.accessibilityValue,
                                   traits: object.accessibilityTraits))
        }
        visit(host.view)
        return found
    }
}

/// Whether the accessibility runtime is active on this device.
///
/// Read from the simulator's own preference rather than inferred, and deliberately not
/// from `UIAccessibility.isVoiceOverRunning`: VoiceOver being *switched on* is a
/// different thing from the accessibility runtime being active, and it is the runtime
/// that decides whether SwiftUI builds a tree at all. The correlation was checked in both
/// directions — with the preference off the walk returns nothing, with it on the walk
/// returns the screen.
enum AccessibilityRuntime {
    static var isActive: Bool {
        let value = CFPreferencesCopyAppValue(
            "ApplicationAccessibilityEnabled" as CFString,
            "com.apple.Accessibility" as CFString
        )
        return (value as? Bool) ?? ((value as? NSNumber)?.boolValue ?? false)
    }
}
