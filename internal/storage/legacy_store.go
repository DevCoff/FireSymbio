// SPDX-License-Identifier: MPL-2.0
package storage

import "fmt"

// ReadLegacy loads a v1 JSON context strictly without rewriting it.
func ReadLegacy(source string, isImport bool) (LegacyRecord, error) {
	path := source
	if !isImport {
		var err error
		path, err = LegacyPath(source)
		if err != nil {
			return LegacyRecord{}, err
		}
	}
	rawMap := map[string]any{}
	if err := readJSONStrict(path, &rawMap); err != nil {
		return LegacyRecord{}, err
	}
	ver, ok := rawMap["version"].(float64)
	if !ok || ver != 1 {
		return LegacyRecord{}, fmt.Errorf("Incompatible v1 context version.")
	}
	return extractLegacyFields(rawMap)
}

func extractLegacyFields(rawMap map[string]any) (LegacyRecord, error) {
	fields := []string{"project", "goal", "limits", "criteria", "history"}
	values := make([]string, len(fields))
	for i, field := range fields {
		str, ok := rawMap[field].(string)
		if !ok {
			return LegacyRecord{}, fmt.Errorf("Missing or invalid field: %s", field)
		}
		values[i] = str
	}
	return LegacyRecord{
		Version:  1,
		Project:  values[0],
		Goal:     values[1],
		Limits:   values[2],
		Criteria: values[3],
		History:  values[4],
	}, nil
}

// SaveLegacy writes a v1 context file atomically without overwriting v2 IDs.
func SaveLegacy(id string, rec LegacyRecord, allowOverwrite bool) error {
	dest, err := LegacyPath(id)
	if err != nil {
		return err
	}
	projDest, err := ProjectPath(id)
	if err != nil {
		return err
	}
	return WithFileLock(dest, LockTimeout(), func() error {
		if !allowOverwrite && fileExists(projDest) {
			return fmt.Errorf("ID already exists. Choose another ID.")
		}
		return writeAtomicJSON(dest, rec, allowOverwrite)
	})
}

// HasLegacy reports whether a v1 context file exists for id.
func HasLegacy(id string) bool {
	p, err := LegacyPath(id)
	return err == nil && fileExists(p)
}
