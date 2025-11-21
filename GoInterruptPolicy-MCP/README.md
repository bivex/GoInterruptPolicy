# GoInterruptPolicy-MCP

An intelligent MCP (Model Context Protocol) server that analyzes Windows interrupt policies and provides AI-powered optimization recommendations for maximum system performance.

## Overview

GoInterruptPolicy-MCP is a companion tool for [GoInterruptPolicy](https://github.com/spddl/GoInterruptPolicy) that uses AI to analyze your system's interrupt configuration and automatically detect the best CPU affinity and MSI settings for optimal performance.

### Key Features

- **Automatic System Analysis**: Analyzes `CurrentSystem.json` to understand your hardware configuration
- **Intelligent Recommendations**: Provides workload-specific optimization recommendations (gaming, server, latency-sensitive, etc.)
- **Conflict Detection**: Identifies interrupt conflicts, CPU overload, and configuration issues
- **Script Generation**: Generates ready-to-run PowerShell/batch scripts to apply optimizations
- **MSI Optimization**: Recommends optimal MSI/MSI-X settings for high-performance devices
- **CPU Topology Awareness**: Understands HyperThreading, NUMA nodes, and efficiency classes (P/E cores)

## Installation

### Prerequisites

- Windows 10/11
- [GoInterruptPolicy](https://github.com/spddl/GoInterruptPolicy) installed
- Go 1.21+ (for building from source)

### Building

```bash
git clone https://github.com/spddl/GoInterruptPolicy-MCP
cd GoInterruptPolicy-MCP
go build -o GoInterruptPolicy-MCP.exe
```

## Usage

### As an MCP Server

GoInterruptPolicy-MCP implements the [Model Context Protocol](https://modelcontextprotocol.io), allowing it to be used with any MCP-compatible AI client (Claude Desktop, etc.).

#### Configure in Claude Desktop

Add to your `claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "gointerruptpolicy": {
      "command": "C:\\path\\to\\GoInterruptPolicy-MCP.exe",
      "args": []
    }
  }
}
```

### Available Tools

#### 1. `analyze_system`
Performs comprehensive system analysis and provides optimization recommendations.

**Parameters:**
- `json_path` (optional): Path to CurrentSystem.json (default: `../GoInterruptPolicy/mcp/CurrentSystem.json`)

**Example:**
```
Analyze my system's interrupt configuration
```

**Output:**
```json
{
  "system_overview": {
    "total_processors": 8,
    "hyper_threading": true,
    "physical_cores": 4
  },
  "device_statistics": {
    "total_devices": 245,
    "msi_enabled": 9,
    "network_devices": 3,
    "gpu_devices": 1
  },
  "cpu_load_distribution": {
    "0": 15,
    "1": 3,
    "2": 2,
    ...
  },
  "recommendations": [...],
  "detected_issues": [...]
}
```

#### 2. `recommend_device_affinity`
Get CPU affinity recommendations for specific devices.

**Parameters:**
- `device_name` (required): Device name or pattern (e.g., "Wi-Fi", "Ethernet", "GPU")
- `workload_type` (optional): Target workload - `gaming`, `server`, `latency_sensitive`, `throughput`, `balanced`

**Example:**
```
Recommend CPU affinity for my network card for gaming
```

#### 3. `generate_optimization_script`
Generate executable scripts to apply recommended optimizations.

**Parameters:**
- `optimization_type` (required): `gaming`, `server`, `workstation`, `custom`
- `output_format` (optional): `powershell`, `batch`, `commands`

**Example:**
```
Generate a PowerShell script for gaming optimization
```

**Output:** Ready-to-run PowerShell script with all recommended changes

#### 4. `detect_conflicts`
Detect interrupt conflicts and bottlenecks.

**Example:**
```
Check for interrupt conflicts in my system
```

**Output:**
```json
{
  "total_conflicts": 2,
  "conflicts": [
    {
      "type": "CPU0_OVERLOAD",
      "description": "CPU 0 is handling 15 interrupts, including high-priority devices",
      "severity": "High",
      "affected_devices": ["Intel Wi-Fi 6", "Realtek Ethernet"],
      "recommendation": "Move high-priority device interrupts away from CPU 0"
    }
  ]
}
```

#### 5. `visualize_cpu_topology`
Get visual representation of CPU topology and interrupt distribution.

**Example:**
```
Show me my CPU topology
```

**Output:**
```
CPU Topology and Interrupt Distribution
========================================

Total Processors: 8
HyperThreading: true
Physical Cores: 4

Interrupt Distribution:
CPU  0:  15 interrupts ███████████████
CPU  1:   3 interrupts ███
CPU  2:   2 interrupts ██
...
```

#### 6. `compare_configurations`
Compare current configuration with recommended optimal settings.

**Parameters:**
- `workload_type` (required): Target workload type

**Example:**
```
Compare my current config with gaming optimizations
```

#### 7. `recommend_msi_settings`
Get MSI/MSI-X optimization recommendations.

**Example:**
```
What MSI settings should I use?
```

## Optimization Strategies

### Gaming Workload
- Isolates GPU interrupts to dedicated cores
- Pins network adapter to specific cores for low latency
- Separates storage from critical devices
- Avoids CPU 0 for high-priority devices
- Maximizes MSI limits for performance

### Server Workload
- Distributes network load across multiple cores
- NUMA-aware placement for multi-socket systems
- Balanced interrupt distribution
- Optimizes for throughput over latency

### Latency-Sensitive Workload
- Pins critical devices to dedicated cores
- Avoids core migration
- Minimizes interrupt jitter
- Ensures consistent performance

### Balanced Workload
- Smart distribution based on device categories
- Prevents CPU overload
- General-purpose optimization

## Understanding Recommendations

Each recommendation includes:

- **Device Name**: The device being configured
- **Category**: Device type (Network, Storage, GPU, etc.)
- **Current Policy**: Current interrupt affinity policy
- **Recommended Policy**: Suggested policy for optimization
- **Assigned CPUs**: Which CPU cores should handle interrupts
- **Reason**: Why this change improves performance
- **Priority**: High/Medium/Low importance
- **MSI Recommendation**: MSI/MSI-X configuration suggestions

## Example AI Conversations

### "Optimize my system for gaming"

The MCP server will:
1. Analyze your current configuration
2. Detect high-priority devices (GPU, network, storage)
3. Generate gaming-specific CPU affinity recommendations
4. Check for MSI optimization opportunities
5. Create a PowerShell script to apply all changes

### "Why is my network latency high?"

The MCP server will:
1. Examine network adapter interrupt configuration
2. Check for CPU 0 overload
3. Detect if network interrupts are sharing cores with other devices
4. Recommend dedicated core assignment
5. Suggest MSI settings for lower latency

### "My system feels sluggish under load"

The MCP server will:
1. Analyze interrupt distribution across all CPUs
2. Detect imbalanced load
3. Identify devices competing for CPU time
4. Recommend redistribution strategy
5. Generate conflict resolution plan

## Advanced Features

### CPU Topology Awareness
- Detects HyperThreading and recommends physical core pinning
- NUMA node awareness for multi-socket systems
- Intel P/E core (efficiency class) detection
- Last-level cache topology understanding

### Conflict Detection
- CPU 0 overload detection
- Interrupt load imbalance analysis
- MSI capability vs. configuration mismatch
- Device priority conflicts

### Intelligent Categorization
Automatically categorizes devices:
- **Network**: Ethernet, Wi-Fi, network adapters
- **Storage**: NVMe, SATA, AHCI controllers
- **GPU**: Graphics cards
- **Audio**: Sound cards, audio interfaces
- **USB**: USB controllers
- **Input**: Keyboards, mice, HID devices

## Integration with GoInterruptPolicy

1. Run `GoInterruptPolicy.exe` to generate `mcp/CurrentSystem.json`
2. Use this MCP server to analyze the configuration
3. Generate optimization scripts
4. Apply scripts using `GoInterruptPolicy.exe`
5. Regenerate `CurrentSystem.json` to verify changes

## Resource Access

The MCP server exposes system configuration via MCP resources:

- `system://current` - Current system interrupt configuration (JSON)

AI assistants can read this resource to understand your system before providing recommendations.

## Performance Impact

Proper interrupt affinity configuration can provide:
- **Gaming**: 5-15% FPS increase, reduced input latency, smoother frame times
- **Networking**: 20-40% latency reduction, increased throughput
- **Storage**: Improved I/O performance, reduced CPU overhead
- **General**: Better CPU utilization, reduced jitter

## Safety

- All recommendations are non-destructive
- Generated scripts include safety checks
- Requires Administrator privileges to apply
- Changes can be reverted
- System restart may be required for some changes

## Troubleshooting

### "Failed to load system snapshot"
- Ensure `CurrentSystem.json` exists in `../GoInterruptPolicy/mcp/`
- Run `GoInterruptPolicy.exe` first to generate the snapshot
- Check file permissions

### "No devices found matching 'X'"
- Check device name spelling
- Use partial names (e.g., "Wi-Fi" instead of full name)
- Run `analyze_system` to see all device names

### "Device could not be restarted"
- Some devices require a full system reboot
- Try rebooting after applying changes
- Check if device is in use

## Contributing

Contributions welcome! This MCP server can be extended with:
- Additional optimization strategies
- More workload profiles
- Enhanced conflict detection
- Performance testing integrations
- GUI integration

## License

Same license as GoInterruptPolicy

## Credits

- Built on [mark3labs/mcp-go](https://github.com/mark3labs/mcp-go)
- Companion tool for [GoInterruptPolicy](https://github.com/spddl/GoInterruptPolicy)
- Implements [Model Context Protocol](https://modelcontextprotocol.io)
