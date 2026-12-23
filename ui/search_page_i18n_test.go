package ui

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/thenktor/discnegative/res"
)

func TestSearchPageTranslationExistsInEveryCatalog(t *testing.T) {
	entries, err := res.Translations.ReadDir("translations")
	if err != nil {
		t.Fatalf("read translation catalogs: %v", err)
	}
	catalogs := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		catalogs++
		data, err := res.Translations.ReadFile("translations/" + entry.Name())
		if err != nil {
			t.Errorf("read %s catalog: %v", entry.Name(), err)
			continue
		}
		var messages map[string]json.RawMessage
		if err := json.Unmarshal(data, &messages); err != nil {
			t.Errorf("parse %s catalog: %v", entry.Name(), err)
			continue
		}
		raw, ok := messages["Search page"]
		if !ok {
			t.Errorf("%s catalog has no Search page translation", entry.Name())
			continue
		}
		var value string
		if err := json.Unmarshal(raw, &value); err != nil || strings.TrimSpace(value) == "" {
			t.Errorf("%s Search page translation is empty or invalid: %s", entry.Name(), raw)
		}
	}
	if catalogs == 0 {
		t.Fatal("no translation catalogs found")
	}
}
