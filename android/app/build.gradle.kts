import java.util.Properties

plugins {
    alias(libs.plugins.android.application)
    alias(libs.plugins.kotlin.compose)
}

// Dev configuration — the server address and the dev member identifier — comes from a
// gitignored `local.properties`, exactly as the iOS client takes it from a gitignored
// `Local.xcconfig`. A checkout without one builds clean and CI is unaffected.
//
// It is NOT committed, and the reason is legal rather than tidy: the dev member
// identifier names a row in an Article 9 store.
//
// The emulator and the phone need DIFFERENT addresses for the same server — from inside
// the emulator the Mac is `10.0.2.2`, and neither the Bonjour name nor a LAN address
// resolves (owner, 26 August 2026). That is why this is configuration rather than a
// shared constant.
//
// `Properties`, not `java.util.Properties`: in a Gradle Kotlin script `java` resolves to
// the Java plugin extension, so the package needs the import above.
val devProperties = Properties().apply {
    val f = rootProject.file("local.properties")
    if (f.exists()) f.inputStream().use { load(it) }
}

android {
    // The Kotlin package: the code's namespace, and the package of the generated R
    // class. It is deliberately not the application ID, and an operator never changes it.
    namespace = "example.mentor"

    compileSdk = libs.versions.compileSdk.get().toInt()

    defaultConfig {
        // The application ID is the app's identity to the store, not its name, and it
        // mirrors the iOS bundle identifier. This value is the template's placeholder:
        // each operator sets their own in their build configuration. Once an identifier
        // has been uploaded to a store it is that app's identity, and changing it makes a
        // different app that loses the old one's listing history.
        applicationId = "example.mentor.app"

        // [OWNER RULING] minSdk 31, requesting word-level confidence only where the
        // device supports it.
        //
        // API 31 is the floor because `SpeechRecognizer.createOnDeviceSpeechRecognizer`
        // arrives there, and that call is how audio stays on the device — the ordinary
        // `createSpeechRecognizer` path is documented as likely to stream audio to
        // remote servers, so it is not a fallback, it is a breach (TK-C2). 34 would have
        // bought `RecognitionPart` word-level confidence at the cost of excluding
        // hardware; the ruling took the devices.
        //
        // The pre-flight measured why "where the device supports it" cannot be read as
        // an SDK_INT check: an API 34 emulator declared word confidence requestable and
        // returned none — `RECOGNITION_PARTS` absent, `CONFIDENCE_SCORES` present as
        // 0.0. Support is a runtime observation of what came back, never an inference
        // from this number (TK-C7).
        minSdk = libs.versions.minSdk.get().toInt()

        // targetSdk 34 rather than 37, and it is a deferral rather than a default.
        // 34 is the level the build can actually be run against: the AVD is API 34,
        // chosen so word-level confidence stays testable whichever way minSdk was
        // ruled. Targeting 37 would claim behaviour under lifecycle and
        // foreground-service rules nothing here has executed. compileSdk stays at 37 so
        // nothing newer is hidden from the compiler.
        //
        // Play enforces a recent target API at submission. Raising it belongs with the
        // store work (AR-8), where it can be tested on an
        // image at that level.
        targetSdk = libs.versions.targetSdk.get().toInt()

        versionCode = 1
        versionName = "0.1"

        resValue("string", "mentor_server_url",
            devProperties.getProperty("mentor.server.url", ""))
        resValue("string", "mentor_dev_member_id",
            devProperties.getProperty("mentor.dev.member.id", ""))

        testInstrumentationRunner = "androidx.test.runner.AndroidJUnitRunner"
    }

    buildTypes {
        release {
            isMinifyEnabled = false
        }
    }

    testOptions {
        unitTests.isIncludeAndroidResources = true
    }

    buildFeatures {
        compose = true
        // `buildConfig` stays off: it is where a build quietly grows a switchable
        // capability, and a disabled capability is still a capability.
        //
        // `resValues` is ON, and only to carry the two dev-configuration strings above.
        // It is the same mechanism the iOS client uses through xcconfig — a value that
        // differs between the dev Mac and anywhere else, injected at build time rather
        // than compiled in. Nothing switches behaviour through it: an absent value means
        // no server is configured, which the client handles by declining to pretend a
        // turn was delivered, not by taking a different code path.
        buildConfig = false
        resValues = true
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    kotlin {
        compilerOptions {
            jvmTarget.set(org.jetbrains.kotlin.gradle.dsl.JvmTarget.JVM_17)
        }
    }

    // No `sourceSets` block: AGP 9's built-in Kotlin already reads src/<set>/kotlin.
}

// The token parity test reads three files that live OUTSIDE this Gradle project —
// the scaffold UX contract's DESIGN.md frontmatter and EXPERIENCE.md, and the iOS token
// layer — and Gradle cannot know that by itself. Until the inputs were declared, changing
// one of them left `testDebugUnitTest` UP-TO-DATE and the guard simply did not run: a
// deliberate drift planted in Tokens.swift kept the suite green, and only
// `--rerun-tasks` revealed it.
//
// That is the same shape as every other silent failure in this build's history — a
// check that reports success because it never executed. Declaring the inputs makes an
// edit to any of them re-run the test, which is the whole point of having it.
val repoRoot = rootProject.layout.projectDirectory.dir("..")

tasks.withType<Test>().configureEach {
    inputs.file(repoRoot.file("ios/Mentor/DesignSystem/Tokens.swift"))
        .withPropertyName("iosTokenLayer")
        .withPathSensitivity(PathSensitivity.RELATIVE)
    inputs.file(
        repoRoot.file(
            "_bmad-output/planning-artifacts/ux-designs/ux-mentor-scaffold-2026-09-27/DESIGN.md"
        )
    )
        .withPropertyName("designTokenSource")
        .withPathSensitivity(PathSensitivity.RELATIVE)
    inputs.file(
        repoRoot.file(
            "_bmad-output/planning-artifacts/ux-designs/ux-mentor-scaffold-2026-09-27/EXPERIENCE.md"
        )
    )
        .withPropertyName("experienceSource")
        .withPathSensitivity(PathSensitivity.RELATIVE)
    // ContractLabelsTest reads the iOS label table as text, so a Swift-only edit must
    // re-run it too.
    inputs.file(repoRoot.file("ios/Mentor/Content/ContentStore.swift"))
        .withPropertyName("iosContentLabels")
        .withPathSensitivity(PathSensitivity.RELATIVE)
}

dependencies {
    implementation(libs.kotlinx.coroutines.android)
    implementation(libs.androidx.core.ktx)
    implementation(libs.androidx.lifecycle.runtime.ktx)
    implementation(libs.androidx.activity.compose)

    implementation(platform(libs.androidx.compose.bom))
    implementation(libs.androidx.compose.ui)
    implementation(libs.androidx.compose.ui.graphics)
    implementation(libs.androidx.compose.foundation)

    testImplementation(libs.junit)
    testImplementation(libs.kotlinx.coroutines.test)
    testImplementation(libs.robolectric)
    testImplementation(libs.androidx.test.ext.junit)
    testImplementation(platform(libs.androidx.compose.bom))
    testImplementation(libs.androidx.compose.ui.test.junit4)
    debugImplementation(libs.androidx.compose.ui.test.manifest)

    // Instrumented tests run on a device or emulator and are NOT in the CI gate: the
    // ubuntu runner has no emulator, and a job that silently skips is worse than no job
    // (this workflow's own header says so). They are the device-pass suite — run with
    // `./gradlew connectedDebugAndroidTest` against a booted emulator and a running dev
    // server — and what they cover is exactly what a JVM test cannot: the real network
    // stack, the real permissions, the real cleartext policy.
    androidTestImplementation(libs.androidx.test.ext.junit)
    androidTestImplementation(libs.androidx.test.runner)
}
