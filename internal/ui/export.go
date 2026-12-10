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

func onOff(b bool) string {
	if b {
		return "on"
	}
	return "off"
}

func stripANSISeq(s string) string {
	var sb strings.Builder
	sb.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] != 0x1b {
			sb.WriteByte(s[i])
			continue
		}

		i++
		if i < len(s) && s[i] == '[' {
			i++
			for i < len(s) && (s[i] < 0x40 || s[i] > 0x7e) {
				i++
			}
		}
	}
	return sb.String()
}

func (m Model) exportSnapshot() (string, error) {
	frame := m.View().Content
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
