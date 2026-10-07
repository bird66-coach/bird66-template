// One repository, one Android project, beside `ios/` and `server/` (story 1.3, TK-A1).
// There is no second repository and no cross-platform client framework: two capture
// modules, one per platform, and one shared source of token *values* are the whole
// cross-platform story. A shared client framework is seam
// inflation.

pluginManagement {
    repositories {
        google {
            content {
                includeGroupByRegex("com\\.android.*")
                includeGroupByRegex("com\\.google.*")
                includeGroupByRegex("androidx.*")
            }
        }
        mavenCentral()
        gradlePluginPortal()
    }
}

dependencyResolutionManagement {
    // Declared here so a subproject cannot quietly add a repository of its own.
    // The deny-list is about capability: every artifact this build can reach is reachable from
    // exactly these two places, and `denyscan` reads the version catalog that names them.
    repositoriesMode.set(RepositoriesMode.FAIL_ON_PROJECT_REPOS)
    repositories {
        google()
        mavenCentral()
    }
}

rootProject.name = "mentor"
include(":app")
