package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func setup(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, "Downloads")
	must(t, os.Mkdir(dir, 0700))
	t.Chdir(t.TempDir())
	return dir
}
func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func put(t *testing.T, path string, sec int64) {
	t.Helper()
	must(t, os.WriteFile(path, []byte("data"), 0600))
	stamp := time.Unix(sec, 0)
	must(t, os.Chtimes(path, stamp, stamp))
}
func invoke(t *testing.T, want string, args ...string) {
	t.Helper()
	var out bytes.Buffer
	must(t, run(args, &out))
	if out.String() != want {
		t.Fatalf("%v got %q, want %q", args, out.String(), want)
	}
}
func fail(t *testing.T, args ...string) {
	t.Helper()
	var out bytes.Buffer
	if run(args, &out) == nil || out.Len() != 0 {
		t.Fatalf("expected failure with empty stdout: %v, %q", args, out.String())
	}
}
func TestOrder(t *testing.T) {
	d := setup(t)
	for _, name := range []string{".hidden", "x.part", "x.DOWNLOAD", "x.crdownload", "x.partial"} {
		put(t, filepath.Join(d, name), 9)
	}
	must(t, os.Mkdir(filepath.Join(d, "folder"), 0700))
	must(t, os.Symlink(filepath.Join(d, "a"), filepath.Join(d, "link")))
	fail(t, "peek")
	for _, name := range []string{"b", "a", "c", "d", "e"} {
		put(t, filepath.Join(d, name), 1)
	}
	put(t, filepath.Join(d, "z"), 2)
	t.Setenv("PATH", t.TempDir())
	invoke(t, "1  z\n2  a\n3  b\n4  c\n5  d\n", "peek")
	invoke(t, "1  z\n2  a\n", "peek", "2")
	invoke(t, filepath.Join(d, "b")+"\n", "path", "3")
	for _, args := range [][]string{{}, {"yoink", "7"}, {"yoink", "0"}, {"yoink", "-1"}, {"yoink", "1", "-i"}, {"peek", "-i"}, {"copy", "abc"}} {
		fail(t, args...)
	}
	invoke(t, filepath.Join(d, "z")+"\n", "path")
	invoke(t, "", "yoink", "3")
	_, err := os.Stat("b")
	must(t, err)
}
func TestTransfers(t *testing.T) {
	d := setup(t)
	name := "- '$(oops)' \t\n雪.zip"
	src := filepath.Join(d, name)
	put(t, src, 123)
	invoke(t, src+"\n", "path")
	invoke(t, "", "copy")
	info, err := os.Stat(name)
	must(t, err)
	if info.ModTime().Unix() != 123 {
		t.Fatal("lost mtime")
	}
	must(t, os.WriteFile(name, []byte("existing"), 0600))
	fail(t, "copy")
	fail(t, "yoink")
	data, err := os.ReadFile(name)
	must(t, err)
	if string(data) != "existing" {
		t.Fatal("overwritten")
	}
	must(t, os.Remove(name))
	invoke(t, "", "yoink")
	if _, err := os.Stat(src); !os.IsNotExist(err) {
		t.Fatal("source remains")
	}
	data, err = os.ReadFile(name)
	must(t, err)
	if string(data) != "data" {
		t.Fatal("lost contents")
	}
}
func fakeFzf(t *testing.T, script string) {
	dir := t.TempDir()
	must(t, os.WriteFile(filepath.Join(dir, "fzf"), []byte("#!/bin/sh\n"+script+"\n"), 0700))
	t.Setenv("PATH", dir)
}
func TestCancel(t *testing.T) {
	d := setup(t)
	put(t, filepath.Join(d, "latest"), 1)
	for _, script := range []string{"exit 130", "exit 1", "exit 0", `printf '\\0009\\tbad\\000'`} {
		fakeFzf(t, script)
		fail(t)
		fail(t, "yoink", "-i")
		invoke(t, filepath.Join(d, "latest")+"\n", "path")
	}
}
func TestPicker(t *testing.T) {
	fzf, err := exec.LookPath("fzf")
	if err != nil {
		t.Skip("fzf unavailable")
	}
	for _, key := range []string{"explicit", "ctrl-p", "ctrl-y", ""} {
		t.Run("key="+key, func(t *testing.T) {
			d := setup(t)
			name := "old weird\nfile name.zip"
			src := filepath.Join(d, name)
			put(t, src, 1)
			put(t, filepath.Join(d, "latest"), 2)
			// Filter mode omits --expect's key record. Supply it for bare dl.
			t.Setenv("REAL_FZF", fzf)
			script := `exec "$REAL_FZF" "$@" --filter=wrd`
			if key == "" || key == "explicit" {
				script = `exec "$REAL_FZF" "$@" --query=wrd --select-1 --exit-0`
			} else {
				script = "printf '" + key + "\\000'\n" + script
			}
			fakeFzf(t, script)
			switch key {
			case "explicit":
				invoke(t, src+"\n", "path", "-i")
			case "ctrl-p":
				invoke(t, src+"\n")
			default:
				invoke(t, "")
				_, err := os.Stat(name)
				must(t, err)
				_, err = os.Stat(src)
				if os.IsNotExist(err) != (key == "") {
					t.Fatal("wrong action")
				}
			}
			invoke(t, filepath.Join(d, "latest")+"\n", "path")
		})
	}
}
