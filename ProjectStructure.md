Project Structure Template
Pemisahan tanggung jawab (separation of concerns) yang tegas sangat krusial. Ini adalah standar struktur direktori untuk menjaga kode tetap rapi saat proyek membesar.

A. Backend Structure (Golang)
Sangat disarankan menggunakan pendekatan Standard Go Project Layout.

Plaintext
/daychat-backend
├── cmd/
│   └── api/
│       └── main.go           # Entry point aplikasi
├── internal/                 # Kode privat khusus aplikasi ini
│   ├── config/               # Load environment variables (.env)
│   ├── delivery/             # Layer presentasi (REST handler & WS router)
│   │   ├── http/
│   │   └── websocket/        # Hub & Client WebSocket manager
│   ├── models/               # Struct/Entity database
│   ├── repository/           # Layer akses database (Query PostgreSQL)
│   └── service/              # Business logic (Bot rules, Handoff logic)
├── pkg/                      # Kode publik yang bisa di-reuse
│   ├── jwt/                  # Utility otentikasi
│   └── s3/                   # Utility presigned URL S3
├── go.mod
└── docker-compose.yml
B. Frontend Structure (React)
Pendekatan berbasis fitur (Feature-based structure) untuk aplikasi kompleks.

Plaintext
/daychat-frontend
├── src/
│   ├── assets/               # Gambar, ikon, dll
│   ├── components/           # UI Reusable (Button, Modal, ChatBubble)
│   ├── features/             # Modul utama aplikasi
│   │   ├── admin/            # Dashboard agen
│   │   ├── chat/             # Logika widget chat pelanggan
│   │   └── auth/             # Login agen/pengguna
│   ├── hooks/                # Custom hooks (e.g., useWebSocket.js)
│   ├── lib/                  # Konfigurasi library eksternal (Axios)
│   ├── store/                # Global state (Zustand/Redux)
│   ├── utils/                # Fungsi helper (format tanggal)
│   ├── App.jsx
│   └── main.jsx
├── package.json
└── vite.config.js