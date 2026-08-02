// Package bot implements the first-line automated responder for DAYChat CS.
// It handles greetings and a small keyword FAQ, and decides when a conversation
// should be handed off to a human agent.
package bot

import (
	"log"
	"strings"
)

// Reply is the result of the bot processing an incoming user message.
type Reply struct {
	// Text is the bot's response to show the customer.
	Text string
	// Handoff indicates the conversation should be escalated to a human agent.
	Handoff bool
}

// Bot copy is professional and Indonesian-first, with no emojis.
const (
	greeting        = "Halo, selamat datang di layanan pelanggan kami. Ada yang bisa kami bantu?"
	replyProduct    = "Dayantra Business OS adalah platform manajemen operasional dan layanan pelanggan terintegrasi. Fitur utama mencakup Omnichannel CS Chat, Automasi Bot, dan Analitik Kinerja Agen."
	replyHours      = "Jam operasional kami adalah Senin sampai Jumat, pukul 09.00 hingga 17.00 WIB."
	replyLocation   = "Kantor kami berlokasi di Jl. Sudirman No. 1, Jakarta Pusat, Indonesia."
	replyPrice      = "Berikut adalah informasi harga paket layanan Dayantra Business OS:\n\n• Paket Mingguan: Rp 150.000 / minggu\n• Paket Bulanan: Rp 450.000 / bulan\n• Paket Tahunan: Rp 4.500.000 / tahun (Hemat 2 bulan!)\n\nSemua paket sudah mencakup akses penuh ke fitur Customer Service Platform, integrasi Bot AI, dan Layanan Dukungan Agent. Silakan beri tahu kami jika Anda ingin mendaftar atau berlangganan."
	replyRefund     = "Kebijakan pengembalian dana kami memungkinkan refund dalam 14 hari setelah pembelian dengan bukti transaksi yang valid."
	replyHandoff    = "Permintaan Anda sedang diproses. Kami sedang menghubungkan Anda dengan Agen Customer Service Dayantra. Mohon menunggu sebentar."
	replyCSATSurvey = "Terima kasih telah menghubungi layanan pelanggan Dayantra.\n\nBagaimana tingkat kepuasan Anda terhadap pelayanan Agen CS kami hari ini?\n\nSilakan balas dengan angka 1 sampai 5:\n5. Sangat Puas\n4. Puas\n3. Cukup\n2. Kurang Puas\n1. Sangat Tidak Puas\n\nTanggapan Anda sangat berharga bagi kami."
	replyCSATThanks = "Terima kasih atas penilaian dan masukan yang Anda berikan. Semoga hari Anda menyenangkan."
	replyNoMatch    = "Mohon maaf, kami belum sepenuhnya memahami pertanyaan Anda. Bisakah Anda menjelaskan lebih detail?"
	replyNoMatchAlt = "Mohon maaf, kami masih belum menemukan jawaban yang tepat. Kami akan menghubungkan Anda dengan agen kami."
)

// CSATSurveyText returns the WhatsApp CSAT survey text prompt.
func CSATSurveyText() string {
	return replyCSATSurvey
}

// CSATThanksText returns the thank you response text for submitting CSAT rating.
func CSATThanksText() string {
	return replyCSATThanks
}

// handoffKeywords trigger an immediate handoff when present in user text.
var handoffKeywords = []string{"agen", "agent", "manusia", "human", "cs"}

// greetingKeywords trigger the friendly welcome greeting response.
var greetingKeywords = []string{
	"hi", "halo", "hallo", "hello", "hey", "hei", "p", "ping",
	"permisi", "pagi", "siang", "sore", "malam", "assalamu", "assalamualaikum",
}

// faqRules maps groups of keywords to a canned reply. Order matters only for
// determinism; the first matching group wins.
var faqRules = []struct {
	keywords []string
	reply    string
}{
	{[]string{"jam", "buka", "hours", "open"}, replyHours},
	{[]string{"lokasi", "alamat", "location", "address"}, replyLocation},
	{[]string{"harga", "price", "biaya", "cost"}, replyPrice},
	{[]string{"refund", "pengembalian", "kembali"}, replyRefund},
}

// ProcessWAMenu handles WhatsApp interactive menu choices (0-4) without emojis.
func ProcessWAMenu(text string) Reply {
	clean := strings.TrimSpace(text)
	lower := strings.ToLower(clean)

	switch lower {
	case "1":
		return Reply{
			Text:    replyProduct + "\n\nBalas 0 jika Anda ingin terhubung langsung dengan Agen Customer Service.",
			Handoff: false,
		}
	case "2":
		return Reply{
			Text:    replyPrice + "\n\nBalas 0 jika Anda ingin terhubung langsung dengan Agen Customer Service.",
			Handoff: false,
		}
	case "3":
		return Reply{
			Text:    replyHours + "\n" + replyLocation + "\n\nBalas 0 jika Anda ingin terhubung langsung dengan Agen Customer Service.",
			Handoff: false,
		}
	case "4":
		return Reply{
			Text:    replyRefund + "\n\nBalas 0 jika Anda ingin terhubung langsung dengan Agen Customer Service.",
			Handoff: false,
		}
	case "0", "cs", "agen", "agent", "manusia", "human":
		return Reply{
			Text:    replyHandoff,
			Handoff: true,
		}
	default:
		return Reply{
			Text:    "Halo, selamat datang di layanan pelanggan Dayantra.\n\nSilakan pilih menu informasi atau bantuan di bawah ini dengan membalas angka yang sesuai:\n\n1. Informasi Produk dan Layanan\n2. Harga Paket Langganan\n3. Jam Operasional dan Lokasi Kantor\n4. Kebijakan Pengembalian Dana (Refund)\n0. Bicara dengan Agen Customer Service\n\nBalas pesan ini dengan angka pilihan Anda (contoh: 0).",
			Handoff: false,
		}
	}
}

// Process evaluates an incoming user message and returns the bot's reply.
func Process(text string, isFirstMessage bool, priorMisses int) Reply {
	lower := strings.ToLower(strings.TrimSpace(text))

	// 1. Explicit request for a human agent: direct user to click ticket button.
	if containsAny(lower, handoffKeywords) {
		return Reply{
			Text:    "Untuk terhubung dengan Agen CS kami, silakan klik tombol **Hubungkan ke Agent CS** di bawah untuk membuat tiket bantuan dan memilih prioritas penanganan.",
			Handoff: false,
		}
	}

	// 2. Keyword FAQ matching (evaluated BEFORE greeting check so quick options get exact answers).
	for _, rule := range faqRules {
		if containsAny(lower, rule.keywords) {
			return Reply{Text: rule.reply, Handoff: false}
		}
	}

	// 3. Greeting keywords (hi, halo, hallo, etc.) or first message in a conversation.
	if isFirstMessage || containsAnyWord(lower, greetingKeywords) {
		return Reply{Text: greeting, Handoff: false}
	}

	// 4. AI Engine: Query NVIDIA NIM LLM (Llama 3.3 70B / DeepSeek R1 / Mistral / Qwen)
	aiReply, err := QueryNvidiaLLM(text, "")
	if err == nil && strings.TrimSpace(aiReply) != "" {
		return Reply{Text: aiReply, Handoff: false}
	}
	if err != nil {
		log.Printf("[BOT AI ERROR] Failed to query NVIDIA NIM API: %v", err)
	}

	// 5. Fallback escalation if AI service is unavailable after prior misses.
	if priorMisses >= 1 {
		return Reply{Text: replyNoMatchAlt + " " + replyHandoff, Handoff: true}
	}
	return Reply{Text: replyNoMatch, Handoff: false}
}

// containsAny reports whether s contains any of the provided substrings.
func containsAny(s string, subs []string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

// containsAnyWord reports whether s contains any of the keywords as a word token or multi-word phrase.
func containsAnyWord(s string, keywords []string) bool {
	fields := strings.Fields(s)
	for _, field := range fields {
		cleaned := strings.Trim(field, ".,!?~:;-_")
		for _, kw := range keywords {
			if cleaned == kw {
				return true
			}
		}
	}
	for _, kw := range keywords {
		if len(kw) > 3 && strings.Contains(s, kw) {
			return true
		}
	}
	return false
}
