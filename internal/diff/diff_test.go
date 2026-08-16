package diff

import "testing"

func TestDiffBasic(t *testing.T) {
	oldT := "line1\nline2\nline3\n"
	newT := "line1\nline2 modified\nline3\n"
	lines := Diff(oldT, newT)
	s := Summarize(lines)
	if s.Removed != 1 || s.Added != 1 {
		t.Fatalf("expected 1 removed + 1 added, got %+v", s)
	}
	// unchanged lines stay as context
	if s.Context != 2 {
		t.Fatalf("expected 2 context lines, got %d", s.Context)
	}
}

func TestDiffIdentical(t *testing.T) {
	lines := Diff("a\nb\n", "a\nb\n")
	s := Summarize(lines)
	if s.Changed {
		t.Fatal("identical inputs should report no change")
	}
}

func TestDiffAddedOnly(t *testing.T) {
	lines := Diff("a\n", "a\nb\nc\n")
	s := Summarize(lines)
	if s.Added != 2 || s.Removed != 0 {
		t.Fatalf("expected 2 added, got %+v", s)
	}
}

func TestRender(t *testing.T) {
	lines := Diff("x\n", "y\n")
	out := Render(lines)
	if out != "- x\n+ y\n" {
		t.Fatalf("render = %q", out)
	}
}

func TestDiffNormalizesCRLF(t *testing.T) {
	oldT := "hostname core\r\ninterface Gi0/1\r\n"
	newT := "hostname core\ninterface Gi0/1\n"
	lines := Diff(oldT, newT)
	s := Summarize(lines)
	if s.Changed {
		t.Fatalf("CRLF vs LF same text should be unchanged, got %+v lines=%v", s, lines)
	}
}

func TestSummarizeAddedOnlyIsChanged(t *testing.T) {
	lines := Diff("keep\n", "keep\nnew\n")
	s := Summarize(lines)
	if !s.Changed {
		t.Fatal("add-only diff should report Changed")
	}
	if s.Added != 1 || s.Removed != 0 {
		t.Fatalf("got %+v", s)
	}
}
