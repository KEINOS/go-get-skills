// Command getskills lists skill information for AI agent harnesses.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/KEINOS/go-get-skills/getskills"
)

const (
	developmentVersion = "(devel)"
	exitFailure        = 1
	exitUsage          = 2
	usage              = `Usage: getskills [OPTIONS] [DIRECTORY]
Recursively list SKILL.md metadata. DIRECTORY defaults to .
Options must precede DIRECTORY. Paths for --ignore and --allow are root-relative.
  --format json|xml|markdown   Output format (default json)
  --ignore PATH               Exclude a directory and descendants (repeatable)
  --allow PATH                Allow a hidden directory (repeatable)
  -h, --help                  Print help
  --version                   Print version
`
)

var errArguments = errors.New("expected at most one DIRECTORY")

var osExit = os.Exit //nolint:gochecknoglobals // allow due to testing osExit

type commandOptions struct {
	format      string
	root        string
	version     bool
	exploration getskills.Options
}

func main() {
	osExit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	options, err := parseArguments(args)
	if errors.Is(err, flag.ErrHelp) {
		return writeOutput(stdout, stderr, []byte(usage))
	}

	if err != nil {
		return report(stderr, err, exitUsage)
	}

	if options.version {
		return writeOutput(stdout, stderr, []byte("getskills "+buildVersion()+"\n"))
	}

	root, err := expandHome(options.root)
	if err != nil {
		return report(stderr, err, exitFailure)
	}

	skills, err := getskills.Scan(root, options.exploration)
	if err != nil {
		code := exitFailure
		if errors.Is(err, getskills.ErrInvalidOptions) {
			code = exitUsage
		}

		return report(stderr, err, code)
	}

	data, err := getskills.Render(skills, options.format)
	if err != nil {
		return report(stderr, err, exitFailure)
	}

	return writeOutput(stdout, stderr, data)
}

func parseArguments(args []string) (*commandOptions, error) {
	options := new(commandOptions)
	flags := flag.NewFlagSet("getskills", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Usage = func() {}
	flags.StringVar(&options.format, "format", "json", "output format")
	flags.BoolVar(&options.version, "version", false, "print version")
	flags.Func("ignore", "exclude directory", func(value string) error {
		options.exploration.Ignore = append(options.exploration.Ignore, value)

		return nil
	})
	flags.Func("allow", "allow hidden directory", func(value string) error {
		options.exploration.Allow = append(options.exploration.Allow, value)

		return nil
	})

	err := flags.Parse(args)
	if err != nil {
		return nil, fmt.Errorf("parse arguments: %w", err)
	}

	if flags.NArg() > 1 {
		return nil, errArguments
	}

	if options.format != "json" && options.format != "xml" && options.format != "markdown" {
		return nil, getskills.ErrInvalidFormat
	}

	options.root = "."
	if flags.NArg() == 1 {
		options.root = flags.Arg(0)
	}

	return options, nil
}

func writeOutput(stdout, stderr io.Writer, data []byte) int {
	written, err := stdout.Write(data)
	if err == nil && written != len(data) {
		err = io.ErrShortWrite
	}

	if err != nil {
		return report(stderr, err, exitFailure)
	}

	return 0
}

func report(stderr io.Writer, err error, code int) int {
	_, _ = fmt.Fprintln(stderr, "getskills:", err)
	if code == exitUsage {
		_, _ = io.WriteString(stderr, usage)
	}

	return code
}

func buildVersion() string {
	info, _ := debug.ReadBuildInfo()

	return versionFromBuildInfo(info)
}

func versionFromBuildInfo(info *debug.BuildInfo) string {
	if info == nil {
		return "unknown"
	}

	version := info.Main.Version
	if version != "" && version != developmentVersion {
		return version
	}

	var (
		revision string
		modified bool
	)

	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			revision = setting.Value
		case "vcs.modified":
			modified = setting.Value == "true"
		}
	}

	version = developmentVersion
	if revision != "" {
		version += " " + revision
	}

	if modified {
		version += "+dirty"
	}

	return version
}

func expandHome(root string) (string, error) {
	if root != "~" && !strings.HasPrefix(root, "~/") {
		return root, nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}

	if root == "~" {
		return home, nil
	}

	return filepath.Join(home, root[2:]), nil
}
