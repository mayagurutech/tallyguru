package tools

import (
	"encoding/json"
	"testing"
)

func TestMappingToolSize(t *testing.T) {
	e, _ := env(t)
	b, _ := json.Marshal(Mapping(e))
	if tok := len(b) / 4; tok > 400 {
		t.Fatalf("mapping tool definitions ~%d tokens, over the 400 target", tok)
	} else {
		t.Logf("mapping tool definitions: ~%d tokens", tok)
	}
}
