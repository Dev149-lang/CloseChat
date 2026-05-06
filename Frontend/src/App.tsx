import { useState, useEffect, useRef, type FormEvent } from 'react';
import './App.css';


interface ChatMessage {
  sender: string;
  content: string;
}

function App() {
  const [joined, setJoined] = useState(false);
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [input, setInput] = useState('');
  
  const ws = useRef<WebSocket | null>(null);
  const messagesEndRef = useRef<HTMLDivElement>(null);

  
  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [messages]);

  // Handle the WebSocket connection once the user clicks "Join"
  useEffect(() => {
    if (!joined) return;

    // Connect to the local Go backend
    const socket = new WebSocket('ws://localhost:8080/ws');
    ws.current = socket;

    socket.onopen = () => {
      console.log('✅ Connected to CloseChat Node');
    };

    // When a message comes from the P2P network, add it to the screen
    socket.onmessage = (event) => {
      const msg: ChatMessage = JSON.parse(event.data);
      setMessages((prevMessages) => [...prevMessages, msg]);
    };

    socket.onclose = () => {
      console.log('❌ Disconnected from node');
    };

    // Clean up the connection if the user closes the app
    return () => {
      socket.close();
    };
  }, [joined]);

  const handleSendMessage = (e: FormEvent) => {
    e.preventDefault();
    if (!input.trim() || !ws.current) return;

    
    const outgoingMsg: ChatMessage = { sender: "Me", content: input };
    
    
    ws.current.send(JSON.stringify(outgoingMsg));
    
    
    setMessages((prevMessages) => [...prevMessages, outgoingMsg]);
    
    // 4. Clear the input box
    setInput(''); 
  };

  
  if (!joined) {
    return (
      <div className="login-container">
        <div className="login-card">
          <h1>CloseChat</h1>
          <p>Offline-First Emergency Comm System</p>
          <button onClick={() => setJoined(true)} className="join-btn">
            Connect to Local Node
          </button>
        </div>
      </div>
    );
  }

  
  return (
    <div className="chat-container">
      <header className="chat-header">
        <h2>CloseChat Emergency Room</h2>
        <span className="status">🟢 Node Active</span>
      </header>

      <main className="chat-window">
        {messages.length === 0 ? (
          <div className="empty-state">Waiting for network messages...</div>
        ) : (
          messages.map((msg, index) => {
            
            const isMe = msg.sender === "Me" || msg.content === input; 
            return (
              <div key={index} className={`message-wrapper ${isMe ? 'my-message' : 'peer-message'}`}>
                {!isMe && <span className="sender-id">Peer {msg.sender}</span>}
                <div className="message-bubble">
                  {msg.content}
                </div>
              </div>
            );
          })
        )}
        {/* Invisible div to help us auto-scroll to the bottom */}
        <div ref={messagesEndRef} />
      </main>

      <form className="input-area" onSubmit={handleSendMessage}>
        <input
          type="text"
          value={input}
          onChange={(e) => setInput(e.target.value)}
          placeholder="Broadcast a message to the network..."
          autoComplete="off"
        />
        <button type="submit">Send</button>
      </form>
    </div>
  );
}

export default App;