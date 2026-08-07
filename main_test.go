package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMakeTempDefault(t *testing.T) {
	p, err := makeTemp("", "ut", "hi")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(p)
	if !strings.HasPrefix(filepath.Base(p), "ut-") {
		t.Errorf("前缀不对: %s", p)
	}
	data, _ := os.ReadFile(p)
	if string(data) != "hi" {
		t.Errorf("内容不对: %q", data)
	}
}

func TestMakeTempKeepDir(t *testing.T) {
	dir := t.TempDir()
	p, err := makeTemp(dir, "x", "")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(p)
	if filepath.Dir(p) != dir {
		t.Errorf("目录不对: %s", p)
	}
}
