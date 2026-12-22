package core

import "testing"

func TestParseLatestReleaseTag(t *testing.T) {
	cases := []struct {
		name string
		body string
		want string
	}{
		{"tag", `{"tag_name":"v1.4.10"}`, "v1.4.10"},
		{"trimmed", `{"tag_name":"  v1.4.11  "}`, "v1.4.11"},
	}
	for _, c := range cases {
		got, err := parseLatestReleaseTag([]byte(c.body))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got != c.want {
			t.Fatalf("%s: tag = %q, want %q", c.name, got, c.want)
		}
	}
	if _, err := parseLatestReleaseTag([]byte(`{"tag_name":""}`)); err == nil {
		t.Fatal("empty tag_name should fail")
	}
	if _, err := parseLatestReleaseTag([]byte(`not json`)); err == nil {
		t.Fatal("invalid JSON should fail")
	}
}
