CREATE TABLE users (
                       id SERIAL PRIMARY KEY,
                       username VARCHAR(50) UNIQUE NOT NULL,
                       email VARCHAR(100) UNIQUE NOT NULL,
                       first_name VARCHAR(50),
                       last_name VARCHAR(50),
                       password VARCHAR(255) NOT NULL,
                       role VARCHAR(20),
                       created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE plant_library (
                               id SERIAL PRIMARY KEY,
                               name VARCHAR(100) NOT NULL,
                               description TEXT,
                               watering_interval INT NOT NULL, -- in days
                               care_difficulty VARCHAR(20),    -- easy, medium, hard
                               light_preference VARCHAR(20),   -- sun, shade
                               image_url TEXT
);

CREATE TABLE user_plants (
                             id SERIAL PRIMARY KEY,
                             user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
                             plant_library_id INTEGER REFERENCES plant_library(id) ON DELETE CASCADE,
                             custom_name VARCHAR(100),
                             image_url TEXT,
                             last_watered_at TIMESTAMP,
                             created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE watering_logs (
                               id SERIAL PRIMARY KEY,
                               user_plant_id INTEGER REFERENCES user_plants(id) ON DELETE CASCADE,
                               watered_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                               note TEXT
);

CREATE TABLE notifications (
                               id SERIAL PRIMARY KEY,
                               user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
                               user_plant_id INTEGER REFERENCES user_plants(id) ON DELETE CASCADE,
                               message TEXT NOT NULL,
                               read BOOLEAN DEFAULT FALSE,
                               created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);