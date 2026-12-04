package cli

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"toa/internal/config"
	"toa/internal/i18n"
)

var formatVerb = regexp.MustCompile(`%[-+# 0]*\d*(?:\.\d+)?[a-zA-Z%]`)

// TestCatalogsAreComplete keeps translations in step: every language has every
// key, no text is empty, and format verbs match English so arguments line up.
func TestCatalogsAreComplete(t *testing.T) {
	for lang, catalog := range catalogs {
		if len(catalog) != int(msgCount) {
			t.Errorf("%s catalog has %d entries, want %d", lang, len(catalog), msgCount)
		}
		for key := msgNone; key < msgCount; key++ {
			text, ok := catalog[key]
			if !ok {
				t.Errorf("%s catalog is missing key %d", lang, key)
				continue
			}
			if key != msgNone && text == "" {
				t.Errorf("%s catalog has empty text for key %d", lang, key)
			}
			got, want := formatVerb.FindAllString(text, -1), formatVerb.FindAllString(catalogEN[key], -1)
			if !slices.Equal(got, want) {
				t.Errorf("%s key %d uses verbs %v, want %v as in English: %q", lang, key, got, want, text)
			}
		}
	}
}

func TestResolveLang(t *testing.T) {
	detectVI := func() i18n.Lang { return i18n.Vietnamese }
	tests := []struct {
		name       string
		env        string
		configured string
		want       i18n.Lang
		wantSource langSource
	}{
		{"system", "", "", i18n.Vietnamese, sourceSystem},
		{"saved choice beats system", "", "en", i18n.English, sourceConfig},
		{"environment beats saved choice", "vi_VN.UTF-8", "en", i18n.Vietnamese, sourceEnv},
		{"unknown values are ignored", "fr", "xx", i18n.Vietnamese, sourceSystem},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, source := resolveLang(tt.env, tt.configured, detectVI)
			if got != tt.want || source != tt.wantSource {
				t.Errorf("resolveLang(%q, %q) = %q, %v; want %q, %v", tt.env, tt.configured, got, source, tt.want, tt.wantSource)
			}
		})
	}
}

func TestVietnameseOutput(t *testing.T) {
	a, out := newTestApp(t, "")
	a.lang = i18n.Vietnamese
	login(t, a, "uuid-a", "alice@example.com", "refA")
	mustRun(t, a, "add")

	out.Reset()
	mustRun(t, a, "--help")
	mustRun(t, a, "ls", "-l")
	mustRun(t, a, "ls")
	for _, want := range []string{"CÁCH DÙNG", "LỆNH TÀI KHOẢN", "toa <tên>", "Giới hạn", "chưa có số liệu", "Tài khoản đang dùng", "1 tài khoản đã lưu:", "Tên", "Tuần"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("Vietnamese output is missing %q", want)
		}
	}

	err := a.Run(t.Context(), []string{"nobody"})
	if got := a.formatError(err); !strings.HasPrefix(got, `Không có profile "nobody"`) {
		t.Errorf("formatError() = %q, want the Vietnamese message", got)
	}
}

func TestLangCommand(t *testing.T) {
	a, out := newTestApp(t, "")

	mustRun(t, a, "lang", "vi")
	if a.lang != i18n.Vietnamese || !strings.Contains(out.String(), "Đã chuyển ngôn ngữ sang Tiếng Việt.") {
		t.Fatalf("after 'lang vi': lang = %q, output %q", a.lang, out.String())
	}
	if cfg, err := config.Load(a.configPath); err != nil || cfg.Language != "vi" {
		t.Errorf("saved config = %+v, %v; want language vi", cfg, err)
	}

	out.Reset()
	mustRun(t, a, "lang")
	if want := "Ngôn ngữ: Tiếng Việt (vi), đặt bằng 'toa lang'"; !strings.Contains(out.String(), want) {
		t.Errorf("'lang' output = %q, want %q", out.String(), want)
	}

	out.Reset()
	mustRun(t, a, "lang", "auto")
	if a.lang != i18n.English || !strings.Contains(out.String(), "follows the system: English") {
		t.Errorf("after 'lang auto': lang = %q, output %q", a.lang, out.String())
	}
}

func TestLangEnvironmentOverride(t *testing.T) {
	a, out := newTestApp(t, "")
	a.getenv = func(name string) string {
		if name == langEnv {
			return "en"
		}
		return ""
	}

	mustRun(t, a, "lang", "vi")
	if a.lang != i18n.English {
		t.Errorf("lang = %q, want en because TOA_LANG overrides the saved choice", a.lang)
	}
	if !strings.Contains(out.String(), "TOA_LANG=en overrides") {
		t.Errorf("output %q does not mention the override", out.String())
	}
}

func TestConfirmAcceptsVietnameseYes(t *testing.T) {
	for _, answer := range []string{"y", "Yes", "c", "có"} {
		a, _ := newTestApp(t, answer+"\n")
		if !a.confirm("? ") {
			t.Errorf("confirm(%q) = false, want true", answer)
		}
	}
}
