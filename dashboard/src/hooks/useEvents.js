import { useEffect, useState } from "react";

export default function useEvents() {
  const [events, setEvents] = useState([]);

  useEffect(() => {
    const ws = new WebSocket("ws://localhost:8080/ws"); // collector must expose WS endpoint
    ws.onmessage = (msg) => {
      const data = JSON.parse(msg.data);
      setEvents((prev) => [data, ...prev].slice(0, 200)); // keep last 200 events
    };
    return () => ws.close();
  }, []);

  return [events, setEvents];
}
