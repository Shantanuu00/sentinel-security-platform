import React, { useEffect, useState } from "react";
import EventTable from "./components/EventTable";

type Event = {
  id?: number;
  agent_id: string;
  type: string;
  path?: string;
  metadata?: string;
  time: string;
};

export default function App() {
  const [events, setEvents] = useState<Event[]>([]);

  useEffect(() => {
    // Initial fetch
    fetch("http://localhost:8080/list")
      .then((res) => res.json())
      .then((data) => setEvents(data));

    // Connect to WebSocket
    const ws = new WebSocket("ws://localhost:8080/stream");
    ws.onmessage = (msg) => {
      try {
        const ev = JSON.parse(msg.data);
        setEvents((prev) => [ev, ...prev].slice(0, 200));
      } catch (err) {
        console.error("WS error", err);
      }
    };

    return () => ws.close();
  }, []);

  return (
    <div className="p-4">
      <h1 className="text-2xl font-bold mb-4 text-gray-800">
        Aegis Security Dashboard
      </h1>
      <EventTable events={events} />
    </div>
  );
}
