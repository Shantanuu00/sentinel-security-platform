import React from "react";

export default function AlertList({ alerts }) {
  return (
    <div className="border p-2 rounded bg-red-50">
      <h3 className="font-bold text-red-700 mb-2">Alerts</h3>
      <ul>
        {alerts.map((a, idx) => (
          <li key={idx} className="text-red-800">
            {a.rule_id}: {a.message} (Agent: {a.event.agent_id})
          </li>
        ))}
      </ul>
    </div>
  );
}
