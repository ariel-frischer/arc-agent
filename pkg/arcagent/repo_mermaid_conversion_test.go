package arcagent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestRepoMermaidExcalidrawConversion(t *testing.T) {
	root := filepath.Join("..", "..")
	var cases []struct {
		name    string
		mermaid string
	}
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			switch entry.Name() {
			case ".git", ".beads", "bin":
				return filepath.SkipDir
			}
			return nil
		}
		switch filepath.Ext(path) {
		case ".mmd":
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			cases = append(cases, struct {
				name    string
				mermaid string
			}{name: path, mermaid: string(data)})
		case ".yaml", ".yml":
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for i, mermaid := range mermaidFromYAML(data) {
				cases = append(cases, struct {
					name    string
					mermaid string
				}{name: path + "#" + string(rune('0'+i)), mermaid: mermaid})
			}
		case ".md":
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for i, mermaid := range mermaidFromMarkdown(string(data)) {
				cases = append(cases, struct {
					name    string
					mermaid string
				}{name: path + "#" + string(rune('0'+i)), mermaid: mermaid})
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("no Mermaid diagrams found")
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := renderExcalidraw(DiagramArtifact{Mermaid: tc.mermaid}, ExcalidrawRenderOptions{Theme: "dark"}); err != nil {
				t.Fatalf("convert %s: %v", tc.name, err)
			}
		})
	}
}

func mermaidFromYAML(data []byte) []string {
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil
	}
	var diagrams []string
	collectMermaidYAML(&root, &diagrams)
	return diagrams
}

func collectMermaidYAML(node *yaml.Node, diagrams *[]string) {
	if node == nil {
		return
	}
	if node.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(node.Content); i += 2 {
			key := node.Content[i]
			value := node.Content[i+1]
			if key.Value == "mermaid" && strings.TrimSpace(value.Value) != "" {
				*diagrams = append(*diagrams, value.Value)
			}
			collectMermaidYAML(value, diagrams)
		}
		return
	}
	for _, child := range node.Content {
		collectMermaidYAML(child, diagrams)
	}
}

func mermaidFromMarkdown(content string) []string {
	var diagrams []string
	parts := strings.Split(content, "```")
	for i := 1; i+1 < len(parts); i += 2 {
		block := parts[i]
		lines := strings.SplitN(block, "\n", 2)
		if len(lines) == 2 && strings.TrimSpace(lines[0]) == "mermaid" {
			diagrams = append(diagrams, lines[1])
		}
	}
	return diagrams
}
