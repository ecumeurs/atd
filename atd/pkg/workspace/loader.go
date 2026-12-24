package workspace

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// FileName is the name of a workspace file.
const FileName = ".atd.workspace"

// ErrNoWorkspace says that no workspace file is above a directory.
var ErrNoWorkspace = errors.New("no workspace found")

// LoadWorkspace reads the nearest workspace file at or above dir.
func LoadWorkspace(dir string) (*Workspace, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	for d := range upward(abs) {
		if path := filepath.Join(d, FileName); isFile(path) {
			return readWorkspace(path)
		}
	}
	return nil, ErrNoWorkspace
}

func readWorkspace(path string) (*Workspace, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read the workspace: %w", err)
	}
	ws := &Workspace{}
	if err := json.Unmarshal(data, &ws.WorkspaceConfig); err != nil {
		return nil, fmt.Errorf("%s is not a valid workspace file: %w; correct it", path, err)
	}
	ws.LoadedFrom = filepath.Dir(path)
	return ws, nil
}

// around is LoadWorkspace, nil when there is none.
func around(dir string) (*Workspace, error) {
	ws, err := LoadWorkspace(dir)
	if errors.Is(err, ErrNoWorkspace) {
		return nil, nil
	}
	return ws, err
}

// upward yields a directory and those above it, nearest first.
func upward(dir string) func(yield func(string) bool) {
	return func(yield func(string) bool) {
		for yield(dir) && filepath.Dir(dir) != dir {
			dir = filepath.Dir(dir)
		}
	}
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
