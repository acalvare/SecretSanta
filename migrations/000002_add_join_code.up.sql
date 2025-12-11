ALTER TABLE events ADD COLUMN join_code VARCHAR(50) UNIQUE DEFAULT substring(md5(random()::text), 0, 10);
