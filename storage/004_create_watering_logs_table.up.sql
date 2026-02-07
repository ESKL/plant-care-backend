CREATE TABLE watering_logs (
                               id SERIAL PRIMARY KEY,
                               user_plant_id INTEGER REFERENCES user_plants(id) ON DELETE CASCADE,
                               watered_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                               note TEXT
);
