// Package getskills retrieves skill information from SKILL.md files.
package getskills

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Skill contains a skill name, description, and Markdown body.
type Skill struct {
	Name        string
	Description string
	Body        string
}

// GetSkills discovers SKILL.md files under pathDir and retrieves their skill information.
func GetSkills(pathDir string) ([]Skill, error) {
	// Implement the logic to retrieve all skills from the specified directory
	// and return them as a slice of Skill structs along with any error encountered.
	pathDir = filepath.Clean(pathDir)

	pathFiles, err := findSkillMd(os.DirFS(pathDir))
	if err != nil {
		return nil, wrapError(err, "failed to find skill files in directory: %s", pathDir)
	}

	skills := make([]Skill, 0, len(pathFiles))

	for _, pathFile := range pathFiles {
		skill, err := getSkill(pathFile)
		if err != nil {
			return nil, wrapError(err, "failed to get skill from file: %s", pathFile)
		}

		skills = append(skills, skill)
	}

	return skills, nil
}

func findSkillMd(pathDir fs.FS) ([]string, error) {
	// Implement the logic to find all skill markdown files (SKILL.md) in the
	// specified directory and return their paths as a slice of strings along
	// with any error encountered.
	const (
		targetFileName = "SKILL.md"
		currDir        = "."
	)

	var pathFiles []string

	fn := func(path string, dirEnt fs.DirEntry, err error) error {
		if err != nil {
			return wrapError(err, "failed to access path: %s", path)
		}

		// 不要な隠しディレクトリ（.gitなど）をスキップしたい場合はここで弾けます
		if dirEnt.IsDir() && dirEnt.Name() == ".git" {
			return fs.SkipDir
		}

		// ディレクトリではなく、ファイル名が完全一致で "SKILL.md" の場合
		if !dirEnt.IsDir() && dirEnt.Name() == targetFileName {
			// OS固有のパス区切り文字（Windowsなら \ ）に変換したい場合は filepath.FromSlash(path) を使用
			pathFiles = append(pathFiles, filepath.FromSlash(path))
		}

		return nil
	}

	err := fs.WalkDir(pathDir, currDir, fn)
	if err != nil {
		return nil, wrapError(err, "failed to walk directory: %s", err)
	}

	return pathFiles, nil
}

func getSkill(pathFile string) (Skill, error) {
	// Implement the logic to read a skill from the specified file path
	// and return it as a Skill struct along with any error encountered.
	pathFile = filepath.Clean(pathFile)

	content, err := os.ReadFile(pathFile)
	if err != nil {
		return Skill{}, wrapError(err, "failed to read file: %s", pathFile)
	}

	return parseSkillMd(string(content)), nil
}

func parseSkillMd(skillTxt string) Skill {
	// Implement the logic to retrieve the skill name, description, and other
	// relevant information from the specified SKILL.md file's front matter.

	// reference the below code for parsing front matter in markdown files
	//nolint:lll // Keep the reference URL intact.
	// https://raw.githubusercontent.com/KEINOS/skillmd-frontmatter-validator/refs/heads/main/cmd/validate-skillmd-frontmatter/main.go
	skill := Skill{
		Name:        "Example Skill Name",        // retrieve this from skillTxt
		Description: "Example Skill Description", // retrieve this from skillTxt
		Body:        skillTxt,                    // placeholder. retrieve the body content
	}

	return skill
}

// wrapError wraps the given error with the provided format string and arguments.
// If args are not provided, format is used as the error message.
// If the error is nil, it returns nil.
func wrapError(err error, format string, args ...any) error {
	if err == nil {
		return nil
	}

	const formatLen = 2

	if len(args) > formatLen {
		errMsg := fmt.Sprintf(format, args...)

		return fmt.Errorf("%s: %w", errMsg, err)
	}

	return fmt.Errorf("%s: %w", format, err)
}
