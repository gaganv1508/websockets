type Props = {
  status: string;
};

export default function ConnectionStatus({ status }: Props) {
  const colors: Record<string, string> = {
    CONNECTED: "green",
    DISCONNECTED: "red",
    ERROR: "orange",
  };

  return (
    <div style={{ marginBottom: "10px", color: colors[status] }}>
      Status: {status}
    </div>
  );
}
