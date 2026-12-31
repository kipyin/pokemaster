package i18n

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestDetectLocale(t *testing.T) {
	for _, tc := range []struct {
		all, messages, lang string
		want                Locale
	}{
		{"", "", "", EN},
		{"", "", "zh_CN.UTF-8", ZH},
		{"", "", "en_US.UTF-8", EN},
		{"", "ZH-Hans", "en_US.UTF-8", ZH},
		{"", "en_GB", "zh", EN},
		{"C", "zh", "zh_CN", EN},
		{"zh_TW.UTF-8", "en", "en", ZH},
	} {
		t.Setenv("LC_ALL", tc.all)
		t.Setenv("LC_MESSAGES", tc.messages)
		t.Setenv("LANG", tc.lang)
		if got := DetectLocale(); got != tc.want {
			t.Errorf("DetectLocale(%+v) = %q", tc, got)
		}
		if got, err := ParseLocale("auto"); err != nil || got != tc.want {
			t.Errorf("auto (%+v) = %q, %v", tc, got, err)
		}
	}
}

func TestParseLocale(t *testing.T) {
	for _, want := range []Locale{EN, ZH} {
		t.Setenv("LC_ALL", string(want.Toggle()))
		if got, err := ParseLocale(string(want)); err != nil || got != want {
			t.Errorf("ParseLocale(%q) = %q, %v", want, got, err)
		}
	}
	for _, invalid := range []string{"", "de", "zh_CN"} {
		if _, err := ParseLocale(invalid); err == nil || !strings.Contains(err.Error(), "--lang") {
			t.Errorf("ParseLocale(%q) error = %v", invalid, err)
		}
	}
}

func TestCatalogsComplete(t *testing.T) {
	for _, lang := range []Locale{EN, ZH} {
		for id := None + 1; id < messageCount; id++ {
			if strings.TrimSpace(lang.Text(id)) == "" {
				t.Errorf("missing %s translation for ID %d", lang, id)
			}
		}
	}
}

func TestCatalogFormatsMatch(t *testing.T) {
	verb := regexp.MustCompile(`%.`)
	for id := None + 1; id < messageCount; id++ {
		en, zh := verb.FindAllString(EN.Text(id), -1), verb.FindAllString(ZH.Text(id), -1)
		if !slices.Equal(en, zh) {
			t.Errorf("format mismatch for ID %d: en %v, zh %v", id, en, zh)
		}
	}
}
