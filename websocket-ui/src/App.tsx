import './App.css'
import { useWebSocket } from './hooks/useWebsocket';
import ConnectionStatus from './components/ConnectionStatus';
import ChatWindow from './components/ChatWindow';
import MessageInput from './components/MessageInput';

function App() {
  const { messages, sendMessage, status } = useWebSocket("ws://localhost:8080/ws");
  return (
    <div style={{ padding: "20px", fontFamily: "sans-serif" }}>
      <h2>WebSocket Client</h2>

      <ConnectionStatus status={status} />
      <ChatWindow messages={messages} />
      <MessageInput onSend={sendMessage} />
    </div>
  );
}

export default App
