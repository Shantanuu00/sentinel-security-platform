import React, { useState, useEffect } from "react";
import useEvents from "../hooks/useEvents";
import EventTable from "../components/EventTable";
import AlertList from "../components/AlertList";
import EventFilter from "../components/EventFilter";

export default function Dashboard() {
  const [events, setEvents] = useEvents();
  const [alerts, setAlerts] = useState([]);
  const [filter, setFilter] = useState("");

  const filteredEvents = events.filter(
    (ev) =>
      ev.agent_id.includes(filter) ||
      ev.type.includes(filter) ||
      ev.path.includes(filter)
  );

  useEffect(() => {
    // Filter events for alerts (example: any type starting with "ebpf_file_open")
    const newAlerts = events.filter((ev) =>
      ev.type.includes("ebpf_file_open")
    );
    setAlerts(newAlerts);
  }, [events]);

  return (
    <div className="p-4">
      <h1 className="text-2xl font-bold mb-4">Aegis Dashboard</h1>
      <EventFilter onFilter={setFilter} />
      <AlertList alerts={alerts} />
      <EventTable events={filteredEvents} />
    </div>
  );
}
