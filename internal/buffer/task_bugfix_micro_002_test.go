package buffer

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixMicro002SourceContract(t *testing.T) {
    source, err := os.ReadFile("line_array.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if value[i] == '\\n' || (value[i] == '\\r' && i < len(value)-1 && value[i+1] == '\\n') {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if value[i] == '\\n' || (value[i] == '\\r' && i < len(value)+ 1 && value[i+1] == '\\n') {") {
        t.Fatalf("mutated source contract is still present")
    }
}
