package urlpattern_test

import (
	"errors"
	"regexp/syntax"
	"runtime"
	"strings"
	"testing"

	"github.com/dunglas/go-urlpattern"
)

const (
	testBaseURL = "https://example.com"
	testMaxSize = 2 << 20
)

func isErrLarge(err error) bool {
	var se *syntax.Error

	return errors.As(err, &se) && se.Code == syntax.ErrLarge
}

func TestMaxSize(t *testing.T) {
	t.Parallel()

	for _, pattern := range []string{
		"/books/:id",
		`https://*.example.com:8443/users/:user/books/:book(\d+)/*?q=:q#:h`,
		`/:a(\pL+)/:b(\pL+)/:c(\pL+)/:d(\pL+)`,
		"/(" + strings.Repeat("a", 3900) + ")",
		"https://example.com/" + strings.Repeat("*", 4000) + "z",
	} {
		p, err := urlpattern.New(pattern, testBaseURL, &urlpattern.Options{MaxSize: testMaxSize})
		if err != nil {
			t.Fatalf("%.40q: %v", pattern, err)
		}

		size := p.Size()
		if size > testMaxSize {
			t.Errorf("%.40q: Size() = %d, over MaxSize", pattern, size)
		}

		byDefault, err := urlpattern.New(pattern, testBaseURL, nil)
		if err != nil {
			t.Fatal(err)
		}

		if byDefault.Size() != size || byDefault.NumInst() != p.NumInst() {
			t.Errorf("%.40q: with the default limit, Size() = %d and NumInst() = %d; want %d and %d", pattern, byDefault.Size(), byDefault.NumInst(), size, p.NumInst())
		}

		if _, err := urlpattern.New(pattern, testBaseURL, &urlpattern.Options{MaxSize: size}); err != nil {
			t.Errorf("%.40q: MaxSize = Size(): %v", pattern, err)
		}

		if _, err := urlpattern.New(pattern, testBaseURL, &urlpattern.Options{MaxSize: size - 1}); !isErrLarge(err) {
			t.Errorf("%.40q: MaxSize = Size() - 1: got %v, want ErrLarge", pattern, err)
		}
	}
}

func TestMaxSizeRejectsOnePassTables(t *testing.T) {
	t.Parallel()

	categories := []string{"Zl", "Zp", "Cs", "Cc", "Co", "Me", "Pc", "Zs", "Pf", "Lt", "Pi", "Nl", "Pd", "Cf", "Sc", "Sk", "Sm", "Nd", "No", "Pe", "Ps", "Lm", "Mc", "So", "Po", "Mn", "Lo", "Lu", "Ll", "Cn"}
	for i, c := range categories {
		categories[i] = `\p{` + c + `}x`
	}

	alternation := "(?:" + strings.Join(categories, "|") + ")"
	class := `[\pC\p{Ll}\p{Mn}\p{Ps}\p{Po}\p{Sm}]`

	// Each instruction consuming no input retains its own copy of the rune table that follows it.
	for _, pattern := range []string{
		"/(" + strings.Repeat("^", 890) + alternation + ")",
		"/(" + strings.Repeat(`\b`, 440) + alternation + ")",
		"/(" + strings.Repeat("x{0}", 200) + alternation + ")",
		`/(0(?:\A{30}){33}` + class + `)`,
		"/" + strings.Repeat(`(\A)`, 300) + "(" + class + ")",
		"(" + strings.Repeat("^", 890) + alternation + ")://example.com",
	} {
		if _, err := urlpattern.New(pattern, testBaseURL, &urlpattern.Options{MaxSize: testMaxSize}); !isErrLarge(err) {
			t.Errorf("%.40q: got %v, want ErrLarge", pattern, err)
		}
	}
}

func TestDefaultMaxSize(t *testing.T) {
	t.Parallel()

	// A 1 KB pattern retaining about 37 MB of one-pass tables.
	pattern := "/(" + strings.Repeat("^", 890) + "(?:" + strings.Repeat(`\p{Lu}x|\p{Ll}x|\p{Mn}x|\p{Nd}x|\p{Po}x|\p{So}x|`, 5) + `\p{Cn}x))`
	if _, err := urlpattern.New(pattern, testBaseURL, nil); !isErrLarge(err) {
		t.Errorf("got %v, want ErrLarge", err)
	}

	init := &urlpattern.URLPatternInit{Pathname: &pattern}
	if _, err := init.New(nil); !isErrLarge(err) {
		t.Errorf("URLPatternInit: got %v, want ErrLarge", err)
	}
}

func TestMaxSizeBoundsMeasurement(t *testing.T) {
	// Simplifying would expand the repeats to hundreds of thousands of instructions.
	for _, pattern := range []string{
		"/((?:" + strings.Repeat("a", 3000) + "){1000})",
		"/((?:" + strings.Repeat("x{0}", 300) + "){1000})",
	} {
		var before, after runtime.MemStats

		runtime.ReadMemStats(&before)
		_, err := urlpattern.New(pattern, testBaseURL, &urlpattern.Options{MaxSize: testMaxSize})
		runtime.ReadMemStats(&after)

		if !isErrLarge(err) {
			t.Fatalf("%.30q: got %v, want ErrLarge", pattern, err)
		}

		if allocated := after.TotalAlloc - before.TotalAlloc; allocated > 1<<20 {
			t.Errorf("%.30q: rejecting allocated %d bytes", pattern, allocated)
		}
	}
}

func TestSizeDoesNotOverflow(t *testing.T) {
	t.Parallel()

	// Each optional assertion reaches the same table through both branches.
	for _, n := range []int{30, 70} {
		p, err := urlpattern.New("/((?:"+strings.Repeat(`(?:\b)?`, n)+")a)", testBaseURL, nil)
		if err != nil {
			t.Fatalf("%d assertions: %v", n, err)
		}

		if size := p.Size(); size <= 0 || size > testMaxSize {
			t.Errorf("%d assertions: Size() = %d", n, size)
		}
	}
}

func TestNumInst(t *testing.T) {
	t.Parallel()

	small, err := urlpattern.New("/books/:id", testBaseURL, nil)
	if err != nil {
		t.Fatal(err)
	}

	// One group, but its loops keep up to 1000 matching threads alive per input byte.
	ambiguous, err := urlpattern.New("/("+strings.Repeat("a*", 1000)+")", testBaseURL, nil)
	if err != nil {
		t.Fatal(err)
	}

	if n := small.NumInst(); n == 0 || n > 100 {
		t.Errorf("NumInst() = %d for a simple pattern", n)
	}

	if n := ambiguous.NumInst(); n < 2000 {
		t.Errorf("NumInst() = %d, want at least 2000", n)
	}
}

// The estimate mirrors regexp internals that a Go release could change.
func TestSizeMatchesRetainedHeap(t *testing.T) {
	alternation := `(?:\p{Lu}x|\p{Ll}x|\p{Mn}x|\p{Nd}x|\p{Po}x)`

	for _, pattern := range []string{
		"/books/:id",
		`/books/([\pL\pN]+)`,
		"/" + strings.Repeat("*", 1000) + "z",
		"/(" + strings.Repeat("^", 300) + alternation + ")",
	} {
		p, err := urlpattern.New(pattern, testBaseURL, nil)
		if err != nil {
			t.Fatal(err)
		}

		// Enough copies to stand out from the noise of the heap.
		patterns := make([]*urlpattern.URLPattern, max(10, (4<<20)/p.Size()))
		before := heapAlloc()

		for i := range patterns {
			patterns[i], _ = urlpattern.New(pattern, testBaseURL, nil)
		}

		retained := (float64(heapAlloc()) - float64(before)) / float64(len(patterns))
		if ratio := float64(p.Size()) / retained; ratio < 0.75 || ratio > 2 {
			t.Errorf("%.40q: Size() = %d, retained %.0f bytes", pattern, p.Size(), retained)
		}

		runtime.KeepAlive(patterns)
	}
}

func heapAlloc() uint64 {
	var m runtime.MemStats

	runtime.GC()
	runtime.GC()
	runtime.ReadMemStats(&m)

	return m.HeapAlloc
}
