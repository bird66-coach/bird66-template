package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Assertion 15: capture lives in ONE isolated module per platform.
//
// Capture lives in one isolated module so the mode never becomes an architecture. It is a
// path/import rule and nothing more. Two halves:
//
//  1. **Nothing outside the capture module may import the recogniser or the microphone.**
//     A second file that reached for `android.speech` or `AVAudioEngine` would be a
//     second capture implementation whatever it was called.
//
//  2. **The engine itself imports no platform at all.** That is what makes the two
//     timers testable without a device, and it is not aspirational: it was briefly untrue
//     — the engine logged, and the logger reached for `android.util.Log`, so every timer
//     test died in a static initialiser. Structure, not intention.
//
// It is checked here rather than in either client's own suite because a Go program reads
// Swift and Kotlin as text with no toolchain, and this job already runs on every pull
// request.
//
// Audio never leaves the phone, no acoustic feature extraction happens client-side, and
// no speaker identification exists anywhere: all three are easier to hold when there is
// exactly one file per platform that can touch the microphone at all.
//
// A platform directory that is missing, or an engine file that is missing, is a breach: an
// assertion that walks nothing passes on nothing.
func checkCaptureIsolation(start string) []failure {
	var out []failure

	// This assertion reads the CLIENT trees, and seamcheck is run from `server/`. Walking
	// up to the repository root is what keeps it alive in CI: resolved relative to the
	// argument it would find no `android/` or `ios/` directory, skip both platforms, and
	// report success for the reason that it checked nothing. That is the failure mode this
	// whole file exists to prevent, so it must not be this file's own.
	root, ok := repoRoot(start)
	if !ok {
		return []failure{{
			assertion: nameCapture,
			pos:       start,
			detail: "cannot locate the repository root (looking for ci/forbidden-dependencies.tsv) " +
				"— this assertion reads the client trees and must not pass by not running",
		}}
	}

	type platform struct {
		name string
		// dir is the tree to walk.
		dir string
		// module is the path fragment that IS the capture module; files under it may
		// import the platform's audio and speech APIs.
		module string
		// ext is the source extension to read.
		ext string
		// forbiddenImports are import fragments no file outside module may carry.
		forbiddenImports []string
		// forbiddenSymbols are types no file outside module may construct. Some capture
		// APIs live in a framework that legitimate non-capture code also needs — iOS
		// playback imports AVFoundation and must keep doing so — so for those the type is
		// the boundary rather than the import.
		forbiddenSymbols []string
		// engine is the file that must import no platform at all.
		engine string
		// enginePlatform are fragments the engine may never carry, even inside module.
		enginePlatform []string
	}

	platforms := []platform{
		{
			name:             "android",
			dir:              filepath.Join(root, "android", "app", "src", "main"),
			module:           filepath.Join("example", "mentor", "capture") + string(filepath.Separator),
			ext:              ".kt",
			forbiddenImports: []string{"android.speech", "android.media.audiofx"},
			forbiddenSymbols: []string{"AudioRecord(", "MediaRecorder("},
			engine:           filepath.Join("capture", "CaptureEngine.kt"),
			enginePlatform:   []string{"import android.", "import androidx."},
		},
		{
			name:   "ios",
			dir:    filepath.Join(root, "ios", "Mentor"),
			module: filepath.Join("Mentor", "Capture") + string(filepath.Separator),
			ext:    ".swift",
			// NOT `import AVFoundation`: the reply player imports it for PLAYBACK and
			// must keep doing so. Capture isolation is about the microphone and the
			// recogniser, and a rule broad enough to catch a speaker is a rule that gets
			// switched off.
			forbiddenImports: []string{"import Speech"},
			forbiddenSymbols: []string{"AVAudioEngine(", "AVAudioRecorder(", "SFSpeechRecognizer("},
			engine:           filepath.Join("Capture", "CaptureEngine.swift"),
			enginePlatform:   []string{"import Speech", "import AVFoundation", "import SwiftUI", "import UIKit"},
		},
	}

	for _, p := range platforms {
		// A breach names the tree relative to the repository root. The absolute path carries
		// the machine's user name into logs.
		relDir, _ := filepath.Rel(root, p.dir)
		relDir = filepath.ToSlash(relDir)
		if _, err := os.Stat(p.dir); err != nil {
			out = append(out, failure{
				assertion: nameCapture,
				pos:       relDir,
				detail:    fmt.Sprintf("the %s client tree is missing; capture isolation cannot pass by not walking it", p.name),
			})
			continue
		}
		engineFound := false
		err := filepath.WalkDir(p.dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, p.ext) {
				return err
			}
			body, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			text := string(body)
			rel, _ := filepath.Rel(root, path)
			inModule := strings.Contains(path, p.module)

			if !inModule {
				for _, frag := range p.forbiddenSymbols {
					if usesSymbol(text, frag) {
						out = append(out, failure{
							assertion: nameCapture,
							pos:       rel,
							detail: fmt.Sprintf(
								"constructs %q outside the capture module — capture lives in ONE "+
									"isolated module per platform so the mode never becomes an "+
									"architecture", frag),
						})
					}
				}
				for _, frag := range p.forbiddenImports {
					if lineImporting(text, frag) {
						out = append(out, failure{
							assertion: nameCapture,
							pos:       rel,
							detail: fmt.Sprintf(
								"imports %q outside the capture module — capture lives in ONE "+
									"isolated module per platform so the mode never becomes an "+
									"architecture", frag),
						})
					}
				}
			}

			if strings.HasSuffix(path, p.engine) {
				engineFound = true
				for _, frag := range p.enginePlatform {
					if strings.Contains(text, frag) {
						out = append(out, failure{
							assertion: nameCapture,
							pos:       rel,
							detail: fmt.Sprintf(
								"the capture engine carries %q — it must import no platform at "+
									"all, which is what makes the two timers testable without a "+
									"device. This was briefly untrue and every timer test died "+
									"in a static initialiser", frag),
						})
					}
				}
			}
			return nil
		})
		if err != nil {
			out = append(out, failure{
				assertion: nameCapture,
				pos:       relDir,
				detail:    fmt.Sprintf("cannot walk the %s client tree: %v", p.name, err),
			})
		}
		if !engineFound {
			out = append(out, failure{
				assertion: nameCapture,
				pos:       relDir,
				detail:    fmt.Sprintf("the %s capture engine (%s) is missing; the engine's half cannot pass by not finding it", p.name, p.engine),
			})
		}
	}
	return out
}

// lineImporting reports whether fragment appears on a line that is an import, so a
// mention inside a comment explaining why the import is forbidden does not fail the
// build. The deny-list learned the same lesson: a scan that fails a file for describing
// the rule it obeys is a scan people route around.
func lineImporting(text, fragment string) bool {
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "import ") {
			continue
		}
		if strings.Contains(trimmed, fragment) {
			return true
		}
	}
	return false
}

// repoRoot walks up from start to the directory holding ci/forbidden-dependencies.tsv,
// the same anchor denyscan's client scan uses.
func repoRoot(start string) (string, bool) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", false
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "ci", "forbidden-dependencies.tsv")); err == nil {
			return dir, true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", false
		}
		dir = parent
	}
}

// usesSymbol reports whether fragment appears on a line that is not a comment, so the
// prose explaining why a type is forbidden does not itself fail the build.
func usesSymbol(text, fragment string) bool {
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "*") ||
			strings.HasPrefix(trimmed, "/*") {
			continue
		}
		if strings.Contains(trimmed, fragment) {
			return true
		}
	}
	return false
}
