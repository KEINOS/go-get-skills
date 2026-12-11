//go:build e2e

package main

import (
	"bytes"
	"context"
	"debug/buildinfo"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type e2eCase struct {
	name     string
	args     []string
	code     int
	golden   string
	expected string
	exact    bool
}

func TestE2E(t *testing.T) {
	const defaultGolden = "default.json"

	t.Parallel()

	binary := os.Getenv("GETSKILLS_BIN")
	require.NotEmpty(t, binary, "run make test-e2e to build and select the executable")

	fixtureRoot, err := filepath.Abs(filepath.Join("..", "..", "testdata"))
	require.NoError(t, err)

	for _, testCase := range []e2eCase{
		{"default directory", nil, 0, defaultGolden, "", false},
		{"quoted home subdirectory", []string{"~/skills"}, 0, defaultGolden, "", false},
		{"quoted home", []string{ignoreFlag, "invalid", "~"}, 0, "", "skills/go/SKILL.md", false},
		{"quoted empty home path", []string{"~/empty"}, 0, "", "[]\n", true},
		{"json", []string{filepath.Join(fixtureRoot, "skills")}, 0, defaultGolden, "", false},
		{xmlFormat, []string{formatFlag, xmlFormat}, 0, "default.xml", "", false},
		{markdownFormat, []string{formatFlag, markdownFormat}, 0, "default.md", "", false},
		{"allow and ignore", []string{allowFlag, hiddenDirectory, ignoreFlag, "archive"}, 0, "allowed.json", "", false},
		{"nested allow", []string{allowFlag, hiddenDirectory, allowFlag, ".agents/.nested"}, 0, "nested.json", "", false},
		{"ignore wins", []string{allowFlag, hiddenDirectory, ignoreFlag, hiddenDirectory},
			0, "ignored-allow.json", "", false},
		{"repeated ignore", []string{ignoreFlag, "archive", ignoreFlag, "docs"}, 0, "go-only.json", "", false},
		{"empty json", []string{filepath.Join(fixtureRoot, "empty")}, 0, "", "[]\n", true},
		{"empty xml", []string{formatFlag, xmlFormat, filepath.Join(fixtureRoot, "empty")},
			0, "", "<skills></skills>\n", true},
		{"empty markdown", []string{formatFlag, markdownFormat, filepath.Join(fixtureRoot, "empty")}, 0, "", "", true},
		{"duplicate key", []string{filepath.Join(fixtureRoot, "invalid", "duplicate")}, 1, "", "SKILL.md", false},
		{"missing field", []string{filepath.Join(fixtureRoot, "invalid", "missing-description")}, 1, "", "SKILL.md", false},
		{"no partial catalogue", []string{filepath.Join(fixtureRoot, "invalid", "mixed")}, 1, "", "z-bad/SKILL.md", false},
		{"invalid root", []string{filepath.Join(fixtureRoot, "missing")}, 1, "", "open root", false},
		{"invalid format", []string{formatFlag, invalidFormat}, 2, "", "format", false},
		{"unknown flag", []string{"--unknown"}, 2, "", "flag", false},
		{"invalid ignore", []string{ignoreFlag, outsideRule}, 2, "", "root", false},
		{"invalid allow", []string{allowFlag, outsideRule}, 2, "", "root", false},
		{"help", []string{"--help"}, 0, "", helpHeading, false},
		{"version", []string{versionFlag}, 0, "", "getskills", false},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertE2E(t, binary, fixtureRoot, testCase)
		})
	}
}

func assertE2E(t *testing.T, binary, fixtureRoot string, testCase e2eCase) {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	// #nosec G204 G702 -- make test-e2e supplies the trusted executable; arguments are fixed test cases.
	command := exec.CommandContext(ctx, binary, testCase.args...)
	command.Dir = filepath.Join(fixtureRoot, "skills")
	command.Env = append(os.Environ(), "HOME="+fixtureRoot, "USERPROFILE="+fixtureRoot)

	var stdout, stderr bytes.Buffer

	command.Stdout = &stdout
	command.Stderr = &stderr
	runErr := command.Run()
	code := 0

	if runErr != nil {
		var exitErr *exec.ExitError
		require.ErrorAs(t, runErr, &exitErr, "execute binary: %v", runErr)
		code = exitErr.ExitCode()
	}

	require.Equal(t, testCase.code, code, "stdout: %s\nstderr: %s", stdout.String(), stderr.String())

	if code != 0 {
		assert.Empty(t, stdout.String())
		assert.Contains(t, stderr.String(), testCase.expected)

		if code == exitUsage {
			assert.Contains(t, stderr.String(), usage)
		} else {
			assert.NotContains(t, stderr.String(), helpHeading)
		}

		return
	}

	assert.Empty(t, stderr.String())

	if len(testCase.args) == 1 && testCase.args[0] == versionFlag {
		info, err := buildinfo.ReadFile(binary)
		require.NoError(t, err)
		assert.Equal(t, "getskills "+versionFromBuildInfo(info)+"\n", stdout.String())
	}

	if testCase.golden != "" {
		expected, readErr := fs.ReadFile(os.DirFS(filepath.Join(fixtureRoot, "expected")), testCase.golden)
		require.NoError(t, readErr)
		assert.Equal(t, string(expected), stdout.String())

		return
	}

	if testCase.exact {
		assert.Equal(t, testCase.expected, stdout.String())

		return
	}

	assert.Contains(t, stdout.String(), testCase.expected)
}
