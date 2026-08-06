package ordered_test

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

// The MustPassRepeatedly(10) spec is the LAST It. Run with:
//
//	go test -v ./ordered/ --ginkgo.v
//
// Expected order:
//	BeforeAll -> It #1 -> It #2 -> (It #3 + AfterAll) x10
var _ = Describe("Ordered", Ordered, func() {

	BeforeAll(func() {
		step("BeforeAll: runs ONCE, before any spec in this Ordered container")
	})

	AfterAll(func() {
		step("AfterAll: runs ONCE, after every spec in this Ordered container")
	})

	Context("greeting", func() {

		It("It #1 — first spec", func() {
			step("It #1: first spec body")
			Expect("hello, world").To(Equal("hello, world"))
		})

		It("It #2 — second spec", func() {
			step("It #2: second spec body")
			Expect("hello, world").To(ContainSubstring("hello"))
		})

		It("It #3 — third spec, repeated", MustPassRepeatedly(10), func() {
			step("It #3: third spec body (MustPassRepeatedly=10 -> body runs 10x)")
			Expect("hello, world").NotTo(BeEmpty())
		})
	})
})
