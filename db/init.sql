-- Подключение к базе emobile происходит автоматически через POSTGRES_DB

-- Создание таблицы подписок, если не существует
CREATE TABLE IF NOT EXISTS subscription (
  id SERIAL PRIMARY KEY,
  user_id UUID NOT NULL,
  service_name VARCHAR(100) NOT NULL,
  price numeric(10, 0) CHECK (price > 0) NOT NULL,
  start_date DATE NOT NULL,
  end_date DATE,
  UNIQUE(user_id, service_name),
  CHECK (end_date IS NULL OR end_date > start_date)
);

-- Выдача прав пользователю, созданному через POSTGRES_USER
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO CURRENT_USER;
