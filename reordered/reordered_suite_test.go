package reordered_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestReordered(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Reordered Suite")
}
