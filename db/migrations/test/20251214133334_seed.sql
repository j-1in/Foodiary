-- Seed a test user and sample restaurants (ensure user_id is provided because the restaurants.user_id column is NOT NULL)

-- Insert a seed user. Provide a 60-char placeholder for hashed_password to satisfy schema constraints.
INSERT INTO users (name, email, hashed_password, created) VALUES (
    'Test User',
    'test@example.com',
    REPEAT('a', 60),
    UTC_TIMESTAMP()
);

-- Insert restaurants associated with the seeded user (user_id = 1)
INSERT INTO restaurants (user_id, name, location, notes, rating, created) VALUES (
    1,
    'Sushi Hana',
    'San Francisco, CA',
    'Great omakase. Try the toro.',
    5,
    UTC_TIMESTAMP()
);

INSERT INTO restaurants (user_id, name, location, notes, rating, created) VALUES (
    1,
    'Pizzeria Uno',
    'Chicago, IL',
    'Deep dish classic. Long wait on weekends.',
    4,
    UTC_TIMESTAMP()
);

INSERT INTO restaurants (user_id, name, location, notes, rating, created) VALUES (
    1,
    'Pho 79',
    'Garden Grove, CA',
    'Rich broth; add extra herbs.',
    5,
    UTC_TIMESTAMP()
);
