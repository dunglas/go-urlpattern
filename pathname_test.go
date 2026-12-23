package urlpattern_test

import (
	"testing"

	"github.com/dunglas/go-urlpattern"
)

func TestPathnameDotSegments(t *testing.T) {
	t.Parallel()

	for _, p := range []string{"https://example.com/*a/..", "https://example.com/:x{a/..}", "https://example.com/{a/..}?", "https://example.com/*a/../.."} {
		if _, err := urlpattern.New(p, "", nil); err != nil {
			t.Errorf("%s: %v", p, err)
		}
	}

	u, err := urlpattern.New("https://example.com/*", "", nil)
	if err != nil {
		t.Fatal(err)
	}

	pathname := "a/.."
	init := &urlpattern.URLPatternInit{Pathname: &pathname}

	if u.TestInit(init) || u.ExecInit(init) != nil {
		t.Error("an init without a hostname must not match")
	}
}

func TestPathnameDotSegmentsRoundTrip(t *testing.T) {
	t.Parallel()

	const input = "https://example.com/ab"

	protocol, hostname := "https", "example.com"

	for _, p := range []string{
		"https://example.com/:x{a/..}(b)",
		"https://example.com/:x{a/../b}(b)",
		"https://example.com/:x{a/..}?(b)",
		"https://example.com/:x{a/..}*",
		"https://example.com/(a){a/..}:x",
	} {
		u, err := urlpattern.New(p, "", nil)
		if err != nil {
			t.Errorf("%s: %v", p, err)

			continue
		}

		pathname := u.Pathname()

		r, err := (&urlpattern.URLPatternInit{Protocol: &protocol, Hostname: &hostname, Pathname: &pathname}).New(nil)
		if err != nil {
			t.Errorf("%s: recompiling %s: %v", p, pathname, err)

			continue
		}

		if !u.Test(input, "") || !r.Test(input, "") {
			t.Errorf("%s: %s must match before and after recompiling %s", p, input, pathname)
		}
	}
}
