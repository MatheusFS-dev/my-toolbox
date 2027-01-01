package overleafsync

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// FolderListing is one folder shown by the folder browser of the page.
type FolderListing struct {
	Path string `json:"path"`
	// Parent is empty at the top of a drive or file system.
	Parent  string   `json:"parent"`
	Folders []string `json:"folders"`
	Roots   []string `json:"roots"`
}

// ListFolders lists the visible folders inside one folder.
//
// Args:
//   - base: Folder used when typed is empty and for relative paths.
//   - typed: Folder to list.
//
// Returns:
//   - FolderListing: Folder names sorted without regard to case.
//   - error: *InputError when the folder cannot be read.
func ListFolders(base, typed string) (FolderListing, error) {
	if strings.TrimSpace(typed) == "" {
		typed = base
	}
	path, err := expandFolder(base, typed)
	if err != nil {
		return FolderListing{}, err
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return FolderListing{}, &InputError{Message: path + " cannot be opened as a folder."}
	}
	listing := FolderListing{Path: path, Folders: []string{}, Roots: folderRoots()}
	if parent := filepath.Dir(path); parent != path {
		listing.Parent = parent
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		isFolder := entry.IsDir()
		if !isFolder && !entry.Type().IsRegular() {
			// Links and junctions count when they lead to a folder.
			info, statErr := os.Stat(filepath.Join(path, entry.Name()))
			isFolder = statErr == nil && info.IsDir()
		}
		if isFolder {
			listing.Folders = append(listing.Folders, entry.Name())
		}
	}
	sort.Slice(listing.Folders, func(left, right int) bool {
		return strings.ToLower(listing.Folders[left]) < strings.ToLower(listing.Folders[right])
	})
	return listing, nil
}

func folderRoots() []string {
	if runtime.GOOS != "windows" {
		return []string{"/"}
	}
	roots := []string{}
	for letter := 'C'; letter <= 'Z'; letter++ {
		root := string(letter) + `:\`
		if _, err := os.Stat(root); err == nil {
			roots = append(roots, root)
		}
	}
	return roots
}
