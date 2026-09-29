DROP TABLE IF EXISTS tasks;
CREATE TABLE tasks (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    completed BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
INSERT INTO tasks (title, description, completed)
VALUES (
    'Изучить Golang #1',
    'Описание задачи...',
    false
),
(
    'Изучить Golang #2',
    'Описание задачи...',
    false
),
(
    'Изучить Golang #3',
    'Описание задачи...',
    false
),
(
    'Изучить Golang #4',
    'Описание задачи...',
    false
),
(
    'Изучить Golang #5',
    'Описание задачи...',
    false
)
