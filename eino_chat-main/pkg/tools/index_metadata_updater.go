package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
	"github.com/simpala/tkbin"
)

type IndexMetadataUpdaterTool struct {
	llmDir string
}

type IndexMetadataUpdaterArgs struct {
	ProjectName string            `json:"project_name" jsonschema:"description=The name of the project index"`
	FilePath    string            `json:"file_path" jsonschema:"description=The relative path of the file within the index to update"`
	Metadata    map[string]string `json:"metadata" jsonschema:"description=Key-value pairs to update in the file's metadata"`
}

func (t *IndexMetadataUpdaterTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "update_index_metadata",
		Desc: "Updates the metadata (e.g., summary, symbols) for a specific file in an existing code index.",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"project_name": {
				Type: schema.String,
				Desc: "The name of the project index",
			},
			"file_path": {
				Type: schema.String,
				Desc: "The relative path of the file within the index to update",
			},
			"metadata": {
				Type: schema.Object,
				Desc: "Key-value pairs to update in the file's metadata (e.g., 'summary', 'symbols')",
			},
		}),
	}, nil
}

func (t *IndexMetadataUpdaterTool) InvokableRun(ctx context.Context, argsJSON string, opts ...tool.Option) (string, error) {
	var args IndexMetadataUpdaterArgs
	if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
		return "", fmt.Errorf("failed to unmarshal arguments: %w", err)
	}

	indexDir := filepath.Join(t.llmDir, "indexes", args.ProjectName)
	binFile := filepath.Join(indexDir, "code.bin")
	idxFile := filepath.Join(indexDir, "code.json")

	packer, err := tkbin.OpenPacker(binFile, idxFile)
	if err != nil {
		return "", fmt.Errorf("failed to open index: %w", err)
	}

	// tkbin.Packer doesn't have an easy way to update JUST metadata of an existing entry
	// without re-adding the content if we use OpenPacker.
	// Actually, let's see how tkbin works.
	// Looking at tkbin source (conceptual): Packer holds entries.

	lib, err := tkbin.Open(binFile, idxFile)
	if err != nil {
		return "", fmt.Errorf("failed to open library for reading: %w", err)
	}

	entry, ok := lib.Index[args.FilePath]
	if !ok {
		lib.Close()
		return "", fmt.Errorf("file '%s' not found in index", args.FilePath)
	}

	content, err := lib.GetContent(args.FilePath)
	if err != nil {
		lib.Close()
		return "", fmt.Errorf("failed to get content for '%s': %w", args.FilePath, err)
	}

	// Copy existing metadata and update with new ones
	newMetadata := make(map[string]string)
	for k, v := range entry.Metadata {
		newMetadata[k] = v
	}
	for k, v := range args.Metadata {
		newMetadata[k] = v
	}

	lib.Close()

	// Now use Packer to re-add the file with updated metadata
	// tkbin.OpenPacker loads existing entries into the packer.
	// Re-adding with the same name should overwrite.
	packer.AddFile(args.FilePath, []byte(content), newMetadata)

	if err := packer.Save(binFile, idxFile); err != nil {
		return "", fmt.Errorf("failed to save updated index: %w", err)
	}

	return fmt.Sprintf("Successfully updated metadata for '%s' in project '%s'", args.FilePath, args.ProjectName), nil
}

func (t *IndexMetadataUpdaterTool) SetAllowedDir(dir string) {
	t.llmDir = dir
}
