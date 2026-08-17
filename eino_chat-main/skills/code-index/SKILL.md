---
name: code-index
description: Skill for indexing codebases and managing project indexes using tkbin.
---

# Code Index Skill

This skill allows you to crawl, index, and analyze codebases. It uses `tkbin` to store file contents and metadata for fast lookups and context retrieval.

## Instructions

1. **Indexing**: When asked to index a codebase, use the `code_indexer` tool. You must provide a `project_path` and a `project_name`.
   - If the index already exists, the tool will notify you. You should then ask the user for confirmation before using `overwrite: true`.

2. **Analysis & Enrichment**: After indexing, you should analyze the files to enrich the index with metadata.
   - Use `read_index` (without `file_path`) to see all files in the project.
   - For important files (source code), use `read_index` with `file_path` to read the content.
   - Generate a short summary (max 50 words) and identify key symbols (functions, types, constants).
   - Use `update_index_metadata` to save this information back into the index.

3. **Retrieval**: When answering questions about the codebase, use the index to find relevant files. You can read the `code.json` via `read_index` to identify which files might contain the information you need based on their paths or metadata.

## Tools
- `code_indexer`: Crawls and creates the initial index.
- `read_index`: Reads the index JSON or specific file content.
- `update_index_metadata`: Updates metadata (summary, symbols) for indexed files.

## Meta Tags Convention
- `summary`: A concise description of the file's purpose (max 50 words).
- `symbols`: A comma-separated list of key functions, types, or classes defined in the file.
- `language`: The programming language of the file.
