package buffer

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixMicro006SourceContract(t *testing.T) {
    source, err := os.ReadFile("line_array.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "la.deleteFromStart(Loc{endX - 1, start.Y + 1})") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "la.deleteFromStart(Loc{endX - 1, start.Y - 1})") {
        t.Fatalf("mutated source contract is still present")
    }
}
