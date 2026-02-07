CREATE TABLE user_plants (
                             id SERIAL PRIMARY KEY,
                             user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
                             plant_library_id INTEGER REFERENCES plant_library(id) ON DELETE CASCADE,
                             custom_name VARCHAR(100),
                             image_url TEXT,
                             last_watered_at TIMESTAMP,
                             created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
