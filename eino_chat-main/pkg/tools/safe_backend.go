package tools

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cloudwego/eino-ext/adk/backend/local"
	"github.com/cloudwego/eino/adk/filesystem"
	"github.com/cloudwego/eino/adk/middlewares/plantask"
	"github.com/cloudwego/eino/schema"
)

// SafeLocalBackend wraps local.Local to ensure all paths are relative to a root directory.
type SafeLocalBackend struct {
	*local.Local
	RootDir string
}

func NewSafeLocalBackend(ctx context.Context, rootDir string) (*SafeLocalBackend, error) {
	absRoot, err := filepath.Abs(rootDir)
	if err != nil {
		return nil, fmt.Errorf("failed to get absolute path for root dir: %w", err)
	}

	l, err := local.NewBackend(ctx, &local.Config{})
	if err != nil {
		return nil, err
	}

	return &SafeLocalBackend{
		Local:   l,
		RootDir: absRoot,
	}, nil
}

func (b *SafeLocalBackend) resolve(path string) (string, error) {
	if path == "" || path == "." || path == "/" {
		return b.RootDir, nil
	}

	var joined string
	if filepath.IsAbs(path) {
		// If it's an absolute path, we must ensure it's inside RootDir
		rel, err := filepath.Rel(b.RootDir, path)
		if err != nil || strings.HasPrefix(rel, "..") {
			return "", fmt.Errorf("access denied: absolute path %s is outside root %s. Use relative paths.", path, b.RootDir)
		}
		joined = path
	} else {
		joined = filepath.Join(b.RootDir, path)
	}

	abs, err := filepath.Abs(joined)
	if err != nil {
		return "", err
	}

	rel, err := filepath.Rel(b.RootDir, abs)
	if err != nil || strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("access denied: path %s is outside root %s", path, b.RootDir)
	}

	return abs, nil
}

func (b *SafeLocalBackend) LsInfo(ctx context.Context, req *filesystem.LsInfoRequest) ([]filesystem.FileInfo, error) {
	resolved, err := b.resolve(req.Path)
	if err != nil {
		return nil, err
	}
	newReq := *req
	newReq.Path = resolved
	return b.Local.LsInfo(ctx, &newReq)
}

func (b *SafeLocalBackend) Read(ctx context.Context, req *filesystem.ReadRequest) (*filesystem.FileContent, error) {
	resolved, err := b.resolve(req.FilePath)
	if err != nil {
		return nil, err
	}
	newReq := *req
	newReq.FilePath = resolved
	return b.Local.Read(ctx, &newReq)
}

func (b *SafeLocalBackend) GrepRaw(ctx context.Context, req *filesystem.GrepRequest) ([]filesystem.GrepMatch, error) {
	resolved, err := b.resolve(req.Path)
	if err != nil {
		return nil, err
	}
	newReq := *req
	newReq.Path = resolved
	return b.Local.GrepRaw(ctx, &newReq)
}

func (b *SafeLocalBackend) GlobInfo(ctx context.Context, req *filesystem.GlobInfoRequest) ([]filesystem.FileInfo, error) {
	resolved, err := b.resolve(req.Path)
	if err != nil {
		return nil, err
	}
	newReq := *req
	newReq.Path = resolved
	return b.Local.GlobInfo(ctx, &newReq)
}

func (b *SafeLocalBackend) Write(ctx context.Context, req *filesystem.WriteRequest) error {
	resolved, err := b.resolve(req.FilePath)
	if err != nil {
		return err
	}
	newReq := *req
	newReq.FilePath = resolved
	return b.Local.Write(ctx, &newReq)
}

func (b *SafeLocalBackend) Edit(ctx context.Context, req *filesystem.EditRequest) error {
	resolved, err := b.resolve(req.FilePath)
	if err != nil {
		return err
	}
	newReq := *req
	newReq.FilePath = resolved
	return b.Local.Edit(ctx, &newReq)
}

func (b *SafeLocalBackend) Delete(ctx context.Context, req *plantask.DeleteRequest) error {
	resolved, err := b.resolve(req.FilePath)
	if err != nil {
		return err
	}
	return os.Remove(resolved)
}

func (b *SafeLocalBackend) Execute(ctx context.Context, input *filesystem.ExecuteRequest) (*filesystem.ExecuteResponse, error) {
	// Shell execution is trickier. For now, we set the working directory to RootDir
	// and hope the model uses relative paths.
	// Eino-ext local backend doesn't seem to support setting working dir in ExecuteRequest.
	// But it uses /bin/sh -c <command>. We can prepend cd <RootDir> && ...

	newInput := *input
	newInput.Command = fmt.Sprintf("cd %q && %s", b.RootDir, input.Command)
	return b.Local.Execute(ctx, &newInput)
}

func (b *SafeLocalBackend) ExecuteStreaming(ctx context.Context, input *filesystem.ExecuteRequest) (*schema.StreamReader[*filesystem.ExecuteResponse], error) {
	newInput := *input
	newInput.Command = fmt.Sprintf("cd %q && %s", b.RootDir, input.Command)
	return b.Local.ExecuteStreaming(ctx, &newInput)
}
