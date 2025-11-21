package main

import "time"

// SystemSnapshot represents the complete system configuration
type SystemSnapshot struct {
	Timestamp      time.Time        `json:"timestamp"`
	SystemInfo     SystemInfo       `json:"system_info"`
	CPUInformation CPUInfo          `json:"cpu_information"`
	Devices        []Device         `json:"devices"`
	Statistics     Statistics       `json:"statistics"`
}

// SystemInfo contains basic system information
type SystemInfo struct {
	NumberOfProcessors uint32 `json:"number_of_processors"`
	PageSize           uint32 `json:"page_size"`
	ProcessorType      uint32 `json:"processor_type"`
}

// CPUInfo contains detailed CPU configuration
type CPUInfo struct {
	HyperThreading    bool         `json:"hyper_threading"`
	CoreCount         int          `json:"core_count"`
	MaxThreadsPerCore int          `json:"max_threads_per_core"`
	NumaNode          bool         `json:"numa_node"`
	LastLevelCache    bool         `json:"last_level_cache"`
	EfficiencyClass   bool         `json:"efficiency_class"`
	CPUs              []CPU        `json:"cpus"`
	Layout            []CoreLayout `json:"layout"`
}

// CPU represents individual CPU core information
type CPU struct {
	ID                    uint32 `json:"id"`
	CoreIndex             uint8  `json:"core_index"`
	LogicalProcessorIndex uint8  `json:"logical_processor_index"`
	LastLevelCacheIndex   uint8  `json:"last_level_cache_index"`
	EfficiencyClass       uint8  `json:"efficiency_class"`
	NumaNodeIndex         uint8  `json:"numa_node_index"`
}

// CoreLayout represents CPU core layout
type CoreLayout struct {
	Rows int `json:"Rows"`
	Cols int `json:"Cols"`
}

// Device represents device interrupt configuration
type Device struct {
	DeviceDesc          string         `json:"device_desc"`
	FriendlyName        string         `json:"friendly_name,omitempty"`
	DevObjName          string         `json:"dev_obj_name"`
	LocationInformation string         `json:"location_information,omitempty"`
	LastChange          string         `json:"last_change,omitempty"`
	AffinityPolicy      AffinityPolicy `json:"affinity_policy"`
	MSIConfiguration    MSIConfig      `json:"msi_configuration"`
	InterruptType       string         `json:"interrupt_type"`
}

// AffinityPolicy contains interrupt affinity settings
type AffinityPolicy struct {
	DevicePolicy          string `json:"device_policy"`
	DevicePolicyValue     uint32 `json:"device_policy_value"`
	DevicePriority        string `json:"device_priority"`
	DevicePriorityValue   uint32 `json:"device_priority_value"`
	AssignedProcessors    []int  `json:"assigned_processors,omitempty"`
	AssignmentSetOverride uint64 `json:"assignment_set_override"`
}

// MSIConfig contains MSI/MSI-X configuration
type MSIConfig struct {
	MSISupported       string `json:"msi_supported"`
	MSISupportedValue  uint32 `json:"msi_supported_value"`
	MessageNumberLimit uint32 `json:"message_number_limit,omitempty"`
	MaxMSILimit        uint32 `json:"max_msi_limit,omitempty"`
}

// Statistics provides summary statistics
type Statistics struct {
	TotalDevices          int `json:"total_devices"`
	MSIEnabledDevices     int `json:"msi_enabled_devices"`
	CustomAffinityDevices int `json:"custom_affinity_devices"`
}

// DeviceCategory categorizes devices by type
type DeviceCategory string

const (
	CategoryNetwork       DeviceCategory = "Network"
	CategoryStorage       DeviceCategory = "Storage"
	CategoryGPU           DeviceCategory = "GPU"
	CategoryAudio         DeviceCategory = "Audio"
	CategoryUSB           DeviceCategory = "USB"
	CategoryInput         DeviceCategory = "Input"
	CategoryOther         DeviceCategory = "Other"
	CategoryHighPriority  DeviceCategory = "HighPriority"
)

// Recommendation represents an optimization recommendation
type Recommendation struct {
	DeviceName     string   `json:"device_name"`
	DevObjName     string   `json:"dev_obj_name"`
	Category       string   `json:"category"`
	CurrentPolicy  string   `json:"current_policy"`
	CurrentCPUs    []int    `json:"current_cpus,omitempty"`
	RecommendedPolicy string `json:"recommended_policy"`
	RecommendedCPUs   []int  `json:"recommended_cpus,omitempty"`
	Reason         string   `json:"reason"`
	Priority       string   `json:"priority"`
	MSIRecommendation *MSIRecommendation `json:"msi_recommendation,omitempty"`
}

// MSIRecommendation represents MSI configuration recommendations
type MSIRecommendation struct {
	CurrentMSI       string `json:"current_msi"`
	RecommendedMSI   string `json:"recommended_msi"`
	CurrentLimit     uint32 `json:"current_limit"`
	RecommendedLimit uint32 `json:"recommended_limit"`
	Reason           string `json:"reason"`
}

// Conflict represents a detected interrupt conflict
type Conflict struct {
	Type        string   `json:"type"`
	Description string   `json:"description"`
	Severity    string   `json:"severity"`
	AffectedDevices []string `json:"affected_devices"`
	AffectedCPUs    []int    `json:"affected_cpus,omitempty"`
	Recommendation  string   `json:"recommendation"`
}
