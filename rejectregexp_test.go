package urlpattern_test

import (
	"encoding/json"
	"errors"
	"os"
	"testing"

	"github.com/dunglas/go-urlpattern"
)

func TestRejectRegexpGroups(t *testing.T) {
	t.Parallel()

	opts := &urlpattern.Options{RejectRegexpGroups: true}
	pathname := `/items/(\d+)`

	for _, tc := range []struct {
		name string
		new  func() (*urlpattern.URLPattern, error)
	}{
		{"pathname", func() (*urlpattern.URLPattern, error) {
			return urlpattern.New("https://example.com/items/(\\d+)", "", opts)
		}},
		{"protocol", func() (*urlpattern.URLPattern, error) { return urlpattern.New("(https?)://example.com/*", "", opts) }},
		{"hostname", func() (*urlpattern.URLPattern, error) {
			return urlpattern.New("https://(foo|bar).example.com/*", "", opts)
		}},
		{"init", func() (*urlpattern.URLPattern, error) {
			return (&urlpattern.URLPatternInit{Pathname: &pathname}).New(opts)
		}},
	} {
		if _, err := tc.new(); !errors.Is(err, urlpattern.ErrRegexpGroup) {
			t.Errorf("%s: want ErrRegexpGroup, got %v", tc.name, err)
		}
	}

	// The spec turns these groups into wildcards.
	for pattern, input := range map[string]string{
		"https://example.com/books/:id/(.*)":  "https://example.com/books/42/x",
		`https://example.com/books/([^\/]+?)`: "https://example.com/books/42",
	} {
		u, err := urlpattern.New(pattern, "", opts)
		if err != nil {
			t.Fatalf("%s: %v", pattern, err)
		}

		if !u.Test(input, "") {
			t.Errorf("%s: want a match for %s", pattern, input)
		}
	}
}

func TestRejectRegexpGroupsWPT(t *testing.T) {
	t.Parallel()

	content, err := os.ReadFile("testdata/urlpatterntestdata.json")
	if err != nil {
		t.Fatal(err)
	}

	var data []Entry
	if err := json.Unmarshal(content, &data); err != nil {
		t.Fatal(err)
	}

	for i := range data {
		p, err := newPattern(t, &data[i], urlpattern.Options{})
		_, rerr := newPattern(t, &data[i], urlpattern.Options{RejectRegexpGroups: true})

		if err != nil {
			if rerr == nil {
				t.Errorf("%d: invalid pattern accepted with RejectRegexpGroups: %#v", i, data[i].Pattern)
			}

			continue
		}

		// The option refuses exactly the valid patterns that have regexp groups.
		if p.HasRegexpGroups() {
			if !errors.Is(rerr, urlpattern.ErrRegexpGroup) {
				t.Errorf("%d: want ErrRegexpGroup, got %v: %#v", i, rerr, data[i].Pattern)
			}
		} else if rerr != nil {
			t.Errorf("%d: group-free pattern refused: %v: %#v", i, rerr, data[i].Pattern)
		}
	}
}
