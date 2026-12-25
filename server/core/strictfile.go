package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
)

// The strict reading of the configuration and overlay files. A stored file is the canonical
// form of its kind's value and nothing else. What a file says in any other way is refused and
// never guessed at, and each way has an error of its own that names the key, so that a key
// nobody reads is told from a value nobody would write.

var (
	// ErrFileUnknownKey is returned, wrapped with ErrKindValue and the key, for a key the
	// file's form does not hold.
	ErrFileUnknownKey = errors.New("core: a key the file's form does not hold")
	// ErrFileMissingKey is returned, wrapped with ErrKindValue and the key, for a key the
	// file's form holds and the file does not.
	ErrFileMissingKey = errors.New("core: a key the file lacks")
	// ErrFileTrailing is returned, wrapped with ErrKindValue, for anything after the file's
	// one value.
	ErrFileTrailing = errors.New("core: more after the file's one value")
	// ErrFileForm is returned, wrapped with ErrKindValue, for a file that reads and is not
	// written in its kind's own form.
	ErrFileForm = errors.New("core: a file that is not in its own form")
)

// fileForm is an object's keys, and the form of each row of a key that holds a list of
// objects.
type fileForm struct {
	keys []string
	rows map[string]fileForm
}

func (f fileForm) check(raw json.RawMessage, at string) error {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(raw, &object); err != nil || object == nil {
		return fmt.Errorf("%w: %s is not an object", ErrKindValue, at)
	}
	for _, key := range slices.Sorted(maps.Keys(object)) {
		if !slices.Contains(f.keys, key) {
			return fmt.Errorf("%w: %w: %q in %s", ErrKindValue, ErrFileUnknownKey, key, at)
		}
	}
	for _, key := range f.keys {
		value, ok := object[key]
		if !ok {
			return fmt.Errorf("%w: %w: %q in %s", ErrKindValue, ErrFileMissingKey, key, at)
		}
		form, ok := f.rows[key]
		if !ok {
			continue
		}
		var list []json.RawMessage
		if err := json.Unmarshal(value, &list); err != nil || list == nil {
			return fmt.Errorf("%w: %q in %s is not a list", ErrKindValue, key, at)
		}
		for i, row := range list {
			if err := form.check(row, fmt.Sprintf("%s row %d", key, i)); err != nil {
				return err
			}
		}
	}
	return nil
}

// readStrict reads a file of the form into into, which decodes it by its own fields.
func readStrict(form fileForm, body []byte, into any) error {
	dec := json.NewDecoder(bytes.NewReader(body))
	var raw json.RawMessage
	if err := dec.Decode(&raw); err != nil {
		return fmt.Errorf("%w: a file that does not parse", ErrKindValue)
	}
	if len(bytes.TrimSpace(body[dec.InputOffset():])) > 0 {
		return fmt.Errorf("%w: %w", ErrKindValue, ErrFileTrailing)
	}
	if err := form.check(raw, "the file"); err != nil {
		return err
	}
	if err := json.Unmarshal(raw, into); err != nil {
		return fmt.Errorf("%w: a value of another type than its key's", ErrKindValue)
	}
	return nil
}

// ownForm holds a file to the bytes its kind writes for the value that was read from it. A
// repeated key, another order and another layout fall here.
func ownForm(kind Kind, value any, body []byte) error {
	again, err := Canonical(kind, value)
	if err != nil {
		return err
	}
	if !bytes.Equal(again, body) {
		return fmt.Errorf("%w: %w", ErrKindValue, ErrFileForm)
	}
	return nil
}
