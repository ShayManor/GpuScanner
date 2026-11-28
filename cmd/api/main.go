// cmd/api/main.go
package main

import (
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	httpSwagger "github.com/swaggo/http-swagger"

	_ "github.com/shaymanor/GpuScanner/docs"
)

func sseMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("X-Accel-Buffering", "no") // Disable nginx buffering
		next.ServeHTTP(w, r)
	})
}

// @title           GPU Catalog API
// @version         1.0
// @description     Read-only list of GPU offers. Updated hourly.
// @BasePath        /
// @schemes         https http
func main() {
	log.Println("Starting API server...")
	r := chi.NewRouter()

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		ExposedHeaders:   []string{"Content-Length"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	log.Println("Setting up Health handler...")

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// MCP Registry proof of domain ownership for the com.gpufindr namespace (public key only).
	r.Get("/.well-known/mcp-registry-auth", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte("v=MCPv1; k=ed25519; p=Cl6/m2kTuFYpCAgQ/sgJPRisxQRqIblJvbePzKBpVm8=\n"))
	})

	log.Println("Setting up gpus handler...")

	r.Get("/gpus", getHandler)
	r.Get("/gpus/count", countHandler)
	r.Get("/blog", blogHandler)

	// Swagger UI at /docs
	r.Route("/docs", func(r chi.Router) {
		r.Get("/", httpSwagger.WrapHandler)  // handles /docs and issues the 301
		r.Get("/*", httpSwagger.WrapHandler) // serves /docs/{files}
	})
	r.Get("/docs/*", httpSwagger.WrapHandler)

	// MCP
	mcpSrv := server.NewMCPServer(
		"GPUFinder-MCP", "0.1.0",
		server.WithToolCapabilities(true),
		server.WithLogging(),
		server.WithRecovery(),
	)

	// search_gpus
	mcpSrv.AddTool(
		mcp.NewTool("search_gpus",
			mcp.WithDescription("Search live cloud GPU rental offers from about a dozen providers (Vast.ai, RunPod, Lambda, Akash, Lium and others), refreshed at least every two hours. "+
				"Use it to find the cheapest or best-value GPU for a workload, or to compare prices for a GPU model across providers. "+
				"Returns a count of matching offers and a JSON array; each offer has id, name, num_gpus, vram_mb, total_cost_ph (USD per hour for the whole offer), "+
				"location, source (provider), reliability, CPU, RAM, disk and network details, and score."),
			mcp.WithTitleAnnotation("Search GPU offers"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithString("query", mcp.Description("Case-insensitive substring of the GPU model name, e.g. \"H100\", \"A100\", \"4090\". Omit or \"*\" for any model.")),
			mcp.WithString("region", mcp.Description("Exact match on the offer's location field; formats vary by provider (e.g. \"California, US\", \"us-southeast-1\"). Omit or \"*\" for any location.")),
			mcp.WithNumber("max_price", mcp.Description("Maximum total_cost_ph in USD per hour. Omit, 0 or -1 for no limit.")),
			mcp.WithNumber("min_score", mcp.Description("Minimum score, 0 to 100, combining GPU compute, memory bandwidth, VRAM, GPU count, reliability, CPU and RAM. Omit or 0 for any.")),
			mcp.WithString("order_by", mcp.Description("Sort as column.direction. total_cost_ph.asc is cheapest first, score.desc is most capable first, score_dollar_ph.desc is best score per dollar. Default updated_at.desc.")),
			mcp.WithNumber("limit", mcp.Description("Maximum offers to return (default 50, max 200).")),
			mcp.WithNumber("offset", mcp.Description("Number of matching offers to skip, for paging (default 0).")),
		),
		searchHandler,
	)

	// fetch_gpu
	mcpSrv.AddTool(
		mcp.NewTool("fetch_gpu",
			mcp.WithDescription("Get the full record of one GPU rental offer by its id, as returned by search_gpus."),
			mcp.WithTitleAnnotation("Get GPU offer"),
			mcp.WithReadOnlyHintAnnotation(true),
			mcp.WithDestructiveHintAnnotation(false),
			mcp.WithString("id", mcp.Required(), mcp.Description("Offer id from a search_gpus result.")),
		),
		fetchHandler,
	)

	sse := server.NewSSEServer(
		mcpSrv,
		server.WithStaticBasePath("/mcp"),
		server.WithSSEEndpoint("/sse"),
		server.WithMessageEndpoint("/message"),
		server.WithBaseURL("https://gpufindr.com"),
		server.WithUseFullURLForMessageEndpoint(true), // some clients require absolute
		server.WithKeepAliveInterval(30*time.Second),
	)

	r.Handle("/mcp/sse", sseMiddleware(sse.SSEHandler()))
	r.Handle("/mcp/message", sse.MessageHandler())
	// Streamable HTTP transport (claude.ai connectors, current MCP clients)
	r.Handle("/mcp", server.NewStreamableHTTPServer(mcpSrv, server.WithStateLess(true)))

	log.Println("Setting up SPA handler...")

	h, err := spaHandler()
	if err != nil {
		log.Printf("Failed to create SPA handler: %v", err)
	} else {
		// GET-only + path guard so /mcp/* never falls through to the SPA
		spa := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if req.Method != http.MethodGet && req.Method != http.MethodHead {
				http.NotFound(w, req)
				return
			}
			// /.well-known/* must 404: an HTML 200 there makes MCP clients think OAuth is required.
			if strings.HasPrefix(req.URL.Path, "/mcp/") ||
				strings.HasPrefix(req.URL.Path, "/.well-known/") ||
				strings.HasPrefix(req.URL.Path, "/gpus") ||
				strings.HasPrefix(req.URL.Path, "/docs/") {
				http.NotFound(w, req)
				return
			}
			h.ServeHTTP(w, req)
		})
		r.Handle("/*", spa) // mount SPA LAST
		r.Handle("/", spa)
	}

	port := "8080"
	if os.Getenv("PORT") != "" {
		port = os.Getenv("PORT")
	}
	addr := "0.0.0.0:" + port
	log.Println("listening on", addr)
	log.Fatal(http.ListenAndServe(addr, r))
}
