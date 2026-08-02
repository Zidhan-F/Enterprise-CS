const { default: makeWASocket, useMultiFileAuthState, DisconnectReason, downloadMediaMessage } = require('@whiskeysockets/baileys');
const express = require('express');
const qrcode = require('qrcode-terminal');
const axios = require('axios');

const app = express();
app.use(express.json());

const PORT = process.env.PORT || 3000;
const DAYCHAT_WEBHOOK_URL = process.env.DAYCHAT_WEBHOOK_URL || 'http://localhost:8080/api/webhooks/whatsapp';
const WEBHOOK_SECRET = process.env.WEBHOOK_SECRET || 'daychat-wa-secret-token-key';

let sock;

async function connectToWhatsApp() {
  const { state, saveCreds } = await useMultiFileAuthState('baileys_auth_info');

  sock = makeWASocket({
    auth: state,
    printQRInTerminal: false,
  });

  sock.ev.on('creds.update', saveCreds);

  sock.ev.on('connection.update', (update) => {
    const { connection, lastDisconnect, qr } = update;

    if (qr) {
      console.log('\n======================================================');
      console.log(' SCAN QR CODE DI BAWAH DENGAN WHATSAPP HP BISNIS ANDA:');
      console.log('======================================================\n');
      qrcode.generate(qr, { small: true });
    }

    if (connection === 'close') {
      const statusCode = lastDisconnect?.error?.output?.statusCode;
      const shouldReconnect = statusCode !== DisconnectReason.loggedOut;
      console.log('Koneksi WA terputus. Status:', statusCode || 'Unknown', '| Reconnect:', shouldReconnect);
      if (shouldReconnect) {
        setTimeout(connectToWhatsApp, 3000);
      } else {
        console.log('Sesi WA expired/logged out. Menghapus sesi lama untuk memunculkan QR Code baru...');
        const fs = require('fs');
        try {
          fs.rmSync('baileys_auth_info', { recursive: true, force: true });
        } catch (e) {}
        setTimeout(connectToWhatsApp, 2000);
      }
    } else if (connection === 'open') {
      console.log('\n✅ Terhubung ke WhatsApp Web! Siap menerima & mengirim pesan.');
    }
  });

  sock.ev.on('messages.upsert', async (m) => {
    try {
      const msg = m.messages[0];
      if (!msg.message || msg.key.fromMe) return;

      const rawJid = msg.key.remoteJid;
      // Abaikan pesan jika berasal dari Grup WhatsApp (@g.us)
      if (rawJid.endsWith('@g.us')) return;
      const phone = rawJid;
      const cleanDisplay = rawJid.replace('@s.whatsapp.net', '').replace('@lid', '').replace('@g.us', '');
      const senderName = msg.pushName || `WA User (${cleanDisplay})`;
      const mType = Object.keys(msg.message)[0];
      const text = msg.message.conversation 
        || msg.message.extendedTextMessage?.text 
        || msg.message.imageMessage?.caption
        || msg.message.videoMessage?.caption
        || msg.message.ephemeralMessage?.message?.conversation
        || msg.message.ephemeralMessage?.message?.extendedTextMessage?.text
        || (mType === 'conversation' ? msg.message.conversation : '');

      if (!text || text.trim() === '') return;

      console.log(`[WA INBOUND] Dari ${senderName} (${cleanDisplay}): ${text}`);

      // Forward incoming message to DayChat Golang Backend Webhook with Secret Header
      await axios.post(DAYCHAT_WEBHOOK_URL, {
        phone: phone,
        name: senderName,
        message: text
      }, {
        headers: {
          'X-Webhook-Secret': WEBHOOK_SECRET
        }
      });
    } catch (err) {
      console.error('[WA WEBHOOK ERROR] Gagal mengirim pesan ke DayChat Backend:', err.message);
    }
  });
}

// Endpoint POST /send-message dipanggil oleh DayChat Golang Backend untuk membalas WA
app.post('/send-message', async (req, res) => {
  // Validate Shared Secret Header
  const clientSecret = req.headers['x-webhook-secret'];
  if (WEBHOOK_SECRET && clientSecret !== WEBHOOK_SECRET) {
    console.warn(`[SECURITY WARNING] Percobaan akses ilegal ke /send-message dari IP ${req.ip}`);
    return res.status(401).json({ error: 'Unauthorized: Header X-Webhook-Secret tidak valid' });
  }

  const { phone, message, imageUrl } = req.body;

  if (!phone || (!message && !imageUrl)) {
    return res.status(400).json({ error: 'phone dan (message atau imageUrl) wajib diisi' });
  }

  if (!sock) {
    return res.status(503).json({ error: 'WhatsApp socket belum terhubung' });
  }

  try {
    let jid = phone;
    if (!jid.includes('@')) {
      jid = `${phone.replace(/[^0-9]/g, '')}@s.whatsapp.net`;
    }

    if (imageUrl) {
      let fullUrl = imageUrl;
      if (!fullUrl.startsWith('http')) {
        fullUrl = 'http://localhost:8080' + (imageUrl.startsWith('/') ? '' : '/') + imageUrl;
      }
      await sock.sendMessage(jid, { image: { url: fullUrl }, caption: message || '' });
      console.log(`[WA OUTBOUND IMAGE] Sukses kirim gambar ke ${jid}: ${fullUrl}`);
    } else {
      await sock.sendMessage(jid, { text: message });
      console.log(`[WA OUTBOUND] Sukses kirim ke ${jid}: ${message}`);
    }

    return res.json({ status: 'sent', phone: jid });
  } catch (err) {
    console.error(`[WA OUTBOUND ERROR] Gagal kirim ke ${phone}:`, err.message);
    return res.status(500).json({ error: 'Gagal mengirim pesan WhatsApp: ' + err.message });
  }
});

app.get('/healthz', (req, res) => {
  res.json({ status: 'ok', connected: !!sock });
});

app.listen(PORT, () => {
  console.log(`WhatsApp Gateway Service berjalan pada http://localhost:${PORT}`);
  connectToWhatsApp();
});
