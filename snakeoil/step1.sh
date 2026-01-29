echo "## 1. Membuat Kunci dan Sertifikat Root CA"

# 1.1 Buat Kunci Privat CA
openssl genrsa -out ca.key 4096

# 1.2 Buat Sertifikat CA (Self-Signed)
openssl req -new -x509 -days 3650 -key ca.key -out ca.crt \
    -subj "/CN=SkyDefender Root CA"
