/*
 * Copyright (c) 2025 Hardiyanto Y -Ebiet.
 * This software is part of the HDX (Hardix Audio) project.
 */

package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	pb "github.com/hardi/skydefender-cc/pkg/api"
	_ "github.com/mattn/go-sqlite3"
)

var DBClient *sql.DB

func InitDB() {
	var err error
	dbPath := os.Getenv("CC_DB_PATH")
	if dbPath == "" {
		dbPath = "./cc_events.db"
	}

	DBClient, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		log.Fatalf("FATAL DB: Gagal membuka database SQLite: %v", err)
	}

	_, err = DBClient.Exec(`
        CREATE TABLE IF NOT EXISTS security_events (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            agent_id TEXT NOT NULL,
            hostname TEXT,
            event_type TEXT NOT NULL,
            severity TEXT, 
            timestamp_utc TEXT NOT NULL,
            event_data_json TEXT
        );
    `)
	if err != nil {
		log.Fatalf("FATAL DB: Gagal membuat tabel security_events: %v", err)
	}

	log.Printf("INFO DB: Database SQLite berhasil diinisialisasi di %s", dbPath)
}

func CloseDB() {
	if DBClient != nil {
		DBClient.Close()
		log.Println("INFO DB: Koneksi database ditutup.")
	}
}

func SaveEvent(event *pb.SecurityEvent) error {
	const insertStmt = `
        INSERT INTO security_events (agent_id, hostname, event_type, severity, timestamp_utc, event_data_json)
        VALUES (?, ?, ?, ?, ?, ?);
    `

	_, err := DBClient.Exec(
		insertStmt,
		event.AgentId,
		event.Hostname,
		event.EventType,
		event.Severity,
		time.Now().Format(time.RFC3339),
		event.EventDataJson,
	)

	if err != nil {
		return fmt.Errorf("gagal menyimpan event: %w", err)
	}
	return nil
}

func GetEvents(severityFilter string) ([]pb.SecurityEvent, error) {
	query := "SELECT agent_id, hostname, event_type, severity, timestamp_utc, event_data_json FROM security_events"
	args := []interface{}{}

	if severityFilter != "" {
		query += " WHERE severity = ?"
		args = append(args, severityFilter)
	}

	query += " ORDER BY id DESC LIMIT 100"

	rows, err := DBClient.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("gagal query events: %w", err)
	}
	defer rows.Close()

	var events []pb.SecurityEvent
	for rows.Next() {
		var e pb.SecurityEvent
		err := rows.Scan(&e.AgentId, &e.Hostname, &e.EventType, &e.Severity, &e.TimestampUtc, &e.EventDataJson)
		if err != nil {
			log.Printf("WARNING DB: Gagal scan row: %v", err)
			continue
		}
		events = append(events, e)
	}
	return events, nil
}

func GetEventCount() (int64, error) {
	var count int64
	row := DBClient.QueryRow("SELECT COUNT(*) FROM security_events")
	err := row.Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}
