package main

import (
	"strings"
	"testing"
)

// envTree is the real shape in small: config reads the environment, cmd/instance imports
// config, transport, the lifetime connection and the model adapter, and cmd/migrate
// imports config and the migrator's package.
func envTree(overrides map[string]string) map[string]string {
	base := map[string]string{
		"config/config.go": "package config\n\nimport \"os\"\n\nfunc Load() string { v, _ := os.LookupEnv(\"X\"); return v }\n",
		"cmd/instance/main.go": "package main\n\nimport (\n" +
			"\t\"example.test/scratch/adapters/model\"\n" +
			"\t\"example.test/scratch/config\"\n" +
			"\t\"example.test/scratch/storage/lifetime\"\n" +
			"\t\"example.test/scratch/transport\"\n)\n\n" +
			"func main() { _ = config.Load(); transport.F(); lifetime.F(); model.F() }\n",
		"cmd/instance/wire.go":         "package main\n",
		"transport/health.go":          "package transport\n\nfunc F() {}\n",
		"storage/lifetime/lifetime.go": "package lifetime\n\nfunc F() {}\n",
		"adapters/model/model.go":      "package model\n\nfunc F() {}\n",
		"cmd/migrate/main.go": "package main\n\nimport (\n" +
			"\t\"example.test/scratch/config\"\n" +
			"\t\"example.test/scratch/storage/migrate\"\n)\n\n" +
			"func main() { _ = config.Load(); migrate.F() }\n",
		"storage/migrate/migrate.go":  "package migrate\n\nfunc F() {}\n",
		"storage/dbtest/dbtest.go":    "package dbtest\n\nimport \"os\"\n\nvar U = os.Getenv(\"DATABASE_URL\")\n",
		"cmd/requiredchecks/main.go":  "package main\n\nimport \"os\"\n\nfunc main() { _ = os.Getenv(\"NEEDS_JSON\") }\n",
		"infra/unused/unused.go":      "package unused\n\nimport \"os\"\n\nvar V = os.Getenv(\"UNUSED\")\n",
		"transport/transport_test.go": "package transport\n\nimport \"os\"\n\nvar T = os.Getenv(\"IN_A_TEST\")\n",
	}
	return withFiles(base, overrides)
}

func TestTheInstanceReadsTheEnvironmentOnlyThroughConfig(t *testing.T) {
	expect(t, "the clean shape", checkEnvironmentOnlyThroughConfig, nameEnvironment, envTree(nil), 0)

	for _, c := range []struct{ label, path, body string }{
		{"os.Getenv in cmd/instance/wire.go", "cmd/instance/wire.go",
			"package main\n\nimport \"os\"\n\nvar _ = os.Getenv(\"X\")\n"},
		{"os.LookupEnv in transport", "transport/health.go",
			"package transport\n\nimport \"os\"\n\nfunc F() { _, _ = os.LookupEnv(\"X\") }\n"},
		{"os.Environ as a value in storage/lifetime", "storage/lifetime/lifetime.go",
			"package lifetime\n\nimport \"os\"\n\nvar read = os.Environ\n\nfunc F() {}\n"},
		{"os.UserHomeDir in adapters/model", "adapters/model/model.go",
			"package model\n\nimport \"os\"\n\nfunc F() { _, _ = os.UserHomeDir() }\n"},
		{"an alias of os in transport", "transport/health.go",
			"package transport\n\nimport sys \"os\"\n\nfunc F() { _ = sys.Getenv(\"X\") }\n"},
		{"a dot import of os in transport", "transport/health.go",
			"package transport\n\nimport . \"os\"\n\nvar _ = Args\n\nfunc F() {}\n"},
	} {
		expect(t, c.label, checkEnvironmentOnlyThroughConfig, nameEnvironment, envTree(map[string]string{c.path: c.body}), 1)
	}

	expect(t, "no cmd/instance", checkEnvironmentOnlyThroughConfig, nameEnvironment,
		envTree(map[string]string{"cmd/instance/main.go": "", "cmd/instance/wire.go": ""}), 1)
}

func TestTheMigratorReadsTheEnvironmentOnlyThroughConfig(t *testing.T) {
	expect(t, "os.Getenv in a new file cmd/migrate/run.go", checkEnvironmentOnlyThroughConfig, nameEnvironment,
		envTree(map[string]string{"cmd/migrate/run.go": "package main\n\nimport \"os\"\n\nvar _ = os.Getenv(\"X\")\n"}), 1)
	expect(t, "os.Getenv in storage/migrate, reached from cmd/migrate", checkEnvironmentOnlyThroughConfig, nameEnvironment,
		envTree(map[string]string{"storage/migrate/migrate.go": "package migrate\n\nimport \"os\"\n\nfunc F() { _ = os.Getenv(\"X\") }\n"}), 1)

	noMigrator := map[string]string{"cmd/migrate/main.go": ""}
	failures := checkEnvironmentOnlyThroughConfig(tree(t, envTree(noMigrator)))
	if len(failures) != 1 || !strings.Contains(failures[0].detail, "there is no cmd/migrate") {
		t.Errorf("no cmd/migrate: %d failures, want one naming cmd/migrate: %v", len(failures), failures)
	}
	noMigrator["transport/health.go"] = "package transport\n\nimport \"os\"\n\nfunc F() { _, _ = os.LookupEnv(\"X\") }\n"
	expect(t, "no cmd/migrate, and a breach cmd/instance reaches", checkEnvironmentOnlyThroughConfig, nameEnvironment,
		envTree(noMigrator), 2)

	expect(t, "storage/dbtest reading the environment", checkEnvironmentOnlyThroughConfig, nameEnvironment, envTree(nil), 0)
}
