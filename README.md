# getskills

List local AI skill metadata as JSON, XML, or Markdown. Give the catalogue to a skill selector such as Jev, then let your harness load the selected instructions. The command does not call an AI service.

## Install

Requires Go 1.27.4 or newer.

```sh
go install "github.com/KEINOS/go-get-skills/cmd/getskills@latest"
```

## Build

To run without installing or build a temporary binary, run these commands from the local checkout.

```sh
go run ./cmd/getskills --help
make build
./bin/getskills --help
```

## Usage

```shellsession
$ ./bin/getskills -h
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
- DIRECTORY accepts `~` and `~/...` even inside quotes, for example `getskills "~/Skills/go"`. Expansion applies only to DIRECTORY; allow/ignore paths remain relative to it. `~username` and environment-variable expressions are not expanded.
- Explicit ignore rules always override allow rules.
- `--allow .agents` permits `.agents`, while hidden directories beneath it still require their own allow rules.
- Allowing a nested path also permits traversal through its hidden ancestors.
- The command recursively finds files named exactly `SKILL.md`.
- Hidden files and directories, including `.git`, are excluded by default.
- Descendant symbolic links are not followed, even when allowed; the specified root itself may be a symbolic link or alias.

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

The retrieved info can be outputted in various format.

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
- **go** (go/SKILL.md`): Develop and test Go modules. **snip**
```

### Exit code

| Exit code | Meaning |
| --- | --- |
| `0` | Success, including empty results, help, or version |
| `1` | Discovery, read, parse, serialization, or output failure |
| `2` | Invalid arguments, format, or exploration rules |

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

byteData, err := getskills.Render(skillData, outFormat)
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
