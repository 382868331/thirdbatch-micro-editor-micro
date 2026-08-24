package buffer

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixMicro010SourceContract(t *testing.T) {
    source, err := os.ReadFile("stack.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if s.Size > 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if s.Size >= 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
