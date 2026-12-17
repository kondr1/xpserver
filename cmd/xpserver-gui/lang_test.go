package main

import (
	"reflect"
	"regexp"
	"slices"
	"testing"
)

func TestTranslationsComplete(t *testing.T) {
	verbs := regexp.MustCompile(`%[a-z]`)
	if len(languages) != len(translations) {
		t.Fatalf("%d languages listed, %d translated", len(languages), len(translations))
	}
	en := reflect.ValueOf(*translations["en"])
	for _, code := range languages {
		tr := reflect.ValueOf(*translations[code])
		for i := range tr.NumField() {
			name, s := tr.Type().Field(i).Name, tr.Field(i).String()
			if s == "" {
				t.Errorf("%s: %s is missing", code, name)
			}
			if want := verbs.FindAllString(en.Field(i).String(), -1); !slices.Equal(verbs.FindAllString(s, -1), want) {
				t.Errorf("%s: %s must use %q: %q", code, name, want, s)
			}
		}
	}
}

func TestMatchLanguage(t *testing.T) {
	for locale, want := range map[string]string{
		"uz-Latn-UZ": "uz", "ru_RU.UTF-8": "ru", "en-US": "en", "de-DE": "en", "C": "en", "": "en",
	} {
		if got := matchLanguage(locale); got != want {
			t.Errorf("%q: got %s, want %s", locale, got, want)
		}
	}
}
