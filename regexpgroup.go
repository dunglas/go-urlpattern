package urlpattern

import (
	"errors"
	"fmt"
	"regexp/syntax"
	"unicode"
	"unicode/utf8"
)

// ErrRegexpGroup reports a regexp group refused by [Options.RejectRegexpGroups]
// or [Options.Untrusted].
var ErrRegexpGroup = errors.New("regexp groups are not allowed")

// maxRegexpGroupRepeat bounds counted repetitions in restricted regexp groups.
const maxRegexpGroupRepeat = 16

type regexpGroupPolicy uint8

const (
	allowRegexpGroups regexpGroupPolicy = iota
	restrictRegexpGroups
	rejectRegexpGroups
)

func (o *Options) regexpGroups() regexpGroupPolicy {
	switch {
	case o == nil:
		return allowRegexpGroups
	case o.RejectRegexpGroups:
		return rejectRegexpGroups
	case o.Untrusted:
		return restrictRegexpGroups
	default:
		return allowRegexpGroups
	}
}

func (g regexpGroupPolicy) check(expr string) error {
	switch g {
	case rejectRegexpGroups:
		return ErrRegexpGroup
	case restrictRegexpGroups:
		re, err := syntax.Parse(expr, syntax.Perl)
		if err != nil {
			return err
		}

		if reason := restrictedRegexpViolation(re, false); reason != "" {
			return fmt.Errorf("%w: %s", ErrRegexpGroup, reason)
		}
	case allowRegexpGroups:
	}

	return nil
}

// restrictedRegexpViolation keeps compiled size and matching time linear in the
// length of the group: no construct expands more than maxRegexpGroupRepeat
// times, and ASCII-only classes keep one-pass tables small.
func restrictedRegexpViolation(re *syntax.Regexp, inCountedRepeat bool) string {
	if re.Flags&syntax.FoldCase != 0 {
		return "case folding"
	}

	switch re.Op {
	case syntax.OpLiteral:
		for _, r := range re.Rune {
			if r >= utf8.RuneSelf {
				return "a non-ASCII character"
			}
		}
	case syntax.OpCharClass:
		// Allow ASCII classes and negated ASCII classes (whose final range ends at unicode.MaxRune).
		for i := 0; i < len(re.Rune); i += 2 {
			lo, hi := re.Rune[i], re.Rune[i+1]
			if i+2 == len(re.Rune) && hi == unicode.MaxRune && lo <= utf8.RuneSelf {
				continue
			}

			if lo >= utf8.RuneSelf || hi >= utf8.RuneSelf {
				return "a non-ASCII class"
			}
		}
	case syntax.OpAnyCharNotNL:
	case syntax.OpEmptyMatch:
		if inCountedRepeat {
			return "an empty match inside a counted repetition"
		}
	case syntax.OpStar, syntax.OpPlus, syntax.OpQuest:
		if inCountedRepeat {
			return "a repetition inside a counted repetition"
		}
	case syntax.OpRepeat:
		switch {
		case inCountedRepeat:
			return "a counted repetition inside a counted repetition"
		case re.Min > maxRegexpGroupRepeat:
			return fmt.Sprintf("a counted repetition above %d", maxRegexpGroupRepeat)
		case re.Max != re.Min && re.Max != -1:
			// x{n,m} nests m-n optional copies, all of which can be active at once.
			return "a counted repetition with a maximum"
		}

		inCountedRepeat = true
	case syntax.OpConcat, syntax.OpCapture:
	case syntax.OpAlternate:
		if inCountedRepeat {
			return "an alternation inside a counted repetition"
		}
	default:
		return fmt.Sprintf("unsupported syntax %q", re.String())
	}

	for _, sub := range re.Sub {
		if reason := restrictedRegexpViolation(sub, inCountedRepeat); reason != "" {
			return reason
		}
	}

	return ""
}
