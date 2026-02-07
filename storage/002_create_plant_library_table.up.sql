CREATE TABLE plant_library (
                               id SERIAL PRIMARY KEY,
                               name VARCHAR(100) NOT NULL,
                               description TEXT,
                               watering_interval INT NOT NULL, -- in days
                               care_difficulty VARCHAR(20),    -- easy, medium, hard
                               light_preference VARCHAR(20),   -- sun, shade
                               image_url TEXT
);

