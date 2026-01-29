### Pembuatan Sertifikat ###

A. Di Sisi Server CC (Hanya Sekali)
1. Regenerasi Sertifikat Server CC:
Hapus server.crt, server.key, dan server.csr lama.
Buat CSR baru dengan CN adalah IP Server CC yang sebenarnya (192.168.1.10).

buat skrip server1.sh
```
cd /home/hardi/Development/SkyDefender/snakeoil/
# Buat CSR dengan CN=IP Server Anda
openssl req -new -key server.key -out server.csr -subj "/CN=192.168.1.10"

# Buat File Ekstensi SAN (Krusial untuk Golang)
echo "subjectAltName = IP:192.168.1.10" > v3.ext

# Tandatangani Sertifikat
openssl x509 -req -days 365 -in server.csr \
    -CA ca.crt -CAkey ca.key \
    -CAserial ca.srl \
    -extfile v3.ext \
    -out server.crt
```
B. Di Sisi Agen EDR (Setiap Host Baru)
Setiap host baru (Agen N) membutuhkan identitas unik (kunci/sertifikat) dan file CA Server.
1. Generasi Kredensial Unik per Agen:
Di setiap host baru, buat file unik (misalnya, Agen N).

```
#Host Agent N
openssl genrsa -out agent_N.key 4096
openssl req -new -key agent_N.key -out agent_N.csr -subj "/CN=AG_HOST_N"
```

2. Penandatanganan (Harus Dilakukan di Server CC):
Salin agent_N.csr ke Server CC. Di Server CC, tandatangani CSR tersebut menggunakan ca.key rahasia Anda.
```
# Di Server CC
openssl x509 -req -days 365 -in agent_N.csr \
    -CA ca.crt -CAkey ca.key \
    -CAserial ca.srl \
    -out agent_N.crt
```
3. Distribusi dan Konfigurasi Agen:
Salin agent_N.crt dan file ca.crt (Root CA) kembali ke Agen Konfigurasi deployment Agen N:

