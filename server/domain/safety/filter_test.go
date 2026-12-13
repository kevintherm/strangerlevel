package safety

import "testing"

func TestFiltered(t *testing.T) {
	blocked := []string{
		"cek https://example.com/promo",
		"buka www.tokoku.id sekarang",
		"chat aku di t.me/jualanmurah",
		"wa.me/628123456789",
		"follow instagram.com/aku",
		"hubungi 0812-3456-7890",
		"wa +62 812 3456 789",
		"call 555-123-4567",
		"add @username_aku ya",
		"tele: @jual.murah",
		"m or f?",
		"F/M",
		"male or female",
		"asl?",
		"a/s/l",
		"cowok atau cewek?",
		"cewe/cowo",
		"cowo apa cewe",
		"co/cw",
		"cowo?",
		"m?",
	}
	for _, text := range blocked {
		if !Filtered(text) {
			t.Errorf("expected %q to be filtered", text)
		}
	}

	allowed := []string{
		"halo, apa kabar?",
		"lagi ngapain malam ini?",
		"aku dari jakarta, kamu dari mana?",
		"harga kopinya 25.000 di sini",
		"ketemu jam 21.42 ya",
		"tahun 2026-12-13 rame banget",
		"ketemu @ mall nanti",
		"halo.kamu lagi sibuk?",
		"gue cowok dari bandung, hobi main musik",
		"film ini seru banget sih",
		"mau makan apa?",
	}
	for _, text := range allowed {
		if Filtered(text) {
			t.Errorf("expected %q to be allowed", text)
		}
	}
}
