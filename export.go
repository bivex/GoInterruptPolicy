package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// SystemSnapshot represents the complete system configuration
type SystemSnapshot struct {
	Timestamp      time.Time         `json:"timestamp"`
	SystemInfo     SystemInfoExport  `json:"system_info"`
	CPUInformation CPUInfoExport     `json:"cpu_information"`
	Devices        []DeviceExport    `json:"devices"`
	Statistics     StatisticsExport  `json:"statistics"`
}

// SystemInfoExport contains basic system information
type SystemInfoExport struct {
	NumberOfProcessors uint32 `json:"number_of_processors"`
	PageSize           uint32 `json:"page_size"`
	ProcessorType      uint32 `json:"processor_type"`
}

// CPUInfoExport contains detailed CPU configuration
type CPUInfoExport struct {
	HyperThreading    bool           `json:"hyper_threading"`
	CoreCount         int            `json:"core_count"`
	MaxThreadsPerCore int            `json:"max_threads_per_core"`
	NumaNode          bool           `json:"numa_node"`
	LastLevelCache    bool           `json:"last_level_cache"`
	EfficiencyClass   bool           `json:"efficiency_class"`
	CPUs              []CPUExport    `json:"cpus"`
	Layout            []CoreLayout   `json:"layout"`
}

// CPUExport represents individual CPU core information
type CPUExport struct {
	ID                    uint32 `json:"id"`
	CoreIndex             uint8  `json:"core_index"`
	LogicalProcessorIndex uint8  `json:"logical_processor_index"`
	LastLevelCacheIndex   uint8  `json:"last_level_cache_index"`
	EfficiencyClass       uint8  `json:"efficiency_class"`
	NumaNodeIndex         uint8  `json:"numa_node_index"`
}

// DeviceExport represents device interrupt configuration
type DeviceExport struct {
	DeviceDesc          string   `json:"device_desc"`
	FriendlyName        string   `json:"friendly_name,omitempty"`
	DevObjName          string   `json:"dev_obj_name"`
	LocationInformation string   `json:"location_information,omitempty"`
	LastChange          string   `json:"last_change,omitempty"`
	AffinityPolicy      AffinityPolicyExport `json:"affinity_policy"`
	MSIConfiguration    MSIConfigExport      `json:"msi_configuration"`
	InterruptType       string   `json:"interrupt_type"`
}

// AffinityPolicyExport contains interrupt affinity settings
type AffinityPolicyExport struct {
	DevicePolicy          string   `json:"device_policy"`
	DevicePolicyValue     uint32   `json:"device_policy_value"`
	DevicePriority        string   `json:"device_priority"`
	DevicePriorityValue   uint32   `json:"device_priority_value"`
	AssignedProcessors    []int    `json:"assigned_processors,omitempty"`
	AssignmentSetOverride uint64   `json:"assignment_set_override"`
}

// MSIConfigExport contains MSI/MSI-X configuration
type MSIConfigExport struct {
	MSISupported       string `json:"msi_supported"`
	MSISupportedValue  uint32 `json:"msi_supported_value"`
	MessageNumberLimit uint32 `json:"message_number_limit,omitempty"`
	MaxMSILimit        uint32 `json:"max_msi_limit,omitempty"`
}

// StatisticsExport provides summary statistics
type StatisticsExport struct {
	TotalDevices       int `json:"total_devices"`
	MSIEnabledDevices  int `json:"msi_enabled_devices"`
	CustomAffinityDevices int `json:"custom_affinity_devices"`
}

// ExportSystemSnapshot creates a JSON file with current system configuration
func ExportSystemSnapshot(devices []Device, outputDir string) error {
	// Create output directory if it doesn't exist
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	snapshot := SystemSnapshot{
		Timestamp:      time.Now(),
		SystemInfo:     exportSystemInfo(),
		CPUInformation: exportCPUInfo(),
		Devices:        exportDevices(devices),
	}

	// Calculate statistics
	snapshot.Statistics = calculateStatistics(devices)

	// Marshal to JSON with indentation
	jsonData, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	// Write to file
	outputPath := filepath.Join(outputDir, "CurrentSystem.json")
	if err := os.WriteFile(outputPath, jsonData, 0644); err != nil {
		return fmt.Errorf("failed to write JSON file: %w", err)
	}

	fmt.Printf("System snapshot exported to: %s\n", outputPath)
	return nil
}

func exportSystemInfo() SystemInfoExport {
	return SystemInfoExport{
		NumberOfProcessors: sysInfo.NumberOfProcessors,
		PageSize:           sysInfo.PageSize,
		ProcessorType:      sysInfo.ProcessorType,
	}
}

func exportCPUInfo() CPUInfoExport {
	cpus := make([]CPUExport, len(cs.CPU))
	for i, cpu := range cs.CPU {
		cpus[i] = CPUExport{
			ID:                    cpu.Id,
			CoreIndex:             cpu.CoreIndex,
			LogicalProcessorIndex: cpu.LogicalProcessorIndex,
			LastLevelCacheIndex:   cpu.LastLevelCacheIndex,
			EfficiencyClass:       cpu.EfficiencyClass,
			NumaNodeIndex:         cpu.NumaNodeIndex,
		}
	}

	return CPUInfoExport{
		HyperThreading:    cs.HyperThreading,
		CoreCount:         cs.CoreCount,
		MaxThreadsPerCore: cs.MaxThreadsPerCore,
		NumaNode:          cs.NumaNode,
		LastLevelCache:    cs.LastLevelCache,
		EfficiencyClass:   cs.EfficiencyClass,
		CPUs:              cpus,
		Layout:            cs.Layout,
	}
}

func exportDevices(devices []Device) []DeviceExport {
	exported := make([]DeviceExport, 0, len(devices))

	for _, dev := range devices {
		deviceExport := DeviceExport{
			DeviceDesc:          dev.DeviceDesc,
			FriendlyName:        dev.FriendlyName,
			DevObjName:          dev.DevObjName,
			LocationInformation: dev.LocationInformation,
			AffinityPolicy:      exportAffinityPolicy(dev),
			MSIConfiguration:    exportMSIConfig(dev),
			InterruptType:       interruptType(dev.InterruptTypeMap),
		}

		if !dev.LastChange.IsZero() {
			deviceExport.LastChange = dev.LastChange.Format("2006-01-02 15:04:05")
		}

		exported = append(exported, deviceExport)
	}

	return exported
}

func exportAffinityPolicy(dev Device) AffinityPolicyExport {
	policy := AffinityPolicyExport{
		DevicePolicy:          devicePolicyToString(dev.DevicePolicy),
		DevicePolicyValue:     dev.DevicePolicy,
		DevicePriority:        devicePriorityToString(dev.DevicePriority),
		DevicePriorityValue:   dev.DevicePriority,
		AssignmentSetOverride: uint64(dev.AssignmentSetOverride),
	}

	// Extract assigned processors
	if dev.AssignmentSetOverride != ZeroBit {
		processors := make([]int, 0)
		for i := 0; i < len(CPUBits); i++ {
			if Has(dev.AssignmentSetOverride, CPUBits[i]) {
				processors = append(processors, i)
			}
		}
		policy.AssignedProcessors = processors
	}

	return policy
}

func exportMSIConfig(dev Device) MSIConfigExport {
	return MSIConfigExport{
		MSISupported:       msiSupportedToString(dev.MsiSupported),
		MSISupportedValue:  dev.MsiSupported,
		MessageNumberLimit: dev.MessageNumberLimit,
		MaxMSILimit:        dev.MaxMSILimit,
	}
}

func calculateStatistics(devices []Device) StatisticsExport {
	stats := StatisticsExport{
		TotalDevices: len(devices),
	}

	for _, dev := range devices {
		if dev.MsiSupported == 1 {
			stats.MSIEnabledDevices++
		}
		if dev.AssignmentSetOverride != ZeroBit {
			stats.CustomAffinityDevices++
		}
	}

	return stats
}

func devicePolicyToString(policy uint32) string {
	switch policy {
	case IrqPolicyMachineDefault:
		return "Default"
	case IrqPolicyAllCloseProcessors:
		return "All Close Processors"
	case IrqPolicyOneCloseProcessor:
		return "One Close Processor"
	case IrqPolicyAllProcessorsInMachine:
		return "All Processors In Machine"
	case IrqPolicySpecifiedProcessors:
		return "Specified Processors"
	case IrqPolicySpreadMessagesAcrossAllProcessors:
		return "Spread Messages Across All Processors"
	default:
		return fmt.Sprintf("Unknown(%d)", policy)
	}
}

func devicePriorityToString(priority uint32) string {
	switch priority {
	case 0:
		return "Undefined"
	case 1:
		return "Low"
	case 2:
		return "Normal"
	case 3:
		return "High"
	default:
		return fmt.Sprintf("Unknown(%d)", priority)
	}
}

func msiSupportedToString(msi uint32) string {
	switch msi {
	case 0:
		return "Disabled"
	case 1:
		return "Enabled"
	case 2:
		return "Not Supported"
	default:
		return fmt.Sprintf("Unknown(%d)", msi)
	}
}
