// Package testgit isolates Git for test processes and their children.
package testgit

import (
	"os"

	"orq/internal/gitx"
)

// aislado keeps the user's and the system's Git configuration out of the tests: a global
// commit.gpgsign=true, a credential helper or a hook path would otherwise reach every git the
// tests start, and a signing prompt hangs the suite. Tests that commit give their own identity
// with -c user.name/user.email, git config in the test repository, or GIT_AUTHOR_*/GIT_COMMITTER_*.
func aislado() map[string]string {
	env := gitx.EntornoSinMantenimiento()
	env["GIT_CONFIG_GLOBAL"] = os.DevNull
	env["GIT_CONFIG_NOSYSTEM"] = "1"
	return env
}

// Aislar is called once from TestMain in every package whose tests run git.
func Aislar() {
	for key, value := range aislado() {
		if err := os.Setenv(key, value); err != nil {
			panic(err)
		}
	}
}

// Env provides the same settings for subprocess tests that start with a clean environment.
func Env() []string {
	config := aislado()
	env := make([]string, 0, len(config))
	for key, value := range config {
		env = append(env, key+"="+value)
	}
	return env
}
