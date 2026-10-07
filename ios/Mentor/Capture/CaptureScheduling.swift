import Foundation

/// The engine's clock and its timers, behind protocols.
///
/// Not an abstraction for its own sake. The two timer values are the part of this story
/// most likely to be got subtly wrong, and the only way to test them honestly is to
/// control time rather than wait for it. A test that sleeps for three real seconds to
/// prove a three-second timer proves the sleep, takes three seconds, and goes flaky on a
/// loaded machine.
///
/// Everything here is main-actor isolated because the engine is: one isolation domain,
/// no locks, and a state machine whose transitions cannot interleave.

@MainActor
protocol CaptureScheduler {
    /// Schedules `body` to run after `delay`, and returns a handle that can cancel it.
    func schedule(after delay: Duration, _ body: @escaping () -> Void) -> CaptureTimerToken
}

@MainActor
protocol CaptureTimerToken {
    func cancel()
}

@MainActor
protocol CaptureClock {
    func now() -> Date
}

// MARK: - The shipped implementations

/// Timers as cancellable Tasks.
@MainActor
struct TaskCaptureScheduler: CaptureScheduler {
    func schedule(after delay: Duration, _ body: @escaping () -> Void) -> CaptureTimerToken {
        let task = Task { @MainActor in
            do {
                try await Task.sleep(for: delay)
            } catch {
                // Cancellation is the ordinary case, not an error: it is what happens
                // every time a member speaks again before the timer runs out.
                return
            }
            body()
        }
        return TaskTimerToken(task: task)
    }

    private struct TaskTimerToken: CaptureTimerToken {
        let task: Task<Void, Never>
        func cancel() { task.cancel() }
    }
}

@MainActor
struct SystemCaptureClock: CaptureClock {
    func now() -> Date { Date() }
}
