echo -e "\n## 2. Membuat Kredensial CC Server dengan SAN"

# 2.1 Buat Kunci Privat Server
openssl genrsa -out server.key 4096

# 2.2 Buat Certificate Signing Request (CSR) dengan CN=127.0.0.1
openssl req -new -key server.key -out server.csr -subj "/CN=127.0.0.1"

# 2.3 Buat File Ekstensi SAN untuk IP
echo "subjectAltName = IP:127.0.0.1" > v3.ext

# 2.4 Inisialisasi Serial CA
echo 01 > ca.srl

# 2.5 Tanda Tangani Sertifikat Server Menggunakan CA dan File Ekstensi
openssl x509 -req -days 365 -in server.csr \
    -CA ca.crt \
    -CAkey ca.key \
    -CAserial ca.srl \
    -extfile v3.ext \
    -out server.crt
