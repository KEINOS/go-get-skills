package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	xmlFormat       = "xml"
	ignoreFlag      = "--ignore"
	formatFlag      = "--format"
	allowFlag       = "--allow"
	hiddenDirectory = ".agents"
	outsideRule     = "../outside"
	helpHeading     = "Usage:"
	versionFlag     = "--version"
	markdownFormat  = "markdown"
	invalidFlag     = "--foobar"
	invalidFormat   = "csv"
)

//nolint:paralleltest // allowed due to temporary changing global values
func Test_main(t *testing.T) {
	oldOsExit := osExit
	oldArgs := os.Args

	t.Cleanup(func() {
		osExit = oldOsExit
		os.Args = oldArgs
	})

	// mock osExit to panic
	osExit = func(code int) {
		panic(code)
	}

	os.Args = []string{t.Name(), invalidFlag}

	require.PanicsWithValue(t, exitUsage, func() {
		main()
	}, "main() should panic due to osExit")
}

func TestRun(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	content := []byte("---\nname: go\ndescription: Go skills\n---\n")
	require.NoError(t, os.WriteFile(filepath.Join(root, "SKILL.md"), content, 0o600))

	for name, testCase := range map[string]struct {
		args     []string
		code     int
		contains string
	}{
		"json":           {[]string{root}, 0, `"name":"go"`},
		xmlFormat:        {[]string{formatFlag, xmlFormat, root}, 0, "<skills>"},
		markdownFormat:   {[]string{"--format=markdown", root}, 0, "**go**"},
		"help":           {[]string{"--help"}, 0, helpHeading},
		"short help":     {[]string{"-h"}, 0, helpHeading},
		"version":        {[]string{versionFlag}, 0, "getskills"},
		"unknown flag":   {[]string{"--unknown"}, 2, ""},
		"invalid format": {[]string{formatFlag, invalidFormat, root}, 2, ""},
		"extra roots":    {[]string{root, root}, 2, ""},
		"missing root":   {[]string{filepath.Join(root, "missing")}, 1, ""},
		"invalid ignore": {[]string{ignoreFlag, outsideRule, root}, 2, ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var stdout, stderr bytes.Buffer

			code := run(testCase.args, &stdout, &stderr)
			assert.Equal(t, testCase.code, code)

			if testCase.code == 0 {
				assert.Contains(t, stdout.String(), testCase.contains)
				assert.Empty(t, stderr.String())
			} else {
				assert.Empty(t, stdout.String())
				assert.NotEmpty(t, stderr.String())

				if testCase.code == exitUsage {
					assert.Contains(t, stderr.String(), usage)
				} else {
					assert.NotContains(t, stderr.String(), helpHeading)
				}
			}
		})
	}
}

func TestRunInvalidFormatBeforeScan(t *testing.T) {
	t.Parallel()

	var stdout, stderr bytes.Buffer

	missingRoot := filepath.Join(t.TempDir(), "missing")
	code := run([]string{formatFlag, invalidFormat, missingRoot}, &stdout, &stderr)
	assert.Equal(t, exitUsage, code)
	assert.Empty(t, stdout.String())
	assert.Contains(t, stderr.String(), "format must be")
	assert.NotContains(t, stderr.String(), "open root")
}

func TestRunNoPartialOutput(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "SKILL.md"), []byte("---\nname: go\n---\n"), 0o600))

	var stdout, stderr bytes.Buffer
	assert.Equal(t, 1, run([]string{root}, &stdout, &stderr))
	assert.Empty(t, stdout.String())
	assert.Contains(t, stderr.String(), "SKILL.md")
}

func TestRunRulesAndEmpty(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	content := []byte("---\nname: go\ndescription: Go skills\n---\n")

	for _, directory := range []string{hiddenDirectory, ".other", "skip", "skip-too"} {
		path := filepath.Join(root, directory)
		require.NoError(t, os.MkdirAll(path, 0o700))
		require.NoError(t, os.WriteFile(filepath.Join(path, "SKILL.md"), content, 0o600))
	}

	var stdout, stderr bytes.Buffer

	args := []string{allowFlag, hiddenDirectory, allowFlag, ".other", ignoreFlag, "skip", ignoreFlag, "skip-too", root}
	assert.Equal(t, 0, run(args, &stdout, &stderr))
	assert.Contains(t, stdout.String(), ".agents/SKILL.md")
	assert.Contains(t, stdout.String(), ".other/SKILL.md")
	assert.NotContains(t, stdout.String(), "skip")
	assert.Empty(t, stderr.String())
	stdout.Reset()
	assert.Equal(t, 0, run([]string{t.TempDir()}, &stdout, &stderr))
	assert.Equal(t, "[]\n", stdout.String())
}

type shortWriter struct{}

func (shortWriter) Write(_ []byte) (int, error) {
	return 0, nil
}

func TestRunWriteFailure(t *testing.T) {
	t.Parallel()

	var stderr bytes.Buffer
	assert.Equal(t, exitFailure, run([]string{versionFlag}, shortWriter{}, &stderr))
	assert.Contains(t, stderr.String(), io.ErrShortWrite.Error())
}

func TestVersionFromBuildInfo(t *testing.T) {
	const (
		revision    = "abcdef"
		revisionKey = "vcs.revision"
	)

	t.Parallel()
	assert.Equal(t, "unknown", versionFromBuildInfo(nil))

	for _, testCase := range []struct {
		name          string
		moduleVersion string
		settings      []debug.BuildSetting
		expected      string
	}{
		{"release", "v1.2.3", nil, "v1.2.3"},
		{"pseudo version", "v0.0.0-20261211000000-abcdef123456", nil, "v0.0.0-20261211000000-abcdef123456"},
		{"local", developmentVersion, nil, developmentVersion},
		{"missing version", "", nil, developmentVersion},
		{"revision", developmentVersion, []debug.BuildSetting{{Key: revisionKey, Value: revision}}, "(devel) abcdef"},
		{"dirty", developmentVersion, []debug.BuildSetting{
			{Key: "vcs.modified", Value: "true"}, {Key: revisionKey, Value: revision},
		}, "(devel) abcdef+dirty"},
		{"clean", developmentVersion, []debug.BuildSetting{
			{Key: revisionKey, Value: revision}, {Key: "vcs.modified", Value: "false"},
		}, "(devel) abcdef"},
		{"other settings", developmentVersion, []debug.BuildSetting{{Key: "GOOS", Value: "darwin"}}, developmentVersion},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			info := new(debug.BuildInfo)
			info.Main.Version = testCase.moduleVersion
			info.Settings = testCase.settings
			assert.Equal(t, testCase.expected, versionFromBuildInfo(info))
		})
	}
}

func TestExpandHome(t *testing.T) {
	t.Parallel()

	home, err := os.UserHomeDir()
	require.NoError(t, err)

	for input, expected := range map[string]string{
		"~":                       home,
		"~/Skills/go":             filepath.Join(home, "Skills", "go"),
		"~/Skills with spaces/go": filepath.Join(home, "Skills with spaces", "go"),
		".":                       ".",
		"./~/Skills":              "./~/Skills",
		"~someone/Skills":         "~someone/Skills",
		"/tmp/~/Skills":           "/tmp/~/Skills",
	} {
		t.Run(input, func(t *testing.T) {
			t.Parallel()

			actual, expandErr := expandHome(input)
			require.NoError(t, expandErr)
			assert.Equal(t, expected, actual)
		})
	}
}

func TestRunHomeLookupFailure(t *testing.T) {
	variable := "HOME"

	switch runtime.GOOS {
	case "windows":
		variable = "USERPROFILE"
	case "plan9":
		variable = "home"
	case "android", "ios":
		t.Skip("home lookup does not require an environment variable on this platform")
	}

	t.Setenv(variable, "")

	for _, root := range []string{"~", "~/skills"} {
		var stdout, stderr bytes.Buffer

		assert.Equal(t, exitFailure, run([]string{root}, &stdout, &stderr), root)
		assert.Empty(t, stdout.String(), root)
		assert.Contains(t, stderr.String(), "resolve home directory:", root)
	}
}
