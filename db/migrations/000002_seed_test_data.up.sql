INSERT INTO users (id, username, email, balance, level, experience, tasks_completed) VALUES
                                                                                         ('user-1', 'alice', 'alice@example.com', 1500, 5, 2500, 15),
                                                                                         ('user-2', 'bob', 'bob@example.com', 3000, 8, 5000, 30),
                                                                                         ('user-3', 'charlie', 'charlie@example.com', 750, 3, 1000, 7),
                                                                                         ('test-user', 'testuser', 'test@example.com', 100, 1, 0, 0)
    ON CONFLICT (id) DO NOTHING;
