CREATE TABLE report_rule (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    internal INTEGER,
    threshold BLOB,
    variation TEXT,
    devices TEXT,
    name TEXT,
    status INTEGER DEFAULT (1),
    create_time TEXT,
    update_time TEXT
);

CREATE UNIQUE INDEX report_rule_id_IDX ON report_rule (id);