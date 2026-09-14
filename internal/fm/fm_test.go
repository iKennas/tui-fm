package fm

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestListDir(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "b.txt"), []byte("x"), 0644)
	_ = os.Mkdir(filepath.Join(dir, "a-dir"), 0755)

	entries, err := ListDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}
	if !entries[0].IsDir || entries[0].Name != "a-dir" {
		t.Fatalf("dirs first: %+v", entries[0])
	}
}

func TestMatchSearchAndFilter(t *testing.T) {
	entries := []Entry{{Name: "foo.go"}, {Name: "bar.txt"}, {Name: "food"}}
	filtered := FilterEntries(entries, "foo")
	if len(filtered) != 2 {
		t.Fatalf("filter: got %d", len(filtered))
	}
	if !MatchSearch("Hello", "ell") {
		t.Fatal("case insensitive match")
	}
}

func TestBulkRenamePlan(t *testing.T) {
	p := BulkRenamePlan{Prefix: "pre_", Suffix: "_bak", Find: ".txt", Replace: ".md"}
	got := p.Apply("notes.txt")
	want := "pre_notes.md_bak"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestPreviewFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "readme.txt")
	_ = os.WriteFile(path, []byte("hello\nworld"), 0644)
	text, err := PreviewFile(path, 1024)
	if err != nil {
		t.Fatal(err)
	}
	if text != "hello\nworld" {
		t.Fatalf("preview: %q", text)
	}
}

func TestParentDir(t *testing.T) {
	if runtime.GOOS == "windows" {
		if ParentDir(`C:\a\b`) != `C:\a` {
			t.Fatal("parent on windows")
		}
		return
	}
	if ParentDir("/a/b") != "/a" {
		t.Fatal("parent")
	}
}
