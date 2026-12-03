package ui

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// onOff renders a boolean as a short label for toasts.
func onOff(b bool) string {
	if b {
		return "on"
	}
	return "off"
}

// stripANSISeq removes ANSI escape sequences for plain-text export.
func stripANSISeq(s string) string {
	var sb strings.Builder
	sb.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == 0x1b {
			j := i + 1
			for j < len(s) && (s[j] < 0x40 || s[j] > 0x7e) {
				j++
			}
			i = j
			continue
		}
		sb.WriteByte(s[i])
	}
	return sb.String()
}

// exportSnapshot writes the current frame as .ansi (raw) and .txt (plain)
// to the export dir, XDG pictures, or CWD. Never overwrites: a counter is
// appended when the name is taken.
func (m Model) exportSnapshot() (string, error) {
	frame := m.View()
	stamp := time.Now().Format("20060102-150405")

	dir := m.cfg.Export.Dir
	if dir == "" {
		dir = os.Getenv("XDG_PICTURES_DIR")
	}
	if dir == "" {
		if home, err := os.UserHomeDir(); err == nil {
			dir = filepath.Join(home, "Pictures")
		}
	}
	if _, err := os.Stat(dir); err != nil {
		dir = "."
	}

	base := filepath.Join(dir, "flow-"+stamp)
	ansi, ansiPath, err := createUnique(base + ".ansi")
	if err != nil {
		return "", err
	}
	if _, err := io.WriteString(ansi, frame); err != nil {
		_ = ansi.Close()
		_ = os.Remove(ansiPath)
		return "", err
	}
	if err := ansi.Close(); err != nil {
		_ = os.Remove(ansiPath)
		return "", err
	}

	txt, txtPath, err := createUnique(base + ".txt")
	if err != nil {
		_ = os.Remove(ansiPath)
		return "", err
	}
	if _, err := io.WriteString(txt, stripANSISeq(frame)); err != nil {
		_ = txt.Close()
		_ = os.Remove(txtPath)
		_ = os.Remove(ansiPath)
		return "", err
	}
	if err := txt.Close(); err != nil {
		_ = os.Remove(txtPath)
		_ = os.Remove(ansiPath)
		return "", err
	}
	return ansiPath, nil
}

// createUnique atomically claims a filename with O_EXCL. Check-then-write can
// let two concurrent exports choose the same path and silently overwrite one.
func createUnique(path string) (*os.File, string, error) {
	ext := filepath.Ext(path)
	stem := strings.TrimSuffix(path, ext)
	for i := 0; ; i++ {
		cand := path
		if i > 0 {
			cand = fmt.Sprintf("%s-%d%s", stem, i, ext)
		}
		f, err := os.OpenFile(cand, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return nil, "", err
		}
		return f, cand, nil
	}
}
