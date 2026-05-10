import { describe, it, expect } from "vitest";
import { render, screen } from "@testing-library/react";
import StatusIndicator from "./StatusIndicator";

describe("StatusIndicator", () => {
  it("renders dash for empty status", () => {
    render(<StatusIndicator status="" />);
    expect(screen.getByText("—")).toBeInTheDocument();
  });

  it("shows green badge for Online", () => {
    const { container } = render(<StatusIndicator status="Online" />);
    expect(screen.getByText("Online")).toBeInTheDocument();
    const span = container.querySelector(".status-indicator")!;
    expect(span.style.color).toBe("var(--badge-green)");
  });

  it("shows red badge for FAILED", () => {
    const { container } = render(<StatusIndicator status="FAILED" />);
    expect(screen.getByText("FAILED")).toBeInTheDocument();
    const span = container.querySelector(".status-indicator")!;
    expect(span.style.color).toBe("var(--badge-red)");
  });

  it("shows amber badge for IN_PROGRESS", () => {
    const { container } = render(<StatusIndicator status="IN_PROGRESS" />);
    expect(screen.getByText("IN_PROGRESS")).toBeInTheDocument();
    const span = container.querySelector(".status-indicator")!;
    expect(span.style.color).toBe("var(--badge-amber)");
  });

  it("shows green badge for COMPLIANT", () => {
    const { container } = render(<StatusIndicator status="COMPLIANT" />);
    const span = container.querySelector(".status-indicator")!;
    expect(span.style.color).toBe("var(--badge-green)");
  });

  it("shows red badge for NON_COMPLIANT", () => {
    const { container } = render(<StatusIndicator status="NON_COMPLIANT" />);
    const span = container.querySelector(".status-indicator")!;
    expect(span.style.color).toBe("var(--badge-red)");
  });

  it("shows gray badge for unknown status", () => {
    const { container } = render(<StatusIndicator status="UNKNOWN" />);
    const span = container.querySelector(".status-indicator")!;
    expect(span.style.color).toBe("var(--badge-gray)");
  });

  it("handles EC2 instance states", () => {
    const { container } = render(<StatusIndicator status="running" />);
    const span = container.querySelector(".status-indicator")!;
    expect(span.style.color).toBe("var(--badge-green)");
  });

  it("shows stopped EC2 state as red", () => {
    const { container } = render(<StatusIndicator status="stopped" />);
    const span = container.querySelector(".status-indicator")!;
    expect(span.style.color).toBe("var(--badge-red)");
  });
});
