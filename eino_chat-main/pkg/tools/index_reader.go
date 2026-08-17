package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
	"github.com/simpala/tkbin"
)

type IndexReaderTool struct {
	llmDir string
}

type IndexReaderArgs struct {
	ProjectName string `json:"project_name" jsonschema:"description=The name of the project index"`
	FilePath    string `json:"file_path,omitempty" jsonschema:"description=Optional: relative path of a specific file to read content from"`
}

func (t *IndexReaderTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "read_index",
		Desc: "Reads the index (JSON) or the content of a specific file from a project index.",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"project_name": {
				Type: schema.String,
				Desc: "The name of the project index",
			},
			"file_path": {
				Type: schema.String,
				Desc: "Optional: relative path of a specific file to read content from. If omitted, returns the full index JSON.",
			},
		}),
	}, nil
}

func (t *IndexReaderTool) InvokableRun(ctx context.Context, argsJSON string, opts ...tool.Option) (string, error) {
	var args IndexReaderArgs
	if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
		return "", fmt.Errorf("failed to unmarshal arguments: %w", err)
	}

	indexDir := filepath.Join(t.llmDir, "indexes", args.ProjectName)
	binFile := filepath.Join(indexDir, "code.bin")
	idxFile := filepath.Join(indexDir, "code.json")

	if args.FilePath != "" {
		lib, err := tkbin.Open(binFile, idxFile)
		if err != nil {
			return "", fmt.Errorf("failed to open index: %w", err)
		}
		defer lib.Close()

		content, err := lib.GetContent(args.FilePath)
		if err != nil {
			return "", fmt.Errorf("failed to get content for '%s': %w", args.FilePath, err)
		}

		entry, ok := lib.Index[args.FilePath]
		metadata := ""
		if ok {
			mdBytes, _ := json.Marshal(entry.Metadata)
			metadata = string(mdBytes)
		}

		return fmt.Sprintf("File: %s\nMetadata: %s\n\nContent:\n%s", args.FilePath, metadata, content), nil
	}

	// Read index JSON
	idxContent, err := os.ReadFile(idxFile)
	if err != nil {
		return "", fmt.Errorf("failed to read index JSON: %w", err)
	}

	return string(idxContent), nil
}

func (t *IndexReaderTool) SetAllowedDir(dir string) {
	t.llmDir = dir
}
