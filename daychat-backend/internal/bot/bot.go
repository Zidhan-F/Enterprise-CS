// Package bot implements the first-line automated responder for DAYChat CS.
// It handles greetings and a small keyword FAQ, and decides when a conversation
// should be handed off to a human agent.
package bot

import "strings"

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
	replyHours      = "Jam operasional kami adalah Senin sampai Jumat, pukul 09.00 hingga 17.00 WIB."
	replyLocation   = "Kantor kami berlokasi di Jl. Sudirman No. 1, Jakarta Pusat, Indonesia."
	replyPrice      = "Untuk informasi harga, silakan sebutkan produk atau layanan yang Anda maksud, dan kami akan bantu menjelaskan detailnya."
	replyRefund     = "Kebijakan pengembalian dana kami memungkinkan refund dalam 14 hari setelah pembelian dengan bukti transaksi yang valid."
	replyHandoff    = "Baik, kami menghubungkan Anda dengan agen kami. Mohon tunggu sebentar."
	replyNoMatch    = "Mohon maaf, kami belum sepenuhnya memahami pertanyaan Anda. Bisakah Anda menjelaskan lebih detail?"
	replyNoMatchAlt = "Mohon maaf, kami masih belum menemukan jawaban yang tepat. Kami akan menghubungkan Anda dengan agen kami."
)

// handoffKeywords trigger an immediate handoff when present in user text.
var handoffKeywords = []string{"agen", "agent", "manusia", "human", "cs"}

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

// Process evaluates an incoming user message and returns the bot's reply.
//
// Parameters:
//   - text: the raw user message.
//   - isFirstMessage: true if this is the first user message in the conversation.
//   - priorMisses: number of previous consecutive messages the bot could not
//     match to an FAQ (used to escalate after two misses).
//
// The returned Reply's Handoff flag signals the caller to move the
// conversation to the queued state.
func Process(text string, isFirstMessage bool, priorMisses int) Reply {
	lower := strings.ToLower(strings.TrimSpace(text))

	// 1. Explicit request for a human agent always wins.
	if containsAny(lower, handoffKeywords) {
		return Reply{Text: replyHandoff, Handoff: true}
	}

	// 2. First message in a conversation gets a professional greeting.
	if isFirstMessage {
		return Reply{Text: greeting, Handoff: false}
	}

	// 3. Keyword FAQ matching.
	for _, rule := range faqRules {
		if containsAny(lower, rule.keywords) {
			return Reply{Text: rule.reply, Handoff: false}
		}
	}

	// 4. No FAQ match. Escalate if the bot has already missed at least once
	//    before (i.e. this is the second consecutive miss).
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
