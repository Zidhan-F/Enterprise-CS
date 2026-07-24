Technical Specification Document (TSD)
Dokumen ini menjelaskan "bagaimana" sistem dibangun secara teknis.

A. Arsitektur Komponen

Frontend (React): Single Page Application (SPA) yang menggunakan antarmuka chat widget untuk customer dan dashboard berbasis kolom untuk agen. Koneksi ke backend menggunakan modul WebSocket.

Backend (Golang): Bertindak sebagai API Gateway dan WebSocket Server. Menggunakan Goroutines untuk setiap koneksi klien.

Database (PostgreSQL): Penyimpanan persisten utama.

Storage (AWS S3 / MinIO): Media penyimpanan untuk aset gambar.

B. Alur Data (Data Flow) - Pengiriman Gambar:

Pengguna memilih gambar di React.

React menembak endpoint REST API Golang POST /api/upload/presigned-url.

Golang mengembalikan URL upload sementara dari S3.

React mengunggah gambar langsung ke S3 via PUT request.

React mengirim pesan WebSocket ke Golang berisi JSON payload URL gambar tersebut.

Golang menyimpan URL ke PostgreSQL dan mem-broadcast ke klien penerima.

C. Strategi Pub/Sub:
Menggunakan fitur LISTEN/NOTIFY bawaan PostgreSQL untuk sinkronisasi pesan antar instance server Golang (memastikan chat tetap tersampaikan meskipun pengirim dan penerima terhubung ke node server yang berbeda).