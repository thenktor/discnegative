package ui

import (
	"encoding/json"
	"testing"

	"github.com/thenktor/discnegative/res"
)

func TestColumnsTranslationExistsInEveryCatalog(t *testing.T) {
	for _, info := range res.TranslationsInfo {
		data, err := res.Translations.ReadFile("translations/" + info.TranslationFileName)
		if err != nil {
			t.Errorf("read %s catalog: %v", info.Name, err)
			continue
		}
		var messages map[string]json.RawMessage
		if err := json.Unmarshal(data, &messages); err != nil {
			t.Errorf("parse %s catalog: %v", info.Name, err)
			continue
		}
		raw, ok := messages["Columns"]
		if !ok {
			t.Errorf("%s catalog has no Columns translation", info.Name)
			continue
		}
		var value string
		if err := json.Unmarshal(raw, &value); err != nil || value == "" {
			t.Errorf("%s Columns translation is empty or invalid: %s", info.Name, raw)
		}
	}
}

func TestColumnsGermanTranslation(t *testing.T) {
	if got := newTranslator("de").L("Columns"); got != "Spalten" {
		t.Fatalf("German Columns translation = %q, want Spalten", got)
	}
}
