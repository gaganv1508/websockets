import { useState } from "react";

type Props = {
  onSend: (msg: string) => void;
};

export default function MessageInput({ onSend }: Props) {
  const [text, setText] = useState("");

  return (
    <div>
      <input
        value={text}
        onChange={(e) => setText(e.target.value)}
        style={{ width: "300px", padding: "8px" }}
      />
      <button
        onClick={() => {
          onSend(text);
          setText("");
        }}
        style={{ marginLeft: "10px", padding: "8px 16px" }}
      >
        Send
      </button>
    </div>
  );
}
