package example.mentor.transport

import android.content.Context

/**
 * Where the server is, and who the dev member is. Both are configuration.
 *
 * The rule is "no second version of the app": dev and live differ by
 * configuration and by nothing else.
 *
 * ## This is not authentication, and it is not a shared secret
 *
 * This is absolute: **a shared secret is not acceptable at
 * any point.** The member identifier below is not one. It grants nothing, is checked
 * against nothing, and possession of it confers no access that possession of any other
 * string would not. There is no password, no bypass token, no API key and no hardcoded
 * credential anywhere in this client.
 *
 * Real authentication is a magic link created at Stripe checkout, and it is Epic 3. **No
 * login UI exists in this story**, which is why this file exists at all: the dev
 * client/server pair has to identify the dev member until authentication is born. When
 * Epic 3 lands this is replaced by the session the magic link establishes — the
 * interposition point, named rather than stubbed.
 *
 * ## Why the values live in a resource rather than in code
 *
 * `local.properties` is gitignored and feeds a generated resource, so a checkout without
 * one builds clean and CI is unaffected — the same shape as the iOS client's
 * `Dev.xcconfig` including an optional `Local.xcconfig`. The dev member identifier names a
 * row in an Article 9 store and is not committed.
 *
 * **`null` is a legitimate state, not an error to crash on.** A build with no server
 * configured still runs, still shows the session surface, and still refuses to pretend a
 * turn was delivered. The alternative — a default address compiled in — is how a
 * development address ends up in a shipped build.
 */
object ClientConfiguration {

    fun current(context: Context): TurnTransport.Configuration? {
        val url = string(context, "mentor_server_url") ?: return null
        val member = string(context, "mentor_dev_member_id") ?: return null
        if (url.isBlank() || member.isBlank()) return null
        return TurnTransport.Configuration(baseUrl = url, memberId = member)
    }

    private fun string(context: Context, name: String): String? {
        val id = context.resources.getIdentifier(name, "string", context.packageName)
        return if (id == 0) null else context.getString(id)
    }
}
