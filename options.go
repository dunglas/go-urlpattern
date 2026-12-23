package urlpattern

// https://urlpattern.spec.whatwg.org/#options-header
type options struct {
	// MUST be an ASCII scode point
	delimiterCodePoint byte
	prefixCodePoint    byte
	ignoreCase         bool
	regexpGroups       regexpGroupPolicy
	// 0 means no limit
	maxGroups int
}
