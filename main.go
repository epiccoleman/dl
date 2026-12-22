package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
)

const usage = `Usage: dl                   Pick a download with fzf
       dl peek [N]          List the newest N files (default 5)
       dl yoink [N | -i]    Move here
       dl copy  [N | -i]    Copy here
       dl open  [N | -i]    Open in the default app
       dl path  [N | -i]    Print the absolute path
Actions default to file 1 (newest). Use -i to pick instead.`

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "dl:", err)
		os.Exit(1)
	}
}

func downloads(dir string) ([]os.FileInfo, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var files []os.FileInfo
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") || !e.Type().IsRegular() {
			continue
		}
		switch strings.ToLower(filepath.Ext(e.Name())) {
		case ".crdownload", ".part", ".download", ".partial":
			continue
		}
		info, err := e.Info()
		if err != nil {
			return nil, err
		}
		if info.Mode().IsRegular() {
			files = append(files, info)
		}
	}
	sort.Slice(files, func(i, j int) bool {
		a, b := files[i], files[j]
		if a.ModTime().Equal(b.ModTime()) {
			return a.Name() < b.Name()
		}
		return a.ModTime().After(b.ModTime())
	})
	if len(files) == 0 {
		return nil, fmt.Errorf("no completed files in %s", dir)
	}
	return files, nil
}

// Keep each filename on one line, including names with terminal controls.
func display(name string) string {
	q := strconv.Quote(name)
	return q[1 : len(q)-1]
}

func run(args []string, out io.Writer) error {
	action, n, interactive := "", 1, len(args) == 0
	if len(args) > 2 {
		return errors.New(usage)
	}
	if len(args) > 0 {
		action = args[0]
		switch action {
		case "-h", "--help", "help":
			_, err := fmt.Fprintln(out, usage)
			return err
		case "peek":
			n = 5
		case "yoink", "copy", "open", "path":
		default:
			return errors.New(usage)
		}
	}
	if len(args) == 2 {
		if args[1] == "-i" && action != "peek" {
			interactive = true
		} else {
			var err error
			n, err = strconv.Atoi(args[1])
			if err != nil || n < 1 {
				return fmt.Errorf("expected a positive number, got %q", args[1])
			}
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	dir, err := filepath.Abs(filepath.Join(home, "Downloads"))
	if err != nil {
		return err
	}
	files, err := downloads(dir)
	if err != nil {
		return err
	}
	if action == "peek" {
		for i, f := range files[:min(n, len(files))] {
			if _, err := fmt.Fprintf(out, "%d  %s\n", i+1, display(f.Name())); err != nil {
				return err
			}
		}
		return nil
	}
	if interactive {
		action, n, err = pick(files, action)
		if err != nil {
			return err
		}
	}
	if n < 1 || n > len(files) {
		return fmt.Errorf("file %d out of range (1–%d)", n, len(files))
	}
	file := files[n-1]
	src := filepath.Join(dir, file.Name())
	if err := checkFile(src, file); err != nil {
		return err
	}
	switch action {
	case "path":
		_, err = fmt.Fprintln(out, src)
		return err
	case "open":
		cmd := exec.Command("/usr/bin/open", src)
		cmd.Stderr = os.Stderr
		return cmd.Run()
	case "yoink", "copy":
		return transfer(src, file.Name(), file, action == "yoink")
	}
	return errors.New("unknown action")
}

func checkFile(src string, file os.FileInfo) error {
	current, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if !os.SameFile(current, file) || current.Size() != file.Size() || !current.ModTime().Equal(file.ModTime()) {
		return fmt.Errorf("%q changed during selection", src)
	}
	return nil
}

func transfer(src, dst string, file os.FileInfo, move bool) error {
	if _, err := os.Lstat(dst); err == nil {
		return fmt.Errorf("%q already exists", dst)
	} else if !os.IsNotExist(err) {
		return err
	}
	if move {
		err := renameExclusive(src, dst)
		if !errors.Is(err, syscall.EXDEV) {
			return err
		}
	}
	// Stage on the destination volume so a failed copy never publishes a partial file.
	dir, err := os.MkdirTemp(filepath.Dir(dst), ".dl-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	tmp := filepath.Join(dir, "file")
	cmd := exec.Command("/bin/cp", "-p", src, tmp)
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("copy %q: %w", src, err)
	}
	if err := checkFile(src, file); err != nil {
		return err
	}
	if err := renameExclusive(tmp, dst); err != nil {
		return err
	}
	if move {
		return os.Remove(src)
	}
	return nil
}
