import SwiftUI

/// The application entry point.
///
/// No wordmark, logo, or product name appears on any member surface, a rule carried from
/// the archived contract. The target is named `Mentor`, the template's placeholder,
/// because a target must be called something; that name never reaches the screen.
@main
struct MentorApp: App {
    init() {
        // The bundled typefaces resolve, or this traps in debug. A font that fails to
        // load falls back to the system font in silence (UX-DR2 broken, and nothing
        // says so), so the check is at launch rather than left to the eye.
        FontAssets.verify()
    }

    var body: some Scene {
        WindowGroup {
            SessionView()
        }
    }
}
