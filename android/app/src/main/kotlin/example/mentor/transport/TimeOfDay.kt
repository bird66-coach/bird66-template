package example.mentor.transport

import java.time.LocalTime

/**
 * The coarse time-of-day band that travels with a turn (story 1.7, FR-9).
 *
 * FR-9's greeting is time-of-day-aware. Nothing volatile may sit in
 * prompt blocks A and B, so the band cannot be part of the method prompt — it enters at
 * the Block D position, where volatile content is legal and cache-safe.
 *
 * # Why a band, and why this is the smallest thing that works
 *
 * The safety country is learned in ordinary conversation and **never from a
 * timezone**. A clock reading, an offset or a timezone identifier are all forbidden
 * sources, and the danger is not that one would be used deliberately — it is that it is a
 * plausible-looking location signal sitting in every request, and a wrong emergency number
 * is worse than none.
 *
 * A band carries none of that. "evening" is true in every timezone at once and locates
 * nobody. The server asserts the separation structurally as well (`cmd/seamcheck`
 * assertion 10): the statement-selection path cannot reference the field at all.
 *
 * It is never stored on the device. On the server it renders into one prompt
 * and is gone from the prompt; since story 2.2 (the owner's ruling of 13 September 2026)
 * the first turn's band is recorded once per session, in its own table, so the member's
 * usual pattern can be known — never in the record or the briefing.
 *
 * # It shapes warmth and nothing else
 *
 * *"Time of day is context, not a mode… The coach never mentions the
 * observation."* The band lets a greeting land the way a person's would at that hour. The
 * coach never remarks on the time, and the prompt says so in terms.
 *
 * It lives in `transport` rather than `session` deliberately: it is a value that goes on
 * the wire, never a thing a surface draws. The idle screen is identical on
 * day 1 and day 400, and a clock reachable from the session surface is the first thing
 * that would change that.
 */
enum class TimeOfDay(val wire: String) {
    MORNING("morning"),
    AFTERNOON("afternoon"),
    EVENING("evening"),
    NIGHT("night");

    companion object {
        /**
         * The band for a moment on the device's own clock.
         *
         * Boundaries are deliberately unremarkable. They are not a schedule, nothing
         * branches on them, and a member whose "evening" starts an hour earlier than these
         * say loses nothing: the worst case is a greeting whose warmth is pitched slightly
         * off, which is the same worst case as sending no band at all.
         *
         * The iOS client uses the same boundaries. They are stated in both places rather
         * than shared, because there is nothing to share them through and a four-line
         * function is not worth a seam (seam inflation is a named
         * failure mode).
         */
        fun band(now: LocalTime = LocalTime.now()): TimeOfDay = when (now.hour) {
            in 5..11 -> MORNING
            in 12..16 -> AFTERNOON
            in 17..21 -> EVENING
            else -> NIGHT
        }
    }
}
