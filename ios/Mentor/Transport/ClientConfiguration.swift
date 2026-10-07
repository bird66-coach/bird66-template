import Foundation

/// Where the server is, and who the dev member is. Both are configuration.
///
/// The rule is "no second version of the app": dev and live differ by
/// configuration and by nothing else. Its own list is server address, database URL, Stripe
/// keys and log level; the TTS endpoint and the member identity source were added to that
/// list by this story on the same principle.
///
/// # This is not authentication, and it is not a shared secret
///
/// The rule is absolute: **a shared secret is not acceptable
/// at any point.** The member identifier below is not one. It grants nothing, is checked
/// against nothing, and possession of it confers no access that possession of any other
/// string would not — the server resolves it against a seeded row, exactly as it would
/// resolve any identifier. There is no password, no bypass token, no API key and no
/// hardcoded credential anywhere in this client.
///
/// Real authentication is a magic link created at Stripe checkout, and it is Epic 3. The
/// login screen is built there. **No login UI exists in this story**, which is why this
/// file exists at all: AC #1 says "the authenticated app", and this is how the dev
/// client/server pair identifies the dev member until authentication is born.
///
/// When Epic 3 lands, this type is replaced by the session the magic link establishes.
/// That is the interposition point, named rather than stubbed.
enum ClientConfiguration {

    /// The current configuration, or `nil` when the app has not been given one.
    ///
    /// `nil` is a legitimate state, not an error to crash on: a build with no server
    /// configured still runs, still shows the session surface, and still refuses to
    /// pretend a turn was delivered. The alternative — a default server address compiled
    /// in — is how a development address ends up in a shipped build.
    static var current: TurnTransport.Configuration? {
        guard
            let address = value(for: Key.serverURL),
            let url = URL(string: address),
            let memberID = value(for: Key.devMemberID)
        else {
            return nil
        }
        return TurnTransport.Configuration(baseURL: url, memberID: memberID)
    }

    private enum Key {
        static let serverURL = "MENTOR_SERVER_URL"
        static let devMemberID = "MENTOR_DEV_MEMBER_ID"
    }

    /// Read from the environment first, then from the bundle.
    ///
    /// The environment is how Xcode's scheme supplies them on a developer's machine, so
    /// the owner's own server address and dev member identifier never need to be
    /// committed to the repository — which matters because the identifier names a row in
    /// a database holding Article 9 data, even when that row is the
    /// owner's own.
    private static func value(for key: String) -> String? {
        if let fromEnvironment = ProcessInfo.processInfo.environment[key],
           !fromEnvironment.isEmpty {
            return fromEnvironment
        }
        if let fromBundle = Bundle.main.object(forInfoDictionaryKey: key) as? String,
           !fromBundle.isEmpty {
            return fromBundle
        }
        return nil
    }
}
