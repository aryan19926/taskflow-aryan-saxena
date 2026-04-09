-- Seed user: test@example.com / password123 (bcrypt cost 12)
INSERT INTO users (id, name, email, password_hash, created_at)
VALUES (
    '00000000-0000-0000-0000-000000000001',
    'Test User',
    'test@example.com',
    '$2a$12$a8Fxutj1elNstkSNffSvWOda99jF/k74Lm4JKa/MNmuBaeYDRZP.G',
    now()
)
ON CONFLICT (email) DO NOTHING;

INSERT INTO projects (id, name, description, owner_id, created_at)
VALUES (
    '00000000-0000-0000-0000-000000000002',
    'Demo Project',
    'Seeded project for reviewers',
    '00000000-0000-0000-0000-000000000001',
    now()
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO tasks (id, title, description, status, priority, project_id, assignee_id, creator_id, due_date, created_at, updated_at)
VALUES
    (
        '00000000-0000-0000-0000-000000000003',
        'Backlog item',
        'A task in todo',
        'todo',
        'low',
        '00000000-0000-0000-0000-000000000002',
        '00000000-0000-0000-0000-000000000001',
        '00000000-0000-0000-0000-000000000001',
        CURRENT_DATE + 7,
        now(),
        now()
    ),
    (
        '00000000-0000-0000-0000-000000000004',
        'In progress work',
        'Currently being worked on',
        'in_progress',
        'medium',
        '00000000-0000-0000-0000-000000000002',
        '00000000-0000-0000-0000-000000000001',
        '00000000-0000-0000-0000-000000000001',
        CURRENT_DATE + 3,
        now(),
        now()
    ),
    (
        '00000000-0000-0000-0000-000000000005',
        'Completed task',
        'Done and dusted',
        'done',
        'high',
        '00000000-0000-0000-0000-000000000002',
        NULL,
        '00000000-0000-0000-0000-000000000001',
        CURRENT_DATE - 1,
        now(),
        now()
    )
ON CONFLICT (id) DO NOTHING;
