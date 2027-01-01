package lorebook

import "testing"

func TestUpgradeMatchesEntryNamesCaseInsensitively(t *testing.T) {
	t.Parallel()

	existing := Lorebook{Entries: map[string]Entry{
		"0": {UID: 0, DisplayIndex: 0, Comment: "Wren", Content: "Old"},
		"1": {UID: 1, DisplayIndex: 1, Comment: "Keep Me", Content: "Kept"},
	}}
	generated := Lorebook{Entries: map[string]Entry{
		"0": {UID: 0, Comment: " wren ", Key: []string{"Wren"}, Content: "New"},
		"1": {UID: 1, Comment: "Fresh", Content: "Fresh content"},
	}}

	book, stats := Upgrade(existing, generated)
	if len(stats.Updated) != 1 || stats.Updated[0] != " wren " {
		t.Fatalf("expected one updated entry, got %+v", stats.Updated)
	}
	if len(stats.Added) != 1 || stats.Added[0] != "Fresh" {
		t.Fatalf("expected one added entry, got %+v", stats.Added)
	}

	wren := book.Entries["0"]
	if wren.Content != "New" || wren.UID != 0 || wren.DisplayIndex != 0 {
		t.Fatalf("expected Wren rewritten in place, got %+v", wren)
	}
	if wren.Comment != " wren " {
		t.Fatalf("expected rewritten entry to keep generated fields, got %+v", wren)
	}
	if book.Entries["1"].Content != "Kept" {
		t.Fatalf("expected unmatched entry preserved, got %+v", book.Entries["1"])
	}

	fresh := book.Entries["2"]
	if fresh.Content != "Fresh content" || fresh.UID != 2 || fresh.DisplayIndex != 2 {
		t.Fatalf("expected added entry with next uid, got %+v", fresh)
	}
}

func TestUpgradeKeepsExistingEntryMapKeys(t *testing.T) {
	t.Parallel()

	existing := Lorebook{Entries: map[string]Entry{
		"abc": {UID: 5, DisplayIndex: 3, Comment: "Wren", Content: "Old"},
	}}
	generated := Lorebook{Entries: map[string]Entry{
		"0": {UID: 0, Comment: "Wren", Content: "New"},
	}}

	book, _ := Upgrade(existing, generated)
	entry, ok := book.Entries["abc"]
	if !ok {
		t.Fatalf("expected original map key to be kept, got %+v", book.Entries)
	}
	if entry.Content != "New" || entry.UID != 5 || entry.DisplayIndex != 3 {
		t.Fatalf("expected uid/displayIndex preserved, got %+v", entry)
	}
	if len(book.Entries) != 1 {
		t.Fatalf("expected no extra entry added, got %+v", book.Entries)
	}
}
