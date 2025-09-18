import React, { useState } from "react";

export default function EventFilter({ onFilter }) {
  const [query, setQuery] = useState("");

  const handleChange = (e) => {
    setQuery(e.target.value);
    onFilter(e.target.value);
  };

  return (
    <input
      type="text"
      value={query}
      placeholder="Filter events by path, type..."
      onChange={handleChange}
      className="border rounded p-2 w-full"
    />
  );
}
