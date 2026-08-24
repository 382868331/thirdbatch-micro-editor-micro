package config

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixMicro017SourceContract(t *testing.T) {
    source, err := os.ReadFile("plugin_manager.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return &info[0], nil") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return &info[1], nil") {
        t.Fatalf("mutated source contract is still present")
    }
}
