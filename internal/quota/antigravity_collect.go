// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package quota

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	agyQuotaTimeout = 20 * time.Second
	agyQuotaMaxOut  = 1 << 20
)

var (
	agyQuotaLookPath   = exec.LookPath
	agyQuotaHomeDir    = os.UserHomeDir
	agyQuotaTrustedBin = trustedQuotaBinary
	agyQuotaRunCLI     = runQuotaCLI
)

// CollectAntigravity runs Antigravity's read-only `agy -p /usage --output-format json`
// command and parses the snapshot with the native antigravity-usage parser.
func CollectAntigravity(ctx context.Context, ttl time.Duration) (Snapshot, error) {
	bin, err := resolveAgyQuotaBin()
	if err != nil {
		return Snapshot{}, err
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, agyQuotaTimeout)
		defer cancel()
	}
	out, err := agyQuotaRunCLI(ctx, bin, "-p", "/usage", "--output-format", "json")
	if err != nil {
		return Snapshot{}, fmt.Errorf("antigravity quota failed: %w", err)
	}
	return ParseNative("antigravity-usage", out, time.Now().UTC(), ttl)
}

func resolveAgyQuotaBin() (string, error) {
	if p, err := agyQuotaLookPath("agy"); err == nil {
		if !agyQuotaTrustedBin(p) {
			return "", errors.New("Antigravity CLI not installed (agy on a trusted path)")
		}
		return p, nil
	}
	home, err := agyQuotaHomeDir()
	if err != nil {
		return "", errors.New("Antigravity CLI not installed (agy)")
	}
	p := filepath.Join(home, ".gemini", "bin", "agy")
	info, err := os.Stat(p)
	if err != nil || info.IsDir() || !agyQuotaTrustedBin(p) {
		return "", errors.New("Antigravity CLI not installed (agy on a trusted path)")
	}
	return p, nil
}

func trustedQuotaBinary(path string) bool {
	if !filepath.IsAbs(path) {
		return false
	}
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return false
	}
	banned := []string{os.TempDir(), "/tmp", "/var/tmp", "/private/tmp"}
	if wd, err := os.Getwd(); err == nil {
		banned = append(banned, wd)
	}
	for _, b := range banned {
		if rb, err := filepath.EvalSymlinks(b); err == nil {
			b = rb
		}
		if rel, err := filepath.Rel(b, real); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return false
		}
	}
	return true
}

func runQuotaCLI(ctx context.Context, bin string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, bin, args...)
	var buf limitedWriter
	buf.limit = agyQuotaMaxOut
	cmd.Stdout = &buf
	cmd.Stderr = io.Discard
	if err := cmd.Run(); err != nil {
		return nil, err
	}
	if buf.overflow {
		return nil, errors.New("CLI output exceeded 1MiB")
	}
	return buf.buf.Bytes(), nil
}

type limitedWriter struct {
	buf      bytes.Buffer
	limit    int
	overflow bool
}

func (w *limitedWriter) Write(p []byte) (int, error) {
	if w.buf.Len()+len(p) > w.limit {
		w.overflow = true
		return len(p), nil
	}
	return w.buf.Write(p)
}
