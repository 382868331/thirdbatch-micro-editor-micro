package buffer

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisMicro020SourceContract(t *testing.T) {
    source, err := os.ReadFile("stack.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "s.Size++") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "s.Size--") {
        t.Fatalf("mutated source contract is still present")
    }
}
