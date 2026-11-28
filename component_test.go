package urlpattern

import (
	"slices"
	"testing"
)

func TestFullWildcardShortcut(t *testing.T) {
	t.Parallel()

	for _, o := range []options{{}, {ignoreCase: true}} {
		c, err := compileComponent("*", func(s string) (string, error) { return s, nil }, o, maxSizeUnlimited)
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
