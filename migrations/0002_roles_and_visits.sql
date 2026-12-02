ALTER TABLE users ADD COLUMN deleted_at TEXT;
ALTER TABLE roles ADD COLUMN description TEXT NOT NULL DEFAULT '';

UPDATE roles SET description = 'Akses penuh ke seluruh fitur.' WHERE id = 1;

INSERT INTO roles (id, name, description) VALUES
    (2, 'Admin Operasional', 'Mengelola tamu dan petugas.'),
    (3, 'Resepsionis', 'Mencatat check-in dan check-out tamu.'),
    (4, 'Viewer / Auditor', 'Melihat data tanpa mengubah.');

CREATE TABLE role_permissions (
    role_id INTEGER NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
    permission TEXT NOT NULL,
    PRIMARY KEY (role_id, permission)
) STRICT;

INSERT INTO role_permissions (role_id, permission) VALUES
    (2, 'dashboard:view'), (2, 'visitor:view'), (2, 'visitor:update'), (2, 'visitor:export'),
    (2, 'scan:create'), (2, 'user:view'), (2, 'user:create'), (2, 'user:update'), (2, 'audit:view'),
    (3, 'dashboard:view'), (3, 'visitor:view'), (3, 'visitor:update'), (3, 'scan:create'),
    (4, 'dashboard:view'), (4, 'visitor:view'), (4, 'audit:view');

CREATE TABLE visits (
    id INTEGER PRIMARY KEY,
    document_type TEXT NOT NULL CHECK (document_type IN ('ktp', 'sim')),
    identity_number TEXT NOT NULL,
    name TEXT NOT NULL,
    birth_place TEXT NOT NULL,
    birth_date TEXT NOT NULL,
    gender TEXT NOT NULL CHECK (gender IN ('', 'male', 'female')),
    address TEXT NOT NULL,
    category TEXT NOT NULL CHECK (category IN ('regular', 'vendor', 'data_center')),
    company TEXT NOT NULL,
    host TEXT NOT NULL,
    work_permit_number TEXT NOT NULL,
    purpose TEXT NOT NULL,
    photo TEXT NOT NULL,
    verifier_id INTEGER NOT NULL REFERENCES users (id),
    status TEXT NOT NULL CHECK (status IN ('checked_in', 'checked_out')),
    checked_in_at TEXT NOT NULL,
    checked_out_at TEXT,
    checked_out_by INTEGER REFERENCES users (id),
    CHECK (category <> 'data_center' OR work_permit_number <> '')
) STRICT;

CREATE UNIQUE INDEX visits_active_identity ON visits (document_type, identity_number) WHERE status = 'checked_in';
CREATE INDEX visits_checked_in_at ON visits (checked_in_at);
CREATE INDEX visits_checked_out_at ON visits (checked_out_at);
