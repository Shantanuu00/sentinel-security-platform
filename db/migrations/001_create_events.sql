CREATE TABLE IF NOT EXISTS events (
    id SERIAL PRIMARY KEY,
    agent_id TEXT NOT NULL,
    event_type TEXT NOT NULL,
    path TEXT,
    metadata JSONB,
    ev_time TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
