package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

// GenerateOptimizationScriptHandler generates scripts to apply recommendations
func (a *SystemAnalyzer) GenerateOptimizationScriptHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if a.snapshot == nil {
		if err := a.LoadSnapshot(""); err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to load snapshot: %v", err)), nil
		}
	}

	optimizationType, err := request.RequireString("optimization_type")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	args := request.GetArguments()
	outputFormat := "powershell"
	if of, ok := args["output_format"].(string); ok && of != "" {
		outputFormat = of
	}

	// Map optimization type to workload type
	workloadType := optimizationType
	if optimizationType == "workstation" {
		workloadType = "balanced"
	}

	recommendations := a.GenerateRecommendations(workloadType)

	var script string
	switch outputFormat {
	case "powershell":
		script = a.generatePowerShellScript(recommendations, optimizationType)
	case "batch":
		script = a.generateBatchScript(recommendations, optimizationType)
	case "commands":
		script = a.generateCommandList(recommendations, optimizationType)
	default:
		return mcp.NewToolResultError(fmt.Sprintf("Unknown output format: %s", outputFormat)), nil
	}

	return mcp.NewToolResultText(script), nil
}

func (a *SystemAnalyzer) generatePowerShellScript(recommendations []Recommendation, optimizationType string) string {
	var sb strings.Builder

	sb.WriteString("# GoInterruptPolicy Optimization Script\n")
	sb.WriteString(fmt.Sprintf("# Optimization Type: %s\n", optimizationType))
	sb.WriteString(fmt.Sprintf("# Generated: %s\n", a.snapshot.Timestamp.Format("2006-01-02 15:04:05")))
	sb.WriteString("#\n")
	sb.WriteString("# Run this script as Administrator\n")
	sb.WriteString("#\n")
	sb.WriteString("# Requires GoInterruptPolicy.exe in the same directory\n\n")

	sb.WriteString("# Check if running as Administrator\n")
	sb.WriteString("$isAdmin = ([Security.Principal.WindowsPrincipal] [Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)\n")
	sb.WriteString("if (-not $isAdmin) {\n")
	sb.WriteString("    Write-Host \"This script requires Administrator privileges\" -ForegroundColor Red\n")
	sb.WriteString("    exit 1\n")
	sb.WriteString("}\n\n")

	sb.WriteString("Write-Host \"Applying interrupt policy optimizations...\" -ForegroundColor Green\n")
	sb.WriteString("Write-Host \"\"\n\n")

	sb.WriteString("$goInterruptPolicy = \"GoInterruptPolicy.exe\"\n")
	sb.WriteString("if (-not (Test-Path $goInterruptPolicy)) {\n")
	sb.WriteString("    Write-Host \"GoInterruptPolicy.exe not found!\" -ForegroundColor Red\n")
	sb.WriteString("    exit 1\n")
	sb.WriteString("}\n\n")

	// Group recommendations by device
	for i, rec := range recommendations {
		if rec.RecommendedPolicy == rec.CurrentPolicy &&
		   equalIntSlices(rec.RecommendedCPUs, rec.CurrentCPUs) &&
		   rec.MSIRecommendation == nil {
			continue
		}

		sb.WriteString(fmt.Sprintf("# %d. %s (%s)\n", i+1, rec.DeviceName, rec.Category))
		sb.WriteString(fmt.Sprintf("#    Reason: %s\n", rec.Reason))
		sb.WriteString(fmt.Sprintf("#    Priority: %s\n", rec.Priority))

		// Build command
		sb.WriteString(fmt.Sprintf("Write-Host \"Configuring: %s\" -ForegroundColor Cyan\n", rec.DeviceName))

		var args []string
		args = append(args, fmt.Sprintf(`-devobj "%s"`, rec.DevObjName))

		// Add affinity policy if changed
		if rec.RecommendedPolicy != rec.CurrentPolicy || !equalIntSlices(rec.RecommendedCPUs, rec.CurrentCPUs) {
			policyValue := a.policyStringToValue(rec.RecommendedPolicy)
			args = append(args, fmt.Sprintf("-policy %d", policyValue))

			if len(rec.RecommendedCPUs) > 0 && policyValue == 4 {
				cpuList := make([]string, len(rec.RecommendedCPUs))
				for i, cpu := range rec.RecommendedCPUs {
					cpuList[i] = fmt.Sprintf("%d", cpu)
				}
				args = append(args, fmt.Sprintf(`-cpu "%s"`, strings.Join(cpuList, ",")))
			}

			if rec.Priority == "High" {
				args = append(args, "-priority 3")
			} else if rec.Priority == "Medium" {
				args = append(args, "-priority 2")
			}
		}

		// Add MSI configuration if recommended
		if rec.MSIRecommendation != nil {
			if rec.MSIRecommendation.RecommendedMSI == "Enabled" {
				args = append(args, "-msisupported 1")
			}
			if rec.MSIRecommendation.RecommendedLimit > 0 {
				args = append(args, fmt.Sprintf("-msilimit %d", rec.MSIRecommendation.RecommendedLimit))
			}
		}

		if len(args) > 0 {
			args = append(args, "-restart-on-change")
			sb.WriteString(fmt.Sprintf("& $goInterruptPolicy %s\n", strings.Join(args, " ")))
			sb.WriteString("if ($LASTEXITCODE -ne 0) {\n")
			sb.WriteString(fmt.Sprintf("    Write-Host \"Failed to configure %s\" -ForegroundColor Red\n", rec.DeviceName))
			sb.WriteString("}\n")
		}

		sb.WriteString("\n")
	}

	sb.WriteString("Write-Host \"\"\n")
	sb.WriteString("Write-Host \"Optimization complete!\" -ForegroundColor Green\n")
	sb.WriteString("Write-Host \"Some changes may require a system reboot to take effect.\" -ForegroundColor Yellow\n")

	return sb.String()
}

func (a *SystemAnalyzer) generateBatchScript(recommendations []Recommendation, optimizationType string) string {
	var sb strings.Builder

	sb.WriteString("@echo off\n")
	sb.WriteString("REM GoInterruptPolicy Optimization Script\n")
	sb.WriteString(fmt.Sprintf("REM Optimization Type: %s\n", optimizationType))
	sb.WriteString(fmt.Sprintf("REM Generated: %s\n", a.snapshot.Timestamp.Format("2006-01-02 15:04:05")))
	sb.WriteString("REM\n")
	sb.WriteString("REM Run this script as Administrator\n")
	sb.WriteString("\n")

	sb.WriteString("net session >nul 2>&1\n")
	sb.WriteString("if %errorLevel% neq 0 (\n")
	sb.WriteString("    echo This script requires Administrator privileges\n")
	sb.WriteString("    pause\n")
	sb.WriteString("    exit /b 1\n")
	sb.WriteString(")\n\n")

	sb.WriteString("echo Applying interrupt policy optimizations...\n")
	sb.WriteString("echo.\n\n")

	for i, rec := range recommendations {
		if rec.RecommendedPolicy == rec.CurrentPolicy &&
		   equalIntSlices(rec.RecommendedCPUs, rec.CurrentCPUs) &&
		   rec.MSIRecommendation == nil {
			continue
		}

		sb.WriteString(fmt.Sprintf("REM %d. %s (%s)\n", i+1, rec.DeviceName, rec.Category))
		sb.WriteString(fmt.Sprintf("REM    Reason: %s\n", rec.Reason))

		sb.WriteString(fmt.Sprintf("echo Configuring: %s\n", rec.DeviceName))

		var args []string
		args = append(args, fmt.Sprintf(`-devobj "%s"`, rec.DevObjName))

		if rec.RecommendedPolicy != rec.CurrentPolicy || !equalIntSlices(rec.RecommendedCPUs, rec.CurrentCPUs) {
			policyValue := a.policyStringToValue(rec.RecommendedPolicy)
			args = append(args, fmt.Sprintf("-policy %d", policyValue))

			if len(rec.RecommendedCPUs) > 0 && policyValue == 4 {
				cpuList := make([]string, len(rec.RecommendedCPUs))
				for i, cpu := range rec.RecommendedCPUs {
					cpuList[i] = fmt.Sprintf("%d", cpu)
				}
				args = append(args, fmt.Sprintf(`-cpu "%s"`, strings.Join(cpuList, ",")))
			}
		}

		if rec.MSIRecommendation != nil {
			if rec.MSIRecommendation.RecommendedMSI == "Enabled" {
				args = append(args, "-msisupported 1")
			}
			if rec.MSIRecommendation.RecommendedLimit > 0 {
				args = append(args, fmt.Sprintf("-msilimit %d", rec.MSIRecommendation.RecommendedLimit))
			}
		}

		if len(args) > 0 {
			args = append(args, "-restart-on-change")
			sb.WriteString(fmt.Sprintf("GoInterruptPolicy.exe %s\n", strings.Join(args, " ")))
		}

		sb.WriteString("\n")
	}

	sb.WriteString("echo.\n")
	sb.WriteString("echo Optimization complete!\n")
	sb.WriteString("pause\n")

	return sb.String()
}

func (a *SystemAnalyzer) generateCommandList(recommendations []Recommendation, optimizationType string) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("GoInterruptPolicy Optimization Commands (%s)\n", optimizationType))
	sb.WriteString(strings.Repeat("=", 60) + "\n\n")

	for i, rec := range recommendations {
		if rec.RecommendedPolicy == rec.CurrentPolicy &&
		   equalIntSlices(rec.RecommendedCPUs, rec.CurrentCPUs) &&
		   rec.MSIRecommendation == nil {
			continue
		}

		sb.WriteString(fmt.Sprintf("%d. %s\n", i+1, rec.DeviceName))
		sb.WriteString(fmt.Sprintf("   Category: %s\n", rec.Category))
		sb.WriteString(fmt.Sprintf("   Reason: %s\n", rec.Reason))
		sb.WriteString(fmt.Sprintf("   Priority: %s\n\n", rec.Priority))

		var args []string
		args = append(args, fmt.Sprintf(`-devobj "%s"`, rec.DevObjName))

		if rec.RecommendedPolicy != rec.CurrentPolicy || !equalIntSlices(rec.RecommendedCPUs, rec.CurrentCPUs) {
			policyValue := a.policyStringToValue(rec.RecommendedPolicy)
			args = append(args, fmt.Sprintf("-policy %d", policyValue))

			if len(rec.RecommendedCPUs) > 0 && policyValue == 4 {
				cpuList := make([]string, len(rec.RecommendedCPUs))
				for i, cpu := range rec.RecommendedCPUs {
					cpuList[i] = fmt.Sprintf("%d", cpu)
				}
				args = append(args, fmt.Sprintf(`-cpu "%s"`, strings.Join(cpuList, ",")))
			}

			sb.WriteString(fmt.Sprintf("   Current: %s", rec.CurrentPolicy))
			if len(rec.CurrentCPUs) > 0 {
				sb.WriteString(fmt.Sprintf(" (CPUs: %v)", rec.CurrentCPUs))
			}
			sb.WriteString("\n")

			sb.WriteString(fmt.Sprintf("   Recommended: %s", rec.RecommendedPolicy))
			if len(rec.RecommendedCPUs) > 0 {
				sb.WriteString(fmt.Sprintf(" (CPUs: %v)", rec.RecommendedCPUs))
			}
			sb.WriteString("\n\n")
		}

		if rec.MSIRecommendation != nil {
			sb.WriteString(fmt.Sprintf("   MSI Current: %s (Limit: %d)\n",
				rec.MSIRecommendation.CurrentMSI,
				rec.MSIRecommendation.CurrentLimit))
			sb.WriteString(fmt.Sprintf("   MSI Recommended: %s (Limit: %d)\n\n",
				rec.MSIRecommendation.RecommendedMSI,
				rec.MSIRecommendation.RecommendedLimit))

			if rec.MSIRecommendation.RecommendedMSI == "Enabled" {
				args = append(args, "-msisupported 1")
			}
			if rec.MSIRecommendation.RecommendedLimit > 0 {
				args = append(args, fmt.Sprintf("-msilimit %d", rec.MSIRecommendation.RecommendedLimit))
			}
		}

		if len(args) > 0 {
			args = append(args, "-restart-on-change")
			sb.WriteString(fmt.Sprintf("   Command:\n   GoInterruptPolicy.exe %s\n", strings.Join(args, " ")))
		}

		sb.WriteString("\n" + strings.Repeat("-", 60) + "\n\n")
	}

	return sb.String()
}

func (a *SystemAnalyzer) policyStringToValue(policy string) int {
	switch policy {
	case "Default":
		return 0
	case "All Close Processors":
		return 1
	case "One Close Processor":
		return 2
	case "All Processors In Machine":
		return 3
	case "Specified Processors":
		return 4
	case "Spread Messages Across All Processors":
		return 5
	default:
		return 0
	}
}
