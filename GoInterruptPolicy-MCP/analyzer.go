package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

// SystemAnalyzer analyzes system interrupt configuration
type SystemAnalyzer struct {
	snapshot     *SystemSnapshot
	snapshotPath string
}

// NewSystemAnalyzer creates a new system analyzer
func NewSystemAnalyzer() *SystemAnalyzer {
	return &SystemAnalyzer{}
}

// LoadSnapshot loads the system snapshot from JSON file
func (a *SystemAnalyzer) LoadSnapshot(path string) error {
	// Default path
	if path == "" {
		path = "../GoInterruptPolicy/mcp/CurrentSystem.json"
	}

	// Make path absolute
	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	data, err := os.ReadFile(absPath)
	if err != nil {
		return fmt.Errorf("failed to read system snapshot: %w", err)
	}

	var snapshot SystemSnapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return fmt.Errorf("failed to parse system snapshot: %w", err)
	}

	a.snapshot = &snapshot
	a.snapshotPath = absPath
	return nil
}

// GetCurrentSystemResource returns the current system configuration as a resource
func (a *SystemAnalyzer) GetCurrentSystemResource() ([]mcp.ResourceContents, error) {
	if a.snapshot == nil {
		if err := a.LoadSnapshot(""); err != nil {
			return nil, err
		}
	}

	data, err := json.MarshalIndent(a.snapshot, "", "  ")
	if err != nil {
		return nil, err
	}

	return []mcp.ResourceContents{
		mcp.TextResourceContents{
			URI:      "system://current",
			MIMEType: "application/json",
			Text:     string(data),
		},
	}, nil
}

// CategorizeDevice determines the category of a device
func (a *SystemAnalyzer) CategorizeDevice(device *Device) DeviceCategory {
	name := strings.ToLower(device.DeviceDesc)

	// High-priority devices
	if strings.Contains(name, "gpu") || strings.Contains(name, "graphics") ||
	   strings.Contains(name, "nvidia") || strings.Contains(name, "amd") ||
	   strings.Contains(name, "radeon") || strings.Contains(name, "geforce") {
		return CategoryGPU
	}

	// Network devices
	if strings.Contains(name, "ethernet") || strings.Contains(name, "wi-fi") ||
	   strings.Contains(name, "wireless") || strings.Contains(name, "network") ||
	   strings.Contains(name, "wi-fi") || strings.Contains(name, "802.11") {
		return CategoryNetwork
	}

	// Storage devices
	if strings.Contains(name, "nvme") || strings.Contains(name, "sata") ||
	   strings.Contains(name, "ahci") || strings.Contains(name, "storage") ||
	   strings.Contains(name, "disk") {
		return CategoryStorage
	}

	// Audio devices
	if strings.Contains(name, "audio") || strings.Contains(name, "sound") ||
	   strings.Contains(name, "realtek") || strings.Contains(name, "speaker") ||
	   strings.Contains(name, "microphone") {
		return CategoryAudio
	}

	// USB controllers
	if strings.Contains(name, "usb") || strings.Contains(name, "xhci") ||
	   strings.Contains(name, "ehci") {
		return CategoryUSB
	}

	// Input devices
	if strings.Contains(name, "keyboard") || strings.Contains(name, "mouse") ||
	   strings.Contains(name, "hid") {
		return CategoryInput
	}

	return CategoryOther
}

// IsHighPriorityDevice determines if a device should be high priority
func (a *SystemAnalyzer) IsHighPriorityDevice(device *Device) bool {
	category := a.CategorizeDevice(device)
	return category == CategoryGPU || category == CategoryNetwork || category == CategoryStorage
}

// GetPhysicalCores returns the list of physical core indices
func (a *SystemAnalyzer) GetPhysicalCores() []int {
	if a.snapshot == nil {
		return nil
	}

	seen := make(map[uint8]bool)
	var physicalCores []int

	for _, cpu := range a.snapshot.CPUInformation.CPUs {
		if !seen[cpu.CoreIndex] {
			seen[cpu.CoreIndex] = true
			physicalCores = append(physicalCores, int(cpu.LogicalProcessorIndex))
		}
	}

	return physicalCores
}

// GetLogicalCores returns all logical processor indices
func (a *SystemAnalyzer) GetLogicalCores() []int {
	if a.snapshot == nil {
		return nil
	}

	cores := make([]int, len(a.snapshot.CPUInformation.CPUs))
	for i, cpu := range a.snapshot.CPUInformation.CPUs {
		cores[i] = int(cpu.LogicalProcessorIndex)
	}
	return cores
}

// GetCoresByEfficiencyClass returns cores grouped by efficiency class
func (a *SystemAnalyzer) GetCoresByEfficiencyClass() map[uint8][]int {
	if a.snapshot == nil {
		return nil
	}

	classes := make(map[uint8][]int)
	for _, cpu := range a.snapshot.CPUInformation.CPUs {
		classes[cpu.EfficiencyClass] = append(classes[cpu.EfficiencyClass], int(cpu.LogicalProcessorIndex))
	}
	return classes
}

// FindDevicesByName finds devices matching the given name pattern
func (a *SystemAnalyzer) FindDevicesByName(pattern string) []*Device {
	if a.snapshot == nil {
		return nil
	}

	pattern = strings.ToLower(pattern)
	var matches []*Device

	for i := range a.snapshot.Devices {
		device := &a.snapshot.Devices[i]
		name := strings.ToLower(device.DeviceDesc)
		friendlyName := strings.ToLower(device.FriendlyName)

		if strings.Contains(name, pattern) || strings.Contains(friendlyName, pattern) {
			matches = append(matches, device)
		}
	}

	return matches
}

// GetDevicesByCategory returns all devices in a specific category
func (a *SystemAnalyzer) GetDevicesByCategory(category DeviceCategory) []*Device {
	if a.snapshot == nil {
		return nil
	}

	var devices []*Device
	for i := range a.snapshot.Devices {
		device := &a.snapshot.Devices[i]
		if a.CategorizeDevice(device) == category {
			devices = append(devices, device)
		}
	}
	return devices
}

// CountInterruptsPerCPU counts how many devices are assigned to each CPU
func (a *SystemAnalyzer) CountInterruptsPerCPU() map[int]int {
	if a.snapshot == nil {
		return nil
	}

	counts := make(map[int]int)

	for _, device := range a.snapshot.Devices {
		if len(device.AffinityPolicy.AssignedProcessors) > 0 {
			// Device has specific CPU assignment
			for _, cpu := range device.AffinityPolicy.AssignedProcessors {
				counts[cpu]++
			}
		} else if device.AffinityPolicy.DevicePolicyValue == 0 {
			// Default policy - spreads across all CPUs
			for _, cpu := range a.GetLogicalCores() {
				counts[cpu]++
			}
		}
	}

	return counts
}

// GetLeastLoadedCores returns cores with the least interrupt load
func (a *SystemAnalyzer) GetLeastLoadedCores(count int) []int {
	cpuLoad := a.CountInterruptsPerCPU()
	allCores := a.GetLogicalCores()

	// Sort cores by load
	type coreLoad struct {
		core int
		load int
	}

	var loads []coreLoad
	for _, core := range allCores {
		loads = append(loads, coreLoad{core: core, load: cpuLoad[core]})
	}

	// Simple bubble sort (good enough for small arrays)
	for i := 0; i < len(loads); i++ {
		for j := i + 1; j < len(loads); j++ {
			if loads[j].load < loads[i].load {
				loads[i], loads[j] = loads[j], loads[i]
			}
		}
	}

	// Return the least loaded cores
	result := make([]int, 0, count)
	for i := 0; i < count && i < len(loads); i++ {
		result = append(result, loads[i].core)
	}

	return result
}

// AnalyzeSystemHandler handles the analyze_system tool call
func (a *SystemAnalyzer) AnalyzeSystemHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args := request.GetArguments()
	jsonPath := ""
	if path, ok := args["json_path"].(string); ok {
		jsonPath = path
	}

	if err := a.LoadSnapshot(jsonPath); err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to load system snapshot: %v", err)), nil
	}

	// Generate comprehensive analysis
	analysis := a.GenerateSystemAnalysis()

	data, err := json.MarshalIndent(analysis, "", "  ")
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to generate analysis: %v", err)), nil
	}

	return mcp.NewToolResultText(string(data)), nil
}
