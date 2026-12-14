package game

// moreQuestions add to each Same Question round, deeper with each round like
// the first ones. None asks for a name, place, photo or account.
var moreQuestions = [SameRounds][]Line{
	{
		{"Minuman apa yang selalu kamu pesen?", "What drink do you always order?"},
		{"Kamu lebih suka hujan-hujanan atau di dalem selimut?", "Would you rather be out in the rain or under a blanket?"},
		{"Emoji apa yang paling sering kamu pake?", "Which emoji do you use most?"},
		{"Kalau jadi hewan, kamu jadi apa?", "If you were an animal, what would you be?"},
		{"Apa camilan wajib kamu kalau nonton?", "What's your must-have snack for watching something?"},
		{"Kamu tim mandi pagi atau mandi malem?", "Are you a morning shower or a night shower person?"},
		{"Game apa yang dulu kamu mainin pas kecil?", "What game did you play as a kid?"},
		{"Warna apa yang paling kamu suka sekarang?", "What's your favourite colour right now?"},
		{"Apa hal paling random yang kamu beli belakangan ini?", "What's the most random thing you bought lately?"},
		{"Kalau bisa makan satu menu seumur hidup, apa?", "If you could eat one dish for the rest of your life, what would it be?"},
	},
	{
		{"Lagu apa yang selalu bikin kamu nyanyi keras-keras?", "What song always makes you sing out loud?"},
		{"Apa yang paling kamu suka dari akhir pekan?", "What do you like most about weekends?"},
		{"Kamu tipe yang suka sendirian atau rame-rame?", "Do you like being alone or with a crowd?"},
		{"Film apa yang bisa kamu tonton berkali-kali?", "What film could you watch again and again?"},
		{"Apa hal kecil yang bikin kamu kesel?", "What small thing annoys you?"},
		{"Kalau dikasih uang sejuta sekarang, buat apa?", "If someone gave you a million rupiah right now, what would you spend it on?"},
		{"Apa hal yang kamu jago tapi jarang orang tau?", "What are you good at that few people know?"},
		{"Kamu orangnya gampang nangis pas nonton film nggak?", "Do you cry easily at films?"},
		{"Apa yang biasanya kamu lakuin kalau lagi bosen?", "What do you usually do when you're bored?"},
		{"Musim apa yang paling kamu suka, hujan atau kemarau?", "Which season do you like more, rainy or dry?"},
	},
	{
		{"Apa yang bikin kamu gampang akrab sama orang?", "What makes you click with people easily?"},
		{"Pujian apa yang paling kamu inget?", "What compliment do you remember most?"},
		{"Apa yang kamu lakuin kalau lagi sedih?", "What do you do when you're sad?"},
		{"Hal apa yang dulu kamu pengen banget, sekarang udah nggak?", "What did you once want badly that you don't anymore?"},
		{"Kamu lebih takut gagal atau nyesel nggak nyoba?", "Are you more afraid of failing or of regretting not trying?"},
		{"Kapan terakhir kamu nyoba hal baru?", "When did you last try something new?"},
		{"Apa yang bikin kamu ngerasa tenang lagi setelah hari berat?", "What calms you down after a hard day?"},
		{"Kebaikan kecil dari orang asing apa yang masih kamu inget?", "What small kindness from a stranger do you still remember?"},
		{"Kamu lebih sering jadi pendengar atau yang cerita?", "Are you more often the listener or the one talking?"},
		{"Apa yang paling kamu kangenin dari masa kecil?", "What do you miss most about being a kid?"},
	},
	{
		{"Apa yang paling susah kamu maafin?", "What's the hardest thing for you to forgive?"},
		{"Kapan kamu ngerasa paling kuat?", "When do you feel strongest?"},
		{"Apa yang kamu pelajarin dari orang tua kamu?", "What did you learn from your parents?"},
		{"Apa yang bikin kamu ngerasa dicintai?", "What makes you feel loved?"},
		{"Hal apa yang pengen kamu lepasin tahun ini?", "What do you want to let go of this year?"},
		{"Kamu pernah berubah pikiran soal hal besar? Soal apa?", "Have you ever changed your mind about something big? What was it?"},
		{"Apa yang paling kamu takutin soal masa depan?", "What scares you most about the future?"},
		{"Siapa yang paling ngaruh ke kamu jadi kayak sekarang? Nggak usah sebut nama", "Who shaped you most into who you are? No names needed"},
		{"Apa yang lagi kamu pelan-pelan pelajarin soal diri kamu?", "What are you slowly learning about yourself?"},
		{"Apa yang bikin kamu ngerasa cukup?", "What makes you feel like you're enough?"},
	},
	{
		{"Kalau bisa ngulang satu hari, hari yang mana?", "If you could relive one day, which would it be?"},
		{"Apa yang pengen kamu bilang ke orang yang udah pergi dari hidup kamu?", "What would you say to someone who's gone from your life?"},
		{"Apa yang bikin hidup kamu berarti?", "What makes your life feel meaningful?"},
		{"Kamu pengen dikenang kayak gimana sama orang yang deket sama kamu?", "How do you want the people close to you to remember you?"},
		{"Apa yang kamu harap bakal tetep sama dari kamu sepuluh tahun lagi?", "What do you hope stays the same about you in ten years?"},
		{"Apa janji ke diri sendiri yang masih kamu pegang?", "What promise to yourself are you still keeping?"},
		{"Kapan terakhir kamu ngerasa bener-bener bebas?", "When did you last feel truly free?"},
		{"Apa yang pengen kamu bilang ke aku, orang asing yang nggak bakal ketemu kamu?", "What would you tell me, a stranger you'll never meet?"},
	},
}

func init() {
	for i := range sameQuestions {
		sameQuestions[i] = append(sameQuestions[i], moreQuestions[i]...)
	}
	thisOrPairs = append(thisOrPairs, morePairs...)
}
