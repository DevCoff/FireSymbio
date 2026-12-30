// SPDX-License-Identifier: MPL-2.0
package storage

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const MaxStoreFileBytes = 10 * 1024 * 1024

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func readJSONStrict(path string, target any) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("Record is inaccessible. Check the ID and path.")
	}
	defer func() { _ = f.Close() }()
	raw, err := io.ReadAll(io.LimitReader(f, MaxStoreFileBytes+1))
	if err != nil {
		return fmt.Errorf("Record is inaccessible. Check the ID and path.")
	}
	if len(raw) > MaxStoreFileBytes {
		return fmt.Errorf("Corrupted record: file exceeds maximum allowed size.")
	}
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	dec := json.NewDecoder(bytes.NewReader(raw))
	if err := dec.Decode(target); err != nil {
		return fmt.Errorf("Corrupted record: invalid JSON content.")
	}
	var trailing any
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		return fmt.Errorf("Corrupted record: invalid JSON content.")
	}
	return nil
}

func writeSyncedTemp(tempPath string, data []byte) error {
	f, err := os.OpenFile(tempPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		_ = os.Remove(tempPath)
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		_ = os.Remove(tempPath)
		return err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tempPath)
		return err
	}
	return nil
}

func writeAtomicJSON(dest string, payload any, allowOverwrite bool) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
		return err
	}
	if _, rlErr := os.Readlink(dest); rlErr == nil {
		return fmt.Errorf("Refusing to write through link destination: %s", dest)
	}
	if !allowOverwrite && fileExists(dest) {
		return fmt.Errorf("ID already exists. Choose another ID.")
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(payload); err != nil {
		return err
	}
	encoded := buf.Bytes()
	if len(encoded) > MaxStoreFileBytes {
		return fmt.Errorf("Record exceeds maximum allowed write size (%d bytes).", MaxStoreFileBytes)
	}
	suffix, err := randomHex(8)
	if err != nil {
		return err
	}
	tempPath := dest + "." + suffix + ".tmp"
	if err := writeSyncedTemp(tempPath, encoded); err != nil {
		return err
	}
	if err := RenameWithRetry(tempPath, dest, 6); err != nil {
		_ = os.Remove(tempPath)
		return err
	}
	return nil
}
