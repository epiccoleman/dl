package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func pick(files []os.FileInfo, action string) (string, int, error) {
	enter := action
	if enter == "" {
		enter = "yoink"
	}
	legend := "Enter: " + enter + "   Esc: cancel"
	args := []string{"--read0", "--print0", "--no-sort", "--layout=reverse", "--height=40%", "--prompt=Downloads > ", "--delimiter=\t", "--nth=2.."}
	if action == "" {
		args = append(args, "--expect=ctrl-y,ctrl-o,ctrl-p")
		legend = "Enter: yoink   Ctrl-Y: copy   Ctrl-O: open   Ctrl-P: path   Esc: cancel"
	}
	cmd := exec.Command("fzf", append(args, "--header="+legend)...)
	if errors.Is(cmd.Err, exec.ErrNotFound) {
		return "", 0, fmt.Errorf("fzf not found. Run dl peek, then dl %s with a number (e.g. dl %s 2)", enter, enter)
	}
	cmd.Env = append(os.Environ(), "FZF_DEFAULT_OPTS=", "FZF_DEFAULT_OPTS_FILE=")
	var input strings.Builder
	for i, f := range files {
		fmt.Fprintf(&input, "%d\t%s\x00", i+1, display(f.Name()))
	}
	cmd.Stdin = strings.NewReader(input.String())
	cmd.Stderr = os.Stderr
	result, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && (exit.ExitCode() == 130 || exit.ExitCode() == 1) {
			return "", 0, errors.New("no selection")
		}
		return "", 0, err
	}
	record := string(result)
	invalid := errors.New("invalid fzf selection")
	if action == "" {
		key, rest, ok := strings.Cut(record, "\x00")
		if !ok {
			return "", 0, invalid
		}
		action = map[string]string{"": "yoink", "ctrl-y": "copy", "ctrl-o": "open", "ctrl-p": "path"}[key]
		if action == "" {
			return "", 0, invalid
		}
		record = rest
	}
	id, name, ok := strings.Cut(record, "\t")
	n, err := strconv.Atoi(id)
	if !ok || err != nil || n < 1 || n > len(files) || name != display(files[n-1].Name())+"\x00" {
		return "", 0, invalid
	}
	return action, n, nil
}
