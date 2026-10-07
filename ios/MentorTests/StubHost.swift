import Foundation

/// The address a test's stub server answers on, renewed for every test.
///
/// Every `SessionSurface` a test builds outlives it: a live one keeps its greeting timer
/// and its transcript read, and a request still in flight completes whenever the URL
/// loading system gets to it. On a starved runner that is seconds later — the push run of
/// 1 October 2026 (36872330170) delivered nothing for more than eight — and by then the
/// next test is running. A stub whose state is static records that request as the next
/// test's and answers it with the next test's canned reply. `renew()` moves the stub to a
/// fresh host, and a request addressed to an earlier one is not admitted: the stub fails
/// it with `refuseStale()` and records nothing.
///
/// The lock is the stub's as well as the host's. State the loading system's thread writes
/// and the test reads — a request log, a held answer — sits behind it, and `admit` decides
/// under it, so a renewal cannot land between the check and the record.
final class StubHost: @unchecked Sendable {
    private let lock = NSLock()
    private let name: String
    private var generation = 0

    init(_ name: String) {
        self.name = name
    }

    /// The base URL a transport built for the current test addresses.
    var baseURL: URL {
        lock.withLock { URL(string: "http://\(host)")! }
    }

    /// A fresh server for the test about to run.
    func renew() {
        lock.withLock { generation += 1 }
    }

    /// Runs `body` under the lock if `request` was addressed to the current host, and
    /// returns its result; nil means the request belongs to a test that has ended.
    func admit<T>(_ request: URLRequest, _ body: () -> T) -> T? {
        lock.withLock { request.url?.host == host ? body() : nil }
    }

    func admits(_ request: URLRequest) -> Bool {
        admit(request) { true } ?? false
    }

    func withLock<T>(_ body: () -> T) -> T {
        lock.withLock(body)
    }

    private var host: String { "\(name)-\(generation).test" }
}

extension URLProtocol {
    /// A request from a test that has already ended: the server it addressed is gone.
    func refuseStale() {
        client?.urlProtocol(self, didFailWithError: URLError(.cancelled))
    }
}
