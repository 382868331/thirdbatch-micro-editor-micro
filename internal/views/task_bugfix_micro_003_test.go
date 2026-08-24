package views

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixMicro003SourceContract(t *testing.T) {
    source, err := os.ReadFile("splits.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if n.Kind == STHoriz {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if n.Kind != STHoriz {") {
        t.Fatalf("mutated source contract is still present")
    }
}
