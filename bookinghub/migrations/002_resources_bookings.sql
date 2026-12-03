-- Человек B: ресурсы и брони
CREATE TABLE IF NOT EXISTS resources (
  id SERIAL PRIMARY KEY,
  title TEXT NOT NULL,
  capacity INT NOT NULL DEFAULT 1,
  description TEXT,
  photo_path TEXT
);
CREATE TABLE IF NOT EXISTS bookings (
  id SERIAL PRIMARY KEY,
  resource_id INT NOT NULL REFERENCES resources(id),
  user_email TEXT NOT NULL,
  start_time TIMESTAMPTZ NOT NULL,
  end_time TIMESTAMPTZ NOT NULL,
  status TEXT NOT NULL DEFAULT 'confirmed',
  CHECK (start_time < end_time)
);
CREATE INDEX IF NOT EXISTS idx_bookings_resource_time ON bookings(resource_id, start_time, end_time);
-- Проверка пересечений на уровне SQL:
-- SELECT * FROM bookings WHERE resource_id=$1 AND start_time < $3 AND $2 < end_time AND status <> 'cancelled';
