echo -e "\n## 3. Membuat Kredensial Agen EDR"

# 3.1 Buat Kunci Privat Agen
openssl genrsa -out agent.key 4096

# 3.2 Buat CSR dengan CN sesuai Agent ID
openssl req -new -key agent.key -out agent.csr -subj "/CN=AG_7c04d0d9b152_HARDI"

# 3.3 Tanda Tangani Sertifikat Agen
openssl x509 -req -days 365 -in agent.csr \
    -CA ca.crt \
    -CAkey ca.key \
    -CAserial ca.srl \
    -out agent.crt
