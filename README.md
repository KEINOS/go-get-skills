# getskills

List local AI skill metadata as JSON, XML, or Markdown. Give the catalogue to a skill selector such as Jev, then let your harness load the selected instructions. The command does not call an AI service.

## Install

Requires Go 1.27.4 or newer.

```sh
go install ./cmd/getskills
```

Run these commands from the local checkout. To run without installing or build a temporary binary:

```sh
go run ./cmd/getskills --help
make build
./bin/getskills --help
```

## Usage

```sh
getskills [OPTIONS] [DIRECTORY]
getskills ./skills
getskills --format xml ./skills
getskills --format markdown --allow .agents --ignore .agents/archive ./skills
```

DIRECTORY defaults to the current directory. Place options before DIRECTORY; use `--` before a directory name beginning with a hyphen. Paths containing spaces must be quoted.

| Option | Meaning |
| --- | --- |
| `--format json\|xml\|markdown` | Output format; defaults to compact JSON |
| `--ignore PATH` | Exclude a root-relative directory and all descendants; repeatable |
| `--allow PATH` | Include a specified hidden directory; repeatable |
| `-h`, `--help` | Show help |
| `--version` | Show the version embedded in Go build information |

Rules use literal paths relative to DIRECTORY, without glob expansion. Absolute paths and paths escaping the root are rejected. Explicit ignore rules always override allow rules. `--allow .agents` permits `.agents`, while hidden directories beneath it still require their own allow rules. Allowing a nested path also permits traversal through its hidden ancestors.

The command recursively finds files named exactly `SKILL.md`. Hidden files and directories, including `.git`, are excluded by default. Descendant symbolic links are not followed, even when allowed; the specified root itself may be a symbolic link or alias.

Version information comes from `runtime/debug.ReadBuildInfo`. Module builds report their embedded module version. Local development builds without a module version report `(devel)`, the VCS revision when available, and `+dirty` when the build records local modifications. Builds without embedded build information report `unknown`; no release version is hardcoded.

## Skill Files

Each skill must begin with YAML front matter enclosed by `---` lines:

```markdown
---
name: go
description: Develop and test Go modules.
---
Full instructions go here.
```

Both fields must be nonempty strings. Multiline YAML strings are supported. Extra fields are ignored; malformed YAML, duplicate keys, and missing required fields fail the command. Skill bodies are available through the Go package but omitted from catalogue output.

## Output

JSON example:

```json
[{"name":"go","description":"Develop and test Go modules.","path":"go/SKILL.md"}]
```

XML uses a `skills` root, containing `skill` elements with `name`, `description`, and `path` children. Markdown uses one bullet per skill, escaping markup and displaying descriptions on one line. JSON and XML preserve description whitespace.

Paths refer to SKILL.md files relative to DIRECTORY and always use `/` separators. Results are sorted by path. Duplicate skill names are retained and distinguished by path. The harness should retain DIRECTORY to resolve a selected skill's path.

Standard output contains only catalogue data. Diagnostics go to standard error. Empty directories succeed with `[]` in JSON, `<skills></skills>` in XML, or empty Markdown. Discovery, read, parse, and serialization failures produce no partial catalogue. An output-stream failure can occur after some bytes have been written.

| Exit code | Meaning |
| --- | --- |
| `0` | Success, including empty results, help, or version |
| `1` | Discovery, read, parse, serialization, or output failure |
| `2` | Invalid arguments, format, or exploration rules |

## Go Package

```go
skills, err := getskills.Scan("./skills", getskills.Options{
    Ignore: []string{"archive"},
    Allow:  []string{".agents"},
})
```

Import `github.com/KEINOS/go-get-skills/getskills`. `GetSkills(directory)` uses default exploration rules. `Scan(directory, options)` accepts explicit rules. `Render(skills, format)` returns catalogue bytes. Each Skill includes Name, Description, Path, and Body; JSON/XML tags omit Body.

## Development

```sh
make test  # Apply fixes and run checks; stop at the first failure.
make check # Inspect the current state without fixing project files.
make test-e2e # Build bin/getskills and test the real command with saved fixtures.
```

Both commands require golangci-lint, markdownlint-cli2, checkmake, and yamlfmt in PATH, in addition to Go. The tests run with the race detector.

`make build` always rebuilds `bin/getskills`; `bin/` is ignored by Git. `make test-e2e` rebuilds first, then runs 21 real-command cases with the race detector and Go test caching disabled. Package tests also read the saved [test data](testdata/README.md). The E2E suite checks all output formats, default arguments, repeated allow/ignore rules, hidden directories, empty results, invalid front matter, exit codes, and absence of partial output on errors.

## License

[MIT](LICENSE). Copyright (c) 2026 KEINOS and The go-get-skills Contributors.
