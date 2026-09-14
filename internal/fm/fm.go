package fm

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Entry is a directory listing item.
type Entry struct {
	Name  string
	IsDir bool
	Size  int64
}

// ListDir returns sorted entries for path (dirs first).
func ListDir(path string) ([]Entry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	names, err := f.Readdirnames(-1)
	if err != nil {
		return nil, err
	}
	var entries []Entry
	for _, name := range names {
		info, err := os.Stat(filepath.Join(path, name))
		if err != nil {
			continue
		}
		entries = append(entries, Entry{
			Name:  name,
			IsDir: info.IsDir(),
			Size:  info.Size(),
		})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir != entries[j].IsDir {
			return entries[i].IsDir
		}
		return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
	})
	return entries, nil
}

// ParentDir returns the parent of path.
func ParentDir(path string) string {
	parent := filepath.Dir(path)
	if parent == "" {
		return string(filepath.Separator)
	}
	return parent
}

// MatchSearch returns true if name matches query (case-insensitive substring).
func MatchSearch(name, query string) bool {
	if query == "" {
		return true
	}
	return strings.Contains(strings.ToLower(name), strings.ToLower(query))
}

// FilterEntries returns entries matching query.
func FilterEntries(entries []Entry, query string) []Entry {
	if query == "" {
		return entries
	}
	var out []Entry
	for _, e := range entries {
		if MatchSearch(e.Name, query) {
			out = append(out, e)
		}
	}
	return out
}

// BulkRenamePlan applies prefix/suffix/replace to each selected name.
type BulkRenamePlan struct {
	Prefix  string
	Suffix  string
	Find    string
	Replace string
}

// Apply returns the new filename for old.
func (p BulkRenamePlan) Apply(old string) string {
	name := old
	if p.Find != "" {
		name = strings.ReplaceAll(name, p.Find, p.Replace)
	}
	return p.Prefix + name + p.Suffix
}

// PreviewFile reads up to maxBytes from a file for display.
func PreviewFile(path string, maxBytes int) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if len(data) > maxBytes {
		data = data[:maxBytes]
	}
	// Replace non-printable runes for terminal safety.
	s := string(data)
	if strings.IndexFunc(s, func(r rune) bool { return r < 32 && r != '\n' && r != '\t' }) >= 0 {
		return "[binary file]", nil
	}
	return s, nil
}
