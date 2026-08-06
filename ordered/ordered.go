// Package ordered reproduces the bug: an Ordered container with
// BeforeAll / AfterAll and three It specs, where the spec carrying the
// MustPassRepeatedly(10) decorator is the LAST It.
//
// AfterAll fires after EACH repetition instead of once at the end.
//
// Compare with the sibling `reordered` package, which is identical except
// the repeated spec is the FIRST It — there AfterAll fires once, as expected.
package ordered
