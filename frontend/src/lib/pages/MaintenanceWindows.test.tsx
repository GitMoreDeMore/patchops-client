import { describe, it, expect, beforeEach } from "vitest";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import MaintenanceWindows from "./MaintenanceWindows";
import { mockInvoke, resetInvoke } from "../../test/mockInvoke";
import type { MaintenanceWindow, WindowTask, WindowTarget, ComplianceDelta, ExecutionRecord } from "../types";

const MW_ENABLED: MaintenanceWindow = {
  window_id: "mw-001",
  name: "Prod Sunday Patch",
  schedule: "cron(0 0 ? * SUN *)",
  duration_hours: 4,
  cutoff_hours: 1,
  enabled: true,
  next_execution_time: "2026-05-11T00:00:00Z",
  patch_operation: "Install",
};

const MW_DISABLED: MaintenanceWindow = {
  window_id: "mw-002",
  name: "Dev Scan Window",
  schedule: "rate(7 days)",
  duration_hours: 2,
  cutoff_hours: 0,
  enabled: false,
  next_execution_time: null,
  patch_operation: "Scan",
};

const TASKS: WindowTask[] = [
  {
    window_task_id: "t-001",
    window_id: "mw-001",
    name: "RunPatchBaseline",
    task_arn: "arn:aws:ssm:::document/AWS-RunPatchBaseline",
    task_type: "RUN_COMMAND",
    operation: "Install",
    priority: 1,
    max_concurrency: "50%",
    max_errors: "25%",
  },
];

const TARGETS: WindowTarget[] = [];

function setup(windows: MaintenanceWindow[] = [MW_ENABLED, MW_DISABLED]) {
  mockInvoke({
    ListMaintenanceWindowsCached: windows,
    ListWindowTasksCached: TASKS,
    ListWindowTargetsCached: TARGETS,
    GetLastSynced: null,
  });
  return render(
    <MaintenanceWindows connected onNavigate={() => {}} />
  );
}

beforeEach(() => {
  resetInvoke();
});

describe("MaintenanceWindows – Sidebar Cards", () => {
  it("renders window name in sidebar card", async () => {
    setup();
    await waitFor(() => {
      expect(screen.getByText("Prod Sunday Patch")).toBeInTheDocument();
    });
  });

  it("renders operation badge with correct class for Install", async () => {
    setup();
    await waitFor(() => {
      expect(screen.getByText("Prod Sunday Patch")).toBeInTheDocument();
    });
    const badge = screen.getByText("Install");
    expect(badge).toHaveClass("mw-card-op-badge", "install");
  });

  it("renders operation badge with correct class for Scan", async () => {
    setup();
    await waitFor(() => {
      expect(screen.getByText("Dev Scan Window")).toBeInTheDocument();
    });
    const badge = screen.getByText("Scan");
    expect(badge).toHaveClass("mw-card-op-badge", "scan");
  });

  it("renders labeled meta items (Schedule and Duration)", async () => {
    setup();
    await waitFor(() => {
      expect(screen.getByText("Prod Sunday Patch")).toBeInTheDocument();
    });
    const card = screen.getByText("Prod Sunday Patch").closest(".mw-window-card")!;
    const cardScope = within(card as HTMLElement);
    expect(cardScope.getByText("Schedule")).toBeInTheDocument();
    expect(cardScope.getByText("cron(0 0 ? * SUN *)")).toBeInTheDocument();
    expect(cardScope.getByText("Duration")).toBeInTheDocument();
    expect(cardScope.getByText("4h")).toBeInTheDocument();
  });

  it("renders next-run time with accent styling for enabled window", async () => {
    setup();
    await waitFor(() => {
      expect(screen.getByText("Prod Sunday Patch")).toBeInTheDocument();
    });
    const card = screen.getByText("Prod Sunday Patch").closest(".mw-window-card")!;
    const next = card.querySelector(".mw-card-next");
    expect(next).not.toBeNull();
    expect(next!.textContent).toContain("Next:");
    expect(next!.textContent).toContain("Mon, May 11 at 12:00 AM UTC");
    // Should contain an SVG clock icon
    expect(next!.querySelector("svg")).not.toBeNull();
  });

  it("does not render next-run when null", async () => {
    setup();
    await waitFor(() => {
      expect(screen.getByText("Dev Scan Window")).toBeInTheDocument();
    });
    const card = screen.getByText("Dev Scan Window").closest(".mw-window-card")!;
    expect(card.querySelector(".mw-card-next")).toBeNull();
  });
});

describe("MaintenanceWindows – Info Grid (Configure Tab)", () => {
  async function selectWindow() {
    setup();
    await waitFor(() => {
      expect(screen.getByText("Prod Sunday Patch")).toBeInTheDocument();
    });
    await userEvent.click(screen.getByText("Prod Sunday Patch"));
    // Wait for detail panel to load
    await waitFor(() => {
      expect(screen.getByText("Configure")).toBeInTheDocument();
    });
  }

  it("renders Status badge with green class for enabled window", async () => {
    await selectWindow();
    await waitFor(() => {
      // Look for the info-badge in the detail panel
      const badge = screen.getByText("Enabled");
      expect(badge).toHaveClass("info-badge", "badge-green");
    });
  });

  it("renders Operation badge with blue class for Install", async () => {
    await selectWindow();
    await waitFor(() => {
      const badges = screen.getAllByText("Install");
      // Find the info-badge (not the sidebar op badge)
      const infoBadge = badges.find(el => el.classList.contains("info-badge"));
      expect(infoBadge).toBeDefined();
      expect(infoBadge).toHaveClass("badge-blue");
    });
  });

  it("renders Next Run in accent card", async () => {
    await selectWindow();
    await waitFor(() => {
      const card = document.querySelector(".info-card-accent");
      expect(card).not.toBeNull();
      expect(card!.textContent).toContain("Next Run");
      expect(card!.textContent).toContain("Mon, May 11 at 12:00 AM UTC");
    });
  });

  it("renders secondary grid with Window ID, Schedule, Duration, Cutoff", async () => {
    await selectWindow();
    await waitFor(() => {
      const secondary = document.querySelector(".info-grid-secondary");
      expect(secondary).not.toBeNull();
      const scope = within(secondary as HTMLElement);
      expect(scope.getByText("Window ID")).toBeInTheDocument();
      expect(scope.getByText("mw-001")).toBeInTheDocument();
      expect(scope.getByText("Duration")).toBeInTheDocument();
      expect(scope.getByText("4h")).toBeInTheDocument();
      expect(scope.getByText("Cutoff")).toBeInTheDocument();
      expect(scope.getByText("1h")).toBeInTheDocument();
    });
  });
});
