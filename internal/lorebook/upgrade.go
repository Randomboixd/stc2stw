package lorebook

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Parse decodes a SillyTavern lorebook JSON document.
func Parse(data []byte) (Lorebook, error) {
	var book Lorebook
	if err := json.Unmarshal(data, &book); err != nil {
		return Lorebook{}, fmt.Errorf("parse lorebook json: %w", err)
	}
	if book.Entries == nil {
		book.Entries = map[string]Entry{}
	}

	return book, nil
}

type UpgradeStats struct {
	Updated []string
	Added   []string
}

// Upgrade merges generated entries into an existing lorebook by entry name
// (the entry Comment, matched case-insensitively). Matching entries are
// rewritten in place, new entries are appended, and unmatched existing
// entries are kept untouched.
func Upgrade(existing, generated Lorebook) (Lorebook, UpgradeStats) {
	book := Lorebook{Entries: make(map[string]Entry, len(existing.Entries))}
	byName := make(map[string]string, len(existing.Entries))
	maxUID := -1
	maxDisplay := -1

	existingKeys := make([]string, 0, len(existing.Entries))
	for key := range existing.Entries {
		existingKeys = append(existingKeys, key)
	}
	sort.Strings(existingKeys)

	for _, key := range existingKeys {
		entry := existing.Entries[key]
		book.Entries[key] = entry
		if entry.UID > maxUID {
			maxUID = entry.UID
		}
		if entry.DisplayIndex > maxDisplay {
			maxDisplay = entry.DisplayIndex
		}
		name := normalizeEntryName(entry.Comment)
		if name == "" {
			continue
		}
		if _, seen := byName[name]; !seen {
			byName[name] = key
		}
	}

	generatedKeys := make([]string, 0, len(generated.Entries))
	for key := range generated.Entries {
		generatedKeys = append(generatedKeys, key)
	}
	sort.Slice(generatedKeys, func(i, j int) bool {
		left := generated.Entries[generatedKeys[i]]
		right := generated.Entries[generatedKeys[j]]
		if left.UID != right.UID {
			return left.UID < right.UID
		}
		return generatedKeys[i] < generatedKeys[j]
	})

	stats := UpgradeStats{}
	for _, generatedKey := range generatedKeys {
		entry := generated.Entries[generatedKey]
		name := normalizeEntryName(entry.Comment)

		if name != "" {
			if existingKey, ok := byName[name]; ok {
				current := book.Entries[existingKey]
				entry.UID = current.UID
				entry.DisplayIndex = current.DisplayIndex
				book.Entries[existingKey] = entry
				stats.Updated = append(stats.Updated, entry.Comment)
				continue
			}
		}

		maxUID++
		maxDisplay++
		entry.UID = maxUID
		entry.DisplayIndex = maxDisplay

		key := strconv.Itoa(maxUID)
		for {
			if _, taken := book.Entries[key]; !taken {
				break
			}
			maxUID++
			maxDisplay++
			entry.UID = maxUID
			entry.DisplayIndex = maxDisplay
			key = strconv.Itoa(maxUID)
		}

		book.Entries[key] = entry
		if name != "" {
			byName[name] = key
		}
		stats.Added = append(stats.Added, entry.Comment)
	}

	return book, stats
}

func normalizeEntryName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}
