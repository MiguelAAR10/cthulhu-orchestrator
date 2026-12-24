package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"orq/internal/agente"
	"orq/internal/app"
	"orq/internal/sandbox"
)

const usoBuilder = "uso: orq builder run --clone DIR (--tickets-ro DIR | --sin-tickets) [--record DIR --exam PATH --base SHA] -- CMD ARGS...\n" +
	"     orq builder perfil agy\n"

// runBuilder runs a builder (agy) in its box: see sandbox.Builder.
func runBuilder(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	sub := ""
	if len(args) > 0 {
		sub = args[0]
	}
	switch sub {
	case "run":
	case "perfil":
		if len(args) != 2 || args[1] != "agy" {
			fmt.Fprint(stderr, usoBuilder)
			return 1
		}
		if err := perfilAgy(stdout); err != nil {
			fmt.Fprintf(stderr, "orq builder perfil agy: %v\n", err)
			return 1
		}
		return 0
	default:
		fmt.Fprint(stderr, usoBuilder)
		return 1
	}
	var exam app.BuilderExamOptions
	clon, tickets, argv, err := parseBuilderRun(args[1:], &exam)
	if err == nil {
		var code int
		code, err = runBuilderCommand(clon, tickets, exam, argv, stdin, stdout, stderr)
		if err == nil {
			return code
		}
	}
	fmt.Fprintf(stderr, "orq builder run: %v\n%s", err, usoBuilder)
	return 1
}

func runBuilderCommand(clon, tickets string, exam app.BuilderExamOptions, argv []string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	if err := agente.BajoLimite(); err != nil {
		return 1, err
	}
	spec, boxed, err := sandbox.Builder(clon, tickets, argv)
	if err != nil {
		return 1, err
	}
	record, err := exam.Prepare(clon, argv, version())
	if err != nil {
		return 1, err
	}
	if record != nil {
		// An exam must use the box's system bash even if PATH points at a wrapper.
		boxed[0] = "/bin/bash"
	}
	code := correrEnCaja(spec, boxed, stdin, stdout, stderr)
	if err := record.Write(code); err != nil {
		return 1, fmt.Errorf("write exam record: %w", err)
	}
	return code, nil
}

// parseBuilderRun requires --tickets-ro DIR, or --sin-tickets for a repo with no tickets. The safer
// default is to refuse: a builder run without the bind would leave <clone>/tickets writable, and a
// forgotten flag must not be the way that happens (Atena's condition 4).
func parseBuilderRun(args []string, exam ...*app.BuilderExamOptions) (clon, tickets string, argv []string, err error) {
	var options app.BuilderExamOptions
	paths := map[string]*string{
		"--clone": &clon, "--tickets-ro": &tickets, "--record": &options.Record, "--exam": &options.Exam,
	}
	sinTickets := false
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			if clon == "" || i+1 >= len(args) {
				return "", "", nil, errors.New("--clone DIR and a command after -- are required")
			}
			switch {
			case tickets != "" && sinTickets:
				return "", "", nil, errors.New("--tickets-ro and --sin-tickets contradict each other")
			case tickets == "" && !sinTickets:
				return "", "", nil, errors.New("--tickets-ro DIR (the Owner's tickets, mounted read-only on the clone's tickets/) is required; pass --sin-tickets only for a repo with no tickets")
			}
			if len(exam) != 0 {
				*exam[0] = options
			}
			return clon, tickets, args[i+1:], nil
		}
		if a == "--sin-tickets" {
			sinTickets = true
			continue
		}
		nombre, v, conIgual := strings.Cut(a, "=")
		dst, isPath := paths[nombre]
		if !isPath && nombre != "--base" {
			return "", "", nil, fmt.Errorf("unknown option %q (the command goes after --)", a)
		}
		if !conIgual {
			if i+1 >= len(args) {
				return "", "", nil, fmt.Errorf("%s without a value", a)
			}
			i++
			v = args[i]
		}
		if v == "" {
			return "", "", nil, fmt.Errorf("%s: empty path", nombre)
		}
		if isPath {
			if *dst, err = filepath.Abs(v); err != nil {
				return "", "", nil, err
			}
		} else {
			options.Base = v
		}
	}
	return "", "", nil, errors.New("missing -- and the command")
}

// perfilAgy makes (or refreshes) the builder-only agy profile: 0700 folders and, copied from the
// Owner's ~/.gemini, only the files auth needs (sandbox.AuthAgy), mode 0600. It never prints them and
// never removes the builders' own agy state already in the profile.
//
// The profile's subfolders are mounted read-write in every builder's box, so a builder can plant links
// in them. The token is written to a new temp file (os.CreateTemp: O_EXCL, mode 0600) in the profile's
// top folder, which no box mounts, and renamed into place: rename replaces a planted link, never follows
// it. Only folders seen with Lstat as real folders, never links, are chmodded.
func perfilAgy(stdout io.Writer) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	p := sandbox.PerfilAgy(filepath.Clean(home))
	for _, d := range []string{p, filepath.Join(p, "antigravity-cli"), filepath.Join(p, "config")} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return err
		}
		if fi, err := os.Lstat(d); err != nil || !fi.IsDir() {
			return fmt.Errorf("%s is not a folder (a link?); remove it and run this again", d)
		}
		if err := os.Chmod(d, 0o700); err != nil {
			return err
		}
	}
	for _, rel := range sandbox.AuthAgy {
		raw, err := os.ReadFile(filepath.Join(home, ".gemini", rel))
		if err != nil {
			return fmt.Errorf("no %s in ~/.gemini: sign in to agy first (%w)", rel, err)
		}
		if err := escribirFuera(p, filepath.Join(p, rel), raw); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "copied %s (%d bytes, mode 0600)\n", rel, len(raw))
	}
	fmt.Fprintf(stdout, "agy builder profile: %s (mounted at ~/.gemini/antigravity-cli and ~/.gemini/config in a builder's box)\n", p)
	return nil
}

// escribirFuera writes raw to dst through a temp file made in dir (a folder no box can write), mode
// 0600, then renames it onto dst. A link at dst is replaced, not followed.
func escribirFuera(dir, dst string, raw []byte) error {
	f, err := os.CreateTemp(dir, ".token-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	_, err = f.Write(raw)
	if err == nil {
		err = f.Chmod(0o600)
	}
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp, dst)
	}
	if err != nil {
		os.Remove(tmp)
	}
	return err
}
