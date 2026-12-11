# getskills

`getskills` lists metadata from local AI skill files (`SKILL.md`) as JSON, XML, or Markdown.

## Usage

```shellsession
$ getskills -h
Usage: getskills [OPTIONS] [DIRECTORY]
Recursively list SKILL.md metadata. DIRECTORY defaults to .
Options must precede DIRECTORY. Paths for --ignore and --allow are root-relative.
  --format json|xml|markdown   Output format (default json)
  --ignore PATH               Exclude a directory and descendants (repeatable)
  --allow PATH                Allow a hidden directory (repeatable)
  -h, --help                  Print help
  --version                   Print version
```

```shellsession
$ getskills "~/.claude/" | jq .
[
  {
    "name": "access",
    "description": "Manage Discord channel access — approve pairings, edit allowlists, set DM/group policy. Use when the user asks to pair, approve someone, check who's allowed, or change policy for the Discord channel.",
    "path": "plugins/marketplaces/claude-plugins-official/external_plugins/discord/skills/access/SKILL.md"
  },
  **snip**
  {
    "name": "skill-creator",
    "description": "Create new skills, modify and improve existing skills, and measure skill performance. Use when users want to create a skill from scratch, edit, or optimize an existing skill, run evals to test a skill, benchmark skill performance with variance analysis, or optimize a skill's description for better triggering accuracy.",
    "path": "plugins/marketplaces/claude-plugins-official/plugins/skill-creator/skills/skill-creator/SKILL.md"
  }
]
```

```sh
# Example usage
getskills ./skills
getskills --format xml ./skills
getskills --format markdown --allow .agents --ignore .agents/archive ./skills
```

| Option | Meaning |
| --- | --- |
| `--format json\|xml\|markdown` | Output format; defaults to compact JSON |
| `--ignore PATH` | Exclude a root-relative directory and all descendants; repeatable |
| `--allow PATH` | Include a specified hidden directory; repeatable |
| `-h`, `--help` | Show help |
| `--version` | Show the version embedded in Go build information |

- Note that paths containing spaces must be quoted.
- Dot files/directories are excluded by default. Use `--allow` to permit them.
- Explicit ignore rules (`--ignore`) always override allow rules.
- Rules are literal, case-sensitive root-relative paths, not glob patterns. Match the spelling of the discovered paths, even on a case-insensitive filesystem.
- Allowing a hidden directory does not allow its nested hidden directories. For example, use `--allow .agents --allow .agents/.nested` to include both.
- A deeper allowance such as `--allow .agents/.nested` also allows its hidden ancestors. This can include `.agents/SKILL.md` and skills in visible descendants of `.agents`; unrelated hidden directories remain excluded.
- `--ignore .` excludes all skills and returns an empty catalogue when the root is accessible and the options are valid.
- The command recursively finds files named exactly `SKILL.md`.
- Descendant symbolic links are not followed, even when allowed; the specified root itself may be a symbolic link or alias.

## Install

Requires Go 1.27.4 or newer.

```sh
go install "github.com/KEINOS/go-get-skills/cmd/getskills@latest"
```

## Docker

```shellsession
$ # Build image
$ docker build -t getskills:latest "https://github.com/KEINOS/go-get-skills.git"
**snip**

$ # Check CVE/Vulnerabilities
$ docker scout cves getskills:latest
    ✓ Image stored for indexing
    ✓ Indexed 3 packages
    ✓ Provenance obtained from attestation
    ✓ No vulnerable package detected

**snip**

## Packages and Vulnerabilities

  No vulnerable packages detected
```

```shellsession
$ # Run container and show help
$ docker run --rm getskills:latest -h
Usage: getskills [OPTIONS] [DIRECTORY]
Recursively list SKILL.md metadata. DIRECTORY defaults to .
Options must precede DIRECTORY. Paths for --ignore and --allow are root-relative.
  --format json|xml|markdown   Output format (default json)
  --ignore PATH               Exclude a directory and descendants (repeatable)
  --allow PATH                Allow a hidden directory (repeatable)
  -h, --help                  Print help
  --version                   Print version
```

```shellsession
$ # Mount target data to '/data' and run
$ docker run --rm -v "$(pwd)/testdata/skills:/data" getskills:latest
[{"name":"archived","description":"Archived reference.","path":"archive/SKILL.md"},{"name":"docs","description":"Write clear documentation. Include examples.","path":"docs/SKILL.md"},{"name":"go","description":"Develop Go.\nRun tests.","path":"go/SKILL.md"}]
```

## Local Build

To run without installing or build a temporary binary, clone the repo and run these commands from the local checkout.

```sh
# Smoke test
go run ./cmd/getskills --help
# Build binary
make build
./bin/getskills --help
```

## Skill Files

Each skill MUST begin with YAML front matter enclosed by `---` lines:

```markdown
---
name: go
description: Develop and test Go modules.
---
Full instructions go here.
```

- Both `name` and `description` fields must be nonempty strings.
- Extra fields are ignored; malformed YAML, duplicate keys, and missing required fields fail the command.
- Skill bodies are omitted from catalogue output. Only `name`, `description` and the path are retrieved.

## Output

Metadata can be rendered in the following formats.

### JSON (default)

```json
[{"name":"go","description":"Develop and test Go modules. **snip**","path":"go/SKILL.md"}]
```

### XML

```xml
<skills><skill><name>go</name><description>Develop and test Go modules. **snip**</description><path>go/SKILL.md</path></skill></skills>
```

### Markdown

```markdown
- **go** (`go/SKILL.md`): Develop and test Go modules. **snip**
```

### Exit code

| Exit code | Meaning |
| --- | --- |
| `0` | Success, including empty results, help, or version |
| `1` | Discovery, read, parse, serialization, or output failure |
| `2` | Invalid arguments, format, or exploration rules |

Usage errors print a diagnostic followed by usage instructions to stderr. Other failures print a diagnostic without usage instructions. Argument, discovery, read, parse, and serialization errors produce no catalogue on stdout. An output failure may leave partial output.

## Go Package

You can use `getskills` as a package in your Go application.

```sh
# Get the module
go get github.com/KEINOS/go-get-skills
```

```go
// Import the package
import "github.com/KEINOS/go-get-skills/getskills"
```

```go
// Use default exploration rules
skills, err := getskills.GetSkills("./skills")
```

```go
// Define explicit rules
skills, err := getskills.Scan("./skills", getskills.Options{
    Ignore: []string{"archive"},
    Allow:  []string{".agents"},
})
```

```go
goSkill := getskills.Skill{
  Name: "go",
  Description: "Develop and test Go modules. **snip**",
  Path: "go/SKILL.md",
  Body: "Here detailed skill body. **snip**",
}
skills := []getskills.Skill{goSkill}

outFormat := "markdown" // choices: json, xml, markdown

byteData, err := getskills.Render(skills, outFormat)
```

Import `github.com/KEINOS/go-get-skills/getskills`. `GetSkills(directory)` uses default exploration rules. `Scan(directory, options)` accepts explicit rules. `Render(skills, format)` returns catalogue bytes. Each Skill includes Name, Description, Path, and Body; JSON/XML tags omit Body.

## Development

`make` requires: `make`, `golangci-lint`, `markdownlint-cli2`, `checkmake`, and `yamlfmt`

```sh
make test  # Apply fixes and run checks; stop at the first failure.
make check # Inspect the current state without fixing project files.
make test-e2e # Build bin/getskills and test the real command with saved fixtures.
```

```sh
make build # Always rebuilds `bin/getskills`; `bin/` is ignored by Git.
```

## License

[MIT](LICENSE). Copyright (c) 2026 KEINOS and The go-get-skills Contributors.
