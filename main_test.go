package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writeCfg(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCompareDirsOnlyOldDoesNotClobberCommon(t *testing.T) {
	oldDir := t.TempDir()
	newDir := t.TempDir()
	writeCfg(t, oldDir, "shared.cfg", "hostname a\n")
	writeCfg(t, oldDir, "gone.cfg", "hostname old\n")
	writeCfg(t, newDir, "shared.cfg", "hostname a\n")
	extSet := map[string]bool{".cfg": true}
	common, onlyOld, onlyNew, err := compareDirs(oldDir, newDir, extSet)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(common, []string{"shared.cfg"}) {
		t.Fatalf("common = %v, want [shared.cfg]", common)
	}
	if !reflect.DeepEqual(onlyOld, []string{"gone.cfg"}) {
		t.Fatalf("onlyOld = %v, want [gone.cfg]", onlyOld)
	}
	if len(onlyNew) != 0 {
		t.Fatalf("onlyNew = %v, want empty", onlyNew)
	}
}

func TestListFilesReportsReadError(t *testing.T) {
	_, err := listFiles(filepath.Join(t.TempDir(), "no-such-dir"), map[string]bool{".cfg": true})
	if err == nil {
		t.Fatal("expected error for missing directory")
	}
}

func TestDiffDirsIdenticalNotChanged(t *testing.T) {
	oldDir := t.TempDir()
	newDir := t.TempDir()
	body := "hostname core\n"
	writeCfg(t, oldDir, "router.cfg", body)
	writeCfg(t, newDir, "router.cfg", body)
	rep, err := diffDirs(oldDir, newDir, ".cfg")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep, "1 common files, 0 changed,") {
		t.Fatalf("summary should count 0 changed, got:\n%s", rep)
	}
}
