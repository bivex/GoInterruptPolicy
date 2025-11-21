# Quick Start Guide

## Setup in 3 Minutes

### Step 1: Generate System Snapshot

Run GoInterruptPolicy to create your system snapshot:

```bash
cd C:\Users\Admin\Desktop\Dev\GoInterruptPolicy
.\GoInterruptPolicy.exe
```

This creates `mcp\CurrentSystem.json` with your current interrupt configuration.

### Step 2: Configure Claude Desktop

1. Open your Claude Desktop configuration file:
   - Windows: `%APPDATA%\Claude\claude_desktop_config.json`

2. Add the MCP server:

```json
{
  "mcpServers": {
    "gointerruptpolicy": {
      "command": "C:\\Users\\Admin\\Desktop\\Dev\\GoInterruptPolicy-MCP\\GoInterruptPolicy-MCP.exe"
    }
  }
}
```

3. Restart Claude Desktop

### Step 3: Start Optimizing!

Open Claude Desktop and try these prompts:

#### Basic Analysis
```
Analyze my system's interrupt configuration and tell me what could be improved
```

#### Gaming Optimization
```
I want to optimize my system for gaming. What CPU affinity settings should I use for my GPU and network adapter?
```

#### Generate Script
```
Generate a PowerShell script to optimize my system for gaming
```

#### Check for Issues
```
Are there any interrupt conflicts or bottlenecks in my current configuration?
```

#### Device-Specific
```
How should I configure my Wi-Fi adapter for low latency?
```

## Example Workflow

### Gaming PC Optimization

1. **Ask for analysis:**
   ```
   Analyze my system and recommend gaming optimizations
   ```

2. **Review recommendations** - Claude will show you:
   - Which devices need optimization
   - Recommended CPU core assignments
   - MSI configuration changes
   - Priority and reasoning

3. **Generate script:**
   ```
   Generate a PowerShell script to apply these gaming optimizations
   ```

4. **Apply changes:**
   - Copy the generated script to `optimize_gaming.ps1`
   - Run as Administrator
   - Restart devices or reboot if needed

5. **Verify:**
   ```
   Run GoInterruptPolicy.exe again to regenerate CurrentSystem.json
   Compare my new configuration with the recommendations
   ```

### Server Optimization

```
I'm running this as a server. Optimize for network throughput and storage I/O.
```

Claude will analyze and provide server-specific recommendations:
- Distribute network interrupts across multiple cores
- NUMA-aware placement
- Storage controller optimization
- Load balancing

### Troubleshooting

```
My network latency is high. What interrupt settings could be causing this?
```

Claude will:
- Check network adapter interrupt configuration
- Look for CPU 0 overload
- Detect core sharing with other high-priority devices
- Provide specific recommendations

## Understanding the Output

### Recommendations Include:

**Device Information:**
- Name and category
- Current configuration
- Recommended changes

**CPU Assignment:**
- Which cores to use
- Why those cores are optimal
- Priority level

**MSI Settings:**
- Enable/disable MSI
- Recommended message limits
- Performance impact

### Severity Levels:

- **High Priority**: Significant performance impact
- **Medium Priority**: Noticeable improvement
- **Low Priority**: Minor optimization

## Tips for Best Results

1. **Run GoInterruptPolicy first** - Always generate a fresh `CurrentSystem.json`

2. **Be specific about workload** - Tell Claude what you use your system for:
   - Gaming (FPS, competitive, etc.)
   - Content creation
   - Server/workstation
   - Mixed use

3. **Ask about specific devices** - For targeted optimization:
   ```
   How should I configure my RTX 4090 for best gaming performance?
   ```

4. **Compare before/after** - Use `compare_configurations` to see the impact

5. **Start with high-priority devices** - Focus on GPU, network, and storage first

## Common Questions

**Q: Will this break my system?**
A: No, all changes are reversible. Scripts include safety checks.

**Q: Do I need to reboot?**
A: Some devices can be restarted in-place. Others require a full reboot.

**Q: What if I don't like the changes?**
A: Use GoInterruptPolicy GUI to revert, or set policy back to "Default".

**Q: How often should I re-analyze?**
A: After hardware changes, driver updates, or if you notice performance issues.

**Q: Can I customize recommendations?**
A: Yes! Ask Claude to adjust for your specific needs:
   ```
   I want GPU on cores 6-7, network on core 4, what about the rest?
   ```

## Next Steps

- Read the full [README.md](README.md) for detailed documentation
- Explore all available tools
- Fine-tune based on your specific hardware
- Monitor performance improvements
- Share your results!

## Need Help?

- Check `CurrentSystem.json` is being generated correctly
- Verify file paths in configuration
- Ensure GoInterruptPolicy.exe is in your PATH or use absolute paths
- Look at the MCP server logs for errors

Happy optimizing! 🚀
