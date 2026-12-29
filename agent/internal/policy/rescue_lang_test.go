package policy

import (
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"homelab-agent/internal/safeops"
)

func TestRescuePageFollowsBrowserLanguage(t *testing.T) {
	type page struct {
		Alive, Error bool
		Change       safeops.Pending
		Ctl          View
	}
	han := regexp.MustCompile(`\p{Han}`)
	for _, tc := range []struct {
		accept string
		lang   string
	}{{"", "zh"}, {"zh-CN,zh;q=0.9,en;q=0.8", "zh"}, {"zh-TW", "zh"}, {"*", "zh"}, {"en-US,en;q=0.9,zh;q=0.5", "en"}, {"de", "en"},
		{"en;q=0, zh-CN;q=1", "zh"}, {"zh-CN;q=0.2, en;q=1", "en"}, {"en;q=0.5, *;q=0.1", "en"}, {"*, en;q=0.5", "zh"}, {"zh;q=0, *", "en"}, {"en;q=x", "en"}, {"fr ; q=0.3 , zh-TW ; q=0.8", "zh"}, {"fr, zh;q=0.8, en;q=0", "zh"}, {"zh-Hans, en;q=0.8, zh;q=0", "zh"}, {"en-GB, zh;q=0.8, en;q=0", "en"},
		{"vi-VN,vi;q=0.9,en;q=0.8", "vi"}, {"vi", "vi"}, {"vi;q=0.2, en;q=1", "en"}, {"fr, vi;q=0.8, en;q=0", "zh"}} {
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("Accept-Language", tc.accept)
		if got := rescueLang(r); got != tc.lang {
			t.Fatalf("%q lang = %v", tc.accept, got)
		}
	}
	for _, change := range []safeops.Pending{{}, {ID: "a", Name: "sqm"}, {ID: "a", Name: "sqm", Ready: true}, {ID: "a", Manual: true}, {ID: "a", Name: "sqm", Restoring: true}} {
		for _, broken := range []bool{false, true} {
			for _, ctl := range []View{{}, {Limits: 2, Note: UnsavedLift}, {Unknown: true}} {
				var en, zh, vi strings.Builder
				data := page{Error: broken, Change: change, Ctl: ctl}
				if err := rescuePages["en"].Execute(&en, data); err != nil {
					t.Fatal(err)
				}
				if err := rescuePages["zh"].Execute(&zh, data); err != nil {
					t.Fatal(err)
				}
				if err := rescuePages["vi"].Execute(&vi, data); err != nil {
					t.Fatal(err)
				}
				if han.MatchString(en.String()) || !strings.Contains(en.String(), `lang="en"`) {
					t.Fatalf("Chinese left on the English page:\n%s", en.String())
				}
				if han.MatchString(vi.String()) || !strings.Contains(vi.String(), `lang="vi"`) {
					t.Fatalf("Chinese left on the Vietnamese page:\n%s", vi.String())
				}
				if !strings.Contains(zh.String(), "HomeLab 恢复") {
					t.Fatal("Chinese page changed")
				}
			}
		}
	}
	for zh, en := range rescueNotes {
		if !han.MatchString(zh) || han.MatchString(en) {
			t.Fatalf("bad note %q: %q", zh, en)
		}
	}
	for zh, vi := range rescueNotesVi {
		if !han.MatchString(zh) || han.MatchString(vi) {
			t.Fatalf("bad note %q: %q", zh, vi)
		}
		if _, ok := rescueNotes[zh]; !ok {
			t.Fatalf("note %q has no English version", zh)
		}
	}
	if len(rescueNotesVi) != len(rescueNotes) {
		t.Fatal("Vietnamese rescue notes must cover the English ones")
	}
}
