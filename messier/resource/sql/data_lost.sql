CREATE TABLE data_lost (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    topic TEXT,
    message TEXT,
    status INTEGER DEFAULT (0),
    delete_at TEXT,
    send_time TEXT);