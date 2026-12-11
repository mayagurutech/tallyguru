package tools

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// MaxJSONFile caps the size of an entries/lines file (author, 11 Dec 2026: JSON only).
const MaxJSONFile = 8 << 20

// listArg returns the objects given inline under key, or read from the JSON file named by
// fileKey: the AI writes the checked entries once and sends only the path, which saves the
// tokens of repeating them in tool calls. Only .json files are read: an array of objects, or
// an object holding that array under key. Nothing else (PDF, Excel, images) is ever opened.
func listArg(a map[string]any, key, fileKey string) ([]any, error) {
	p := strings.TrimSpace(str(a, fileKey))
	if p == "" {
		x, _ := a[key].([]any)
		return x, nil
	}
	if _, ok := a[key].([]any); ok {
		return nil, fmt.Errorf("give %s or %s, not both", key, fileKey)
	}
	if !strings.EqualFold(filepath.Ext(p), ".json") {
		return nil, fmt.Errorf("%s must be a .json file", fileKey)
	}
	if !filepath.IsAbs(p) {
		return nil, fmt.Errorf("%s must be a full path", fileKey)
	}
	st, err := os.Stat(p)
	if err != nil {
		return nil, err
	}
	if st.Size() > MaxJSONFile {
		return nil, fmt.Errorf("%s is over %d MB", fileKey, MaxJSONFile>>20)
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, fmt.Errorf("%s is not valid JSON: %v", fileKey, err)
	}
	if m, ok := v.(map[string]any); ok {
		v = m[key]
	}
	list, ok := v.([]any)
	if !ok {
		return nil, fmt.Errorf("%s must hold an array of objects (or {%q: [...]})", fileKey, key)
	}
	return list, nil
}
