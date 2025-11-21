package main

import (
	"context"
	"log"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	// Create MCP server for interrupt policy optimization
	s := server.NewMCPServer(
		"GoInterruptPolicy Optimizer",
		"1.0.0",
		server.WithToolCapabilities(false),
		server.WithRecovery(),
	)

	// Initialize the analyzer
	analyzer := NewSystemAnalyzer()

	// Add resource to expose current system configuration
	s.AddResource(
		mcp.NewResource(
			"system://current",
			"Current System Configuration",
			mcp.WithResourceDescription("Current interrupt policy configuration from CurrentSystem.json"),
			mcp.WithMIMEType("application/json"),
		),
		func(ctx context.Context, request mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
			return analyzer.GetCurrentSystemResource()
		},
	)

	// Tool 1: Analyze system and get recommendations
	s.AddTool(
		mcp.NewTool("analyze_system",
			mcp.WithDescription("Analyze the current system configuration and provide optimization recommendations"),
			mcp.WithString("json_path",
				mcp.Description("Path to CurrentSystem.json file (default: ../GoInterruptPolicy/mcp/CurrentSystem.json)"),
			),
		),
		func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return analyzer.AnalyzeSystemHandler(ctx, request)
		},
	)

	// Tool 2: Get device-specific recommendations
	s.AddTool(
		mcp.NewTool("recommend_device_affinity",
			mcp.WithDescription("Get CPU affinity recommendations for a specific device"),
			mcp.WithString("device_name",
				mcp.Required(),
				mcp.Description("Name or partial name of the device (e.g., 'Wi-Fi', 'Ethernet', 'GPU')"),
			),
			mcp.WithString("workload_type",
				mcp.Description("Type of workload (gaming, server, latency_sensitive, throughput)"),
				mcp.Enum("gaming", "server", "latency_sensitive", "throughput", "balanced"),
			),
		),
		func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return analyzer.RecommendDeviceAffinityHandler(ctx, request)
		},
	)

	// Tool 3: Generate optimization script
	s.AddTool(
		mcp.NewTool("generate_optimization_script",
			mcp.WithDescription("Generate a PowerShell or batch script to apply recommended optimizations"),
			mcp.WithString("optimization_type",
				mcp.Required(),
				mcp.Description("Type of optimization to apply"),
				mcp.Enum("gaming", "server", "workstation", "custom"),
			),
			mcp.WithString("output_format",
				mcp.Description("Output format for the script"),
				mcp.Enum("powershell", "batch", "commands"),
			),
		),
		func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return analyzer.GenerateOptimizationScriptHandler(ctx, request)
		},
	)

	// Tool 4: Detect interrupt conflicts
	s.AddTool(
		mcp.NewTool("detect_conflicts",
			mcp.WithDescription("Detect potential interrupt conflicts and bottlenecks in current configuration"),
		),
		func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return analyzer.DetectConflictsHandler(ctx, request)
		},
	)

	// Tool 5: Get CPU topology visualization
	s.AddTool(
		mcp.NewTool("visualize_cpu_topology",
			mcp.WithDescription("Get a visual representation of CPU topology and current interrupt distribution"),
		),
		func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return analyzer.VisualizeCPUTopologyHandler(ctx, request)
		},
	)

	// Tool 6: Compare configurations
	s.AddTool(
		mcp.NewTool("compare_configurations",
			mcp.WithDescription("Compare current configuration with recommended optimal settings"),
			mcp.WithString("workload_type",
				mcp.Required(),
				mcp.Description("Target workload type for comparison"),
				mcp.Enum("gaming", "server", "workstation", "balanced"),
			),
		),
		func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return analyzer.CompareConfigurationsHandler(ctx, request)
		},
	)

	// Tool 7: Get MSI optimization recommendations
	s.AddTool(
		mcp.NewTool("recommend_msi_settings",
			mcp.WithDescription("Get MSI/MSI-X optimization recommendations for devices"),
		),
		func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return analyzer.RecommendMSISettingsHandler(ctx, request)
		},
	)

	log.Println("Starting GoInterruptPolicy MCP Server...")
	if err := server.ServeStdio(s); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
