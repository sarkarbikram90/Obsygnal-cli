-- Initial schema for Obsygnal

CREATE TABLE IF NOT EXISTS users (
  id SERIAL PRIMARY KEY,
  username TEXT UNIQUE NOT NULL,
  password TEXT NOT NULL,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

CREATE TABLE IF NOT EXISTS tasks (
  id SERIAL PRIMARY KEY,
  title TEXT NOT NULL,
  input JSONB,
  status TEXT DEFAULT 'pending',
  user_id INTEGER REFERENCES users(id),
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

CREATE TABLE IF NOT EXISTS agent_runs (
  id SERIAL PRIMARY KEY,
  task_id INTEGER REFERENCES tasks(id),
  result JSONB,
  status TEXT DEFAULT 'created',
  created_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

CREATE TABLE IF NOT EXISTS logs (
  id SERIAL PRIMARY KEY,
  task_id INTEGER REFERENCES tasks(id),
  level TEXT,
  message TEXT,
  ts TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- Seed: admin user (password: admin)
INSERT INTO users (username, password) VALUES ('admin', 'admin') ON CONFLICT (username) DO NOTHING;
