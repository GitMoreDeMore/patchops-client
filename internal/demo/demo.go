// Package demo provides sample data for demo mode.
package demo

import (
	"time"

	"patchops/internal/database"
	"patchops/internal/types"
)

// SeedDemoData populates the database with realistic sample data matching the original Tauri demo.
func SeedDemoData(db *database.DB) error {
	// Clear existing data first
	ClearDemoData(db)

	// Dynamic times for the IN_PROGRESS execution so it always looks current
	now := time.Now().UTC()
	timeStr := func(t time.Time) string { return t.Format("2006-01-02T15:04:05Z") }
	execStartTime := now.Add(-15 * time.Minute).Format(time.RFC3339)
	nextExec := now.Add(6 * 24 * time.Hour).Format(time.RFC3339)

	// Task-level timestamps for the IN_PROGRESS execution
	preCheckStart := now.Add(-14 * time.Minute).Format(time.RFC3339)
	preCheckEnd := now.Add(-12 * time.Minute).Format(time.RFC3339)
	patchStart := now.Add(-11 * time.Minute).Format(time.RFC3339)

	// ─── Instances ──────────────────────────────────────────────────────────────
	instances := []types.ManagedInstance{
		{InstanceID: "i-0a1b2c3d4e5f00001", Name: "PROD-WEB-01", Platform: "Windows", PlatformName: "Microsoft Windows Server 2022 Datacenter", PlatformVersion: "10.0.20348", IPAddress: "10.0.1.10", PingStatus: "Online", AgentVersion: "3.3.987.0", LastPing: "2026-05-03T14:30:00Z"},
		{InstanceID: "i-0a1b2c3d4e5f00002", Name: "PROD-WEB-02", Platform: "Windows", PlatformName: "Microsoft Windows Server 2022 Datacenter", PlatformVersion: "10.0.20348", IPAddress: "10.0.1.11", PingStatus: "Online", AgentVersion: "3.3.987.0", LastPing: "2026-05-03T14:31:00Z"},
		{InstanceID: "i-0a1b2c3d4e5f00003", Name: "PROD-APP-01", Platform: "Windows", PlatformName: "Microsoft Windows Server 2019 Datacenter", PlatformVersion: "10.0.17763", IPAddress: "10.0.2.10", PingStatus: "Online", AgentVersion: "3.3.987.0", LastPing: "2026-05-03T14:29:00Z"},
		{InstanceID: "i-0a1b2c3d4e5f00004", Name: "PROD-APP-02", Platform: "Windows", PlatformName: "Microsoft Windows Server 2019 Datacenter", PlatformVersion: "10.0.17763", IPAddress: "10.0.2.11", PingStatus: "Online", AgentVersion: "3.3.987.0", LastPing: "2026-05-03T14:28:00Z"},
		{InstanceID: "i-0a1b2c3d4e5f00005", Name: "PROD-DB-01", Platform: "Windows", PlatformName: "Microsoft Windows Server 2022 Datacenter", PlatformVersion: "10.0.20348", IPAddress: "10.0.3.10", PingStatus: "Online", AgentVersion: "3.3.987.0", LastPing: "2026-05-03T14:32:00Z"},
		{InstanceID: "i-0a1b2c3d4e5f00006", Name: "PROD-DB-02", Platform: "Windows", PlatformName: "Microsoft Windows Server 2022 Datacenter", PlatformVersion: "10.0.20348", IPAddress: "10.0.3.11", PingStatus: "Online", AgentVersion: "3.3.987.0", LastPing: "2026-05-03T14:30:00Z"},
		{InstanceID: "i-0a1b2c3d4e5f00007", Name: "STAGING-WEB-01", Platform: "Windows", PlatformName: "Microsoft Windows Server 2022 Datacenter", PlatformVersion: "10.0.20348", IPAddress: "10.1.1.10", PingStatus: "Online", AgentVersion: "3.3.987.0", LastPing: "2026-05-03T14:25:00Z"},
		{InstanceID: "i-0a1b2c3d4e5f00008", Name: "STAGING-APP-01", Platform: "Windows", PlatformName: "Microsoft Windows Server 2019 Datacenter", PlatformVersion: "10.0.17763", IPAddress: "10.1.2.10", PingStatus: "Online", AgentVersion: "3.3.987.0", LastPing: "2026-05-03T14:26:00Z"},
		{InstanceID: "i-0a1b2c3d4e5f00009", Name: "DEV-LINUX-01", Platform: "Linux", PlatformName: "Amazon Linux", PlatformVersion: "2023", IPAddress: "10.2.1.10", PingStatus: "Online", AgentVersion: "3.3.987.0", LastPing: "2026-05-03T14:30:00Z"},
		{InstanceID: "i-0a1b2c3d4e5f00010", Name: "DEV-LINUX-02", Platform: "Linux", PlatformName: "Amazon Linux", PlatformVersion: "2023", IPAddress: "10.2.1.11", PingStatus: "Offline", AgentVersion: "3.3.950.0", LastPing: "2026-05-01T08:15:00Z"},
		{InstanceID: "i-0a1b2c3d4e5f00011", Name: "PROD-UTIL-01", Platform: "Windows", PlatformName: "Microsoft Windows Server 2022 Datacenter", PlatformVersion: "10.0.20348", IPAddress: "10.0.4.10", PingStatus: "Online", AgentVersion: "3.3.987.0", LastPing: "2026-05-03T14:31:00Z"},
		{InstanceID: "i-0a1b2c3d4e5f00012", Name: "PROD-UTIL-02", Platform: "Windows", PlatformName: "Microsoft Windows Server 2019 Datacenter", PlatformVersion: "10.0.17763", IPAddress: "10.0.4.11", PingStatus: "Online", AgentVersion: "3.3.987.0", LastPing: "2026-05-03T14:29:00Z"},
	}
	for _, inst := range instances {
		db.UpsertInstance(&inst)
	}

	// Populate EC2-sourced fields (state, instance_type) via UpdateInstanceEC2
	ec2Data := []struct {
		id, name, ip, state, launchTime, instanceType string
	}{
		{"i-0a1b2c3d4e5f00001", "PROD-WEB-01", "10.0.1.10", "running", "2025-08-15T10:00:00Z", "m5.xlarge"},
		{"i-0a1b2c3d4e5f00002", "PROD-WEB-02", "10.0.1.11", "running", "2025-08-15T10:05:00Z", "m5.xlarge"},
		{"i-0a1b2c3d4e5f00003", "PROD-APP-01", "10.0.2.10", "running", "2025-06-20T08:00:00Z", "m5.2xlarge"},
		{"i-0a1b2c3d4e5f00004", "PROD-APP-02", "10.0.2.11", "running", "2025-06-20T08:05:00Z", "m5.2xlarge"},
		{"i-0a1b2c3d4e5f00005", "PROD-DB-01", "10.0.3.10", "running", "2025-03-01T06:00:00Z", "r5.2xlarge"},
		{"i-0a1b2c3d4e5f00006", "PROD-DB-02", "10.0.3.11", "running", "2025-03-01T06:05:00Z", "r5.2xlarge"},
		{"i-0a1b2c3d4e5f00007", "STAGING-WEB-01", "10.1.1.10", "running", "2025-11-10T12:00:00Z", "t3.large"},
		{"i-0a1b2c3d4e5f00008", "STAGING-APP-01", "10.1.2.10", "running", "2025-11-10T12:05:00Z", "t3.large"},
		{"i-0a1b2c3d4e5f00009", "DEV-LINUX-01", "10.2.1.10", "running", "2025-12-01T09:00:00Z", "t3.medium"},
		{"i-0a1b2c3d4e5f00010", "DEV-LINUX-02", "10.2.1.11", "stopped", "2025-12-01T09:05:00Z", "t3.medium"},
		{"i-0a1b2c3d4e5f00011", "PROD-UTIL-01", "10.0.4.10", "running", "2025-09-20T07:00:00Z", "t3.large"},
		{"i-0a1b2c3d4e5f00012", "PROD-UTIL-02", "10.0.4.11", "running", "2025-09-20T07:05:00Z", "t3.large"},
	}
	for _, d := range ec2Data {
		db.UpdateInstanceEC2(d.id, d.name, d.ip, d.state, d.launchTime, d.instanceType)
	}

	// ─── Unmanaged EC2 instances (no SSM agent) ─────────────────────────────────
	unmanagedEC2 := []struct {
		id, name, ip, state, launchTime, instanceType, platform string
	}{
		{"i-0a1b2c3d4e5f00020", "DEV-UNMANAGED-01", "10.2.5.10", "running", "2025-10-01T14:00:00Z", "t3.small", "Linux"},
		{"i-0a1b2c3d4e5f00021", "LEGACY-APP-01", "10.0.9.10", "running", "2024-03-15T09:30:00Z", "m4.large", "Windows"},
		{"i-0a1b2c3d4e5f00022", "TEST-SANDBOX-01", "10.3.1.10", "stopped", "2026-01-20T16:00:00Z", "t3.micro", "Linux"},
	}
	for _, d := range unmanagedEC2 {
		db.UpsertInstanceFromEC2(d.id, d.name, d.ip, d.state, d.launchTime, d.instanceType, d.platform)
	}

	// ─── Patch States ───────────────────────────────────────────────────────────
	scanRecent := timeStr(now.AddDate(0, 0, -3))
	scanWeek := timeStr(now.AddDate(0, 0, -7))
	scanWarning := timeStr(now.AddDate(0, 0, -24))
	scanCritical := timeStr(now.AddDate(0, 0, -35))

	patchStates := []types.PatchComplianceItem{
		// Compliant
		{InstanceID: "i-0a1b2c3d4e5f00001", InstanceName: "PROD-WEB-01", BaselineID: "pb-0123456789abcdef0", ComplianceStatus: "COMPLIANT", InstalledCount: 145, MissingCount: 0, FailedCount: 0, SeverityCounts: types.SeverityCounts{}, LastScanTime: &scanRecent},
		{InstanceID: "i-0a1b2c3d4e5f00002", InstanceName: "PROD-WEB-02", BaselineID: "pb-0123456789abcdef0", ComplianceStatus: "COMPLIANT", InstalledCount: 145, MissingCount: 0, FailedCount: 0, SeverityCounts: types.SeverityCounts{}, LastScanTime: &scanRecent},
		{InstanceID: "i-0a1b2c3d4e5f00005", InstanceName: "PROD-DB-01", BaselineID: "pb-0123456789abcdef0", ComplianceStatus: "COMPLIANT", InstalledCount: 152, MissingCount: 0, FailedCount: 0, SeverityCounts: types.SeverityCounts{}, LastScanTime: &scanWeek},
		{InstanceID: "i-0a1b2c3d4e5f00006", InstanceName: "PROD-DB-02", BaselineID: "pb-0123456789abcdef0", ComplianceStatus: "COMPLIANT", InstalledCount: 152, MissingCount: 0, FailedCount: 0, SeverityCounts: types.SeverityCounts{}, LastScanTime: &scanWeek},
		{InstanceID: "i-0a1b2c3d4e5f00007", InstanceName: "STAGING-WEB-01", BaselineID: "pb-0123456789abcdef0", ComplianceStatus: "COMPLIANT", InstalledCount: 145, MissingCount: 0, FailedCount: 0, SeverityCounts: types.SeverityCounts{}, LastScanTime: &scanWarning},
		{InstanceID: "i-0a1b2c3d4e5f00011", InstanceName: "PROD-UTIL-01", BaselineID: "pb-0123456789abcdef0", ComplianceStatus: "COMPLIANT", InstalledCount: 138, MissingCount: 0, FailedCount: 0, SeverityCounts: types.SeverityCounts{}, LastScanTime: &scanRecent},
		// Non-compliant
		{InstanceID: "i-0a1b2c3d4e5f00003", InstanceName: "PROD-APP-01", BaselineID: "pb-0123456789abcdef1", ComplianceStatus: "NON_COMPLIANT", InstalledCount: 130, MissingCount: 8, FailedCount: 1, SeverityCounts: types.SeverityCounts{Critical: 2, Important: 3, Medium: 2, Low: 1}, LastScanTime: &scanRecent},
		{InstanceID: "i-0a1b2c3d4e5f00004", InstanceName: "PROD-APP-02", BaselineID: "pb-0123456789abcdef1", ComplianceStatus: "NON_COMPLIANT", InstalledCount: 130, MissingCount: 8, FailedCount: 1, SeverityCounts: types.SeverityCounts{Critical: 2, Important: 3, Medium: 2, Low: 1}, LastScanTime: &scanWeek},
		{InstanceID: "i-0a1b2c3d4e5f00008", InstanceName: "STAGING-APP-01", BaselineID: "pb-0123456789abcdef1", ComplianceStatus: "NON_COMPLIANT", InstalledCount: 128, MissingCount: 3, FailedCount: 0, SeverityCounts: types.SeverityCounts{Critical: 1, Important: 1, Medium: 1}, LastScanTime: &scanWarning},
		{InstanceID: "i-0a1b2c3d4e5f00009", InstanceName: "DEV-LINUX-01", BaselineID: "pb-fedcba9876543210f", ComplianceStatus: "NON_COMPLIANT", InstalledCount: 210, MissingCount: 5, FailedCount: 0, SeverityCounts: types.SeverityCounts{Critical: 1, Important: 2, Medium: 2}, LastScanTime: &scanCritical},
		{InstanceID: "i-0a1b2c3d4e5f00010", InstanceName: "DEV-LINUX-02", BaselineID: "pb-fedcba9876543210f", ComplianceStatus: "NON_COMPLIANT", InstalledCount: 195, MissingCount: 12, FailedCount: 2, SeverityCounts: types.SeverityCounts{Critical: 3, Important: 4, Medium: 3, Low: 2}, LastScanTime: nil},
		{InstanceID: "i-0a1b2c3d4e5f00012", InstanceName: "PROD-UTIL-02", BaselineID: "pb-0123456789abcdef1", ComplianceStatus: "NON_COMPLIANT", InstalledCount: 135, MissingCount: 2, FailedCount: 0, SeverityCounts: types.SeverityCounts{Important: 1, Medium: 1}, LastScanTime: &scanRecent},
	}
	for _, ps := range patchStates {
		db.UpsertPatchState(&ps)
	}

	// ─── Patches for non-compliant instances ────────────────────────────────────
	// PROD-APP-01
	db.ReplaceInstancePatches("i-0a1b2c3d4e5f00003", []types.PatchDetail{
		{Title: "2026-04 Cumulative Update for Windows Server 2019 (KB5035845)", KbID: "KB5035845", Classification: "SecurityUpdates", Severity: "Critical", Status: "Missing", CVEIds: "CVE-2026-21001,CVE-2026-21002"},
		{Title: "2026-04 Security Update for Windows Server 2019 (KB5036234)", KbID: "KB5036234", Classification: "SecurityUpdates", Severity: "Critical", Status: "Missing", CVEIds: "CVE-2026-20990"},
		{Title: "2026-04 .NET Framework 4.8.1 Security Update (KB5036567)", KbID: "KB5036567", Classification: "SecurityUpdates", Severity: "Important", Status: "Missing", CVEIds: "CVE-2026-20985"},
		{Title: "2026-03 Servicing Stack Update for Windows Server 2019 (KB5035123)", KbID: "KB5035123", Classification: "SecurityUpdates", Severity: "Important", Status: "Missing"},
		{Title: "2026-03 Security Update for Windows Server 2019 (KB5034890)", KbID: "KB5034890", Classification: "SecurityUpdates", Severity: "Important", Status: "Missing", CVEIds: "CVE-2026-20112"},
		{Title: "2026-04 Update for Windows Defender Antimalware (KB2267602)", KbID: "KB2267602", Classification: "DefinitionUpdates", Severity: "Medium", Status: "Missing"},
		{Title: "2026-03 Cumulative Update Preview (KB5034567)", KbID: "KB5034567", Classification: "UpdateRollups", Severity: "Medium", Status: "Missing"},
		{Title: "2026-02 Security Update for OLE DB (KB5033456)", KbID: "KB5033456", Classification: "SecurityUpdates", Severity: "Low", Status: "Failed", CVEIds: "CVE-2026-20050"},
		{Title: "2026-03 Cumulative Update for Windows Server 2019 (KB5034012)", KbID: "KB5034012", Classification: "SecurityUpdates", Severity: "Critical", Status: "Installed", InstalledTime: strPtr("2026-03-15T04:30:00Z"), CVEIds: "CVE-2026-20800,CVE-2026-20801"},
		{Title: "2026-02 Cumulative Update for Windows Server 2019 (KB5033001)", KbID: "KB5033001", Classification: "SecurityUpdates", Severity: "Critical", Status: "Installed", InstalledTime: strPtr("2026-02-18T04:30:00Z"), CVEIds: "CVE-2026-20700"},
	})
	// PROD-APP-02
	db.ReplaceInstancePatches("i-0a1b2c3d4e5f00004", []types.PatchDetail{
		{Title: "2026-04 Cumulative Update for Windows Server 2019 (KB5035845)", KbID: "KB5035845", Classification: "SecurityUpdates", Severity: "Critical", Status: "Missing", CVEIds: "CVE-2026-21001,CVE-2026-21002"},
		{Title: "2026-04 Security Update for Windows Server 2019 (KB5036234)", KbID: "KB5036234", Classification: "SecurityUpdates", Severity: "Critical", Status: "Missing", CVEIds: "CVE-2026-20990"},
		{Title: "2026-04 .NET Framework 4.8.1 Security Update (KB5036567)", KbID: "KB5036567", Classification: "SecurityUpdates", Severity: "Important", Status: "Missing", CVEIds: "CVE-2026-20985"},
		{Title: "2026-03 Servicing Stack Update for Windows Server 2019 (KB5035123)", KbID: "KB5035123", Classification: "SecurityUpdates", Severity: "Important", Status: "Missing"},
		{Title: "2026-02 Security Update for OLE DB (KB5033456)", KbID: "KB5033456", Classification: "SecurityUpdates", Severity: "Low", Status: "Failed", CVEIds: "CVE-2026-20050"},
		{Title: "2026-03 Cumulative Update for Windows Server 2019 (KB5034012)", KbID: "KB5034012", Classification: "SecurityUpdates", Severity: "Critical", Status: "Installed", InstalledTime: strPtr("2026-03-15T04:30:00Z"), CVEIds: "CVE-2026-20800,CVE-2026-20801"},
	})
	// DEV-LINUX-02
	db.ReplaceInstancePatches("i-0a1b2c3d4e5f00010", []types.PatchDetail{
		{Title: "kernel-2026.04.1-al2023", Classification: "Security", Severity: "Critical", Status: "Missing", CVEIds: "CVE-2026-1234"},
		{Title: "openssl-3.0.14-1.amzn2023", Classification: "Security", Severity: "Critical", Status: "Missing", CVEIds: "CVE-2026-1100,CVE-2026-1101"},
		{Title: "glibc-2.38-4.amzn2023", Classification: "Security", Severity: "Critical", Status: "Missing", CVEIds: "CVE-2026-0899"},
		{Title: "curl-8.7.1-1.amzn2023", Classification: "Security", Severity: "Important", Status: "Missing", CVEIds: "CVE-2026-0750"},
		{Title: "systemd-254.19-1.amzn2023", Classification: "Security", Severity: "Important", Status: "Missing"},
		{Title: "python3-3.9.19-1.amzn2023", Classification: "Security", Severity: "Important", Status: "Missing", CVEIds: "CVE-2026-0600"},
		{Title: "sudo-1.9.15-1.amzn2023", Classification: "Security", Severity: "Important", Status: "Missing", CVEIds: "CVE-2026-0550"},
		{Title: "openssh-9.7p1-1.amzn2023", Classification: "Security", Severity: "Medium", Status: "Missing", CVEIds: "CVE-2026-0400"},
		{Title: "vim-9.1.300-1.amzn2023", Classification: "Bugfix", Severity: "Medium", Status: "Missing"},
		{Title: "bash-5.2.26-1.amzn2023", Classification: "Bugfix", Severity: "Medium", Status: "Missing"},
		{Title: "aws-cli-2.17.0-1.amzn2023", Classification: "Bugfix", Severity: "Low", Status: "Failed"},
		{Title: "amazon-ssm-agent-3.3.987.0", Classification: "Bugfix", Severity: "Low", Status: "Failed"},
	})
	// PROD-WEB-01 (all installed — compliant, patches from we-0abc1111 Apr 13 02:00-04:45)
	db.ReplaceInstancePatches("i-0a1b2c3d4e5f00001", []types.PatchDetail{
		{Title: "2026-04 Cumulative Update for Windows Server 2022 (KB5036900)", KbID: "KB5036900", Classification: "SecurityUpdates", Severity: "Critical", Status: "Installed", InstalledTime: strPtr("2026-04-13T03:15:00Z"), CVEIds: "CVE-2026-21100"},
		{Title: "2026-04 .NET Framework 4.8.1 Update (KB5036567)", KbID: "KB5036567", Classification: "SecurityUpdates", Severity: "Important", Status: "Installed", InstalledTime: strPtr("2026-04-13T03:20:00Z"), CVEIds: "CVE-2026-20985"},
		{Title: "2026-03 Cumulative Update for Windows Server 2022 (KB5035200)", KbID: "KB5035200", Classification: "SecurityUpdates", Severity: "Critical", Status: "Installed", InstalledTime: strPtr("2026-03-09T03:10:00Z"), CVEIds: "CVE-2026-20900"},
	})
	// PROD-WEB-02 (compliant, patches from we-0abc1111)
	db.ReplaceInstancePatches("i-0a1b2c3d4e5f00002", []types.PatchDetail{
		{Title: "2026-04 Cumulative Update for Windows Server 2022 (KB5036900)", KbID: "KB5036900", Classification: "SecurityUpdates", Severity: "Critical", Status: "Installed", InstalledTime: strPtr("2026-04-13T03:18:00Z"), CVEIds: "CVE-2026-21100"},
		{Title: "2026-04 .NET Framework 4.8.1 Update (KB5036567)", KbID: "KB5036567", Classification: "SecurityUpdates", Severity: "Important", Status: "Installed", InstalledTime: strPtr("2026-04-13T03:25:00Z"), CVEIds: "CVE-2026-20985"},
		{Title: "2026-03 Cumulative Update for Windows Server 2022 (KB5035200)", KbID: "KB5035200", Classification: "SecurityUpdates", Severity: "Critical", Status: "Installed", InstalledTime: strPtr("2026-03-09T03:12:00Z"), CVEIds: "CVE-2026-20900"},
	})
	// PROD-DB-01 (compliant, patches from we-0abc1111)
	db.ReplaceInstancePatches("i-0a1b2c3d4e5f00005", []types.PatchDetail{
		{Title: "2026-04 Cumulative Update for Windows Server 2022 (KB5036900)", KbID: "KB5036900", Classification: "SecurityUpdates", Severity: "Critical", Status: "Installed", InstalledTime: strPtr("2026-04-13T03:30:00Z"), CVEIds: "CVE-2026-21100"},
		{Title: "2026-04 Security Update for SQL Server (KB5036234)", KbID: "KB5036234", Classification: "SecurityUpdates", Severity: "Critical", Status: "Installed", InstalledTime: strPtr("2026-04-13T03:35:00Z"), CVEIds: "CVE-2026-20990"},
		{Title: "2026-04 .NET Framework 4.8.1 Update (KB5036567)", KbID: "KB5036567", Classification: "SecurityUpdates", Severity: "Important", Status: "Installed", InstalledTime: strPtr("2026-04-13T03:40:00Z"), CVEIds: "CVE-2026-20985"},
	})
	// PROD-DB-02 (compliant, patches from we-0abc1111)
	db.ReplaceInstancePatches("i-0a1b2c3d4e5f00006", []types.PatchDetail{
		{Title: "2026-04 Cumulative Update for Windows Server 2022 (KB5036900)", KbID: "KB5036900", Classification: "SecurityUpdates", Severity: "Critical", Status: "Installed", InstalledTime: strPtr("2026-04-13T03:28:00Z"), CVEIds: "CVE-2026-21100"},
		{Title: "2026-04 Security Update for SQL Server (KB5036234)", KbID: "KB5036234", Classification: "SecurityUpdates", Severity: "Critical", Status: "Installed", InstalledTime: strPtr("2026-04-13T03:33:00Z"), CVEIds: "CVE-2026-20990"},
		{Title: "2026-04 .NET Framework 4.8.1 Update (KB5036567)", KbID: "KB5036567", Classification: "SecurityUpdates", Severity: "Important", Status: "Installed", InstalledTime: strPtr("2026-04-13T03:38:00Z"), CVEIds: "CVE-2026-20985"},
	})
	// STAGING-WEB-01 (compliant, patches from we-0abc4444 Apr 23 03:00-03:45)
	db.ReplaceInstancePatches("i-0a1b2c3d4e5f00007", []types.PatchDetail{
		{Title: "2026-04 Cumulative Update for Windows Server 2022 (KB5036900)", KbID: "KB5036900", Classification: "SecurityUpdates", Severity: "Critical", Status: "Installed", InstalledTime: strPtr("2026-04-23T03:12:00Z"), CVEIds: "CVE-2026-21100"},
		{Title: "2026-04 .NET Framework 4.8.1 Update (KB5036567)", KbID: "KB5036567", Classification: "SecurityUpdates", Severity: "Important", Status: "Installed", InstalledTime: strPtr("2026-04-23T03:18:00Z"), CVEIds: "CVE-2026-20985"},
	})
	// STAGING-APP-01 (non-compliant, some patches from we-0abc4444 but post-check failed)
	db.ReplaceInstancePatches("i-0a1b2c3d4e5f00008", []types.PatchDetail{
		{Title: "2026-04 Cumulative Update for Windows Server 2019 (KB5035845)", KbID: "KB5035845", Classification: "SecurityUpdates", Severity: "Critical", Status: "Missing", CVEIds: "CVE-2026-21001,CVE-2026-21002"},
		{Title: "2026-04 .NET Framework 4.8.1 Security Update (KB5036567)", KbID: "KB5036567", Classification: "SecurityUpdates", Severity: "Important", Status: "Missing", CVEIds: "CVE-2026-20985"},
		{Title: "2026-04 Update for Windows Defender Antimalware (KB2267602)", KbID: "KB2267602", Classification: "DefinitionUpdates", Severity: "Medium", Status: "Missing"},
		{Title: "2026-04 Security Update for Windows Server 2019 (KB5036234)", KbID: "KB5036234", Classification: "SecurityUpdates", Severity: "Critical", Status: "Installed", InstalledTime: strPtr("2026-04-23T03:15:00Z"), CVEIds: "CVE-2026-20990"},
		{Title: "2026-03 Cumulative Update for Windows Server 2019 (KB5034012)", KbID: "KB5034012", Classification: "SecurityUpdates", Severity: "Critical", Status: "Installed", InstalledTime: strPtr("2026-03-15T04:30:00Z"), CVEIds: "CVE-2026-20800,CVE-2026-20801"},
	})
	// DEV-LINUX-01
	db.ReplaceInstancePatches("i-0a1b2c3d4e5f00009", []types.PatchDetail{
		{Title: "kernel-2026.04.1-al2023", Classification: "Security", Severity: "Critical", Status: "Missing", CVEIds: "CVE-2026-1234"},
		{Title: "openssl-3.0.14-1.amzn2023", Classification: "Security", Severity: "Critical", Status: "Missing", CVEIds: "CVE-2026-1100,CVE-2026-1101"},
		{Title: "curl-8.7.1-1.amzn2023", Classification: "Security", Severity: "Important", Status: "Missing", CVEIds: "CVE-2026-0750"},
		{Title: "systemd-254.19-1.amzn2023", Classification: "Security", Severity: "Important", Status: "Missing"},
		{Title: "openssh-9.7p1-1.amzn2023", Classification: "Security", Severity: "Medium", Status: "Missing", CVEIds: "CVE-2026-0400"},
		{Title: "kernel-2026.03.1-al2023", Classification: "Security", Severity: "Critical", Status: "Installed", InstalledTime: strPtr("2026-03-10T06:00:00Z"), CVEIds: "CVE-2026-0999"},
	})
	// PROD-UTIL-02
	db.ReplaceInstancePatches("i-0a1b2c3d4e5f00012", []types.PatchDetail{
		{Title: "2026-03 Security Update for Windows Server 2019 (KB5034890)", KbID: "KB5034890", Classification: "SecurityUpdates", Severity: "Important", Status: "Missing", CVEIds: "CVE-2026-20112"},
		{Title: "2026-04 Update for Windows Defender Antimalware (KB2267602)", KbID: "KB2267602", Classification: "DefinitionUpdates", Severity: "Medium", Status: "Missing"},
		{Title: "2026-03 Cumulative Update for Windows Server 2019 (KB5034012)", KbID: "KB5034012", Classification: "SecurityUpdates", Severity: "Critical", Status: "Installed", InstalledTime: strPtr("2026-03-15T04:30:00Z"), CVEIds: "CVE-2026-20800,CVE-2026-20801"},
	})

	// ─── Baselines ──────────────────────────────────────────────────────────────
	baselines := []types.PatchBaseline{
		{BaselineID: "pb-0123456789abcdef0", Name: "Windows-Production-Baseline", OperatingSystem: "WINDOWS", Description: "Custom baseline for production Windows servers. Auto-approves Critical/High after 7 days.", IsDefault: false},
		{BaselineID: "pb-0123456789abcdef1", Name: "Windows-App-Baseline", OperatingSystem: "WINDOWS", Description: "Custom baseline for application servers. Includes .NET patches, 14-day approval delay.", IsDefault: false},
		{BaselineID: "pb-fedcba9876543210f", Name: "Linux-Dev-Baseline", OperatingSystem: "AMAZON_LINUX_2023", Description: "Baseline for dev Linux instances. Auto-approves all severities after 3 days.", IsDefault: false},
		{BaselineID: "pb-aws-default-win", Name: "AWS-DefaultPatchBaseline", OperatingSystem: "WINDOWS", Description: "AWS managed default baseline for Windows.", IsDefault: true},
		{BaselineID: "pb-aws-default-linux", Name: "AWS-AmazonLinux2023DefaultPatchBaseline", OperatingSystem: "AMAZON_LINUX_2023", Description: "AWS managed default baseline for Amazon Linux 2023.", IsDefault: true},
	}
	for _, bl := range baselines {
		db.UpsertBaseline(&bl)
	}

	// ─── SSM Documents ─────────────────────────────────────────────────────────
	demoDocuments := []types.SSMDocumentDetail{
		{
			SSMDocument: types.SSMDocument{
				DocumentName:    "PatchOps-PrePatchHealthCheck",
				DocumentType:    "Command",
				DocumentFormat:  "YAML",
				DocumentVersion: "1",
				SchemaVersion:   "2.2",
				Owner:           "123456789012",
				Status:          "Active",
				Description:     "Validates disk space, service health, and backup status before patching.",
				PlatformTypes:   `["Windows"]`,
				TargetType:      "/AWS::EC2::Instance",
				CreatedDate:     "2026-03-15T10:30:00Z",
			},
			Content: `---
schemaVersion: "2.2"
description: "Pre-patch health check — validates disk space, services, and backup status."
mainSteps:
  - action: "aws:runPowerShellScript"
    name: "CheckDiskSpace"
    inputs:
      runCommand:
        - |
          $drives = Get-WmiObject Win32_LogicalDisk -Filter "DriveType=3"
          foreach ($d in $drives) {
            $freeGB = [math]::Round($d.FreeSpace / 1GB, 2)
            if ($freeGB -lt 5) {
              Write-Error "FAIL: Drive $($d.DeviceID) has only $freeGB GB free"
              exit 1
            }
            Write-Output "OK: Drive $($d.DeviceID) — $freeGB GB free"
          }
  - action: "aws:runPowerShellScript"
    name: "CheckCriticalServices"
    inputs:
      runCommand:
        - |
          $services = @("W32Time", "WinRM", "AmazonSSMAgent")
          foreach ($svc in $services) {
            $s = Get-Service -Name $svc -ErrorAction SilentlyContinue
            if ($s -and $s.Status -ne "Running") {
              Write-Error "FAIL: Service $svc is $($s.Status)"
              exit 1
            }
            Write-Output "OK: $svc is running"
          }
  - action: "aws:runPowerShellScript"
    name: "CheckBackupAgent"
    inputs:
      runCommand:
        - |
          $backup = Get-Service -Name "VSS" -ErrorAction SilentlyContinue
          if ($backup -and $backup.Status -eq "Running") {
            Write-Output "OK: VSS service is running"
          } else {
            Write-Warning "WARN: VSS service not running — backups may not be current"
          }
`,
		},
		{
			SSMDocument: types.SSMDocument{
				DocumentName:    "PatchOps-PostPatchValidation",
				DocumentType:    "Command",
				DocumentFormat:  "YAML",
				DocumentVersion: "2",
				SchemaVersion:   "2.2",
				Owner:           "123456789012",
				Status:          "Active",
				Description:     "Verifies services restarted, application health, and patch compliance after patching.",
				PlatformTypes:   `["Windows","Linux"]`,
				TargetType:      "/AWS::EC2::Instance",
				CreatedDate:     "2026-03-20T14:00:00Z",
			},
			Content: `---
schemaVersion: "2.2"
description: "Post-patch validation — checks services, health endpoints, and compliance."
mainSteps:
  - action: "aws:runPowerShellScript"
    name: "ValidateServices"
    precondition:
      StringEquals: ["platformType", "Windows"]
    inputs:
      runCommand:
        - |
          $critical = @("W32Time", "WinRM", "AmazonSSMAgent", "W3SVC")
          $failed = @()
          foreach ($svc in $critical) {
            $s = Get-Service -Name $svc -ErrorAction SilentlyContinue
            if ($s -and $s.Status -ne "Running") {
              $failed += $svc
              Start-Service -Name $svc -ErrorAction SilentlyContinue
            }
          }
          if ($failed.Count -gt 0) {
            Write-Warning "Restarted services: $($failed -join ', ')"
          }
          Write-Output "Service validation complete"
  - action: "aws:runShellScript"
    name: "ValidateServicesLinux"
    precondition:
      StringEquals: ["platformType", "Linux"]
    inputs:
      runCommand:
        - |
          for svc in amazon-ssm-agent chronyd; do
            if systemctl is-active --quiet "$svc" 2>/dev/null; then
              echo "OK: $svc is running"
            else
              echo "WARN: $svc is not running, attempting restart"
              systemctl start "$svc" 2>/dev/null || true
            fi
          done
  - action: "aws:runPowerShellScript"
    name: "CheckRebootPending"
    precondition:
      StringEquals: ["platformType", "Windows"]
    inputs:
      runCommand:
        - |
          $reboot = Test-Path "HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Component Based Servicing\RebootPending"
          if ($reboot) {
            Write-Warning "REBOOT PENDING — server needs restart to complete patching"
          } else {
            Write-Output "OK: No reboot pending"
          }
`,
		},
		{
			SSMDocument: types.SSMDocument{
				DocumentName:    "PatchOps-PatchWithApproval",
				DocumentType:    "Automation",
				DocumentFormat:  "JSON",
				DocumentVersion: "1",
				SchemaVersion:   "0.3",
				Owner:           "123456789012",
				Status:          "Active",
				Description:     "Orchestrates patch scan, approval gate, install, and rollback on failure.",
				PlatformTypes:   `["Windows","Linux"]`,
				TargetType:      "/AWS::EC2::Instance",
				CreatedDate:     "2026-04-01T09:00:00Z",
			},
			Content: `{
  "schemaVersion": "0.3",
  "description": "Orchestrates patch scan, approval gate, install, and rollback on failure.",
  "assumeRole": "{{ AutomationAssumeRole }}",
  "parameters": {
    "InstanceId": { "type": "String", "description": "Target instance ID" },
    "AutomationAssumeRole": { "type": "String", "default": "" },
    "Operation": { "type": "String", "default": "Scan", "allowedValues": ["Scan", "Install"] }
  },
  "mainSteps": [
    {
      "name": "ScanForPatches",
      "action": "aws:runCommand",
      "inputs": {
        "DocumentName": "AWS-RunPatchBaseline",
        "InstanceIds": ["{{ InstanceId }}"],
        "Parameters": { "Operation": ["Scan"] }
      }
    },
    {
      "name": "ApprovalGate",
      "action": "aws:approve",
      "inputs": {
        "Approvers": ["arn:aws:iam::123456789012:role/PatchApprovers"],
        "MinRequiredApprovals": 1,
        "Message": "Patch scan complete for {{ InstanceId }}. Approve to proceed with install."
      }
    },
    {
      "name": "InstallPatches",
      "action": "aws:runCommand",
      "inputs": {
        "DocumentName": "AWS-RunPatchBaseline",
        "InstanceIds": ["{{ InstanceId }}"],
        "Parameters": { "Operation": ["Install"] }
      }
    }
  ]
}`,
		},
	}
	// 3rd party app deployment document
	demoDocuments = append(demoDocuments, types.SSMDocumentDetail{
		SSMDocument: types.SSMDocument{
			DocumentName:    "Install-3rdParty-Apps",
			DocumentType:    "Command",
			DocumentFormat:  "YAML",
			DocumentVersion: "3",
			SchemaVersion:   "2.2",
			Owner:           "123456789012",
			Status:          "Active",
			Description:     "Install or update 3rd-party applications via SSM Distributor packages.",
			PlatformTypes:   `["Windows"]`,
			TargetType:      "/AWS::EC2::Instance",
			CreatedDate:     "2026-04-01T09:00:00Z",
			Source:          "custom",
		},
		Content: `---
schemaVersion: "2.2"
description: "Install or update 3rd-party applications via SSM Distributor packages"
mainSteps:
  - action: "aws:configurePackage"
    name: "install7Zip"
    inputs:
      action: "Install"
      name: "7Zip"
      version: "24.09"
  - action: "aws:configurePackage"
    name: "installNotepadPlusPlus"
    inputs:
      action: "Install"
      name: "NotepadPlusPlus"`,
	})
	for _, doc := range demoDocuments {
		db.UpsertSSMDocument(doc)
	}

	// Distributor package manifests — these represent the latest available versions
	distributorPkgs := []types.SSMDocumentDetail{
		{
			SSMDocument: types.SSMDocument{
				DocumentName: "7Zip", DocumentType: "Package", DocumentFormat: "JSON",
				DocumentVersion: "2", SchemaVersion: "2.0", Owner: "aws", Status: "Active",
				Description: "Distributor package: 7Zip", PlatformTypes: `["Windows"]`,
				TargetType: "/", CreatedDate: "2026-01-01T00:00:00Z", Source: "mw-referenced",
			},
			Content: `{"schemaVersion":"2.0","version":"24.09","publisher":"Igor Pavlov","packages":{"windows":{"_any":{"x86_64":{"file":"7Zip_windows.zip"}}}}}`,
		},
		{
			SSMDocument: types.SSMDocument{
				DocumentName: "NotepadPlusPlus", DocumentType: "Package", DocumentFormat: "JSON",
				DocumentVersion: "3", SchemaVersion: "2.0", Owner: "aws", Status: "Active",
				Description: "Distributor package: NotepadPlusPlus", PlatformTypes: `["Windows"]`,
				TargetType: "/", CreatedDate: "2026-01-01T00:00:00Z", Source: "mw-referenced",
			},
			Content: `{"schemaVersion":"2.0","version":"8.7.1","publisher":"Notepad++ Team","packages":{"windows":{"_any":{"x86_64":{"file":"NotepadPlusPlus_windows.zip"}}}}}`,
		},
	}
	for _, doc := range distributorPkgs {
		db.UpsertMWReferencedDocument(doc)
	}

	// ─── Maintenance Windows ────────────────────────────────────────────────────
	scanNextExec := now.Add(2 * 24 * time.Hour).Format(time.RFC3339)
	windows := []types.MaintenanceWindow{
		{WindowID: "mw-0abc12345def67890", Name: "Prod-Monthly-Patch-Window", Schedule: "cron(0 2 ? * SUN#2 *)", DurationHours: 4, CutoffHours: 1, Enabled: true, NextExecutionTime: &nextExec},
		{WindowID: "mw-0abc12345def67891", Name: "Staging-Weekly-Patch-Window", Schedule: "cron(0 3 ? * WED *)", DurationHours: 3, CutoffHours: 1, Enabled: true, NextExecutionTime: strPtr("2026-05-07T03:00:00Z")},
		{WindowID: "mw-0abc12345def67892", Name: "Dev-Nightly-Patch-Window", Schedule: "cron(0 4 ? * * *)", DurationHours: 2, CutoffHours: 0, Enabled: false, NextExecutionTime: nil},
		{WindowID: "mw-0abc12345def67893", Name: "Linux-Weekly-Patch-Window", Schedule: "cron(0 5 ? * SAT *)", DurationHours: 3, CutoffHours: 1, Enabled: true, NextExecutionTime: strPtr("2026-05-10T05:00:00Z")},
		// Scan-only windows
		{WindowID: "mw-scan-winprod-001", Name: "Scan-WinProd-Baseline", Schedule: "cron(0 6 ? * FRI *)", DurationHours: 1, CutoffHours: 0, Enabled: true, NextExecutionTime: &scanNextExec},
		{WindowID: "mw-scan-winapp-001", Name: "Scan-WinApp-Baseline", Schedule: "cron(0 6 ? * FRI *)", DurationHours: 1, CutoffHours: 0, Enabled: true, NextExecutionTime: &scanNextExec},
		{WindowID: "mw-scan-linuxdev-001", Name: "Scan-LinuxDev-Baseline", Schedule: "cron(0 6 ? * FRI *)", DurationHours: 1, CutoffHours: 0, Enabled: true, NextExecutionTime: &scanNextExec},
	}
	for _, mw := range windows {
		db.UpsertMaintenanceWindow(&mw)
	}

	// ─── Window Tasks ───────────────────────────────────────────────────────────
	tasks := []types.WindowTask{
		// Prod MW: 5-step pipeline
		{WindowTaskID: "wt-prod-001", WindowID: "mw-0abc12345def67890", TaskArn: "AWS-RunPowerShellScript", TaskType: "RUN_COMMAND", Operation: "", Priority: 1, MaxConcurrency: "50%", MaxErrors: "1"},
		{WindowTaskID: "wt-prod-002", WindowID: "mw-0abc12345def67890", TaskArn: "AWS-RunPowerShellScript", TaskType: "RUN_COMMAND", Operation: "", Priority: 2, MaxConcurrency: "50%", MaxErrors: "1"},
		{WindowTaskID: "wt-prod-003", WindowID: "mw-0abc12345def67890", TaskArn: "AWS-RunPatchBaseline", TaskType: "RUN_COMMAND", Operation: "Install", Priority: 3, MaxConcurrency: "25%", MaxErrors: "1"},
		{WindowTaskID: "wt-prod-004", WindowID: "mw-0abc12345def67890", TaskArn: "AWS-RunPowerShellScript", TaskType: "RUN_COMMAND", Operation: "", Priority: 4, MaxConcurrency: "50%", MaxErrors: "1"},
		{WindowTaskID: "wt-prod-005", WindowID: "mw-0abc12345def67890", TaskArn: "AWS-RunPowerShellScript", TaskType: "RUN_COMMAND", Operation: "", Priority: 5, MaxConcurrency: "50%", MaxErrors: "0"},
		// Prod MW: 3rd party app updates (single document with multiple configurePackage steps)
		{WindowTaskID: "wt-prod-006", WindowID: "mw-0abc12345def67890", Name: "Install 3rd Party Apps", TaskArn: "Install-3rdParty-Apps", TaskType: "RUN_COMMAND", Operation: "", Priority: 6, MaxConcurrency: "50%", MaxErrors: "0"},
		// Staging MW: 3 tasks
		{WindowTaskID: "wt-stag-001", WindowID: "mw-0abc12345def67891", TaskArn: "AWS-RunShellScript", TaskType: "RUN_COMMAND", Operation: "", Priority: 1, MaxConcurrency: "100%", MaxErrors: "0"},
		{WindowTaskID: "wt-stag-002", WindowID: "mw-0abc12345def67891", TaskArn: "AWS-RunPatchBaseline", TaskType: "RUN_COMMAND", Operation: "Install", Priority: 2, MaxConcurrency: "50%", MaxErrors: "1"},
		{WindowTaskID: "wt-stag-003", WindowID: "mw-0abc12345def67891", TaskArn: "AWS-RunShellScript", TaskType: "RUN_COMMAND", Operation: "", Priority: 3, MaxConcurrency: "100%", MaxErrors: "0"},
		// Dev MW: 1 task
		{WindowTaskID: "wt-dev-001", WindowID: "mw-0abc12345def67892", TaskArn: "AWS-RunPatchBaseline", TaskType: "RUN_COMMAND", Operation: "Install", Priority: 1, MaxConcurrency: "100%", MaxErrors: "0"},
		// Linux MW: 2 tasks
		{WindowTaskID: "wt-linux-001", WindowID: "mw-0abc12345def67893", TaskArn: "AWS-RunShellScript", TaskType: "RUN_COMMAND", Operation: "", Priority: 1, MaxConcurrency: "100%", MaxErrors: "0"},
		{WindowTaskID: "wt-linux-002", WindowID: "mw-0abc12345def67893", TaskArn: "AWS-RunPatchBaseline", TaskType: "RUN_COMMAND", Operation: "Install", Priority: 2, MaxConcurrency: "50%", MaxErrors: "1"},
		// Scan-only tasks
		{WindowTaskID: "wt-scan-wp-001", WindowID: "mw-scan-winprod-001", TaskArn: "AWS-RunPatchBaseline", TaskType: "RUN_COMMAND", Operation: "Scan", Priority: 1, MaxConcurrency: "100%", MaxErrors: "0"},
		{WindowTaskID: "wt-scan-wa-001", WindowID: "mw-scan-winapp-001", TaskArn: "AWS-RunPatchBaseline", TaskType: "RUN_COMMAND", Operation: "Scan", Priority: 1, MaxConcurrency: "100%", MaxErrors: "0"},
		{WindowTaskID: "wt-scan-ld-001", WindowID: "mw-scan-linuxdev-001", TaskArn: "AWS-RunPatchBaseline", TaskType: "RUN_COMMAND", Operation: "Scan", Priority: 1, MaxConcurrency: "100%", MaxErrors: "0"},
	}
	for _, t := range tasks {
		db.UpsertWindowTask(&t)
	}

	// ─── Window Targets ─────────────────────────────────────────────────────────
	db.UpsertWindowTarget(&types.WindowTarget{
		WindowTargetID: "wt-target-prod-01", WindowID: "mw-0abc12345def67890", ResourceType: "RESOURCE_GROUP",
		Targets: []types.TargetEntry{{Key: "resource-groups:Name", Values: []string{"Prod-Windows-Servers"}}},
	})
	db.UpsertWindowTarget(&types.WindowTarget{
		WindowTargetID: "wt-target-stag-01", WindowID: "mw-0abc12345def67891", ResourceType: "RESOURCE_GROUP",
		Targets: []types.TargetEntry{{Key: "resource-groups:Name", Values: []string{"Staging-Servers"}}},
	})
	db.UpsertWindowTarget(&types.WindowTarget{
		WindowTargetID: "wt-target-dev-01", WindowID: "mw-0abc12345def67892", ResourceType: "RESOURCE_GROUP",
		Targets: []types.TargetEntry{{Key: "resource-groups:Name", Values: []string{"Dev-Linux-Servers"}}},
	})
	db.UpsertWindowTarget(&types.WindowTarget{
		WindowTargetID: "wt-target-linux-01", WindowID: "mw-0abc12345def67893", ResourceType: "RESOURCE_GROUP",
		Targets: []types.TargetEntry{{Key: "resource-groups:Name", Values: []string{"Dev-Linux-Servers"}}},
	})
	db.UpsertWindowTarget(&types.WindowTarget{
		WindowTargetID: "wt-target-scan-wp", WindowID: "mw-scan-winprod-001", ResourceType: "RESOURCE_GROUP",
		Targets: []types.TargetEntry{{Key: "resource-groups:Name", Values: []string{"PatchGroup-WinProd"}}},
	})
	db.UpsertWindowTarget(&types.WindowTarget{
		WindowTargetID: "wt-target-scan-wa", WindowID: "mw-scan-winapp-001", ResourceType: "RESOURCE_GROUP",
		Targets: []types.TargetEntry{{Key: "resource-groups:Name", Values: []string{"PatchGroup-WinApp"}}},
	})
	db.UpsertWindowTarget(&types.WindowTarget{
		WindowTargetID: "wt-target-scan-ld", WindowID: "mw-scan-linuxdev-001", ResourceType: "RESOURCE_GROUP",
		Targets: []types.TargetEntry{{Key: "resource-groups:Name", Values: []string{"PatchGroup-LinuxDev"}}},
	})

	// ─── Executions ─────────────────────────────────────────────────────────────
	executions := []types.ExecutionRecord{
		{WindowExecutionID: "we-0abc0000", WindowID: "mw-0abc12345def67890", Status: "IN_PROGRESS", StartTime: execStartTime},
		{WindowExecutionID: "we-0abc1111", WindowID: "mw-0abc12345def67890", Status: "SUCCESS", StartTime: "2026-04-13T02:00:00Z", EndTime: strPtr("2026-04-13T04:45:00Z")},
		{WindowExecutionID: "we-0abc2222", WindowID: "mw-0abc12345def67890", Status: "SUCCESS", StartTime: "2026-03-09T02:00:00Z", EndTime: strPtr("2026-03-09T04:30:00Z")},
		{WindowExecutionID: "we-0abc3333", WindowID: "mw-0abc12345def67891", Status: "SUCCESS", StartTime: "2026-04-30T03:00:00Z", EndTime: strPtr("2026-04-30T04:15:00Z")},
		{WindowExecutionID: "we-0abc4444", WindowID: "mw-0abc12345def67891", Status: "FAILED", StartTime: "2026-04-23T03:00:00Z", EndTime: strPtr("2026-04-23T03:45:00Z")},
		{WindowExecutionID: "we-0abc5555", WindowID: "mw-0abc12345def67890", Status: "SUCCESS", StartTime: "2026-02-09T02:00:00Z", EndTime: strPtr("2026-02-09T04:20:00Z")},
	}
	for _, ex := range executions {
		db.UpsertExecution(&ex)
	}

	// ─── Execution Tasks (hierarchy: Execution → Tasks → Invocations) ───────
	// IN_PROGRESS execution (we-0abc0000): 4 tasks — pre-check, patch, 3rd-party apps, post-check
	db.UpsertExecutionTask(&types.ExecutionTask{TaskExecutionID: "te-0000-pre", ExecutionID: "we-0abc0000", TaskArn: "AWS-RunPowerShellScript", TaskType: "RUN_COMMAND", Status: "SUCCESS", StartTime: preCheckStart, EndTime: &preCheckEnd, Priority: 1, CommandID: "cmd-0000-pre"})
	db.UpsertExecutionTask(&types.ExecutionTask{TaskExecutionID: "te-0000-patch", ExecutionID: "we-0abc0000", TaskArn: "AWS-RunPatchBaselineWithHooks", TaskType: "RUN_COMMAND", Status: "IN_PROGRESS", StartTime: patchStart, Priority: 2, CommandID: "cmd-0000-patch"})
	db.UpsertExecutionTask(&types.ExecutionTask{TaskExecutionID: "te-0000-3rdparty", ExecutionID: "we-0abc0000", TaskArn: "Install-3rdParty-Apps", TaskType: "RUN_COMMAND", Status: "PENDING", Priority: 6})
	db.UpsertExecutionTask(&types.ExecutionTask{TaskExecutionID: "te-0000-post", ExecutionID: "we-0abc0000", TaskArn: "AWS-RunPowerShellScript", TaskType: "RUN_COMMAND", Status: "PENDING", Priority: 7})

	// Past SUCCESS execution (we-0abc1111): 4 tasks — all succeeded (incl 3rd-party)
	db.UpsertExecutionTask(&types.ExecutionTask{TaskExecutionID: "te-1111-pre", ExecutionID: "we-0abc1111", TaskArn: "AWS-RunPowerShellScript", TaskType: "RUN_COMMAND", Status: "SUCCESS", StartTime: "2026-04-13T02:01:00Z", EndTime: strPtr("2026-04-13T02:04:00Z"), Priority: 1, CommandID: "cmd-1111-pre"})
	db.UpsertExecutionTask(&types.ExecutionTask{TaskExecutionID: "te-1111-patch", ExecutionID: "we-0abc1111", TaskArn: "AWS-RunPatchBaselineWithHooks", TaskType: "RUN_COMMAND", Status: "SUCCESS", StartTime: "2026-04-13T02:05:00Z", EndTime: strPtr("2026-04-13T04:00:00Z"), Priority: 2, CommandID: "cmd-1111-patch"})
	db.UpsertExecutionTask(&types.ExecutionTask{TaskExecutionID: "te-1111-3rdparty", ExecutionID: "we-0abc1111", TaskArn: "Install-3rdParty-Apps", TaskType: "RUN_COMMAND", Status: "SUCCESS", StartTime: "2026-04-13T04:11:00Z", EndTime: strPtr("2026-04-13T04:18:00Z"), Priority: 6, CommandID: "cmd-1111-3rdparty"})
	db.UpsertExecutionTask(&types.ExecutionTask{TaskExecutionID: "te-1111-post", ExecutionID: "we-0abc1111", TaskArn: "AWS-RunPowerShellScript", TaskType: "RUN_COMMAND", Status: "SUCCESS", StartTime: "2026-04-13T04:19:00Z", EndTime: strPtr("2026-04-13T04:25:00Z"), Priority: 7, CommandID: "cmd-1111-post"})

	// FAILED staging execution (we-0abc4444): 3 tasks — post-check failed
	db.UpsertExecutionTask(&types.ExecutionTask{TaskExecutionID: "te-4444-pre", ExecutionID: "we-0abc4444", TaskArn: "AWS-RunShellScript", TaskType: "RUN_COMMAND", Status: "SUCCESS", StartTime: "2026-04-23T03:01:00Z", EndTime: strPtr("2026-04-23T03:03:00Z"), Priority: 1, CommandID: "cmd-4444-pre"})
	db.UpsertExecutionTask(&types.ExecutionTask{TaskExecutionID: "te-4444-patch", ExecutionID: "we-0abc4444", TaskArn: "AWS-RunPatchBaseline", TaskType: "RUN_COMMAND", Status: "SUCCESS", StartTime: "2026-04-23T03:04:00Z", EndTime: strPtr("2026-04-23T03:35:00Z"), Priority: 2, CommandID: "cmd-4444-patch"})
	db.UpsertExecutionTask(&types.ExecutionTask{TaskExecutionID: "te-4444-post", ExecutionID: "we-0abc4444", TaskArn: "AWS-RunShellScript", TaskType: "RUN_COMMAND", Status: "FAILED", StartTime: "2026-04-23T03:36:00Z", EndTime: strPtr("2026-04-23T03:42:00Z"), Priority: 3, CommandID: "cmd-4444-post"})

	// ─── Task Invocations (per-instance results within each task) ────────────
	// IN_PROGRESS execution — Pre-check task (te-0000-pre)
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-0000-pre-001", InstanceID: "i-0a1b2c3d4e5f00001", TaskExecutionID: "te-0000-pre", CommandID: "cmd-0000-pre", DocumentName: "AWS-RunPowerShellScript", Status: "SUCCESS", StatusDetail: "Success", StartTime: preCheckStart, EndTime: &preCheckEnd, Output: "Pre-check passed.\nDisk space: 45GB free\nServices: All running"}, "we-0abc0000")
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-0000-pre-002", InstanceID: "i-0a1b2c3d4e5f00002", TaskExecutionID: "te-0000-pre", CommandID: "cmd-0000-pre", DocumentName: "AWS-RunPowerShellScript", Status: "SUCCESS", StatusDetail: "Success", StartTime: preCheckStart, EndTime: &preCheckEnd, Output: "Pre-check passed.\nDisk space: 52GB free\nServices: All running"}, "we-0abc0000")
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-0000-pre-005", InstanceID: "i-0a1b2c3d4e5f00005", TaskExecutionID: "te-0000-pre", CommandID: "cmd-0000-pre", DocumentName: "AWS-RunPowerShellScript", Status: "SUCCESS", StatusDetail: "Success", StartTime: preCheckStart, EndTime: &preCheckEnd, Output: "Pre-check passed.\nDisk space: 120GB free\nServices: All running"}, "we-0abc0000")
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-0000-pre-006", InstanceID: "i-0a1b2c3d4e5f00006", TaskExecutionID: "te-0000-pre", CommandID: "cmd-0000-pre", DocumentName: "AWS-RunPowerShellScript", Status: "SUCCESS", StatusDetail: "Success", StartTime: preCheckStart, EndTime: &preCheckEnd, Output: "Pre-check passed.\nDisk space: 115GB free\nServices: All running"}, "we-0abc0000")

	// IN_PROGRESS execution — Patch task (te-0000-patch)
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-0000-patch-005", InstanceID: "i-0a1b2c3d4e5f00005", TaskExecutionID: "te-0000-patch", CommandID: "cmd-0000-patch", DocumentName: "AWS-RunPatchBaselineWithHooks", Status: "IN_PROGRESS", StatusDetail: "Installing patches (12 of 18)", StartTime: patchStart}, "we-0abc0000")
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-0000-patch-006", InstanceID: "i-0a1b2c3d4e5f00006", TaskExecutionID: "te-0000-patch", CommandID: "cmd-0000-patch", DocumentName: "AWS-RunPatchBaselineWithHooks", Status: "IN_PROGRESS", StatusDetail: "Downloading updates", StartTime: patchStart}, "we-0abc0000")
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-0000-patch-011", InstanceID: "i-0a1b2c3d4e5f00011", TaskExecutionID: "te-0000-patch", CommandID: "cmd-0000-patch", DocumentName: "AWS-RunPatchBaselineWithHooks", Status: "PENDING", StatusDetail: "Waiting for concurrency slot"}, "we-0abc0000")
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-0000-patch-012", InstanceID: "i-0a1b2c3d4e5f00012", TaskExecutionID: "te-0000-patch", CommandID: "cmd-0000-patch", DocumentName: "AWS-RunPatchBaselineWithHooks", Status: "PENDING", StatusDetail: "Waiting for concurrency slot"}, "we-0abc0000")

	// Past SUCCESS execution (we-0abc1111) — Pre-check
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-1111-pre-001", InstanceID: "i-0a1b2c3d4e5f00001", TaskExecutionID: "te-1111-pre", CommandID: "cmd-1111-pre", DocumentName: "AWS-RunPowerShellScript", Status: "SUCCESS", StatusDetail: "Success", StartTime: "2026-04-13T02:01:00Z", EndTime: strPtr("2026-04-13T02:03:00Z"), Output: "Pre-check passed."}, "we-0abc1111")
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-1111-pre-002", InstanceID: "i-0a1b2c3d4e5f00002", TaskExecutionID: "te-1111-pre", CommandID: "cmd-1111-pre", DocumentName: "AWS-RunPowerShellScript", Status: "SUCCESS", StatusDetail: "Success", StartTime: "2026-04-13T02:01:00Z", EndTime: strPtr("2026-04-13T02:03:00Z"), Output: "Pre-check passed."}, "we-0abc1111")
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-1111-pre-005", InstanceID: "i-0a1b2c3d4e5f00005", TaskExecutionID: "te-1111-pre", CommandID: "cmd-1111-pre", DocumentName: "AWS-RunPowerShellScript", Status: "SUCCESS", StatusDetail: "Success", StartTime: "2026-04-13T02:01:00Z", EndTime: strPtr("2026-04-13T02:04:00Z"), Output: "Pre-check passed."}, "we-0abc1111")
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-1111-pre-006", InstanceID: "i-0a1b2c3d4e5f00006", TaskExecutionID: "te-1111-pre", CommandID: "cmd-1111-pre", DocumentName: "AWS-RunPowerShellScript", Status: "SUCCESS", StatusDetail: "Success", StartTime: "2026-04-13T02:01:00Z", EndTime: strPtr("2026-04-13T02:04:00Z"), Output: "Pre-check passed."}, "we-0abc1111")

	// Past SUCCESS execution (we-0abc1111) — Patch
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-1111-patch-001", InstanceID: "i-0a1b2c3d4e5f00001", TaskExecutionID: "te-1111-patch", CommandID: "cmd-1111-patch", DocumentName: "AWS-RunPatchBaselineWithHooks", Status: "SUCCESS", StatusDetail: "Success", StartTime: "2026-04-13T02:05:00Z", EndTime: strPtr("2026-04-13T03:30:00Z"), Output: "All patches installed successfully. Reboot completed."}, "we-0abc1111")
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-1111-patch-002", InstanceID: "i-0a1b2c3d4e5f00002", TaskExecutionID: "te-1111-patch", CommandID: "cmd-1111-patch", DocumentName: "AWS-RunPatchBaselineWithHooks", Status: "SUCCESS", StatusDetail: "Success", StartTime: "2026-04-13T02:05:00Z", EndTime: strPtr("2026-04-13T03:25:00Z"), Output: "All patches installed successfully. Reboot completed."}, "we-0abc1111")
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-1111-patch-005", InstanceID: "i-0a1b2c3d4e5f00005", TaskExecutionID: "te-1111-patch", CommandID: "cmd-1111-patch", DocumentName: "AWS-RunPatchBaselineWithHooks", Status: "SUCCESS", StatusDetail: "Success", StartTime: "2026-04-13T02:35:00Z", EndTime: strPtr("2026-04-13T04:00:00Z"), Output: "All patches installed successfully. Reboot completed."}, "we-0abc1111")
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-1111-patch-006", InstanceID: "i-0a1b2c3d4e5f00006", TaskExecutionID: "te-1111-patch", CommandID: "cmd-1111-patch", DocumentName: "AWS-RunPatchBaselineWithHooks", Status: "SUCCESS", StatusDetail: "Success", StartTime: "2026-04-13T02:35:00Z", EndTime: strPtr("2026-04-13T04:10:00Z"), Output: "All patches installed successfully. Reboot completed."}, "we-0abc1111")

	// Past SUCCESS execution (we-0abc1111) — 3rd-party apps
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-1111-3p-001", InstanceID: "i-0a1b2c3d4e5f00001", TaskExecutionID: "te-1111-3rdparty", CommandID: "cmd-1111-3rdparty", DocumentName: "Install-3rdParty-Apps", Status: "SUCCESS", StatusDetail: "Success", StartTime: "2026-04-13T04:11:00Z", EndTime: strPtr("2026-04-13T04:14:00Z"), Output: "7Zip 24.09: Already installed, skipped.\nNotepadPlusPlus: Installed successfully."}, "we-0abc1111")
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-1111-3p-002", InstanceID: "i-0a1b2c3d4e5f00002", TaskExecutionID: "te-1111-3rdparty", CommandID: "cmd-1111-3rdparty", DocumentName: "Install-3rdParty-Apps", Status: "SUCCESS", StatusDetail: "Success", StartTime: "2026-04-13T04:11:00Z", EndTime: strPtr("2026-04-13T04:15:00Z"), Output: "7Zip 24.09: Upgraded from 23.01.\nNotepadPlusPlus: Installed successfully."}, "we-0abc1111")
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-1111-3p-005", InstanceID: "i-0a1b2c3d4e5f00005", TaskExecutionID: "te-1111-3rdparty", CommandID: "cmd-1111-3rdparty", DocumentName: "Install-3rdParty-Apps", Status: "SUCCESS", StatusDetail: "Success", StartTime: "2026-04-13T04:12:00Z", EndTime: strPtr("2026-04-13T04:16:00Z"), Output: "7Zip 24.09: Already installed, skipped.\nNotepadPlusPlus: Installed successfully."}, "we-0abc1111")
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-1111-3p-006", InstanceID: "i-0a1b2c3d4e5f00006", TaskExecutionID: "te-1111-3rdparty", CommandID: "cmd-1111-3rdparty", DocumentName: "Install-3rdParty-Apps", Status: "SUCCESS", StatusDetail: "Success", StartTime: "2026-04-13T04:12:00Z", EndTime: strPtr("2026-04-13T04:17:00Z"), Output: "7Zip 24.09: Upgraded from 23.01.\nNotepadPlusPlus: Installed successfully."}, "we-0abc1111")

	// Past SUCCESS execution (we-0abc1111) — Post-check
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-1111-post-001", InstanceID: "i-0a1b2c3d4e5f00001", TaskExecutionID: "te-1111-post", CommandID: "cmd-1111-post", DocumentName: "AWS-RunPowerShellScript", Status: "SUCCESS", StatusDetail: "Success", StartTime: "2026-04-13T04:19:00Z", EndTime: strPtr("2026-04-13T04:23:00Z"), Output: "Post-check passed. All services healthy."}, "we-0abc1111")
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-1111-post-002", InstanceID: "i-0a1b2c3d4e5f00002", TaskExecutionID: "te-1111-post", CommandID: "cmd-1111-post", DocumentName: "AWS-RunPowerShellScript", Status: "SUCCESS", StatusDetail: "Success", StartTime: "2026-04-13T04:19:00Z", EndTime: strPtr("2026-04-13T04:23:00Z"), Output: "Post-check passed. All services healthy."}, "we-0abc1111")
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-1111-post-005", InstanceID: "i-0a1b2c3d4e5f00005", TaskExecutionID: "te-1111-post", CommandID: "cmd-1111-post", DocumentName: "AWS-RunPowerShellScript", Status: "SUCCESS", StatusDetail: "Success", StartTime: "2026-04-13T04:20:00Z", EndTime: strPtr("2026-04-13T04:24:00Z"), Output: "Post-check passed. All services healthy."}, "we-0abc1111")
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-1111-post-006", InstanceID: "i-0a1b2c3d4e5f00006", TaskExecutionID: "te-1111-post", CommandID: "cmd-1111-post", DocumentName: "AWS-RunPowerShellScript", Status: "SUCCESS", StatusDetail: "Success", StartTime: "2026-04-13T04:20:00Z", EndTime: strPtr("2026-04-13T04:24:00Z"), Output: "Post-check passed. All services healthy."}, "we-0abc1111")

	// FAILED staging execution (we-0abc4444) — Pre-check
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-4444-pre-007", InstanceID: "i-0a1b2c3d4e5f00007", TaskExecutionID: "te-4444-pre", CommandID: "cmd-4444-pre", DocumentName: "AWS-RunShellScript", Status: "SUCCESS", StatusDetail: "Success", StartTime: "2026-04-23T03:01:00Z", EndTime: strPtr("2026-04-23T03:02:00Z"), Output: "Pre-check passed."}, "we-0abc4444")
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-4444-pre-008", InstanceID: "i-0a1b2c3d4e5f00008", TaskExecutionID: "te-4444-pre", CommandID: "cmd-4444-pre", DocumentName: "AWS-RunShellScript", Status: "SUCCESS", StatusDetail: "Success", StartTime: "2026-04-23T03:01:00Z", EndTime: strPtr("2026-04-23T03:02:00Z"), Output: "Pre-check passed."}, "we-0abc4444")

	// FAILED staging execution (we-0abc4444) — Patch
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-4444-patch-007", InstanceID: "i-0a1b2c3d4e5f00007", TaskExecutionID: "te-4444-patch", CommandID: "cmd-4444-patch", DocumentName: "AWS-RunPatchBaseline", Status: "SUCCESS", StatusDetail: "Success", StartTime: "2026-04-23T03:04:00Z", EndTime: strPtr("2026-04-23T03:30:00Z"), Output: "Patches installed. Reboot completed."}, "we-0abc4444")
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-4444-patch-008", InstanceID: "i-0a1b2c3d4e5f00008", TaskExecutionID: "te-4444-patch", CommandID: "cmd-4444-patch", DocumentName: "AWS-RunPatchBaseline", Status: "SUCCESS", StatusDetail: "Success", StartTime: "2026-04-23T03:04:00Z", EndTime: strPtr("2026-04-23T03:32:00Z"), Output: "Patches installed. Reboot completed."}, "we-0abc4444")

	// FAILED staging execution (we-0abc4444) — Post-check (failed on APP-01)
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-4444-post-007", InstanceID: "i-0a1b2c3d4e5f00007", TaskExecutionID: "te-4444-post", CommandID: "cmd-4444-post", DocumentName: "AWS-RunShellScript", Status: "SUCCESS", StatusDetail: "Success", StartTime: "2026-04-23T03:36:00Z", EndTime: strPtr("2026-04-23T03:38:00Z"), Output: "Post-check passed. All services healthy."}, "we-0abc4444")
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-4444-post-008", InstanceID: "i-0a1b2c3d4e5f00008", TaskExecutionID: "te-4444-post", CommandID: "cmd-4444-post", DocumentName: "AWS-RunShellScript", Status: "FAILED", StatusDetail: "Post-check script failed: service 'AppPool' did not start within timeout", StartTime: "2026-04-23T03:36:00Z", EndTime: strPtr("2026-04-23T03:42:00Z"), Output: "Patches installed but post-check failed.\nERROR: Service 'AppPool' status: Stopped\nExpected: Running"}, "we-0abc4444")

	// ─── Scan Execution History ────────────────────────────────────────────────
	lastFriday := now.Add(-3 * 24 * time.Hour)
	scanStart := lastFriday.Truncate(time.Hour).Add(6 * time.Hour).Format(time.RFC3339)
	scanEnd := lastFriday.Truncate(time.Hour).Add(6*time.Hour + 25*time.Minute).Format(time.RFC3339)

	scanExecs := []types.ExecutionRecord{
		{WindowExecutionID: "we-scan-wp-001", WindowID: "mw-scan-winprod-001", Status: "SUCCESS", StartTime: scanStart, EndTime: strPtr(scanEnd)},
		{WindowExecutionID: "we-scan-wa-001", WindowID: "mw-scan-winapp-001", Status: "SUCCESS", StartTime: scanStart, EndTime: strPtr(scanEnd)},
		{WindowExecutionID: "we-scan-ld-001", WindowID: "mw-scan-linuxdev-001", Status: "SUCCESS", StartTime: scanStart, EndTime: strPtr(scanEnd)},
	}
	for _, ex := range scanExecs {
		db.UpsertExecution(&ex)
	}

	// Scan execution tasks
	scanInvStart := lastFriday.Truncate(time.Hour).Add(6*time.Hour + 2*time.Minute).Format(time.RFC3339)
	scanInvEnd := lastFriday.Truncate(time.Hour).Add(6*time.Hour + 20*time.Minute).Format(time.RFC3339)

	db.UpsertExecutionTask(&types.ExecutionTask{TaskExecutionID: "te-scan-wp-001", ExecutionID: "we-scan-wp-001", TaskArn: "AWS-RunPatchBaseline", TaskType: "RUN_COMMAND", Status: "SUCCESS", StartTime: scanInvStart, EndTime: &scanInvEnd, Priority: 1, CommandID: "cmd-scan-wp"})
	db.UpsertExecutionTask(&types.ExecutionTask{TaskExecutionID: "te-scan-wa-001", ExecutionID: "we-scan-wa-001", TaskArn: "AWS-RunPatchBaseline", TaskType: "RUN_COMMAND", Status: "SUCCESS", StartTime: scanInvStart, EndTime: &scanInvEnd, Priority: 1, CommandID: "cmd-scan-wa"})
	db.UpsertExecutionTask(&types.ExecutionTask{TaskExecutionID: "te-scan-ld-001", ExecutionID: "we-scan-ld-001", TaskArn: "AWS-RunPatchBaseline", TaskType: "RUN_COMMAND", Status: "SUCCESS", StartTime: scanInvStart, EndTime: &scanInvEnd, Priority: 1, CommandID: "cmd-scan-ld"})

	// Scan invocations
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-scan-wp-001", InstanceID: "i-0a1b2c3d4e5f00001", TaskExecutionID: "te-scan-wp-001", CommandID: "cmd-scan-wp", DocumentName: "AWS-RunPatchBaseline", Status: "SUCCESS", StatusDetail: "Scan complete — 0 missing patches", StartTime: scanInvStart, EndTime: &scanInvEnd, Output: "Operation: Scan\nBaseline: Windows-Production-Baseline (pb-0123456789abcdef0)\nPatch Group: WinProd\n\nInstalled: 145 | Missing: 0 | Failed: 0\nCompliance: COMPLIANT\n\nNo action required."}, "we-scan-wp-001")
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-scan-wp-002", InstanceID: "i-0a1b2c3d4e5f00002", TaskExecutionID: "te-scan-wp-001", CommandID: "cmd-scan-wp", DocumentName: "AWS-RunPatchBaseline", Status: "SUCCESS", StatusDetail: "Scan complete — 0 missing patches", StartTime: scanInvStart, EndTime: &scanInvEnd, Output: "Operation: Scan\nBaseline: Windows-Production-Baseline (pb-0123456789abcdef0)\nPatch Group: WinProd\n\nInstalled: 145 | Missing: 0 | Failed: 0\nCompliance: COMPLIANT\n\nNo action required."}, "we-scan-wp-001")
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-scan-wp-003", InstanceID: "i-0a1b2c3d4e5f00005", TaskExecutionID: "te-scan-wp-001", CommandID: "cmd-scan-wp", DocumentName: "AWS-RunPatchBaseline", Status: "SUCCESS", StatusDetail: "Scan complete — 0 missing patches", StartTime: scanInvStart, EndTime: &scanInvEnd, Output: "Operation: Scan\nBaseline: Windows-Production-Baseline (pb-0123456789abcdef0)\nPatch Group: WinProd\n\nInstalled: 152 | Missing: 0 | Failed: 0\nCompliance: COMPLIANT\n\nNo action required."}, "we-scan-wp-001")
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-scan-wp-004", InstanceID: "i-0a1b2c3d4e5f00006", TaskExecutionID: "te-scan-wp-001", CommandID: "cmd-scan-wp", DocumentName: "AWS-RunPatchBaseline", Status: "SUCCESS", StatusDetail: "Scan complete — 0 missing patches", StartTime: scanInvStart, EndTime: &scanInvEnd, Output: "Operation: Scan\nBaseline: Windows-Production-Baseline (pb-0123456789abcdef0)\nPatch Group: WinProd\n\nInstalled: 152 | Missing: 0 | Failed: 0\nCompliance: COMPLIANT\n\nNo action required."}, "we-scan-wp-001")
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-scan-wp-005", InstanceID: "i-0a1b2c3d4e5f00011", TaskExecutionID: "te-scan-wp-001", CommandID: "cmd-scan-wp", DocumentName: "AWS-RunPatchBaseline", Status: "SUCCESS", StatusDetail: "Scan complete — 0 missing patches", StartTime: scanInvStart, EndTime: &scanInvEnd, Output: "Operation: Scan\nBaseline: Windows-Production-Baseline (pb-0123456789abcdef0)\nPatch Group: WinProd\n\nInstalled: 138 | Missing: 0 | Failed: 0\nCompliance: COMPLIANT\n\nNo action required."}, "we-scan-wp-001")

	// WinApp scan
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-scan-wa-001", InstanceID: "i-0a1b2c3d4e5f00003", TaskExecutionID: "te-scan-wa-001", CommandID: "cmd-scan-wa", DocumentName: "AWS-RunPatchBaseline", Status: "SUCCESS", StatusDetail: "Scan complete — 8 missing, 1 failed", StartTime: scanInvStart, EndTime: &scanInvEnd, Output: "Operation: Scan\nBaseline: Windows-App-Baseline (pb-0123456789abcdef1)\nPatch Group: WinApp\n\nInstalled: 130 | Missing: 8 | Failed: 1\nCompliance: NON_COMPLIANT\n\nMissing patches:\n  - KB5035845 (Critical)\n  - KB5036234 (Critical)\n  - KB5036567 (High)\n  - KB5035123 (High)\n  - KB5034890 (High)\n  - KB2267602 (Medium)\n  - KB5034567 (Medium)\n  - KB5033456 (Low) [FAILED]"}, "we-scan-wa-001")
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-scan-wa-002", InstanceID: "i-0a1b2c3d4e5f00004", TaskExecutionID: "te-scan-wa-001", CommandID: "cmd-scan-wa", DocumentName: "AWS-RunPatchBaseline", Status: "SUCCESS", StatusDetail: "Scan complete — 8 missing, 1 failed", StartTime: scanInvStart, EndTime: &scanInvEnd, Output: "Operation: Scan\nBaseline: Windows-App-Baseline (pb-0123456789abcdef1)\nPatch Group: WinApp\n\nInstalled: 130 | Missing: 8 | Failed: 1\nCompliance: NON_COMPLIANT"}, "we-scan-wa-001")
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-scan-wa-003", InstanceID: "i-0a1b2c3d4e5f00012", TaskExecutionID: "te-scan-wa-001", CommandID: "cmd-scan-wa", DocumentName: "AWS-RunPatchBaseline", Status: "SUCCESS", StatusDetail: "Scan complete — 2 missing", StartTime: scanInvStart, EndTime: &scanInvEnd, Output: "Operation: Scan\nBaseline: Windows-App-Baseline (pb-0123456789abcdef1)\nPatch Group: WinApp\n\nInstalled: 135 | Missing: 2 | Failed: 0\nCompliance: NON_COMPLIANT"}, "we-scan-wa-001")

	// LinuxDev scan
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-scan-ld-001", InstanceID: "i-0a1b2c3d4e5f00009", TaskExecutionID: "te-scan-ld-001", CommandID: "cmd-scan-ld", DocumentName: "AWS-RunPatchBaseline", Status: "SUCCESS", StatusDetail: "Scan complete — 5 missing", StartTime: scanInvStart, EndTime: &scanInvEnd, Output: "Operation: Scan\nBaseline: Linux-Dev-Baseline (pb-fedcba9876543210f)\nPatch Group: LinuxDev\n\nInstalled: 210 | Missing: 5 | Failed: 0\nCompliance: NON_COMPLIANT\n\nMissing packages:\n  - kernel-2026.04.1-al2023 (Critical)\n  - openssl-3.0.14-1.amzn2023 (Critical)\n  - curl-8.7.1-1.amzn2023 (High)\n  - systemd-254.19-1.amzn2023 (High)\n  - openssh-9.7p1-1.amzn2023 (Medium)"}, "we-scan-ld-001")
	db.UpsertTaskInvocation(&types.TaskInvocation{InvocationID: "inv-scan-ld-002", InstanceID: "i-0a1b2c3d4e5f00010", TaskExecutionID: "te-scan-ld-001", CommandID: "cmd-scan-ld", DocumentName: "AWS-RunPatchBaseline", Status: "FAILED", StatusDetail: "Instance offline — could not connect", StartTime: scanInvStart, EndTime: &scanInvEnd, Output: "Operation: Scan\nBaseline: Linux-Dev-Baseline (pb-fedcba9876543210f)\n\nERROR: Unable to reach instance i-0a1b2c3d4e5f00010 (DEV-LINUX-02)\nPing status: Offline\nLast contact: 2026-05-01T08:15:00Z"}, "we-scan-ld-001")

	// ─── Resource Groups ────────────────────────────────────────────────────────
	db.UpsertResourceGroup("Prod-Windows-Servers", "All production Windows servers across web, app, and database tiers.", `{"Type":"TAG","Query":{"ResourceTypeFilters":["AWS::SSM::ManagedInstance"],"TagFilters":[{"Key":"Environment","Values":["Production"]},{"Key":"OS","Values":["Windows"]}]}}`)
	db.SetResourceGroupMembers("Prod-Windows-Servers", []string{
		"i-0a1b2c3d4e5f00001", "i-0a1b2c3d4e5f00002", "i-0a1b2c3d4e5f00003", "i-0a1b2c3d4e5f00004",
		"i-0a1b2c3d4e5f00005", "i-0a1b2c3d4e5f00006", "i-0a1b2c3d4e5f00011", "i-0a1b2c3d4e5f00012",
	})

	db.UpsertResourceGroup("Staging-Servers", "Staging environment — web and application tier.", `{"Type":"TAG","Query":{"ResourceTypeFilters":["AWS::SSM::ManagedInstance"],"TagFilters":[{"Key":"Environment","Values":["Staging"]}]}}`)
	db.SetResourceGroupMembers("Staging-Servers", []string{
		"i-0a1b2c3d4e5f00007", "i-0a1b2c3d4e5f00008",
	})

	db.UpsertResourceGroup("Dev-Linux-Servers", "Development Linux instances running Amazon Linux 2023.", `{"Type":"TAG","Query":{"ResourceTypeFilters":["AWS::SSM::ManagedInstance"],"TagFilters":[{"Key":"Environment","Values":["Development"]},{"Key":"OS","Values":["Linux"]}]}}`)
	db.SetResourceGroupMembers("Dev-Linux-Servers", []string{
		"i-0a1b2c3d4e5f00009", "i-0a1b2c3d4e5f00010",
	})

	db.UpsertResourceGroup("PatchGroup-WinProd", "Servers tagged PatchGroup=WinProd — mapped to Windows-Production-Baseline.", `{"Type":"TAG","Query":{"ResourceTypeFilters":["AWS::SSM::ManagedInstance"],"TagFilters":[{"Key":"PatchGroup","Values":["WinProd"]}]}}`)
	db.SetResourceGroupMembers("PatchGroup-WinProd", []string{
		"i-0a1b2c3d4e5f00001", "i-0a1b2c3d4e5f00002",
		"i-0a1b2c3d4e5f00005", "i-0a1b2c3d4e5f00006",
		"i-0a1b2c3d4e5f00011",
	})

	db.UpsertResourceGroup("PatchGroup-WinApp", "Servers tagged PatchGroup=WinApp — mapped to Windows-App-Baseline.", `{"Type":"TAG","Query":{"ResourceTypeFilters":["AWS::SSM::ManagedInstance"],"TagFilters":[{"Key":"PatchGroup","Values":["WinApp"]}]}}`)
	db.SetResourceGroupMembers("PatchGroup-WinApp", []string{
		"i-0a1b2c3d4e5f00003", "i-0a1b2c3d4e5f00004",
		"i-0a1b2c3d4e5f00012",
	})

	db.UpsertResourceGroup("PatchGroup-LinuxDev", "Servers tagged PatchGroup=LinuxDev — mapped to Linux-Dev-Baseline.", `{"Type":"TAG","Query":{"ResourceTypeFilters":["AWS::SSM::ManagedInstance"],"TagFilters":[{"Key":"PatchGroup","Values":["LinuxDev"]}]}}`)
	db.SetResourceGroupMembers("PatchGroup-LinuxDev", []string{
		"i-0a1b2c3d4e5f00009", "i-0a1b2c3d4e5f00010",
	})

	// ─── Inventory Applications ────────────────────────────────────────────────
	inventoryApps := []types.InventoryApplication{
		// PROD-WEB-01: has both apps, older versions
		{InstanceID: "i-0a1b2c3d4e5f00001", Name: "7-Zip", Version: "23.01", Publisher: "Igor Pavlov", Architecture: "x64", InstalledTime: "2025-11-15T10:00:00Z"},
		{InstanceID: "i-0a1b2c3d4e5f00001", Name: "Notepad++", Version: "8.5.8", Publisher: "Notepad++ Team", Architecture: "x64", InstalledTime: "2025-10-20T14:00:00Z"},
		{InstanceID: "i-0a1b2c3d4e5f00001", Name: "Microsoft Visual C++ 2015-2022 Redistributable (x64)", Version: "14.38.33130.0", Publisher: "Microsoft Corporation", Architecture: "x64", InstalledTime: "2025-06-01T08:00:00Z"},
		// PROD-WEB-02: has 7-Zip but NOT Notepad++
		{InstanceID: "i-0a1b2c3d4e5f00002", Name: "7-Zip", Version: "23.01", Publisher: "Igor Pavlov", Architecture: "x64", InstalledTime: "2025-11-15T10:30:00Z"},
		{InstanceID: "i-0a1b2c3d4e5f00002", Name: "Microsoft Visual C++ 2015-2022 Redistributable (x64)", Version: "14.38.33130.0", Publisher: "Microsoft Corporation", Architecture: "x64", InstalledTime: "2025-06-01T08:00:00Z"},
		// APP-SERVER-01: up-to-date versions
		{InstanceID: "i-0a1b2c3d4e5f00003", Name: "7-Zip", Version: "24.09", Publisher: "Igor Pavlov", Architecture: "x64", InstalledTime: "2026-03-01T09:00:00Z"},
		{InstanceID: "i-0a1b2c3d4e5f00003", Name: "Notepad++", Version: "8.7.1", Publisher: "Notepad++ Team", Architecture: "x64", InstalledTime: "2026-03-01T09:15:00Z"},
		// APP-SERVER-02: has Notepad++ but not 7-Zip
		{InstanceID: "i-0a1b2c3d4e5f00004", Name: "Notepad++", Version: "8.6.0", Publisher: "Notepad++ Team", Architecture: "x64", InstalledTime: "2026-01-10T11:00:00Z"},
		// STAGING-01: both apps
		{InstanceID: "i-0a1b2c3d4e5f00005", Name: "7-Zip", Version: "24.09", Publisher: "Igor Pavlov", Architecture: "x64", InstalledTime: "2026-04-01T07:00:00Z"},
		{InstanceID: "i-0a1b2c3d4e5f00005", Name: "Notepad++", Version: "8.7.1", Publisher: "Notepad++ Team", Architecture: "x64", InstalledTime: "2026-04-01T07:15:00Z"},
	}
	for i := range inventoryApps {
		db.UpsertInventoryApplication(&inventoryApps[i])
	}

	db.SetSetting("demo_mode", "true")
	return nil
}

// ClearDemoData removes all cached data.
func ClearDemoData(db *database.DB) {
	tables := []string{"instances", "patch_states", "patches", "maintenance_windows", "window_tasks", "window_targets", "executions", "execution_tasks", "task_invocations", "baselines", "resource_groups", "resource_group_members", "ssm_documents", "inventory_applications"}
	for _, t := range tables {
		db.Exec("DELETE FROM " + t)
	}
	db.SetSetting("demo_mode", "false")
}

func strPtr(s string) *string {
	return &s
}
