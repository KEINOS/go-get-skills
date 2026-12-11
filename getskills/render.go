package getskills

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"strings"
)

// ErrInvalidFormat indicates an unsupported catalogue serialization format.
var ErrInvalidFormat = errors.New("format must be json, xml, or markdown")

// Render serializes metadata only. Body is never included in the catalogue.
func Render(skills []Skill, format string) ([]byte, error) {
	var data []byte

	var err error

	switch format {
	case "json":
		if skills == nil {
			skills = []Skill{}
		}

		data, err = json.Marshal(skills)
	case "xml":
		document := struct {
			XMLName xml.Name `xml:"skills"`
			Skills  []Skill  `xml:"skill"`
		}{XMLName: xml.Name{Space: "", Local: "skills"}, Skills: skills}
		data, err = xml.Marshal(document)
	case "markdown":
		replacer := strings.NewReplacer(
			"&", "&amp;", "<", "&lt;", ">", "&gt;", "\\", "\\\\",
			"*", "\\*", "_", "\\_", "`", "\\`", "[", "\\[", "]", "\\]",
		)

		var output strings.Builder
		for _, skill := range skills {
			fmt.Fprintf(&output, "- **%s** (%s): %s\n",
				markdownText(skill.Name, replacer), markdownCode(skill.Path), markdownText(skill.Description, replacer))
		}

		return []byte(output.String()), nil
	default:
		return nil, ErrInvalidFormat
	}

	if err != nil {
		return nil, fmt.Errorf("encode %s: %w", format, err)
	}

	return []byte(string(data) + "\n"), nil
}

func markdownText(text string, replacer *strings.Replacer) string {
	text = strings.Join(strings.Fields(text), " ")

	return replacer.Replace(text)
}

func markdownCode(text string) string {
	fence := "`"
	for strings.Contains(text, fence) {
		fence += "`"
	}

	if strings.Contains(text, "`") || strings.HasPrefix(text, " ") || strings.HasSuffix(text, " ") {
		return fence + " " + text + " " + fence
	}

	return fence + text + fence
}
