// Copyright 2015 by caixw, All rights reserved.
// Use of this source code is governed by a MIT
// license that can be found in the LICENSE file.

package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/issue9/assert"
)

func TestGetExts(t *testing.T) {
	a := assert.New(t)

	a.Equal(getExts(""), []string{})
	a.Equal(getExts(",, ,"), []string{})
	a.Equal(getExts(",.go, ,.php,"), []string{".go", ".php"})
	a.Equal(getExts(",go,.php,"), []string{".go", ".php"})
	a.Equal(getExts(",go , .php,"), []string{".go", ".php"})
}

func TestRecursivePath(t *testing.T) {
	a := assert.New(t)

	a.Equal(recursivePaths(false, false, false, []string{"./testdir"}), []string{
		"./testdir",
	})

	a.Equal(recursivePaths(true, false, false, []string{"./testdir"}), []string{
		"./testdir",
		filepath.Join("testdir", "testdir1"),
		filepath.Join("testdir", "testdir2"),
		filepath.Join("testdir", "testdir2", "testdir3"),
	})

	a.Equal(recursivePaths(true, false, false, []string{"./testdir/testdir1", "./testdir/testdir2"}), []string{
		"./testdir/testdir1",
		"./testdir/testdir2",
		filepath.Join("testdir", "testdir2", "testdir3"),
	})

	a.Equal(recursivePaths(true, false, false, []string{"./testdir/testdir2"}), []string{
		"./testdir/testdir2",
		filepath.Join("testdir", "testdir2", "testdir3"),
	})
}

func TestRecursivePathSkipNodeModules(t *testing.T) {
	a := assert.New(t)

	root := t.TempDir()
	a.Nil(os.MkdirAll(filepath.Join(root, "node_modules", "pkg"), 0755))
	a.Nil(os.MkdirAll(filepath.Join(root, "src"), 0755))

	a.Equal(recursivePaths(true, false, false, []string{root}), []string{
		root,
		filepath.Join(root, "src"),
	})
}

func TestRecursivePathMissing(t *testing.T) {
	a := assert.New(t)

	a.Equal(recursivePaths(true, false, false, []string{"./does-not-exist"}), []string{})
}

func TestValidateWatchPaths(t *testing.T) {
	a := assert.New(t)

	a.Nil(validateWatchPaths(nil))
	a.Nil(validateWatchPaths([]string{"./testdir"}))
	a.NotNil(validateWatchPaths([]string{"./does-not-exist"}))
}

func TestChildProcessMarker(t *testing.T) {
	a := assert.New(t)

	t.Setenv(gobuildChildEnv, "")
	a.False(isChildProcess())

	env := childEnv()
	a.Equal(env[len(env)-1], gobuildChildEnv+"=1")

	t.Setenv(gobuildChildEnv, "1")
	a.True(isChildProcess())
}

func TestSplitArgs(t *testing.T) {
	a := assert.New(t)

	a.Equal(splitArgs("x=5 y=6"), []string{"x", "5", "y", "6"})
	a.Equal(splitArgs("xxx=5 -yy=6 -bool"), []string{"xxx", "5", "-yy", "6", "-bool"})
	a.Equal(splitArgs("xxx=5 yy=6 bool="), []string{"xxx", "5", "yy", "6", "bool"})
}
