// Command netcfg-diff compares two network-device configuration snapshots
// (files or whole directories) and prints a unified line-level diff. It is
// meant for change review: given a previous backup and the current running
// config, it shows exactly what changed.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"netcfg-diff/internal/diff"
)

func main() {
	oldP := flag.String("old", "", "old config snapshot: a file or a directory (required)")
	newP := flag.String("new", "", "new config snapshot: a file or a directory (required)")
	out := flag.String("out", "", "output file; empty writes to stdout")
	exts := flag.String("ext", ".cfg,.conf,.txt,.ini", "filename extensions to compare when inputs are directories")
	flag.Parse()

	if *oldP == "" || *newP == "" {
		fatal("both -old and -new are required")
	}
	oldInfo, err := os.Stat(*oldP)
	if err != nil {
		fatal("cannot access -old %q: %v", *oldP, err)
	}
	newInfo, err := os.Stat(*newP)
	if err != nil {
		fatal("cannot access -new %q: %v", *newP, err)
	}
	if oldInfo.IsDir() != newInfo.IsDir() {
		fatal("-old and -new must both be files or both be directories")
	}

	var report string
	if oldInfo.IsDir() {
		report, err = diffDirs(*oldP, *newP, *exts)
	} else {
		report, err = diffFiles(*oldP, *newP)
	}
	if err != nil {
		fatal("%v", err)
	}

	if *out == "" {
		fmt.Print(report)
		return
	}
	if err := os.WriteFile(*out, []byte(report), 0o644); err != nil {
		fatal("write %q: %v", *out, err)
	}
}

func diffFiles(oldPath, newPath string) (string, error) {
	oldB, err := os.ReadFile(oldPath)
	if err != nil {
		return "", err
	}
	newB, err := os.ReadFile(newPath)
	if err != nil {
		return "", err
	}
	lines := diff.Diff(string(oldB), string(newB))
	var b strings.Builder
	fmt.Fprintf(&b, "=== diff %s -> %s ===\n", oldPath, newPath)
	b.WriteString(diff.Render(lines))
	return b.String(), nil
}

func diffDirs(oldDir, newDir, exts string) (string, error) {
	extSet := make(map[string]bool)
	for _, e := range strings.Split(exts, ",") {
		if e = strings.ToLower(strings.TrimSpace(e)); e != "" {
			extSet[e] = true
		}
	}
	common, onlyOld, onlyNew, err := compareDirs(oldDir, newDir, extSet)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	totalChanged := 0
	for _, name := range common {
		rep, err := diffFiles(filepath.Join(oldDir, name), filepath.Join(newDir, name))
		if err != nil {
			return "", err
		}
		if strings.Contains(rep, "- ") || strings.Contains(rep, "+ ") {
			totalChanged++
		}
		b.WriteString(rep)
		b.WriteString("\n")
	}
	for _, name := range onlyOld {
		fmt.Fprintf(&b, "=== REMOVED in new: %s ===\n\n", name)
	}
	for _, name := range onlyNew {
		fmt.Fprintf(&b, "=== ADDED in new: %s ===\n\n", name)
	}
	fmt.Fprintf(&b, "summary: %d common files, %d changed, %d only-in-old, %d only-in-new\n",
		len(common), totalChanged, len(onlyOld), len(onlyNew))
	return b.String(), nil
}

func compareDirs(oldDir, newDir string, extSet map[string]bool) (common, onlyOld, onlyNew []string, err error) {
	oldFiles, err := listFiles(oldDir, extSet)
	if err != nil {
		return nil, nil, nil, err
	}
	newFiles, err := listFiles(newDir, extSet)
	if err != nil {
		return nil, nil, nil, err
	}
	oldSet := make(map[string]bool, len(oldFiles))
	for _, f := range oldFiles {
		oldSet[f] = true
	}
	newSet := make(map[string]bool, len(newFiles))
	for _, f := range newFiles {
		newSet[f] = true
	}
	for _, f := range oldFiles {
		if newSet[f] {
			common = append(common, f)
		} else {
			onlyOld = append(onlyOld, f)
		}
	}
	for _, f := range newFiles {
		if !oldSet[f] {
			onlyNew = append(onlyNew, f)
		}
	}
	sort.Strings(common)
	sort.Strings(onlyOld)
	sort.Strings(onlyNew)
	return common, onlyOld, onlyNew, nil
}

func listFiles(dir string, extSet map[string]bool) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if len(extSet) > 0 && !extSet[strings.ToLower(filepath.Ext(e.Name()))] {
			continue
		}
		out = append(out, e.Name())
	}
	return out, nil
}

func fatal(format string, a ...interface{}) {
	fmt.Fprintf(os.Stderr, "netcfg-diff: "+format+"\n", a...)
	os.Exit(1)
}
