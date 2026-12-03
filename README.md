# [GpuScanner](https://gpufindr.com)

[![users](https://img.shields.io/endpoint?url=https://pantheos.app/api/analytics/badge/gpufindr)](https://gpufindr.com)

A comprehensive GPU monitoring and blog automation system that tracks GPU availability and pricing across multiple cloud providers while generating automated blog content.

https://gpufindr.com

## Overview

GpuScanner is a multi-component Go application that:
- Scans and monitors GPU resources across 14 cloud providers (Akamai Cloud/Linode, Akash, Azure, Cudo Compute, Koyeb, Lambda, Lium, Nosana, Runcrate, RunPod, TensorDock, Theta EdgeCloud, Vast.ai, Verda)
- Provides a web API and frontend for GPU search and monitoring
- Automatically generates and publishes blog content about GPU market trends
- Integrates with MCP (Model Context Protocol) for AI-powered interactions

## MCP Server

GPU Finder runs a hosted, read-only MCP server with live cloud GPU rental offers. Nothing needs to be cloned, built or installed, and no API key is required: point your MCP client at the URL below.

- Endpoint: `https://gpufindr.com/mcp` (Streamable HTTP)
- Legacy SSE endpoint: `https://gpufindr.com/mcp/sse`

**Cline:** add this to `cline_mcp_settings.json`:

```json
{
  "mcpServers": {
    "gpu-finder": {
      "type": "streamableHttp",
      "url": "https://gpufindr.com/mcp"
    }
  }
}
```

**Claude (claude.ai, Desktop):** Settings → Connectors → Add custom connector, URL `https://gpufindr.com/mcp`.

**Claude Code:** `claude mcp add --transport http gpu-finder https://gpufindr.com/mcp`

**Cursor** (`~/.cursor/mcp.json`): `{"mcpServers": {"gpu-finder": {"url": "https://gpufindr.com/mcp"}}}`

Tools:

- `search_gpus`: search offers by GPU model, location, max price per hour and min score; sort by price, score or value.
- `fetch_gpu`: get the full record of one offer by id.

Setup guides and the tool reference are at https://gpufindr.com/mcp.html, and the privacy policy is at https://gpufindr.com/privacy.html.

## Architecture

The project is organized into several key components:

### Core Applications

- **`cmd/api/`** - Web API server with frontend interface
- **`cmd/blog/`** - Blog content generation and management system
- **`cmd/scan/`** - GPU scanning service across multiple providers

### Key Features

- **Multi-Provider GPU Scanning**: Monitors GPU availability across Lambda, Lium, RunPod, TensorDock, and Vast.ai
- **REST API**: Provides endpoints for GPU data retrieval and search
- **Web Frontend**: HTML interface for searching and viewing GPU information
- **Automated Blogging**: Daily blog post generation using AI
- **MCP Integration**: Model Context Protocol support for AI interactions

## Components

### GPU Scanning (`cmd/scan/`)
- `lambdaGetter.go` - AWS Lambda GPU monitoring
- `liumGetter.go` - Lium public nodes feed
- `runpodGetter.go` - RunPod GPU tracking
- `tensordockGetter.go` - TensorDock integration
- `vastGetter.go` - Vast.ai monitoring
- `scan.go` - Main scanning orchestrator

### API Server (`cmd/api/`)
- `main.go` - HTTP server and routing
- `gpu.go` - GPU-related API endpoints
- `blog.go` - Blog management API
- `mcp.go` - MCP protocol implementation
- `static.go` - Static file serving
- `frontend/` - HTML templates and UI

### Blog System (`cmd/blog/`)
- `main.go` - Blog generation entry point
- `write.go` - Content creation and publishing
- `upload.go` - Media and asset management
- `types.go` - Data structures

## Installation

1. Clone the repository:
```bash
git clone https://github.com/ShayManor/GpuScanner.git
cd GpuScanner
```
2. Install dependencies:
```bash
go mod tidy
```
3. Set up environment variables:
```bash
export SUPABASE_URL="example"
export SUPABASE_SERVICE_KEY="example"
export OPENAI_API_KEY="example"
... GPU provider keys
```

## Usage

### Running API
```bash
go run ./cmd/api
```

### Manual GPU scan
```bash
go run ./cmd/scan
```

### Generate Article for Blog
```bash
go run ./cmd/blog
```

## Automation

The project includes GitHub Actions workflow (.github/workflows/blog.yaml) that:
- Runs daily at midnight
- Automatically generates articles
- Publishes to Supabase

## API Documentation

- OpenAPI specification: `cmd/api/openapi.yaml`
- Swagger documentation: `docs/swagger.json`

