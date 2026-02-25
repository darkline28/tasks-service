CREATE TABLE tasks (
    id     SERIAL PRIMARY KEY,
    title   varchar(255),
    user_id int,
    is_done bool    NOT NULL DEFAULT false
);