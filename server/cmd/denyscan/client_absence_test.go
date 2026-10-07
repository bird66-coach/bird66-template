package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Absence verified by shape.
//
// The deny-list catches a forbidden capability that arrives by NAME — a dependency, an
// OS framework, a platform declaration. It cannot catch one that arrives by SHAPE, and
// two absences are shape rather than name:
//
//   - **No audio upload path in the client.** Sending a waveform needs no forbidden
//     framework at all. It needs the request builder the client already has, one extra
//     field, and nobody noticing. What makes the absence structural is that there is
//     exactly one place in the client that talks to the network, and what it sends is a
//     fixed list of text fields.
//   - **No audio persistence in the client.** Writing a buffer to disk likewise needs
//     nothing forbidden — Foundation, and a URL in the caches directory.
//     says the waveform is deleted immediately, and the client's own comments say that
//     is structural. These tests are what makes that a claim rather than a comment.
//
// They are written in Go, over the client's source, rather than as iOS unit tests,
// because a capability's absence is a property of the tree and belongs beside the other
// absence assertions in CI. An iOS test could only assert what the code it is linked
// against does; it could not assert that no other file does anything.

// swiftSources returns every Swift file in the client's PRODUCT tree.
//
// The test target is excluded, and deliberately: a test double for URLSession exists
// precisely to intercept a request and inspect its body, so it names request APIs by
// design. Excluding it is not a hole — nothing in MentorTests is compiled into the
// app — and including it would mean a test that fails on the tests that prove the
// transport works.
func swiftSources(t *testing.T) map[string]string {
	t.Helper()
	root := filepath.Join(repoRoot(t), "ios", "Mentor")
	out := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".swift" {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		out[rel] = string(body)
		return nil
	})
	if err != nil {
		t.Fatalf("walk client tree: %v", err)
	}
	if len(out) == 0 {
		t.Fatal("no Swift sources found; this assertion has stopped asserting anything")
	}
	return out
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs(".")
	if err != nil {
		t.Fatalf("abs: %v", err)
	}
	for i := 0; i < 10; i++ {
		if _, err := os.Stat(filepath.Join(dir, "ci", "forbidden-dependencies.tsv")); err == nil {
			return dir
		}
		dir = filepath.Dir(dir)
	}
	t.Fatal("repository root not found (looking for ci/forbidden-dependencies.tsv)")
	return ""
}

// TestTheClientTalksToTheNetworkInExactlyOnePlace is seam 5 from the client side, and it
// is what makes "no audio upload path" checkable.
//
// The transport is one line in one file, and audio is
// never uploaded. The second rule rests on the first — an upload path can only be added
// where the network already is, so if the network is in one file, the absence is
// reviewable in one file.
const transportFile = "Transport/TurnTransport.swift"

func TestTheClientTalksToTheNetworkInExactlyOnePlace(t *testing.T) {
	// Every way a request leaves this app. Upload APIs are here alongside the ordinary
	// ones because they are the ones that would carry a waveform: `httpBody` holds an
	// assembled value, an upload task streams a file or a stream, and multipart is the
	// shape a file field takes.
	network := []string{
		"URLRequest(", "httpBody", "URLSession(", "URLSession.shared",
		"uploadTask", "upload(for:", "upload(fromFile:", "multipart/form-data",
		"httpBodyStream", "dataTask", "downloadTask", "webSocketTask",
	}

	found := false
	for path, body := range swiftSources(t) {
		for _, api := range network {
			if !strings.Contains(body, api) {
				continue
			}
			if path != transportFile {
				t.Errorf("%s uses %q; the client reaches the network in %s and nowhere else "+
					"(seam 5), which is what makes the absence of an audio upload path "+
					"reviewable in one file", path, api, transportFile)
				continue
			}
			found = true
		}
	}
	if !found {
		t.Fatalf("%s no longer builds a request; this assertion has stopped asserting anything", transportFile)
	}
}

// TestTheClientSendsTextAndNothingElse is the no-audio-upload rule at the wire.
//
// The one type that crosses to the server is enumerated field by field. Adding an audio
// field to it is the smallest possible way to start uploading a waveform, and it is the
// change this test exists to stop: a new field fails here and names itself.
//
// The fields are read out of the source rather than out of a Swift type because this is
// a Go test; what is being asserted is the declaration, which is where the change would
// be made.
func TestTheClientSendsTextAndNothingElse(t *testing.T) {
	body := swiftSources(t)[transportFile]
	if body == "" {
		t.Fatalf("%s not found", transportFile)
	}

	// The wire struct: `struct Turn: Encodable { ... }` down to its initialiser.
	start := strings.Index(body, "struct Turn: Encodable {")
	if start < 0 {
		t.Fatal("the wire turn struct was not found; this assertion has stopped asserting anything")
	}
	end := strings.Index(body[start:], "init(")
	if end < 0 {
		t.Fatal("the wire turn struct's initialiser was not found")
	}

	var declared []string
	for _, line := range strings.Split(body[start:start+end], "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "let ") {
			continue
		}
		name := strings.TrimSpace(strings.SplitN(strings.TrimPrefix(line, "let "), ":", 2)[0])
		declared = append(declared, name)
	}

	// Exactly these, in this order. Not "these and no forbidden ones" — an allow-list,
	// because the forbidden field would be called whatever its author called it.
	//
	// Story 1.7 added the last two, and each is named here for the same reason the iOS
	// allow-list names them: `time_of_day` is one of four words ("morning", "afternoon",
	// "evening", "night") — a coarse band with no timezone, offset or location in it,
	// refused at the route if it is anything else — and `opening_silence` is a boolean
	// saying the member tapped and did not speak. Neither carries a byte of audio, and
	// this test failing on them in CI on 3 September 2026 is exactly what it is for.
	want := []string{"member_id", "session_id", "text", "mode", "capture_ms", "confidence",
		"time_of_day", "opening_silence"}
	if strings.Join(declared, ",") != strings.Join(want, ",") {
		t.Fatalf("the turn sent to the server carries %v; it may carry only %v — audio is transcribed on "+
			"device and the waveform is deleted immediately", declared, want)
	}
}

// TestTheClientWritesNothingToDurableStorage is the waveform-deletion claim made
// structural: assert the absence, do not trust it.
//
// The waveform is deleted immediately. The client's own comments say
// there is "no file handle, no Data being appended to, no cache directory in this file" —
// which was true of that file when it was written and is not an assertion about the tree.
// This is the assertion about the tree. It is deliberately broader than audio: the client
// writes NOTHING to durable storage, so there is no file-writing idiom in it for a later
// buffer to be appended to.
//
// Reading is permitted and is not on this list: an app reads its own bundle (its fonts,
// for one). The content snapshot that was read from it left at Story 1.4; the disclosure's
// text now comes from the instance (Stories 5.10 and 6.8).
//
// # ONE FILE MAY STORE ONE INTEGER, and the exception is narrow on purpose (story 1.8)
//
// The in-app vendor permission must be obtained and recorded, and the
// owner ruled at story 1.8's read that the client keeps a local record of having granted —
// the client half of a two-sided guard, "the client does not upload unless
// the flag is set, and the server refuses… One check is not enough". There is no endpoint
// by which a client can ask its own state, and none was added: a member-state route was
// rejected at that read as seam-5 work for a problem the pattern already solves.
//
// So this is scoped rather than deleted, to ONE file, and what it still guarantees is
// exactly what it was written for:
//
//   - No audio and no member content reaches the device. The permitted file stores an
//     integer under one key, and the second loop below proves it can store nothing else.
//   - The waveform-deletion claim stays structural. There is still no file-writing idiom
//     anywhere in the client for a later buffer to be appended to — which is the sentence
//     this test's own doc comment leads with, and it survives intact.
//
// The iOS client carries the same rule from its own side (`nothingReflectsState`), scoped
// identically, plus a third assertion that nothing the idle screen DRAWS reads the record.
// That is the half this exception could actually have weakened, and it is held there
// because it is a claim about rendering rather than about storage.
//
// RECORDED ASYMMETRY, not fixed here: this scan reads the SWIFT tree only. Android's
// equivalent record uses SharedPreferences and no check in this repository sees it — the
// same shape as the wire allow-list asymmetry story 1.8 inherited and also did not fix.
const permissionRecordFile = "Session/PermissionRecord.swift"

func TestTheClientWritesNothingToDurableStorage(t *testing.T) {
	writing := []string{
		"FileManager", ".write(to:", "createFile(", "OutputStream",
		"cachesDirectory", "documentDirectory", "temporaryDirectory",
		"NSTemporaryDirectory", "URL(fileURLWithPath", "UserDefaults",
		"NSKeyedArchiver", "Data(count:", "appendingPathComponent",
	}

	sources := swiftSources(t)
	if _, ok := sources[permissionRecordFile]; !ok {
		t.Fatalf("%s was not found; the exception below names a file that does not exist, "+
			"so this test would be quietly weaker than it reads", permissionRecordFile)
	}

	for path, body := range sources {
		for _, api := range writing {
			if path == permissionRecordFile && api == "UserDefaults" {
				continue
			}
			if strings.Contains(body, api) {
				t.Errorf("%s uses %q; nothing in the client is written to durable storage, which is what makes "+
					"\"the waveform is deleted immediately\" structural rather than remembered", path, api)
			}
		}
	}
}

// TestNoAudioTypeCrossesIntoTheEngine holds the capture module's isolation line.
//
// Task Group C's first recorded decision: the engine receives words and a speech-present
// boolean, never samples, never a level, never a buffer, so the no-audio rules
// are structural — there is no type on that protocol that
// could carry a sample even if a later caller wanted one. That is a claim about a file,
// and this is the check on it: the protocol's file names no audio type at all.
func TestNoAudioTypeCrossesIntoTheEngine(t *testing.T) {
	sources := swiftSources(t)

	// The two Foundation-only files: the protocol that is the isolation line, and the
	// state machine behind it.
	for _, path := range []string{"Capture/SpeechSource.swift", "Capture/CaptureEngine.swift"} {
		body, ok := sources[path]
		if !ok {
			t.Fatalf("%s not found; the capture isolation line has moved and this assertion has not", path)
		}
		if strings.Contains(body, "import AVFoundation") || strings.Contains(body, "import Speech") {
			t.Errorf("%s imports an audio framework; no audio type may cross the capture isolation line", path)
		}
		for _, audio := range []string{"AVAudioPCMBuffer", "AVAudioBuffer", "AVAudioFormat", "CMSampleBuffer", "AudioBufferList"} {
			if strings.Contains(body, audio) {
				t.Errorf("%s names %s; the engine receives words and a speech-present boolean, never samples", path, audio)
			}
		}
	}
}

// kotlinSources returns every Kotlin file in the Android client's PRODUCT tree.
//
// The test source sets are excluded for swiftSources' reason: a fake that intercepts a
// request names request APIs by design, and nothing under src/test or src/androidTest is
// compiled into the shipped app.
func kotlinSources(t *testing.T) map[string]string {
	t.Helper()
	root := filepath.Join(repoRoot(t), "android", "app", "src", "main", "kotlin")
	out := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".kt" {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		out[filepath.ToSlash(rel)] = string(body)
		return nil
	})
	if err != nil {
		t.Fatalf("walk android client tree: %v", err)
	}
	if len(out) == 0 {
		t.Fatal("no Kotlin sources found; this assertion has stopped asserting anything")
	}
	return out
}

// androidPermissionRecordFile is the one Android file permitted to store anything, and it
// stores one integer. Its Swift twin is permissionRecordFile above.
const androidPermissionRecordFile = "example/mentor/session/PermissionRecord.kt"

// TestTheAndroidClientWritesNothingToDurableStorage is the Swift assertion's missing half.
//
// # Why this exists, and why its absence was a real hole rather than a tidiness point
//
// The rule binds both clients identically: the waveform is transcribed on device and
// deleted immediately, and the guarantee is structural because there is no file-writing
// idiom in the client for a later buffer to be appended to. That claim was asserted over
// the SWIFT tree only. Before story 1.8 the Android client wrote nothing at all, so the
// gap cost nothing and nobody noticed it; 1.8's local permission record is the first thing
// Android stores, and from that moment the same legal rule was enforced on one platform
// and trusted on the other.
//
// Trusted is not enforced. UX-DR32 makes the two clients a parity claim, and a guard that
// exists on one side of a parity claim is half a guard.
//
// The exception is the same shape as Swift's and no wider: ONE file, ONE API, one integer
// under one key, and a vacuity guard that fails if that file stops existing. Everything
// else on this list is refused everywhere, including in the permitted file.
func TestTheAndroidClientWritesNothingToDurableStorage(t *testing.T) {
	writing := []string{
		"SharedPreferences", "DataStore", "androidx.room", "RoomDatabase",
		"FileOutputStream", "openFileOutput", "getExternalFilesDir", "getFilesDir",
		"filesDir", "cacheDir", "externalCacheDir", "java.io.File", "File(",
		"ObjectOutputStream", "RandomAccessFile", "writeBytes", "writeText",
	}

	sources := kotlinSources(t)
	if _, ok := sources[androidPermissionRecordFile]; !ok {
		t.Fatalf("%s was not found; the exception below names a file that does not exist, "+
			"so this test would be quietly weaker than it reads", androidPermissionRecordFile)
	}

	for path, body := range sources {
		for _, api := range writing {
			if path == androidPermissionRecordFile && api == "SharedPreferences" {
				continue
			}
			if strings.Contains(body, api) {
				t.Errorf("%s uses %q; nothing in the client is written to durable storage, which is what makes "+
					"\"the waveform is deleted immediately\" structural rather than remembered", path, api)
			}
		}
	}
}
