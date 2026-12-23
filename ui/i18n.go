package ui

import (
	"encoding/json"
	"log"
	"strings"

	"github.com/egoist/mygo"
	"github.com/thenktor/discnegative/res"
)

// translator keeps DiscNegative's existing key-based JSON catalogs. MyGo's
// generated ICU catalogs use a different format, so the small lookup layer
// below preserves the existing translations without converting every key.
type translator struct {
	messages map[string]string
	plurals  map[string]map[string]string
}

func newTranslator(configured string) *translator {
	t := &translator{messages: make(map[string]string), plurals: make(map[string]map[string]string)}
	t.load("en")
	language := configured
	if language == "" || language == "auto" {
		language = preferredTranslation()
	}
	if language != "" && language != "en" {
		t.load(language)
	}
	return t
}

func preferredTranslation() string {
	preferences := mygo.App.PreferredLanguages()
	for _, preference := range preferences {
		normalized := strings.ToLower(strings.ReplaceAll(preference, "_", "-"))
		for _, info := range res.TranslationsInfo {
			candidate := strings.ToLower(strings.ReplaceAll(info.Name, "_", "-"))
			if normalized == candidate || strings.HasPrefix(normalized, candidate+"-") {
				return info.Name
			}
		}
		// BCP 47 uses zh-Hans/zh-Hant while the existing catalog names
		// omit the dash. Also prefer the traditional catalog for zh-TW/HK.
		if strings.HasPrefix(normalized, "zh-") {
			if strings.Contains(normalized, "tw") || strings.Contains(normalized, "hk") || strings.Contains(normalized, "hant") {
				return "zhHant"
			}
			return "zhHans"
		}
		if strings.HasPrefix(normalized, "pt-") {
			return "pt_BR"
		}
		if len(normalized) >= 2 {
			base := normalized[:2]
			for _, info := range res.TranslationsInfo {
				if strings.ToLower(info.Name) == base {
					return info.Name
				}
			}
		}
	}
	return "en"
}

func (t *translator) load(language string) {
	var info *res.TranslationInfo
	for i := range res.TranslationsInfo {
		if res.TranslationsInfo[i].Name == language {
			info = &res.TranslationsInfo[i]
			break
		}
	}
	if info == nil {
		return
	}
	data, err := res.Translations.ReadFile("translations/" + info.TranslationFileName)
	if err != nil {
		log.Printf("load translation %s: %v", language, err)
		return
	}
	var messages map[string]json.RawMessage
	if err := json.Unmarshal(data, &messages); err != nil {
		log.Printf("parse translation %s: %v", language, err)
		return
	}
	for key, raw := range messages {
		var value string
		if err := json.Unmarshal(raw, &value); err == nil {
			t.messages[key] = value
			continue
		}
		var forms map[string]string
		if err := json.Unmarshal(raw, &forms); err == nil {
			t.plurals[key] = forms
		}
	}
}

func (t *translator) L(text string) string {
	if translated, ok := t.messages[text]; ok && translated != "" {
		return translated
	}
	return text
}

func (t *translator) LPlural(key string, count int, values map[string]string) string {
	forms := t.plurals[key]
	form := "other"
	if count == 1 {
		if _, ok := forms["one"]; ok {
			form = "one"
		}
	}
	text := forms[form]
	if text == "" {
		text = forms["other"]
	}
	if text == "" {
		return key
	}
	for name, value := range values {
		text = strings.ReplaceAll(text, "{{."+name+"}}", value)
	}
	return text
}
