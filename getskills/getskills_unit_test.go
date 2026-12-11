package getskills

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const samplePathA = "a/SKILL.md"

const hiddenSkillPath = ".agents/SKILL.md"

const visibleSkillPath = ".agents/visible/SKILL.md"

const (
	skillFilename  = "SKILL.md"
	jsonFormat     = "json"
	xmlFormat      = "xml"
	markdownFormat = "markdown"
)

func writeSkill(t *testing.T, root, path, content string) {
	t.Helper()

	target := filepath.Join(root, filepath.FromSlash(path))
	require.NoError(t, os.MkdirAll(filepath.Dir(target), 0o700))
	require.NoError(t, os.WriteFile(target, []byte(content), 0o600))
}

func TestScan(t *testing.T) {
	const hidden = ".agents"

	t.Parallel()
	root := t.TempDir()

	valid := "---\nname: go\ndescription: |\n  Develop Go.\n  Run tests.\nextra: ignored\n---\nBody\n"
	for _, path := range []string{
		"SKILL.md", "z/SKILL.md", samplePathA, ".git/SKILL.md",
		hiddenSkillPath, ".agents/.hidden/SKILL.md", ".outer/.inner/skills/SKILL.md",
	} {
		writeSkill(t, root, path, valid)
	}

	require.NoError(t, os.Symlink(filepath.Join(root, "a"), filepath.Join(root, "linked")))
	require.NoError(t, os.Symlink(filepath.Join(root, "a", "SKILL.md"), filepath.Join(root, "z", "link.md")))
	skills, err := GetSkills(root)
	require.NoError(t, err)
	require.Len(t, skills, 3)
	assert.Equal(t, []string{"SKILL.md", samplePathA, "z/SKILL.md"},
		[]string{skills[0].Path, skills[1].Path, skills[2].Path})
	assert.Equal(t, "Develop Go.\nRun tests.\n", skills[0].Description)
	assert.Equal(t, "Body\n", skills[0].Body)

	options := Options{Ignore: []string{"z", ".agents/.hidden"}, Allow: []string{hidden, ".outer/.inner/skills"}}
	skills, err = Scan(root, options)
	require.NoError(t, err)
	require.Len(t, skills, 4)
	assert.Equal(t, hiddenSkillPath, skills[0].Path)
	assert.Equal(t, ".outer/.inner/skills/SKILL.md", skills[1].Path)
	skills, err = Scan(root, Options{Ignore: []string{hidden}, Allow: []string{hidden}})
	require.NoError(t, err)
	assert.Len(t, skills, 3)
	alias := filepath.Join(t.TempDir(), "root")
	require.NoError(t, os.Symlink(root, alias))
	skills, err = GetSkills(alias)
	require.NoError(t, err)
	assert.Len(t, skills, 3)
}

func TestInvalidFrontMatter(t *testing.T) {
	t.Parallel()

	for name, content := range map[string]string{
		"missing": "No header\n", "unclosed": "---\nname: go\n", "invalid YAML": "---\nname: [\n---\n",
		"missing description": "---\nname: go\n---\n", "non string": "---\nname: 42\ndescription: text\n---\n",
		"blank":                  "---\nname: ' '\ndescription: text\n---\n",
		"duplicate":              "---\nname: go\nname: other\ndescription: text\n---\n",
		"non mapping":            "---\n- go\n---\n",
		"unclosed final line":    "---\nname: go",
		"content after YAML end": "---\nname: go\ndescription: text\n...\nextra: document\n---\n",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			writeSkill(t, root, "SKILL.md", content)
			skills, err := GetSkills(root)
			require.ErrorIs(t, err, ErrInvalidSkill)
			assert.Nil(t, skills)
			assert.Contains(t, err.Error(), "SKILL.md")
		})
	}
}

func TestScannerAccessFailure(t *testing.T) {
	t.Parallel()

	scan := new(scanner)
	err := scan.visit(samplePathA, nil, fs.ErrPermission)
	require.ErrorIs(t, err, fs.ErrPermission)
	assert.Contains(t, err.Error(), `access "a/SKILL.md"`)
	assert.Empty(t, scan.skills)
}

func TestScanHiddenAncestors(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	for _, path := range []string{
		hiddenSkillPath, visibleSkillPath, ".agents/.nested/SKILL.md", ".agents/.other/SKILL.md",
	} {
		writeSkill(t, root, path, "---\nname: go\ndescription: text\n---\n")
	}

	for _, testCase := range []struct {
		name     string
		allowed  string
		expected []string
	}{
		{"parent", ".agents", []string{hiddenSkillPath, visibleSkillPath}},
		{"nested", ".agents/.nested", []string{
			".agents/.nested/SKILL.md", hiddenSkillPath, visibleSkillPath,
		}},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			skills, err := Scan(root, Options{Ignore: nil, Allow: []string{testCase.allowed}})
			require.NoError(t, err)

			paths := make([]string, 0, len(skills))
			for _, skill := range skills {
				paths = append(paths, skill.Path)
			}

			assert.Equal(t, testCase.expected, paths)
		})
	}
}

func TestScanRuleCase(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeSkill(t, root, samplePathA, "---\nname: go\ndescription: text\n---\n")

	skills, err := Scan(root, Options{Ignore: []string{"A"}, Allow: nil})
	require.NoError(t, err)
	require.Len(t, skills, 1)
	assert.Equal(t, samplePathA, skills[0].Path)
}

func TestScannerReadFailure(t *testing.T) {
	t.Parallel()

	// Discovery succeeded, but the file disappeared before it could be read.
	files := fstest.MapFS{skillFilename: new(fstest.MapFile)}
	entries, err := fs.ReadDir(files, ".")
	require.NoError(t, err)
	require.Len(t, entries, 1)
	delete(files, skillFilename)

	scan := scanner{directory: files, rules: Options{Ignore: nil, Allow: nil}, skills: nil}
	err = scan.visit(skillFilename, entries[0], nil)
	require.ErrorIs(t, err, fs.ErrNotExist)
	assert.Contains(t, err.Error(), `read "SKILL.md"`)
	assert.Empty(t, scan.skills)
}

func TestScanFailuresAndEmpty(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	skills, err := GetSkills(root)
	require.NoError(t, err)
	assert.NotNil(t, skills)
	assert.Empty(t, skills)

	_, err = GetSkills(filepath.Join(root, "missing"))
	require.Error(t, err)

	for _, path := range []string{"../outside", "/absolute", ""} {
		_, err = Scan(root, Options{Ignore: []string{path}, Allow: nil})
		require.ErrorIs(t, err, ErrInvalidOptions)
	}

	writeSkill(t, root, "SKILL.md", "---\r\nname: go\r\ndescription: text\r\n---\r\nbody\r\n")
	skills, err = GetSkills(root)
	require.NoError(t, err)
	assert.Equal(t, "go", skills[0].Name)

	_, err = GetSkills(filepath.Join(root, "SKILL.md"))
	require.Error(t, err)
}

func TestRender(t *testing.T) {
	t.Parallel()

	skill := Skill{Name: "go", Description: "Develop Go.", Path: "go/SKILL.md", Body: "private body"}

	for format, expected := range map[string]string{
		jsonFormat: "[{\"name\":\"go\",\"description\":\"Develop Go.\",\"path\":\"go/SKILL.md\"}]\n",
		xmlFormat: "<skills><skill><name>go</name><description>Develop Go.</description>" +
			"<path>go/SKILL.md</path></skill></skills>\n",
		markdownFormat: "- **go** (`go/SKILL.md`): Develop Go.\n",
	} {
		t.Run(format, func(t *testing.T) {
			t.Parallel()

			data, err := Render([]Skill{skill}, format)
			require.NoError(t, err)
			assert.Equal(t, expected, string(data))
		})
	}

	for format, expected := range map[string]string{
		jsonFormat: "[]\n", xmlFormat: "<skills></skills>\n", markdownFormat: "",
	} {
		data, err := Render(nil, format)
		require.NoError(t, err)
		assert.Equal(t, expected, string(data))
	}

	_, err := Render(nil, "invalid")
	require.ErrorIs(t, err, ErrInvalidFormat)
}

func TestScanPathOrderingAndExclusion(t *testing.T) {
	t.Parallel()
	root := t.TempDir()

	valid := "---\nname: duplicate\ndescription: text\n---\n"
	for _, path := range []string{samplePathA, "a-/SKILL.md", "bad/SKILL.md", ".hidden/SKILL.md"} {
		writeSkill(t, root, path, valid)
	}

	writeSkill(t, root, "bad/SKILL.md", "broken")
	skills, err := Scan(root, Options{Ignore: []string{"bad"}, Allow: nil})
	require.NoError(t, err)
	require.Len(t, skills, 2)
	assert.Equal(t, "a-/SKILL.md", skills[0].Path)
	assert.Equal(t, samplePathA, skills[1].Path)
	writeSkill(t, root, "bad/SKILL.md", valid)
	require.NoError(t, os.MkdirAll(filepath.Join(root, "link"), 0o700))
	require.NoError(t, os.Symlink(filepath.Join(root, "a", "SKILL.md"), filepath.Join(root, "link", "SKILL.md")))
	skills, err = GetSkills(root)
	require.NoError(t, err)
	assert.Len(t, skills, 3)
	skills, err = Scan(root, Options{Ignore: []string{"."}, Allow: nil})
	require.NoError(t, err)
	assert.Empty(t, skills)
}

func TestMarkdownEscaping(t *testing.T) {
	t.Parallel()

	skill := Skill{Name: "*name* <tag>", Description: "a\nb [link](url)", Path: "a`b/SKILL.md", Body: ""}
	data, err := Render([]Skill{skill}, markdownFormat)
	require.NoError(t, err)
	assert.Equal(t, "- **\\*name\\* &lt;tag&gt;** (`` a`b/SKILL.md ``): a b \\[link\\](url)\n", string(data))
}

func TestSavedFixtures(t *testing.T) {
	t.Parallel()

	root := filepath.Join("..", "testdata")
	skills, err := GetSkills(filepath.Join(root, "skills"))
	require.NoError(t, err)
	require.Len(t, skills, 3)

	for _, format := range []string{jsonFormat, xmlFormat, markdownFormat} {
		t.Run(format, func(t *testing.T) {
			t.Parallel()

			extension := format
			if format == markdownFormat {
				extension = "md"
			}

			expected, readErr := fs.ReadFile(os.DirFS(filepath.Join(root, "expected")), "default."+extension)
			require.NoError(t, readErr)

			actual, renderErr := Render(skills, format)
			require.NoError(t, renderErr)
			assert.Equal(t, string(expected), string(actual))
		})
	}

	for _, name := range []string{"duplicate", "missing-description", "mixed"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			result, scanErr := GetSkills(filepath.Join(root, "invalid", name))
			require.ErrorIs(t, scanErr, ErrInvalidSkill)
			assert.Nil(t, result)
		})
	}

	empty, err := GetSkills(filepath.Join(root, "empty"))
	require.NoError(t, err)
	assert.Empty(t, empty)
}
