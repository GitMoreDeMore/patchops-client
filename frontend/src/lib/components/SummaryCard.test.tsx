import { describe, it, expect } from "vitest";
import { render, screen } from "@testing-library/react";
import SummaryCard from "./SummaryCard";

describe("SummaryCard", () => {
  it("renders label and value", () => {
    render(<SummaryCard label="Total Instances" value={42} />);
    expect(screen.getByText("Total Instances")).toBeInTheDocument();
    expect(screen.getByText("42")).toBeInTheDocument();
  });

  it("renders string values", () => {
    render(<SummaryCard label="Status" value="Healthy" />);
    expect(screen.getByText("Healthy")).toBeInTheDocument();
  });

  it("applies green color", () => {
    const { container } = render(<SummaryCard label="Compliant" value={10} color="green" />);
    const valueEl = container.querySelector(".card-value")!;
    expect(valueEl.style.color).toBe("var(--badge-green)");
  });

  it("applies red color", () => {
    const { container } = render(<SummaryCard label="Non-Compliant" value={3} color="red" />);
    const valueEl = container.querySelector(".card-value")!;
    expect(valueEl.style.color).toBe("var(--badge-red)");
  });

  it("uses default color when none specified", () => {
    const { container } = render(<SummaryCard label="Count" value={0} />);
    const valueEl = container.querySelector(".card-value")!;
    expect(valueEl.style.color).toBe("var(--text-primary)");
  });

  it("renders zero value", () => {
    render(<SummaryCard label="Missing" value={0} />);
    expect(screen.getByText("0")).toBeInTheDocument();
  });
});
