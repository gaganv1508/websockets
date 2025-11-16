type ChatWindowProps = {
  messages: string[];
};

export default function ChatWindow({ messages }: ChatWindowProps) {
  return (
    <div style={{
      border: "1px solid #ccc",
      height: "250px",
      padding: "10px",
      overflowY: "auto",
      marginBottom: "10px",
    }}>
      {messages.map((msg, index) => <div key={index}>{msg}</div>)}
    </div>
  );
}
