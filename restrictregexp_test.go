package urlpattern_test

import (
	"encoding/json"
	"errors"
	"os"
	"testing"

	"github.com/dunglas/go-urlpattern"
)

func TestRestrictRegexpGroups(t *testing.T) {
	t.Parallel()

	opts := &urlpattern.Options{RestrictRegexpGroups: true}

	for _, g := range []string{
		`\d+`, `news|alerts`, `[0-9a-f]{8}`, `\d{4}`, `.{16,}`, `[^/]+`, `(?:a|b)+`, `[a-z0-9-]+`, `\w*?`,
	} {
		if _, err := urlpattern.New("https://example.com/items/("+g+")", "", opts); err != nil {
			t.Errorf("(%s): %v", g, err)
		}
	}

	for _, g := range []string{
		`\d{17}`, `\d{2,4}`, `\pL+`, `[^\PL]`, `(?i)a`, `\x{e9}`, `[\x{e9}]`, `(?:a{2}){2}`, `(?:a+){2}`, `^a`, `\ba`,
	} {
		if _, err := urlpattern.New("https://example.com/items/("+g+")", "", opts); !errors.Is(err, urlpattern.ErrRegexpGroup) {
			t.Errorf("(%s): want ErrRegexpGroup, got %v", g, err)
		}
	}

	// The constructor string compiles the protocol early.
	if _, err := urlpattern.New(`(\pL+)://example.com/*`, "", opts); !errors.Is(err, urlpattern.ErrRegexpGroup) {
		t.Errorf("protocol: want ErrRegexpGroup, got %v", err)
	}

	// RejectRegexpGroups wins.
	if _, err := urlpattern.New(`https://example.com/items/(\d+)`, "", &urlpattern.Options{RejectRegexpGroups: true, RestrictRegexpGroups: true}); !errors.Is(err, urlpattern.ErrRegexpGroup) {
		t.Errorf("both options: want ErrRegexpGroup, got %v", err)
	}

	u, err := urlpattern.New(`https://example.com/items/:id(\d{4})`, "", opts)
	if err != nil {
		t.Fatal(err)
	}

	if !u.Test("https://example.com/items/2026", "") || u.Test("https://example.com/items/26", "") {
		t.Error("restricted groups still constrain matches")
	}
}

func TestRestrictRegexpGroupsWPT(t *testing.T) {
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
		_, err := newPattern(t, &data[i], urlpattern.Options{})
		_, rerr := newPattern(t, &data[i], urlpattern.Options{RestrictRegexpGroups: true})

		if err != nil {
			if rerr == nil {
				t.Errorf("%d: invalid pattern accepted with RestrictRegexpGroups: %#v", i, data[i].Pattern)
			}

			continue
		}

		// Every valid WPT pattern stays within the restricted syntax.
		if rerr != nil {
			t.Errorf("%d: refused: %v: %#v", i, rerr, data[i].Pattern)
		}
	}
}
