// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package clix_test

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/alecthomas/kong"
	"github.com/lrstanley/clix/v2"
)

func TestLoggingPluginInitSource(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "out.log")

	oldArgs := os.Args
	t.Cleanup(func() { os.Args = oldArgs })
	os.Args = []string{"testapp", "--debug", "--log.path", logPath}

	_, wantFile, wantLine, _ := runtime.Caller(0)
	cli := clix.New(clix.WithLoggingPlugin[struct{}](false, nil), clix.WithKongOptions[struct{}](kong.Exit(func(int) {})))
	wantLine++

	if cli.GetLogger() == nil {
		t.Fatal("expected logger to be initialized")
	}

	f, err := os.Open(logPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close() //nolint:errcheck

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		var entry struct {
			Msg    string `json:"msg"`
			Source struct {
				File string `json:"file"`
				Line int    `json:"line"`
			} `json:"source"`
		}
		if err = json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			t.Fatalf("invalid log line %q: %v", scanner.Text(), err)
		}
		if entry.Msg != "logger initialized" {
			continue
		}
		if entry.Source.File != wantFile || entry.Source.Line != wantLine {
			t.Fatalf("source = %s:%d, want %s:%d", entry.Source.File, entry.Source.Line, wantFile, wantLine)
		}
		return
	}
	t.Fatalf("no %q entry found in log output", "logger initialized")
}
