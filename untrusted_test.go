package urlpattern_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/dunglas/go-urlpattern"
)

func TestUntrustedRegexpGroups(t *testing.T) {
	t.Parallel()

	opts := &urlpattern.Options{Untrusted: true}

	for _, g := range []string{
		`\d+`, `news|alerts`, `[0-9a-f]{8}`, `\d{4}`, `.{16,}`, `[^/]+`, `(?:a|b)+`, `(?:a|b){8}`, `[a-z0-9-]+`, `\w*?`, `[^\x00-\x7f]`, `(?<x>a)`,
		`\x{e9}`, `[\x{e9}]`, `[a-\x{e9}]`, `[\x{80}-\x{81}]`, `[[:alpha:]]+`, `[!#%'+\-/13579;=?ACEGIKMOQSUWY_acegikmoqsuwy}]{16}`,
		`\\Q`, `[\\Q]`,
	} {
		if _, err := urlpattern.New("https://example.com/items/("+g+")", "", opts); err != nil {
			t.Errorf("(%s): %v", g, err)
		}
	}

	for _, g := range []string{
		`\d{17}`, `\d{2,4}`, `\pL+`, `[^\PL]`, `\p{Greek}`, `(?i)a`, `(?:a{2}){2}`, `(?:a+){2}`, `(?:a|){16}`, `(?:.|){16}`, `(?:a|b|){2}`, `(?:foo|bar){2}`, `^a`, `\ba`,
		`\Q`, `a\Q`, `\Qa\E`, `\\\Q`,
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
	if _, err := urlpattern.New(`https://example.com/items/(\d+)`, "", &urlpattern.Options{RejectRegexpGroups: true, Untrusted: true}); !errors.Is(err, urlpattern.ErrRegexpGroup) {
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

func TestUntrustedRegexpGroupsJoined(t *testing.T) {
	t.Parallel()

	opts := &urlpattern.Options{Untrusted: true}

	for _, x := range []string{`(?i)a`, `\w{1000}`, strings.Repeat(`(?:.?){1000}`, 336)} {
		// Each group is harmless alone, but the quote opened by the first ends in the second.
		if _, err := urlpattern.New(`https://example.com/{}(\Q)([\\E|(?:`+x+`)])`, "", opts); !errors.Is(err, urlpattern.ErrRegexpGroup) {
			t.Errorf("%.20s: want ErrRegexpGroup, got %v", x, err)
		}
	}
}

func TestUntrustedLength(t *testing.T) {
	t.Parallel()

	opts := &urlpattern.Options{Untrusted: true}
	prefix := "https://example.com/"

	if _, err := urlpattern.New(prefix+strings.Repeat("a", urlpattern.MaxUntrustedLength-len(prefix)), "", opts); err != nil {
		t.Errorf("pattern of the maximum length: %v", err)
	}

	if _, err := urlpattern.New(prefix+strings.Repeat("a", urlpattern.MaxUntrustedLength-len(prefix)+1), "", opts); !errors.Is(err, urlpattern.ErrPatternTooLong) {
		t.Errorf("want ErrPatternTooLong, got %v", err)
	}

	// The components of an init share the limit.
	half := "/" + strings.Repeat("a", urlpattern.MaxUntrustedLength/2)
	if _, err := (&urlpattern.URLPatternInit{Pathname: &half, Search: &half}).New(opts); !errors.Is(err, urlpattern.ErrPatternTooLong) {
		t.Errorf("init: want ErrPatternTooLong, got %v", err)
	}

	if _, err := urlpattern.New("/"+strings.Repeat("a", urlpattern.MaxUntrustedLength-1), "https://example.com/.well-known/mercure", opts); err != nil {
		t.Errorf("maximum-length relative pattern with base URL: %v", err)
	}

	longBase := "https://example.com/" + strings.Repeat("a", urlpattern.MaxUntrustedLength)
	if _, err := urlpattern.New("/foo", longBase, opts); !errors.Is(err, urlpattern.ErrPatternTooLong) {
		t.Errorf("long base URL: want ErrPatternTooLong, got %v", err)
	}

	pathname := "/foo"
	if _, err := (&urlpattern.URLPatternInit{Pathname: &pathname, BaseURL: &longBase}).New(opts); !errors.Is(err, urlpattern.ErrPatternTooLong) {
		t.Errorf("init long base URL: want ErrPatternTooLong, got %v", err)
	}

	if _, err := urlpattern.New(prefix+strings.Repeat("a", urlpattern.MaxUntrustedLength), "", nil); err != nil {
		t.Errorf("trusted patterns have no limit: %v", err)
	}
}

func TestUntrustedRegexpGroupsWPT(t *testing.T) {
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
		_, rerr := newPattern(t, &data[i], urlpattern.Options{Untrusted: true})

		if err != nil {
			if rerr == nil {
				t.Errorf("%d: invalid pattern accepted with Untrusted: %#v", i, data[i].Pattern)
			}

			continue
		}

		// Every valid WPT pattern stays within the restricted syntax.
		if rerr != nil {
			t.Errorf("%d: refused: %v: %#v", i, rerr, data[i].Pattern)
		}
	}
}

func TestUntrustedGroupCount(t *testing.T) {
	t.Parallel()

	opts := &urlpattern.Options{Untrusted: true}

	var captures strings.Builder
	for i := range 32 {
		fmt.Fprintf(&captures, "(?<g%d>a)", i)
	}

	for _, p := range []string{
		"https://example.com/" + strings.Repeat("{*}", 33),
		"https://example.com/" + strings.Repeat(`(\d)`, 33),
		"https://example.com/(" + captures.String() + ")",
		strings.Repeat("{*}", 33) + "://example.com/",
	} {
		if _, err := urlpattern.New(p, "", opts); !errors.Is(err, urlpattern.ErrTooManyGroups) {
			t.Errorf("%.40s: want ErrTooManyGroups, got %v", p, err)
		}

		if _, err := urlpattern.New(p, "", nil); err != nil {
			t.Errorf("%.40s: trusted patterns have no limit: %v", p, err)
		}
	}

	both := &urlpattern.Options{RejectRegexpGroups: true, Untrusted: true}
	if _, err := urlpattern.New("https://example.com/"+strings.Repeat("{*}", 33), "", both); !errors.Is(err, urlpattern.ErrTooManyGroups) {
		t.Errorf("both options: want ErrTooManyGroups, got %v", err)
	}

	if _, err := urlpattern.New("https://example.com/"+strings.Repeat("{*}", 32), "", opts); err != nil {
		t.Errorf("maximum number of groups: %v", err)
	}
}

func TestUntrustedGroupCountMemory(t *testing.T) {
	// Not parallel: it reads the global allocation counters.
	proto := strings.Repeat("{*}", 1300)

	for _, opts := range []*urlpattern.Options{{Untrusted: true}, {Untrusted: true, RejectRegexpGroups: true}} {
		for name, create := range map[string]func() error{
			"New":  func() error { _, err := urlpattern.New(proto+":", "", opts); return err },
			"Init": func() error { _, err := (&urlpattern.URLPatternInit{Protocol: &proto}).New(opts); return err },
		} {
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)

			err := create()

			runtime.ReadMemStats(&after)

			if !errors.Is(err, urlpattern.ErrTooManyGroups) {
				t.Errorf("%s: want ErrTooManyGroups, got %v", name, err)
			}

			if n := after.TotalAlloc - before.TotalAlloc; n > 16<<20 {
				t.Errorf("%s: %d MB allocated to refuse a pattern", name, n>>20)
			}
		}
	}
}
