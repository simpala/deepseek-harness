package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
	"github.com/simpala/tkbin"
)

type CodeIndexerTool struct {
	llmDir string
}

type CodeIndexerArgs struct {
	ProjectPath string `json:"project_path" jsonschema:"description=The path to the project to index"`
	ProjectName string `json:"project_name" jsonschema:"description=A short name for the project (used for storage directory)"`
	Overwrite   bool   `json:"overwrite" jsonschema:"description=Whether to overwrite an existing index,default=false"`
}

func (t *CodeIndexerTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "code_indexer",
		Desc: "Crawls a codebase and creates a tkbin index. Supports .go, .py, .c, .cpp, .h, .js, .md, .rs files.",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"project_path": {
				Type: schema.String,
				Desc: "The path to the project to index",
			},
			"project_name": {
				Type: schema.String,
				Desc: "A short name for the project (used for storage directory)",
			},
			"overwrite": {
				Type: schema.Boolean,
				Desc: "Whether to overwrite an existing index (default false)",
			},
		}),
	}, nil
}

func (t *CodeIndexerTool) InvokableRun(ctx context.Context, argsJSON string, opts ...tool.Option) (string, error) {
	var args CodeIndexerArgs
	if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
		return "", fmt.Errorf("failed to unmarshal arguments: %w", err)
	}

	indexDir := filepath.Join(t.llmDir, "indexes", args.ProjectName)
	binFile := filepath.Join(indexDir, "code.bin")
	idxFile := filepath.Join(indexDir, "code.json")

	if _, err := os.Stat(binFile); err == nil && !args.Overwrite {
		return fmt.Sprintf("Index already exists for project '%s' at %s. Please ask for user confirmation to overwrite.", args.ProjectName, binFile), nil
	}

	if err := os.MkdirAll(indexDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create index directory: %w", err)
	}

	packer, err := tkbin.NewPacker()
	if err != nil {
		return "", fmt.Errorf("failed to initialize packer: %w", err)
	}

	extensions := map[string]bool{
		".go":  true,
		".py":  true,
		".c":   true,
		".cpp": true,
		".h":   true,
		".js":  true,
		".md":  true,
		".rs":  true,
	}

	count := 0
	err = filepath.Walk(args.ProjectPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if info.Name() == ".git" || info.Name() == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}

		ext := filepath.Ext(path)
		if extensions[strings.ToLower(ext)] {
			content, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("failed to read file %s: %w", path, err)
			}

			relPath, err := filepath.Rel(args.ProjectPath, path)
			if err != nil {
				relPath = path
			}

			metadata := map[string]string{
				"path": relPath,
				"ext":  ext,
			}

			packer.AddFile(relPath, content, metadata)
			count++
		}
		return nil
	})

	if err != nil {
		return "", fmt.Errorf("failed to crawl codebase: %w", err)
	}

	if err := packer.Save(binFile, idxFile); err != nil {
		return "", fmt.Errorf("failed to save index: %w", err)
	}

	return fmt.Sprintf("Successfully indexed %d files for project '%s' at %s", count, args.ProjectName, binFile), nil
}

func (t *CodeIndexerTool) SetAllowedDir(dir string) {
	t.llmDir = dir
}
