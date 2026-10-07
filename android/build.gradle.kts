// Root build file. Plugins are declared here and applied in `:app`, so versions live in
// exactly one place — the version catalog — and a second subproject cannot drift.

plugins {
    alias(libs.plugins.android.application) apply false
    alias(libs.plugins.kotlin.compose) apply false
}

// There is deliberately no `org.jetbrains.kotlin.android` plugin. AGP 9 carries Kotlin
// built in and fails the build if it is applied alongside — the Kotlin version is the
// one AGP ships, configured through the `kotlin { }` block inside `android { }`.
// The catalog still pins the Kotlin version, because the Compose compiler plugin is
// versioned with Kotlin and must match what AGP brings.
