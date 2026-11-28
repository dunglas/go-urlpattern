package urlpattern

import (
	"slices"
	"strings"
	"testing"
	"unsafe"
)

func TestFullWildcardShortcut(t *testing.T) {
	t.Parallel()

	for _, o := range []options{{}, {ignoreCase: true}} {
		c, err := compileComponent("*", func(s string) (string, error) { return s, nil }, o, defaultMaxSize)
		if err != nil {
			t.Fatal(err)
		}

		if !c.matchesAll {
			t.Fatal("the full wildcard takes the shortcut")
		}

		for _, s := range []string{"", "a", "/a%0Ab", "\xff"} {
			if got, want := c.matchString(s), c.regularExpression.MatchString(s); got != want {
				t.Errorf("matchString(%q) = %t, want %t", s, got, want)
			}

			if got, want := c.findStringSubmatch(s), c.regularExpression.FindStringSubmatch(s); !slices.Equal(got, want) {
				t.Errorf("findStringSubmatch(%q) = %q, want %q", s, got, want)
			}
		}
	}
}

func TestNamesDoNotKeepTheInputAlive(t *testing.T) {
	t.Parallel()

	input := strings.Repeat("x", 1<<20) + "/:a/:b"

	c, err := compileComponent(input[1<<20:], func(s string) (string, error) { return s, nil }, options{delimiterCodePoint: '/', prefixCodePoint: '/'}, defaultMaxSize)
	if err != nil {
		t.Fatal(err)
	}

	start := uintptr(unsafe.Pointer(unsafe.StringData(input)))
	for _, name := range c.groupNameList {
		if p := uintptr(unsafe.Pointer(unsafe.StringData(name))); p >= start && p < start+uintptr(len(input)) {
			t.Errorf("name %q points into the input", name)
		}
	}

	if !slices.Equal(c.groupNameList, []string{"a", "b"}) {
		t.Errorf("names = %q", c.groupNameList)
	}
}
