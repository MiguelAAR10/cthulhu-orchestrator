package missioncontrol_test

import (
	"os"
	"testing"

	"orq/internal/testgit"
)

// TestMain keeps the user's Git configuration out of every git these tests start.
func TestMain(m *testing.M) {
	testgit.Aislar()
	os.Exit(m.Run())
}
