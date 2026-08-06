package reordered_test

import (
	"sync/atomic"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var stepCounter int32

func step(msg string) {
	n := atomic.AddInt32(&stepCounter, 1)
	GinkgoWriter.Printf("[step %02d] %s\n", n, msg)
}

// Control case: identical to the `ordered` suite, but the MustPassRepeatedly(10)
// spec is now the FIRST It instead of the last. AfterAll fires once, as expected.
// Run with:
//
//	go test -v ./reordered/ --ginkgo.v
var _ = Describe("Reordered", Ordered, func() {

	BeforeAll(func() {
		step("BeforeAll: runs ONCE, before any spec in this Ordered container")
	})

	AfterAll(func() {
		step("AfterAll: runs ONCE, after every spec in this Ordered container")
	})

	Context("greeting", func() {

		It("It #1 — first spec, repeated", MustPassRepeatedly(10), func() {
			step("It #1: first spec body (MustPassRepeatedly=10 -> body runs 10x)")
			Expect("hello, world").NotTo(BeEmpty())
		})

		It("It #2 — second spec", func() {
			step("It #2: second spec body")
			Expect("hello, world").To(ContainSubstring("hello"))
		})

		It("It #3 — third spec", func() {
			step("It #3: third spec body")
			Expect("hello, world").To(Equal("hello, world"))
		})
	})
})
