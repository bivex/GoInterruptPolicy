package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

// GenerateSystemAnalysis creates a comprehensive system analysis
func (a *SystemAnalyzer) GenerateSystemAnalysis() map[string]interface{} {
	if a.snapshot == nil {
		return map[string]interface{}{"error": "No snapshot loaded"}
	}

	cpuLoad := a.CountInterruptsPerCPU()
	physicalCores := a.GetPhysicalCores()

	analysis := map[string]interface{}{
		"system_overview": map[string]interface{}{
			"total_processors":        a.snapshot.SystemInfo.NumberOfProcessors,
			"hyper_threading":         a.snapshot.CPUInformation.HyperThreading,
			"physical_cores":          len(physicalCores),
			"numa_aware":              a.snapshot.CPUInformation.NumaNode,
			"efficiency_class_aware":  a.snapshot.CPUInformation.EfficiencyClass,
		},
		"device_statistics": map[string]interface{}{
			"total_devices":            a.snapshot.Statistics.TotalDevices,
			"msi_enabled":              a.snapshot.Statistics.MSIEnabledDevices,
			"custom_affinity":          a.snapshot.Statistics.CustomAffinityDevices,
			"network_devices":          len(a.GetDevicesByCategory(CategoryNetwork)),
			"storage_devices":          len(a.GetDevicesByCategory(CategoryStorage)),
			"gpu_devices":              len(a.GetDevicesByCategory(CategoryGPU)),
		},
		"cpu_load_distribution": cpuLoad,
		"recommendations":       a.GenerateRecommendations("balanced"),
		"detected_issues":       a.DetectIssues(),
	}

	return analysis
}

// GenerateRecommendations generates optimization recommendations
func (a *SystemAnalyzer) GenerateRecommendations(workloadType string) []Recommendation {
	if a.snapshot == nil {
		return nil
	}

	var recommendations []Recommendation

	// Analyze high-priority devices
	highPriorityDevices := []DeviceCategory{CategoryGPU, CategoryNetwork, CategoryStorage}

	for _, category := range highPriorityDevices {
		devices := a.GetDevicesByCategory(category)
		for _, device := range devices {
			rec := a.analyzeDevice(device, workloadType)
			if rec != nil {
				recommendations = append(recommendations, *rec)
			}
		}
	}

	// Analyze MSI configurations
	for i := range a.snapshot.Devices {
		device := &a.snapshot.Devices[i]
		if a.IsHighPriorityDevice(device) {
			msiRec := a.analyzeMSIConfig(device)
			if msiRec != nil {
				// Find or create recommendation for this device
				found := false
				for j := range recommendations {
					if recommendations[j].DevObjName == device.DevObjName {
						recommendations[j].MSIRecommendation = msiRec
						found = true
						break
					}
				}
				if !found {
					recommendations = append(recommendations, Recommendation{
						DeviceName:        device.DeviceDesc,
						DevObjName:        device.DevObjName,
						Category:          string(a.CategorizeDevice(device)),
						CurrentPolicy:     device.AffinityPolicy.DevicePolicy,
						CurrentCPUs:       device.AffinityPolicy.AssignedProcessors,
						RecommendedPolicy: device.AffinityPolicy.DevicePolicy,
						RecommendedCPUs:   device.AffinityPolicy.AssignedProcessors,
						Reason:            "MSI configuration optimization",
						Priority:          "Medium",
						MSIRecommendation: msiRec,
					})
				}
			}
		}
	}

	return recommendations
}

// analyzeDevice analyzes a single device and generates recommendations
func (a *SystemAnalyzer) analyzeDevice(device *Device, workloadType string) *Recommendation {
	category := a.CategorizeDevice(device)
	currentPolicy := device.AffinityPolicy.DevicePolicy
	currentCPUs := device.AffinityPolicy.AssignedProcessors

	var recommendedPolicy string
	var recommendedCPUs []int
	var reason string
	var priority string

	switch workloadType {
	case "gaming":
		// Gaming: Isolate high-priority devices to specific cores
		if category == CategoryGPU {
			// GPU on last physical cores
			physicalCores := a.GetPhysicalCores()
			if len(physicalCores) >= 2 {
				recommendedCPUs = []int{physicalCores[len(physicalCores)-1]}
				recommendedPolicy = "Specified Processors"
				reason = "Isolate GPU interrupts to dedicated core for gaming performance"
				priority = "High"
			}
		} else if category == CategoryNetwork {
			// Network on dedicated core(s)
			leastLoaded := a.GetLeastLoadedCores(2)
			if len(leastLoaded) > 0 {
				recommendedCPUs = leastLoaded[:1]
				recommendedPolicy = "Specified Processors"
				reason = "Dedicate core to network interrupts for low-latency gaming"
				priority = "High"
			}
		} else if category == CategoryStorage {
			// Storage on separate cores
			leastLoaded := a.GetLeastLoadedCores(2)
			if len(leastLoaded) >= 2 {
				recommendedCPUs = leastLoaded[1:2]
				recommendedPolicy = "Specified Processors"
				reason = "Separate storage interrupts from network/GPU"
				priority = "Medium"
			}
		}

	case "server":
		// Server: Spread load, use NUMA-aware placement
		if category == CategoryNetwork {
			// Spread network interrupts across multiple cores
			physicalCores := a.GetPhysicalCores()
			if len(physicalCores) >= 4 {
				recommendedCPUs = physicalCores[:4]
				recommendedPolicy = "Specified Processors"
				reason = "Distribute network load across multiple cores for throughput"
				priority = "High"
			}
		} else if category == CategoryStorage {
			// Storage on multiple cores
			physicalCores := a.GetPhysicalCores()
			if len(physicalCores) >= 4 {
				recommendedCPUs = physicalCores[2:4]
				recommendedPolicy = "Specified Processors"
				reason = "Dedicate cores to storage I/O for server workloads"
				priority = "High"
			}
		}

	case "latency_sensitive":
		// Latency-sensitive: Pin to specific cores, avoid core 0
		if a.IsHighPriorityDevice(device) {
			leastLoaded := a.GetLeastLoadedCores(3)
			// Avoid core 0 if possible
			for i, core := range leastLoaded {
				if core != 0 {
					recommendedCPUs = []int{leastLoaded[i]}
					break
				}
			}
			if len(recommendedCPUs) == 0 && len(leastLoaded) > 0 {
				recommendedCPUs = []int{leastLoaded[0]}
			}
			recommendedPolicy = "Specified Processors"
			reason = "Pin to dedicated core for consistent low latency"
			priority = "High"
		}

	case "throughput":
		// Throughput: Spread across all available cores
		if a.IsHighPriorityDevice(device) {
			recommendedCPUs = a.GetPhysicalCores()
			recommendedPolicy = "Spread Messages Across All Processors"
			reason = "Maximize throughput by distributing across all cores"
			priority = "Medium"
		}

	default: // balanced
		// Balanced: Smart distribution based on device type
		if category == CategoryGPU || category == CategoryNetwork {
			leastLoaded := a.GetLeastLoadedCores(2)
			if len(leastLoaded) > 0 {
				recommendedCPUs = leastLoaded[:1]
				recommendedPolicy = "Specified Processors"
				reason = "Balance performance and system load"
				priority = "Medium"
			}
		}
	}

	// Only return recommendation if there's a change
	if recommendedPolicy == "" ||
	   (recommendedPolicy == currentPolicy && equalIntSlices(recommendedCPUs, currentCPUs)) {
		return nil
	}

	return &Recommendation{
		DeviceName:        device.DeviceDesc,
		DevObjName:        device.DevObjName,
		Category:          string(category),
		CurrentPolicy:     currentPolicy,
		CurrentCPUs:       currentCPUs,
		RecommendedPolicy: recommendedPolicy,
		RecommendedCPUs:   recommendedCPUs,
		Reason:            reason,
		Priority:          priority,
	}
}

// analyzeMSIConfig analyzes MSI configuration and provides recommendations
func (a *SystemAnalyzer) analyzeMSIConfig(device *Device) *MSIRecommendation {
	msi := device.MSIConfiguration

	// Skip if device doesn't support MSI
	if msi.MSISupported == "Not Supported" {
		return nil
	}

	var rec *MSIRecommendation

	// Recommend enabling MSI if supported but disabled
	if msi.MSISupported == "Disabled" || msi.MSISupportedValue == 0 {
		rec = &MSIRecommendation{
			CurrentMSI:       msi.MSISupported,
			RecommendedMSI:   "Enabled",
			CurrentLimit:     msi.MessageNumberLimit,
			RecommendedLimit: msi.MaxMSILimit,
			Reason:           "MSI provides better interrupt performance and lower latency",
		}
	} else if msi.MSISupportedValue == 1 {
		// MSI is enabled, check if limit is optimal
		if msi.MessageNumberLimit < msi.MaxMSILimit && a.IsHighPriorityDevice(device) {
			rec = &MSIRecommendation{
				CurrentMSI:       msi.MSISupported,
				RecommendedMSI:   "Enabled",
				CurrentLimit:     msi.MessageNumberLimit,
				RecommendedLimit: msi.MaxMSILimit,
				Reason:           "Increase MSI limit to maximum for better multi-queue performance",
			}
		}
	}

	return rec
}

// DetectIssues detects potential configuration issues
func (a *SystemAnalyzer) DetectIssues() []Conflict {
	if a.snapshot == nil {
		return nil
	}

	var conflicts []Conflict
	cpuLoad := a.CountInterruptsPerCPU()

	// Check for CPU 0 overload
	if cpuLoad[0] > 10 {
		var affectedDevices []string
		for _, device := range a.snapshot.Devices {
			if len(device.AffinityPolicy.AssignedProcessors) == 0 ||
			   contains(device.AffinityPolicy.AssignedProcessors, 0) {
				if a.IsHighPriorityDevice(&device) {
					affectedDevices = append(affectedDevices, device.DeviceDesc)
				}
			}
		}

		if len(affectedDevices) > 0 {
			conflicts = append(conflicts, Conflict{
				Type:            "CPU0_OVERLOAD",
				Description:     fmt.Sprintf("CPU 0 is handling %d interrupts, including high-priority devices", cpuLoad[0]),
				Severity:        "High",
				AffectedDevices: affectedDevices,
				AffectedCPUs:    []int{0},
				Recommendation:  "Move high-priority device interrupts away from CPU 0",
			})
		}
	}

	// Check for imbalanced load
	var maxLoad, minLoad int
	for _, load := range cpuLoad {
		if load > maxLoad {
			maxLoad = load
		}
		if minLoad == 0 || load < minLoad {
			minLoad = load
		}
	}

	if maxLoad > minLoad*3 && maxLoad > 5 {
		conflicts = append(conflicts, Conflict{
			Type:        "LOAD_IMBALANCE",
			Description: fmt.Sprintf("Interrupt load is heavily imbalanced (max: %d, min: %d)", maxLoad, minLoad),
			Severity:    "Medium",
			Recommendation: "Redistribute interrupts more evenly across CPUs",
		})
	}

	// Check for disabled MSI on capable devices
	var msiDisabled []string
	for _, device := range a.snapshot.Devices {
		if device.MSIConfiguration.MSISupported == "Disabled" &&
		   device.MSIConfiguration.MaxMSILimit > 0 &&
		   a.IsHighPriorityDevice(&device) {
			msiDisabled = append(msiDisabled, device.DeviceDesc)
		}
	}

	if len(msiDisabled) > 0 {
		conflicts = append(conflicts, Conflict{
			Type:            "MSI_DISABLED",
			Description:     "High-priority devices have MSI disabled despite being capable",
			Severity:        "Medium",
			AffectedDevices: msiDisabled,
			Recommendation:  "Enable MSI for better interrupt performance",
		})
	}

	return conflicts
}

// Helper functions

func equalIntSlices(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func contains(slice []int, val int) bool {
	for _, v := range slice {
		if v == val {
			return true
		}
	}
	return false
}

// Tool Handlers

func (a *SystemAnalyzer) RecommendDeviceAffinityHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if a.snapshot == nil {
		if err := a.LoadSnapshot(""); err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to load snapshot: %v", err)), nil
		}
	}

	deviceName, err := request.RequireString("device_name")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	args := request.GetArguments()
	workloadType := "balanced"
	if wt, ok := args["workload_type"].(string); ok && wt != "" {
		workloadType = wt
	}

	devices := a.FindDevicesByName(deviceName)
	if len(devices) == 0 {
		return mcp.NewToolResultError(fmt.Sprintf("No devices found matching '%s'", deviceName)), nil
	}

	var recommendations []Recommendation
	for _, device := range devices {
		rec := a.analyzeDevice(device, workloadType)
		if rec != nil {
			recommendations = append(recommendations, *rec)
		} else {
			// Device is already optimal
			recommendations = append(recommendations, Recommendation{
				DeviceName:        device.DeviceDesc,
				DevObjName:        device.DevObjName,
				Category:          string(a.CategorizeDevice(device)),
				CurrentPolicy:     device.AffinityPolicy.DevicePolicy,
				CurrentCPUs:       device.AffinityPolicy.AssignedProcessors,
				RecommendedPolicy: device.AffinityPolicy.DevicePolicy,
				RecommendedCPUs:   device.AffinityPolicy.AssignedProcessors,
				Reason:            "Current configuration is already optimal",
				Priority:          "None",
			})
		}
	}

	data, err := json.MarshalIndent(map[string]interface{}{
		"workload_type":   workloadType,
		"devices_found":   len(devices),
		"recommendations": recommendations,
	}, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to generate recommendations: %v", err)), nil
	}

	return mcp.NewToolResultText(string(data)), nil
}

func (a *SystemAnalyzer) DetectConflictsHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if a.snapshot == nil {
		if err := a.LoadSnapshot(""); err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to load snapshot: %v", err)), nil
		}
	}

	conflicts := a.DetectIssues()

	data, err := json.MarshalIndent(map[string]interface{}{
		"total_conflicts": len(conflicts),
		"conflicts":       conflicts,
	}, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to generate conflict report: %v", err)), nil
	}

	return mcp.NewToolResultText(string(data)), nil
}

func (a *SystemAnalyzer) RecommendMSISettingsHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if a.snapshot == nil {
		if err := a.LoadSnapshot(""); err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to load snapshot: %v", err)), nil
		}
	}

	var recommendations []map[string]interface{}

	for i := range a.snapshot.Devices {
		device := &a.snapshot.Devices[i]
		msiRec := a.analyzeMSIConfig(device)
		if msiRec != nil {
			recommendations = append(recommendations, map[string]interface{}{
				"device":          device.DeviceDesc,
				"dev_obj_name":    device.DevObjName,
				"category":        string(a.CategorizeDevice(device)),
				"recommendation":  msiRec,
			})
		}
	}

	data, err := json.MarshalIndent(map[string]interface{}{
		"total_recommendations": len(recommendations),
		"recommendations":       recommendations,
	}, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to generate MSI recommendations: %v", err)), nil
	}

	return mcp.NewToolResultText(string(data)), nil
}

func (a *SystemAnalyzer) VisualizeCPUTopologyHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if a.snapshot == nil {
		if err := a.LoadSnapshot(""); err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to load snapshot: %v", err)), nil
		}
	}

	cpuLoad := a.CountInterruptsPerCPU()

	var output strings.Builder
	output.WriteString("CPU Topology and Interrupt Distribution\n")
	output.WriteString("========================================\n\n")

	output.WriteString(fmt.Sprintf("Total Processors: %d\n", a.snapshot.SystemInfo.NumberOfProcessors))
	output.WriteString(fmt.Sprintf("HyperThreading: %v\n", a.snapshot.CPUInformation.HyperThreading))
	output.WriteString(fmt.Sprintf("Physical Cores: %d\n\n", len(a.GetPhysicalCores())))

	output.WriteString("Interrupt Distribution:\n")
	for cpu := 0; cpu < int(a.snapshot.SystemInfo.NumberOfProcessors); cpu++ {
		load := cpuLoad[cpu]
		bar := strings.Repeat("█", load)
		output.WriteString(fmt.Sprintf("CPU %2d: %3d interrupts %s\n", cpu, load, bar))
	}

	if a.snapshot.CPUInformation.EfficiencyClass {
		output.WriteString("\nEfficiency Classes:\n")
		classes := a.GetCoresByEfficiencyClass()
		for class, cores := range classes {
			output.WriteString(fmt.Sprintf("  Class %d: %v\n", class, cores))
		}
	}

	return mcp.NewToolResultText(output.String()), nil
}

func (a *SystemAnalyzer) CompareConfigurationsHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if a.snapshot == nil {
		if err := a.LoadSnapshot(""); err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to load snapshot: %v", err)), nil
		}
	}

	workloadType, err := request.RequireString("workload_type")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	currentConfig := a.summarizeCurrentConfig()
	recommendations := a.GenerateRecommendations(workloadType)

	data, err := json.MarshalIndent(map[string]interface{}{
		"workload_type":      workloadType,
		"current_config":     currentConfig,
		"recommendations":    recommendations,
		"total_changes":      len(recommendations),
	}, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to generate comparison: %v", err)), nil
	}

	return mcp.NewToolResultText(string(data)), nil
}

func (a *SystemAnalyzer) summarizeCurrentConfig() map[string]interface{} {
	cpuLoad := a.CountInterruptsPerCPU()

	var maxLoad, totalLoad int
	for _, load := range cpuLoad {
		totalLoad += load
		if load > maxLoad {
			maxLoad = load
		}
	}

	avgLoad := float64(totalLoad) / float64(a.snapshot.SystemInfo.NumberOfProcessors)

	return map[string]interface{}{
		"custom_affinity_devices": a.snapshot.Statistics.CustomAffinityDevices,
		"msi_enabled_devices":     a.snapshot.Statistics.MSIEnabledDevices,
		"max_cpu_load":            maxLoad,
		"avg_cpu_load":            avgLoad,
		"cpu_load_distribution":   cpuLoad,
	}
}
