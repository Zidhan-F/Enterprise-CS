# WhatsApp Gateway Microservice (DayChat CS)

Microservice berbasis Node.js dan `@whiskeysockets/baileys` untuk menghubungkan WhatsApp HP Bisnis Dayantara secara instan dengan **DayChat CS Platform**.

## CARA MEMULAI / JALANKAN

### 1. Install Dependencies
```bash
npm install
```

### 2. Jalankan Gateway
```bash
npm start
```

### 3. Scan QR Code
1. Setelah perintah `npm start` dijalankan, **QR Code** akan muncul di terminal console.
2. Buka aplikasi **WhatsApp** di HP Bisnis Dayantara Anda.
3. Pilih **Perangkat Tertaut (Linked Devices)** ➔ **Tautkan Perangkat**.
4. Arahkan kamera HP ke QR Code di terminal.

---

## ALUR SINKRONISASI

- **Pesan WA Masuk**: Diteruskan secara otomatis via Webhook HTTP POST ke DayChat Backend Golang (`http://localhost:8080/api/webhooks/whatsapp`).
- **Pesan Balasan CS**: DayChat Backend Golang memanggil `POST http://localhost:3000/send-message` untuk mengirimkan balasan agen dari Dashboard Web DayChat langsung ke nomor WhatsApp pelanggan.
