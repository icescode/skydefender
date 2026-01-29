## Arsitektur SkyDefender

| Komponen | Deskripsi Singkat | Bahasa/Teknologi |
| :--- | :--- | :--- |
| **Agent Client (`agent_client.go`)** | Aplikasi *daemon* di host terdistribusi. Mengumpulkan data, memantau integritas file, dan mengirimkan *event* ke CC Server. | Golang, gRPC Client, `gopsutil`, `logtail` |
| **CC Server (`cc_server.go`)** | Server terpusat. Menerima *event* dari Agent melalui gRPC mTLS, memprosesnya, dan menyimpan data terstruktur ke database. | Golang, gRPC Server, PostgreSQL (`lib/pq`) |

---

## Agent Client (`agent_client.go`)

### Deskripsi
Aplikasi Golang yang berjalan sebagai agen pemantauan di host. Dibangun sebagai klien gRPC yang menggunakan mTLS untuk koneksi aman ke CC Server. Berjalan dalam mode *daemon* dengan beberapa monitor yang berjalan secara *goroutine*.

### Kemampuan
* **Koneksi Aman:** Menggunakan mTLS (Client Certs) untuk otentikasi dan enkripsi komunikasi gRPC.
* **Multi-Daemon:** Menjalankan FIM, ResMon, dan Log Tailer secara simultan menggunakan *goroutines*.
* **Konfigurasi Terpusat:** Memuat konfigurasi dari empat file JSON terpisah (`agent.json`, `resource.json`, `fim.json`, `tailer.json`).

### Fitur Daemon

| Daemon | Interval | Fungsi Utama | Deteksi Event |
| :--- | :--- | :--- | :--- |
| **Resource Monitor (ResMon)** | 5 detik | Memantau penggunaan CPU global. | Mengirim `CPUAlertRequest` jika `% CPU` melebihi `CPUThresholdPercent`. Juga mengumpulkan 3 proses teratas pengguna CPU. |
| **File Integrity Monitor (FIM)** | 10 detik | Memantau perubahan hash pada *file* dan *direktori* (rekursif). | Mengirim `FIMEventRequest` untuk event **CREATE**, **WRITE/MODIFICATION**, dan **REMOVE**. Menggunakan SHA-256. |
| **Log Tailer** | Real-time | Membaca baris baru yang ditambahkan ke file log yang dikonfigurasi. | Mengirim `LogEventRequest` untuk setiap baris log baru. Dapat menangani *log rotation*. |

---

## CC Server (`cc_server.go`)

### Deskripsi
Aplikasi Golang yang berfungsi sebagai *endpoint* gRPC Server. Server ini menangani koneksi gRPC mTLS (memerlukan sertifikat klien dari Agent) dan mengimplementasikan *service* `AgentService`.

### Kemampuan
* **Endpoint RPC:** Mengimplementasikan tiga *method* utama: `SendCPUAlert`, `SendFIMEvent`, dan `SendLogEvent`.
* **Validasi mTLS:** Memerlukan dan memverifikasi Sertifikat Klien dari Agent.
* **Database Persisten:** Terhubung ke PostgreSQL (melalui konfigurasi `db.json`) untuk menyimpan semua *event* yang diterima.

### Struktur Database (PostgreSQL)

| Tabel | Data yang Disimpan |
| :--- | :--- |
| `cpu_alerts` | `agent_id`, `global_cpu`, `threshold`, `timestamp`, `top_processes_json` (JSONB) |
| `fim_events` | `agent_id`, `file_path`, `event_type`, `timestamp`, `hash_before`, `hash_after` |
| `log_events` | `agent_id`, `log_path`, `log_line`, `timestamp` |

### Penanganan RPC

| RPC Method | Aksi Server |
| :--- | :--- |
| `SendCPUAlert` | Mencatat log penerimaan. Memanggil `insertAlert` untuk menyimpan data ke tabel `cpu_alerts`. |
| `SendFIMEvent` | Mencatat log penerimaan. Memanggil `insertFIMEvent` untuk menyimpan data ke tabel `fim_events`. |
| `SendLogEvent` | Mencatat log penerimaan. Memanggil `insertLogEvent` untuk menyimpan data ke tabel `log_events`. |

## Systemd ##
```
[Unit]
Description=SkyDefender Security Agent
After=network.target

[Service]
User=skydefender
WorkingDirectory=/opt/skydefender/agent
ExecStart=/opt/skydefender/agent/agent_client -cfgpath /etc/skydefender/config
Restart=always
RestartSec=5s
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
```