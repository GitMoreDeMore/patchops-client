import StatusIndicator from "./StatusIndicator";

interface Props {
  status: string;
}

export default function ComplianceBadge({ status }: Props) {
  return <StatusIndicator status={status} />;
}
