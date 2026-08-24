package views

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisMicro016SourceContract(t *testing.T) {
    source, err := os.ReadFile("splits.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if n.parent == nil {") {
        t.Fatalf("expected source contract is missing")
    }
}
