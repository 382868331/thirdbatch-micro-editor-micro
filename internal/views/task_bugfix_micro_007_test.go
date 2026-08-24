package views

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixMicro007SourceContract(t *testing.T) {
    source, err := os.ReadFile("splits.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if c.id == id && c.IsLeaf() {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if c.id != id && c.IsLeaf() {") {
        t.Fatalf("mutated source contract is still present")
    }
}
