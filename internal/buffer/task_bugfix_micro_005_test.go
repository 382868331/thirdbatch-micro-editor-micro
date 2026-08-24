package buffer

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixMicro005SourceContract(t *testing.T) {
    source, err := os.ReadFile("line_array.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "for i := start.Y + 1; i <= end.Y-1; i++ {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "for i := start.Y + 1; i <= end.Y-1; i-- {") {
        t.Fatalf("mutated source contract is still present")
    }
}
