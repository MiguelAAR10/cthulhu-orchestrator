package internal_test

import (
	"testing"

	"orq/internal/testgit"
)

func TestMain(m *testing.M) {
	testgit.DisableMaintenance()
	m.Run()
}
