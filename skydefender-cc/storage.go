/*
 * Copyright (c) 2025 Hardiyanto Y -Ebiet.
 * This software is part of the HDX (Hardix Audio) project.
 */

package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"

	pb "github.com/hardi/skydefender-cc/pkg/api"
)

var DBClient *sql.DB

func initDB(dbPath string) {
	var err error

	DBClient, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		log.Fatalf("Fatal: Gagal membuka koneksi SQLite: %v", err)
	}

	createTableSQL := `
	CREATE TABLE IF NOT EXISTS security_events (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		agent_id TEXT NOT NULL,
		event_type TEXT,
		severity TEXT,
		event_data_json TEXT,
		timestamp DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	_, err = DBClient.Exec(createTableSQL)
	if err != nil {
		log.Fatalf("Fatal: Gagal membuat tabel SQLite: %v", err)
	}

	log.Printf("INFO: Koneksi SQLite berhasil. Database: %s", dbPath)
}

func saveEvent(event *pb.SecurityEvent) error {
	const query = `
	INSERT INTO security_events (agent_id, event_type, severity, event_data_json) 
	VALUES (?, ?, ?, ?);
	`

	_, err := DBClient.Exec(query,
		event.GetAgentId(),
		event.GetEventType(),
		event.GetSeverity(),
		event.GetEventDataJson(),
	)

	if err != nil {
		return fmt.Errorf("gagal memasukkan event ke DB: %w", err)
	}
	return nil
}

func getEventCount() int {
	row := DBClient.QueryRow("SELECT COUNT(*) FROM security_events")
	var count int
	if err := row.Scan(&count); err != nil {
		log.Printf("ERROR: Gagal menghitung event: %v", err)
		return -1
	}
	return count
}
