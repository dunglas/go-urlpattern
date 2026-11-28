package urlpattern

import (
	"regexp/syntax"
	"unicode"
	"unsafe"
)

const (
	// The Regexp and Prog structs, measured on Go 1.27.
	regexpOverhead  = 512
	instSize        = int(unsafe.Sizeof(syntax.Inst{}))
	onePassInstSize = instSize + int(unsafe.Sizeof([]uint32(nil)))
	runeSize        = int(unsafe.Sizeof(rune(0)))
	nextSize        = int(unsafe.Sizeof(uint32(0)))
	stringSize      = int(unsafe.Sizeof(""))
	// regexp builds one-pass programs only below this many instructions.
	maxOnePassInsts = 1000

	// Far above any realistic pattern, below what Go's own limits let through.
	defaultMaxSize = 16 << 20
)

// componentSize estimates the bytes a component retains besides its regexp.
func componentSize(patternString string, nameList []string) int {
	return int(unsafe.Sizeof(component{})) + len(patternString) + namesSize(nameList)
}

func namesSize(names []string) int {
	size := len(names) * stringSize
	for _, n := range names {
		size += len(n)
	}

	return size
}

type regexpStats struct {
	size, numInst int
}

// measureRegexp estimates the cost of regexp.Compile(expr) without compiling it.
// Past maxSize, it stops at a lower bound that already exceeds it.
func measureRegexp(expr string, maxSize int) (regexpStats, error) {
	re, err := syntax.Parse(expr, syntax.Perl)
	if err != nil {
		return regexpStats{}, err
	}

	// Simplifying and compiling expand repeats, so check their output size first.
	if n := progSize(re); n > maxSize/instSize {
		return regexpStats{n * instSize, n}, nil
	}

	prog, err := syntax.Compile(re.Simplify())
	if err != nil {
		return regexpStats{}, err
	}

	size := regexpOverhead + len(expr) + len(prog.Inst)*instSize + namesSize(re.CapNames())
	for i := range prog.Inst {
		size += len(prog.Inst[i].Rune) * runeSize
	}

	// Generated regexps are anchored, so regexp tries to make them one-pass, and
	// failing that, may have allocated the tables up to the failure.
	if len(prog.Inst) < maxOnePassInsts {
		size += len(prog.Inst)*onePassInstSize + onePassTablesSize(prog)
	}

	return regexpStats{size, len(prog.Inst)}, nil
}

// progSize estimates the number of instructions syntax.Compile emits for re once simplified.
func progSize(re *syntax.Regexp) int {
	var sub int
	for _, s := range re.Sub {
		sub += progSize(s)
	}

	switch re.Op {
	case syntax.OpLiteral:
		return len(re.Rune)
	case syntax.OpCapture:
		return sub + 2
	case syntax.OpAlternate:
		return sub + len(re.Sub) - 1
	case syntax.OpStar, syntax.OpPlus, syntax.OpQuest:
		return sub + 1
	case syntax.OpRepeat:
		if re.Max < 0 {
			return max(re.Min, 1)*sub + 1
		}

		return re.Max*sub + re.Max - re.Min
	case syntax.OpConcat:
		return sub
	default:
		return 1
	}
}

// onePassTablesSize follows regexp's makeOnePass, where every instruction keeps
// its own copy of the rune ranges it dispatches on, merged across alternations.
func onePassTablesSize(prog *syntax.Prog) int {
	const (
		unvisited = iota
		visiting
		visited
	)

	state := make([]uint8, len(prog.Inst))
	runes := make([]int, len(prog.Inst))

	var visit func(pc uint32) int
	visit = func(pc uint32) int {
		switch state[pc] {
		case visiting:
			return 0
		case visited:
			return runes[pc]
		}

		state[pc] = visiting

		var n int

		switch inst := &prog.Inst[pc]; inst.Op {
		case syntax.InstAlt, syntax.InstAltMatch:
			n = visit(inst.Out) + visit(inst.Arg)
		case syntax.InstCapture, syntax.InstNop, syntax.InstEmptyWidth:
			n = visit(inst.Out)
		case syntax.InstRune:
			n = len(inst.Rune)
			if n == 1 && syntax.Flags(inst.Arg)&syntax.FoldCase != 0 {
				n = foldRunes(inst.Rune[0])
			}
		case syntax.InstRune1:
			n = 2
			if syntax.Flags(inst.Arg)&syntax.FoldCase != 0 {
				n = foldRunes(inst.Rune[0])
			}
		case syntax.InstRuneAny:
			n = 2
		case syntax.InstRuneAnyNotNL:
			n = 4
		case syntax.InstMatch, syntax.InstFail:
		}

		state[pc], runes[pc] = visited, n

		return n
	}

	var size int
	for pc := range prog.Inst {
		n := visit(uint32(pc))
		size += n*runeSize + (n/2+1)*nextSize
	}

	return size
}

// foldRunes returns the length of the range list matching r and its case folds.
func foldRunes(r rune) int {
	n := 2
	for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
		n += 2
	}

	return n
}
