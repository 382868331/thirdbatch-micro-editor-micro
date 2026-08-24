package util

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixMicro001SourceContract(t *testing.T) {
    source, err := os.ReadFile("util.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "for len(b) > 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "for len(b) >= 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
