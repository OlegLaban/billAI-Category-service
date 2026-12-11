CREATE TABLE IF NOT EXISTS user_categories (
    id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id UUID NOT NULL,
    category_name TEXT NOT NULL,
    is_default BOOLEAN DEFAULT false,
    
    CONSTRAINT uniq_categories UNIQUE (user_id, category_name)
);

CREATE INDEX idx_categories_user_id ON user_categories(user_id);

CREATE TABLE IF NOT EXISTS default_categories(
    id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    category_name TEXT NOT NULL UNIQUE
);

INSERT INTO default_categories (category_name) VALUES
    ('Продукты питания'),
    ('Кафе и рестораны'),
    ('Для дома и бытовая химия'),
    ('Здоровье и принадлежности для ухода'),
    ('Транспорт'),
    ('Одежда и обувь'),
    ('Развлечения и хобби'),
    ('Образование'),
    ('Домашние животные'),
    ('Техника и электронника'),
    ('Жилье и коммунальные услуги'),
    ('Путешествия');
