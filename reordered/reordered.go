// Package reordered is the control case: identical to the `ordered` package
// except the spec carrying the MustPassRepeatedly(10) decorator is the FIRST
// It instead of the last.
//
// Here AfterAll fires once, at the end — the expected behavior.
package reordered
