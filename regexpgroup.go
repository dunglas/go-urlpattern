package urlpattern

import (
	"errors"
	"fmt"
	"regexp/syntax"
)

// ErrRegexpGroup reports a regexp group refused by [Options.RejectRegexpGroups]
// or [Options.Untrusted].
var ErrRegexpGroup = errors.New("regexp groups are not allowed")

// maxRegexpGroupRepeat bounds counted repetitions in restricted regexp groups.
const maxRegexpGroupRepeat = 16

// maxUntrustedGroups bounds the groups of a component: [URLPattern.Exec] copies
// every capture for each active state, so its cost is their product.
const maxUntrustedGroups = 32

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

func (o *Options) componentOptions() options {
	opts := options{regexpGroups: o.regexpGroups()}
	if o != nil && o.Untrusted {
		opts.maxGroups = maxUntrustedGroups
	}

	return opts
}

func (g regexpGroupPolicy) check(expr string) error {
	switch g {
	case rejectRegexpGroups:
		return ErrRegexpGroup
	case restrictRegexpGroups:
		// An unclosed \Q would quote the text that follows the group once joined.
		if hasQuote(expr) {
			return fmt.Errorf("%w: a \\Q quote", ErrRegexpGroup)
		}

		// Unicode classes such as \pL span hundreds of ranges in a few bytes.
		re, err := syntax.Parse(expr, syntax.Perl&^syntax.UnicodeGroups)
		if err != nil {
			if _, perr := syntax.Parse(expr, syntax.Perl); perr == nil {
				return fmt.Errorf("%w: a Unicode class", ErrRegexpGroup)
			}

			return err
		}

		if reason := restrictedRegexpViolation(re, false); reason != "" {
			return fmt.Errorf("%w: %s", ErrRegexpGroup, reason)
		}
	case allowRegexpGroups:
	}

	return nil
}

func hasQuote(expr string) bool {
	for i := 0; i+1 < len(expr); i++ {
		if expr[i] != '\\' {
			continue
		}

		i++
		if expr[i] == 'Q' {
			return true
		}
	}

	return false
}

// restrictedRegexpViolation keeps compiled size and matching time linear in the
// length of the group: no construct expands more than maxRegexpGroupRepeat
// times, and each range of a class takes at least a byte of the group.
func restrictedRegexpViolation(re *syntax.Regexp, inCountedRepeat bool) string {
	if re.Flags&syntax.FoldCase != 0 {
		return "case folding"
	}

	switch re.Op {
	case syntax.OpLiteral, syntax.OpAnyCharNotNL, syntax.OpCharClass:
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
