import React from "react";

export default function EventTable({ events }) {
  return (
    <table className="w-full table-auto border-collapse border">
      <thead>
        <tr className="bg-gray-200">
          <th className="border p-2">Agent ID</th>
          <th className="border p-2">Type</th>
          <th className="border p-2">Path</th>
          <th className="border p-2">Time</th>
        </tr>
      </thead>
      <tbody>
        {events.map((ev, idx) => (
          <tr key={idx} className="hover:bg-gray-100">
            <td className="border p-2">{ev.agent_id}</td>
            <td className="border p-2">{ev.type}</td>
            <td className="border p-2">{ev.path}</td>
            <td className="border p-2">{new Date(ev.time).toLocaleString()}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}
