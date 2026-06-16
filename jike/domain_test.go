package jike

import (
	"strings"
	"testing"

	"github.com/tamnd/any-cli/kit"
)

func TestDomainInfo(t *testing.T) {
	info := Domain{}.Info()
	if info.Scheme != "jike" {
		t.Errorf("Scheme = %q, want jike", info.Scheme)
	}
	if len(info.Hosts) == 0 {
		t.Error("Hosts should not be empty")
	}
	if info.Identity.Binary != "jike" {
		t.Errorf("Binary = %q, want jike", info.Identity.Binary)
	}
}

func TestClassify(t *testing.T) {
	cases := []struct {
		in      string
		wantTyp string
		wantID  string
		wantErr bool
	}{
		{"https://web.okjike.com/u/82D23B32-CF36-4C59-AD6F-D05E3552CBF1", "user", "82D23B32-CF36-4C59-AD6F-D05E3552CBF1", false},
		{"https://web.okjike.com/originalPost/abc123def456", "post", "abc123def456", false},
		{"https://web.okjike.com/topic/TopicID123", "topic", "TopicID123", false},
		{"82D23B32-CF36-4C59-AD6F-D05E3552CBF1", "post", "82D23B32-CF36-4C59-AD6F-D05E3552CBF1", false},
		{"", "", "", true},
		{"ab", "", "", true}, // too short to be a valid ID
	}
	for _, tc := range cases {
		typ, id, err := Domain{}.Classify(tc.in)
		if tc.wantErr {
			if err == nil {
				t.Errorf("Classify(%q) expected error, got (%q,%q)", tc.in, typ, id)
			}
			continue
		}
		if err != nil {
			t.Errorf("Classify(%q) error = %v", tc.in, err)
			continue
		}
		if typ != tc.wantTyp || id != tc.wantID {
			t.Errorf("Classify(%q) = (%q,%q), want (%q,%q)", tc.in, typ, id, tc.wantTyp, tc.wantID)
		}
	}
}

func TestLocate(t *testing.T) {
	cases := []struct {
		typ     string
		id      string
		want    string
		wantErr bool
	}{
		{"user", "user-123", "https://web.okjike.com/u/user-123", false},
		{"post", "post-456", "https://web.okjike.com/originalPost/post-456", false},
		{"topic", "topic-789", "https://web.okjike.com/topic/topic-789", false},
		{"bogus", "x", "", true},
	}
	for _, tc := range cases {
		got, err := Domain{}.Locate(tc.typ, tc.id)
		if tc.wantErr {
			if err == nil {
				t.Errorf("Locate(%q,%q) expected error", tc.typ, tc.id)
			}
			continue
		}
		if err != nil {
			t.Errorf("Locate(%q,%q) error = %v", tc.typ, tc.id, err)
			continue
		}
		if got != tc.want {
			t.Errorf("Locate(%q,%q) = %q, want %q", tc.typ, tc.id, got, tc.want)
		}
	}
}

func TestHostWiring(t *testing.T) {
	h, err := kit.Open()
	if err != nil {
		t.Fatal(err)
	}
	got, err := h.ResolveOn("jike", "https://web.okjike.com/originalPost/abc123def456")
	if err != nil {
		t.Fatalf("ResolveOn: %v", err)
	}
	if !strings.Contains(got.String(), "jike://post/") {
		t.Errorf("ResolveOn = %q, want jike://post/...", got.String())
	}
}
