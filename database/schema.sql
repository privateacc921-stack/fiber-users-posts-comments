-- Создай эту таблицу в PostgreSQL перед запуском приложения

CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    age INT NOT NULL
);

-- Добавляем начальные данные
INSERT INTO users (name, age) VALUES ('Anna', 25);
INSERT INTO users (name, age) VALUES ('Max', 30);
