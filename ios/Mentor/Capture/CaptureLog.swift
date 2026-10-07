import Foundation
import OSLog

/// What capture is doing, so a session that goes quiet can be diagnosed.
///
/// The client had no instrument at all, which is why a device pass could see "it went
/// live and said nothing" and get no further. The server's access log settled the same
/// question on its side in one line; this is that, for the phone.
///
/// # What it may never record
///
/// **No member speech, ever.** Not a word, not a fragment, not a
/// "first few characters". The transcript is GDPR Article 9 special-category health data
/// from its first row, and a device log is readable by anything with the phone. What it
/// records is *shape*: that a run arrived, how many, how long capture lasted. Counts
/// diagnose a silent recogniser exactly as well as text would, and cost nothing if the
/// log leaks.
///
/// No member identifier either, for the same reason it is absent from the
/// server's access log.
///
/// Read it by running from Xcode and watching the console, or in Console.app filtered to
/// the subsystem below, which is the build's bundle identifier (`MENTOR_BUNDLE_IDENTIFIER`).
enum CaptureLog {
    private static let log = Logger(subsystem: Bundle.main.bundleIdentifier ?? "unbundled", category: "capture")

    static func event(_ message: String) {
        log.info("\(message, privacy: .public)")
        echo(message)
    }

    static func failure(_ message: String, _ error: Error) {
        log.error("\(message, privacy: .public): \(String(describing: error), privacy: .public)")
        echo("\(message): \(error)")
    }

    /// The same line on standard error, in debug builds only.
    ///
    /// The unified log is the right home for this, but it is readable only from Xcode's
    /// console or Console.app — which means a device pass can only be diagnosed by
    /// whoever is holding the phone, reading lines aloud. `devicectl process launch
    /// --console` streams a process's standard error and nothing else, so one `fputs`
    /// makes the same instrument readable from a terminal, and by anyone helping.
    ///
    /// `#if DEBUG` because a release build has no business writing to a console, and
    /// because this is a development affordance rather than a product one. It carries the
    /// same lines as the unified log and therefore the same guarantee:
    /// shape only, never a word of member speech.
    private static func echo(_ message: String) {
        #if DEBUG
        fputs("[capture \(stamp())] \(message)\n", stderr)
        #endif
    }

    /// Seconds since the process started, to three decimals.
    ///
    /// Wall-clock time is not what these lines are read for. The questions they answer are
    /// all durations — how long the recogniser took to finalise after capture closed, how
    /// much of a turn is the grace window, where the seconds between speaking and hearing
    /// actually go — and every one of them needed a stopwatch and a guess while the lines
    /// carried no time at all.
    ///
    /// The first of those matters most: the grace window has to outlast finalisation,
    /// which sets a floor under how short it can be made. That floor has never been
    /// measured, and shortening the window without it would be guessing at a number the
    /// device can simply report.
    private static func stamp() -> String {
        String(format: "%.3f", ProcessInfo.processInfo.systemUptime - start)
    }

    private static let start = ProcessInfo.processInfo.systemUptime
}
