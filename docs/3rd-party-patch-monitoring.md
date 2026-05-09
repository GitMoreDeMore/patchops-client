# 3rd-Party Patch Monitoring

PatchOps can track 3rd-party application deployments managed through AWS SSM Distributor packages. When configured, it detects whether each target instance has the expected version installed and surfaces upgrade status across Patch Preview and Server Detail views.

## Requirements

### AWS Configuration

1. **SSM Distributor Packages** -- Applications must be available as Distributor packages in your account (either AWS-published like `AmazonCloudWatchAgent` or custom packages you've created). Each Distributor package is an SSM Document of type `Package` with a JSON manifest containing a `version` field:

   ```json
   {
     "schemaVersion": "2.0",
     "version": "24.09",
     "publisher": "Example Publisher",
     "packages": {
       "windows": {
         "_any": {
           "x86_64": {
             "file": "MyApp_windows.zip"
           }
         }
       }
     }
   }
   ```

   PatchOps reads the top-level `version` field from this manifest to determine the latest available software version. You can view a package's manifest in the AWS console under **Systems Manager > Distributor > Package name > Manifest** tab, or via the CLI:

   ```
   aws ssm get-document --name "YourPackageName" --document-version "$LATEST"
   ```

2. **Maintenance Window with `aws:configurePackage` Tasks** -- A maintenance window must include a task that runs an SSM Document containing one or more `aws:configurePackage` steps. The document can have any name and can bundle multiple packages in a single document:

   ```yaml
   schemaVersion: "2.2"
   description: "Install 3rd-party applications"
   mainSteps:
     - action: "aws:configurePackage"
       name: "install7Zip"
       inputs:
         action: "Install"
         name: "7Zip"
         version: "24.09"
     - action: "aws:configurePackage"
       name: "installCloudWatch"
       inputs:
         action: "Install"
         name: "AmazonCloudWatchAgent"
   ```

   - The `name` under `inputs` must match the Distributor package's SSM Document name exactly.
   - The `version` field is optional. If pinned (e.g. `"24.09"`), PatchOps compares it directly against the installed version. If omitted, PatchOps fetches the latest version from the Distributor package manifest.

3. **SSM Inventory Collection** -- Instances must have SSM Inventory collection enabled with the `AWS:Application` inventory type. This is what provides the list of installed applications and their versions per instance. Without this, there is no installed version data to compare against.

   Inventory collection is typically enabled via an SSM Association using the `AWS-GatherSoftwareInventory` document.

4. **Maintenance Window Targets** -- The maintenance window must have targets configured (resource groups, instance IDs, or tags) that include the instances you want to monitor. PatchOps resolves these targets to determine which instances are affected by which package deployments.

### PatchOps Gateway Permissions

The following API actions must be enabled in the PatchOps gateway (Settings > API Permissions):

| Action | Purpose |
|--------|---------|
| `SSM.ListInventoryEntries` | Fetches installed application data per instance |
| `SSM.GetDocument` | Retrieves MW task document content and Distributor package manifests |
| `SSM.DescribeMaintenanceWindows` | Lists maintenance windows |
| `SSM.DescribeMaintenanceWindowTargets` | Resolves which instances are targeted |
| `SSM.DescribeMaintenanceWindowTasks` | Lists tasks within each window |

### IAM Policy

The IAM role or user configured in PatchOps needs the corresponding IAM permissions:

```json
{
  "Effect": "Allow",
  "Action": [
    "ssm:ListInventoryEntries",
    "ssm:GetDocument",
    "ssm:DescribeMaintenanceWindows",
    "ssm:DescribeMaintenanceWindowTargets",
    "ssm:DescribeMaintenanceWindowTasks"
  ],
  "Resource": "*"
}
```

## How It Works

### Data Collection (Sync)

During a full or targeted sync, PatchOps:

1. **Collects inventory** -- Calls `ListInventoryEntries` for each managed instance with `TypeName: AWS:Application` to get the list of installed software and versions.

2. **Parses MW task documents** -- For each cached maintenance window task document, parses the YAML content looking for `aws:configurePackage` action steps.

3. **Fetches Distributor manifests** -- For each package referenced in a `configurePackage` step, fetches the Distributor package's SSM Document via `GetDocument` with `$LATEST` version. The manifest JSON contains the current software version published in the package.

### Version Resolution

For each package deployment found in a maintenance window task:

| Scenario | Target Version Source |
|----------|---------------------|
| Version pinned in document (e.g. `version: "24.09"`) | Uses the pinned version directly |
| Version omitted (installs latest) | Reads `version` field from the Distributor package manifest |
| Version omitted, manifest unavailable | Falls back to `"latest"` (status shown as unknown) |

### Upgrade Status

PatchOps compares the resolved target version against the version installed on each instance:

| Status | Condition | Example |
|--------|-----------|---------|
| **Up to Date** | Installed version matches target version | Installed `24.09`, target `24.09` |
| **Outdated** | Installed version differs from target version | Installed `23.01`, target `24.09` |
| **Not Installed** | Package not found in instance inventory | No matching application installed |
| **Unknown** | Target version could not be resolved | Unpinned version with no manifest available |

### Name Matching

Distributor package names often differ from how the OS reports installed applications (e.g. the Distributor package is `7Zip` but Windows reports `7-Zip`). PatchOps uses normalized name matching that:

- Converts to lowercase
- Strips punctuation (hyphens, spaces, dots)
- Converts `++` to `plusplus`

This allows `7-Zip` (OS) to match `7Zip` (Distributor) and `Notepad++` (OS) to match `NotepadPlusPlus` (Distributor).

## Where It Appears

### Patch Preview

The Patch Preview page shows package deployments alongside OS patches for each maintenance window. Each package row displays:

- Package name and action (Install/Update)
- Target version
- Installed version (per instance)
- Upgrade status indicator

### Server Detail -- Installed Applications

The Server Detail page includes an Installed Applications table with:

- Application name
- Installed version
- Target version (if the app is managed by a MW package deployment)
- Upgrade status (if applicable)

Applications that are not referenced by any maintenance window task show no target or status -- they are simply listed as installed software.

## Limitations

- **Name matching is heuristic** -- The normalized matching covers common cases but may not match every Distributor package name to its OS-reported application name. Custom packages with unusual naming may not match automatically.

- **Version comparison is string-based** -- PatchOps compares version strings for equality. It does not perform semantic version comparison (e.g. `1.2.3` vs `1.2.4`). If the versions differ at all, the status is `outdated`.

- **Inventory refresh timing** -- Installed application data comes from SSM Inventory, which is collected on a schedule (typically every 30 minutes). There may be a delay between a package being installed and the inventory reflecting the new version.

- **Cross-account packages** -- Distributor packages shared from other accounts may require additional IAM permissions to fetch the manifest via `GetDocument`.
