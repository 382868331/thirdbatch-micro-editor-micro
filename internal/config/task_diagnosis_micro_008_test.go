package config

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisMicro008SourceContract(t *testing.T) {
    source, err := os.ReadFile("plugin_installer.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if v.pack.Name == ppName {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if v.pack.Name != ppName {") {
        t.Fatalf("mutated source contract is still present")
    }
}
