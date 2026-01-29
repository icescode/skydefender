/*
 * Copyright (c) 2025 Hardiyanto Y -Ebiet.
 * This software is part of the HDX (Hardix Audio) project.
 */

package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"time"

	_ "github.com/lib/pq"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"

	"github.com/hardi/skydefender-agent/alert"
)

// --- Konfigurasi dan Konstanta ---

type DBConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	DBName   string `json:"dbname"`
	SSLMode  string `json:"sslmode"`
}

var (
	serverPort   int
	certPathBase string
	dbConfigPath string

	dbConfig DBConfig
	db       *sql.DB
)

type ccServer struct {
	alert.UnimplementedAgentServiceServer
}

func init() {
	flag.IntVar(&serverPort, "port", 50051, "Port TCP Server CC.")
	flag.StringVar(&certPathBase, "certpath", "../snakeoil", "Base path direktori yang berisi sertifikat.")
	flag.StringVar(&dbConfigPath, "configdb", "", "Path wajib ke file konfigurasi database PostgreSQL (misalnya: db.json).")
}

func main() {
	flag.Parse()

	if dbConfigPath == "" {
		log.Fatalf("FATAL: Argumen -configdb wajib.")
	}

	loadDBConfig(dbConfigPath)
	log.Println("Memulai CC Server...")

	initDB()
	defer db.Close()

	creds := loadTLSCredentials()

	ccAddress := fmt.Sprintf(":%d", serverPort)
	lis, err := net.Listen("tcp", ccAddress)
	if err != nil {
		log.Fatalf("FATAL: Gagal mendengarkan port %s: %v", ccAddress, err)
	}

	s := grpc.NewServer(grpc.Creds(creds))
	alert.RegisterAgentServiceServer(s, &ccServer{})

	log.Printf("CC Server berjalan di port %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("FATAL: Gagal melayani gRPC server: %v", err)
	}
}

func loadDBConfig(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("FATAL: Gagal membaca file konfigurasi DB %s: %v", path, err)
	}

	err = json.Unmarshal(data, &dbConfig)
	if err != nil {
		log.Fatalf("FATAL: Gagal parsing JSON konfigurasi DB: %v", err)
	}
}

func initDB() {
	psqlInfo := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		dbConfig.Host, dbConfig.Port, dbConfig.User, dbConfig.Password, dbConfig.DBName, dbConfig.SSLMode)

	var err error
	db, err = sql.Open("postgres", psqlInfo)
	if err != nil {
		log.Fatalf("FATAL DB: Gagal membuka koneksi ke PostgreSQL: %v", err)
	}

	if err = db.Ping(); err != nil {
		log.Fatalf("FATAL DB: Gagal PING ke PostgreSQL: %v", err)
	}

	createTable()
}

func createTable() {
	cpuQuery := `
        CREATE TABLE IF NOT EXISTS cpu_alerts (
            alert_id SERIAL PRIMARY KEY,
            agent_id VARCHAR(255) NOT NULL,
            global_cpu REAL NOT NULL,
            threshold REAL NOT NULL,
            timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
            top_processes_json JSONB
        );`

	fimQuery := `
        CREATE TABLE IF NOT EXISTS fim_events (
            event_id SERIAL PRIMARY KEY,
            agent_id VARCHAR(255) NOT NULL,
            file_path TEXT NOT NULL,
            event_type VARCHAR(50) NOT NULL,
            timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
            hash_before VARCHAR(64),
            hash_after VARCHAR(64),
            user_context VARCHAR(255)
        );`

	logQuery := `
        CREATE TABLE IF NOT EXISTS log_events (
            event_id SERIAL PRIMARY KEY,
            agent_id VARCHAR(255) NOT NULL,
            log_path TEXT NOT NULL,
            log_line TEXT NOT NULL,
            timestamp TIMESTAMP WITH TIME ZONE NOT NULL
        );`

	_, err := db.Exec(cpuQuery)
	if err != nil {
		log.Fatalf("FATAL DB: Gagal membuat tabel cpu_alerts: %v", err)
	}

	_, err = db.Exec(fimQuery)
	if err != nil {
		log.Fatalf("FATAL DB: Gagal membuat tabel fim_events: %v", err)
	}

	_, err = db.Exec(logQuery)
	if err != nil {
		log.Fatalf("FATAL DB: Gagal membuat tabel log_events: %v", err)
	}

	log.Println("INFO DB: Semua tabel (cpu_alerts, fim_events, log_events) berhasil diverifikasi/dibuat.")
}

func insertAlert(req *alert.CPUAlertRequest) error {
	processesJSON, err := json.Marshal(req.TopProcesses)
	if err != nil {
		return fmt.Errorf("gagal marshalling top processes: %w", err)
	}

	stmt, err := db.Prepare(`
        INSERT INTO cpu_alerts 
        (agent_id, global_cpu, threshold, timestamp, top_processes_json) 
        VALUES ($1, $2, $3, $4, $5)
    `)
	if err != nil {
		return fmt.Errorf("gagal menyiapkan statement SQL: %w", err)
	}
	defer stmt.Close()

	_, err = stmt.Exec(
		req.AgentId,
		req.GlobalCpuPercent,
		req.ThresholdPercent,
		time.Now(),
		string(processesJSON),
	)
	if err != nil {
		return fmt.Errorf("gagal mengeksekusi insert: %w", err)
	}

	return nil
}

func (s *ccServer) SendCPUAlert(ctx context.Context, req *alert.CPUAlertRequest) (*alert.CPUAlertResponse, error) {
	log.Printf("== CPU ALERT DITERIMA DARI AGENT: %s | CPU: %.2f%% ==", req.AgentId, req.GlobalCpuPercent)

	err := insertAlert(req)
	if err != nil {
		log.Printf("ERROR DB: Gagal menyimpan alert CPU ke PostgreSQL: %v", err)
		return &alert.CPUAlertResponse{Success: false, Message: fmt.Sprintf("Server failed to store: %v", err)}, nil
	}

	return &alert.CPUAlertResponse{Success: true, Message: "Alert successfully received and stored."}, nil
}

func insertFIMEvent(req *alert.FIMEventRequest) error {
	eventTime := time.Unix(0, req.TimestampUnixNano)
	eventTypeStr := req.EventType.String()

	stmt, err := db.Prepare(`
        INSERT INTO fim_events 
        (agent_id, file_path, event_type, timestamp, hash_before, hash_after, user_context) 
        VALUES ($1, $2, $3, $4, $5, $6, $7)
    `)
	if err != nil {
		return fmt.Errorf("gagal menyiapkan statement SQL untuk FIM: %w", err)
	}
	defer stmt.Close()

	_, err = stmt.Exec(
		req.AgentId, req.FilePath, eventTypeStr, eventTime,
		req.HashBefore, req.HashAfter, req.UserContext,
	)
	if err != nil {
		return fmt.Errorf("gagal mengeksekusi insert FIM: %w", err)
	}

	return nil
}

func (s *ccServer) SendFIMEvent(ctx context.Context, req *alert.FIMEventRequest) (*alert.FIMEventResponse, error) {
	err := insertFIMEvent(req)
	if err != nil {
		log.Printf("ERROR DB: Gagal menyimpan FIM event ke PostgreSQL: %v", err)
	}

	return &alert.FIMEventResponse{Success: true, Message: "FIM event successfully received and stored."}, nil
}
func insertLogEvent(req *alert.LogEventRequest) error {
	eventTime := time.Unix(0, req.Timestamp)

	stmt, err := db.Prepare(`
        INSERT INTO log_events 
        (agent_id, log_path, log_line, timestamp) 
        VALUES ($1, $2, $3, $4)
    `)
	if err != nil {
		return fmt.Errorf("gagal menyiapkan statement SQL untuk Log: %w", err)
	}
	defer stmt.Close()

	_, err = stmt.Exec(req.AgentId, req.LogPath, req.LogLine, eventTime)
	if err != nil {
		return fmt.Errorf("gagal mengeksekusi insert log: %w", err)
	}

	return nil
}

func (s *ccServer) SendLogEvent(ctx context.Context, req *alert.LogEventRequest) (*alert.LogEventResponse, error) {
	log.Printf("== LOG EVENT DITERIMA DARI AGENT: %s ==", req.AgentId)
	log.Printf("  Path: %s | Line: %s...", req.LogPath, req.LogLine[:min(20, len(req.LogLine))])

	err := insertLogEvent(req)
	if err != nil {
		log.Printf("ERROR DB: Gagal menyimpan Log event ke PostgreSQL: %v", err)
	}

	return &alert.LogEventResponse{Success: true, Message: "Log event successfully received and stored."}, nil
}

func loadTLSCredentials() credentials.TransportCredentials {
	serverCertPath := fmt.Sprintf("%s/server.crt", certPathBase)
	serverKeyPath := fmt.Sprintf("%s/server.key", certPathBase)
	caCertPath := fmt.Sprintf("%s/ca.crt", certPathBase)

	certPool := x509.NewCertPool()
	caCert, err := os.ReadFile(caCertPath)
	if err != nil {
		log.Fatalf("FATAL: Gagal memuat Root CA (%s): %v", caCertPath, err)
	}
	if ok := certPool.AppendCertsFromPEM(caCert); !ok {
		log.Fatalf("FATAL: Gagal menambahkan sertifikat CA ke pool")
	}

	serverCert, err := tls.LoadX509KeyPair(serverCertPath, serverKeyPath)
	if err != nil {
		log.Fatalf("FATAL: Gagal memuat sertifikat server dan kunci: %v", err)
	}

	config := &tls.Config{
		Certificates: []tls.Certificate{serverCert},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    certPool,
	}

	return credentials.NewTLS(config)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
