package config

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisMicro004SourceContract(t *testing.T) {
    source, err := os.ReadFile("colorscheme.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if link == \"default\" {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if link != \"default\" {") {
        t.Fatalf("mutated source contract is still present")
    }
}
