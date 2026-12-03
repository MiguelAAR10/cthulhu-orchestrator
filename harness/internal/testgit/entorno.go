// Package testgit configures Git for test processes and their children.
package testgit

import (
	"os"

	"orq/internal/gitx"
)

// DisableMaintenance is called from TestMain so Git cannot race TempDir cleanup.
func DisableMaintenance() {
	for key, value := range gitx.EntornoSinMantenimiento() {
		if err := os.Setenv(key, value); err != nil {
			panic(err)
		}
	}
}

// Env provides the same settings for subprocess tests that start with a clean environment.
func Env() []string {
	config := gitx.EntornoSinMantenimiento()
	env := make([]string, 0, len(config))
	for key, value := range config {
		env = append(env, key+"="+value)
	}
	return env
}
