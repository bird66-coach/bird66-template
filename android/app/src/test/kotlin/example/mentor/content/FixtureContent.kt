package example.mentor.content

/**
 * Synthetic content for tests that exercise a mechanism needing *some* text.
 *
 * The app bundles no content snapshot (AD-6): [ContentStore.from] holds only the contract's
 * labels, and every other key resolves to "" until the instance sends content. A test of how
 * a statement frame or a transcript line is handled still needs a statement to resolve, so
 * this gives every key and every statement slot a row, and a test hands it to
 * `SessionController` through its `content` parameter. The text says what it is and is
 * never the archived wording. The iOS counterpart is `MentorTests/FixtureContent.swift`.
 */
object FixtureContent {
    val slots = listOf("1", "2", "3", "4", "5a", "5b", "6", "7")

    fun store(): ContentStore = ContentStore.of(
        entries = ContentKey.entries.associate { it.id to ContentStore.Entry("fixture ${it.name}", 1, "DRAFT") },
        statements = slots.associateWith { ContentStore.Entry("fixture statement, slot $it", 1, "DRAFT") },
    )
}
