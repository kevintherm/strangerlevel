package game

// Line is a piece of game text in both languages.
type Line struct{ ID, EN string }

// ThisOrPair is one This or That: two things to pick between.
type ThisOrPair struct{ A, B Line }

// sameQuestions get deeper with each round, written for the app. None asks
// for anything that finds a person: no names, places, photos or socials.
var sameQuestions = [SameRounds][]Line{
	{
		{"Kalau besok libur seharian, kamu ngapain?", "If tomorrow were a whole day off, what would you do?"},
		{"Makanan apa yang nggak pernah bosen kamu makan?", "What food do you never get tired of?"},
		{"Lagu apa yang lagi sering kamu puter?", "What song have you been playing a lot lately?"},
		{"Hal kecil apa yang bikin hari kamu bagus?", "What small thing makes your day good?"},
		{"Kamu tipe yang tidur cepet atau begadang?", "Are you an early sleeper or a night owl?"},
		{"Jajanan apa yang paling enak menurut kamu?", "What's the best snack, in your opinion?"},
		{"Kalau bisa punya satu kekuatan super, apa?", "If you could have one superpower, what would it be?"},
		{"Film atau series apa yang terakhir kamu tonton?", "What's the last film or series you watched?"},
	},
	{
		{"Apa yang lagi bikin kamu semangat belakangan ini?", "What's been getting you excited lately?"},
		{"Hobi apa yang pengen kamu coba tapi belum sempet?", "What hobby do you want to try but haven't yet?"},
		{"Tempat kayak gimana yang bikin kamu paling tenang?", "What kind of place makes you feel calmest?"},
		{"Kebiasaan aneh apa yang kamu punya?", "What's a weird habit you have?"},
		{"Kamu lebih suka rencana atau spontan?", "Do you prefer plans or being spontaneous?"},
		{"Apa yang paling kamu suka dari kerjaan atau sekolah kamu?", "What do you like most about your work or school?"},
		{"Kalau bisa liburan ke mana aja minggu depan, ke mana?", "If you could travel anywhere next week, where would you go?"},
		{"Apa skill yang kamu bangga punya?", "What's a skill you're proud to have?"},
	},
	{
		{"Apa yang orang sering salah sangka tentang kamu?", "What do people often get wrong about you?"},
		{"Kapan terakhir kamu ketawa sampe sakit perut?", "When did you last laugh until your stomach hurt?"},
		{"Nasihat apa yang paling nempel di kepala kamu?", "What advice has stuck with you the most?"},
		{"Apa yang bikin kamu ngerasa dihargain?", "What makes you feel appreciated?"},
		{"Hal apa yang dulu kamu takutin, sekarang nggak lagi?", "What were you once afraid of that you aren't anymore?"},
		{"Kamu lebih banyak mikir pake logika atau perasaan?", "Do you go more by logic or by feeling?"},
		{"Apa yang pengen kamu bilang ke diri kamu lima tahun lalu?", "What would you tell yourself five years ago?"},
		{"Momen kecil apa yang masih kamu inget banget?", "What small moment do you still remember clearly?"},
	},
	{
		{"Apa yang paling kamu syukurin tahun ini?", "What are you most grateful for this year?"},
		{"Kapan terakhir kamu ngerasa bener-bener bangga sama diri sendiri?", "When did you last feel truly proud of yourself?"},
		{"Apa yang bikin kamu susah percaya sama orang?", "What makes it hard for you to trust people?"},
		{"Hal apa yang lagi kamu perjuangin sekarang?", "What are you working hard at right now?"},
		{"Apa arti temen deket buat kamu?", "What does a close friend mean to you?"},
		{"Kebiasaan apa yang pengen banget kamu ubah?", "What habit do you really want to change?"},
		{"Apa yang bikin kamu ngerasa paling jadi diri sendiri?", "What makes you feel most like yourself?"},
		{"Keputusan apa yang paling ngubah hidup kamu?", "What decision changed your life the most?"},
	},
	{
		{"Apa mimpi yang belum pernah kamu ceritain ke siapa-siapa?", "What's a dream you've never told anyone?"},
		{"Apa yang pengen orang inget dari kamu?", "What do you want people to remember about you?"},
		{"Kalau hidup kamu jadi buku, judul bab sekarang apa?", "If your life were a book, what would this chapter be called?"},
		{"Apa yang lagi kamu cari dalam hidup sekarang?", "What are you looking for in life right now?"},
		{"Apa pelajaran paling berat yang pernah kamu dapet?", "What's the hardest lesson you've learned?"},
		{"Kapan kamu ngerasa paling nggak sendirian?", "When do you feel least alone?"},
		{"Apa yang pengen kamu lakuin sebelum umur kamu nambah satu dekade?", "What do you want to do before you're ten years older?"},
		{"Apa yang kamu harap orang tau tanpa harus kamu bilang?", "What do you wish people knew without you having to say it?"},
	},
}

// thisOrPairs are quick picks, written for the app.
var thisOrPairs = []ThisOrPair{
	{Line{"Kopi", "Coffee"}, Line{"Teh", "Tea"}},
	{Line{"Pagi", "Morning"}, Line{"Malam", "Night"}},
	{Line{"Pantai", "Beach"}, Line{"Gunung", "Mountains"}},
	{Line{"Film", "Films"}, Line{"Series", "Series"}},
	{Line{"Telepon", "Calls"}, Line{"Chat", "Texting"}},
	{Line{"Kucing", "Cats"}, Line{"Anjing", "Dogs"}},
	{Line{"Manis", "Sweet"}, Line{"Pedas", "Spicy"}},
	{Line{"Hujan", "Rain"}, Line{"Cerah", "Sunshine"}},
	{Line{"Rumah", "Staying in"}, Line{"Jalan-jalan", "Going out"}},
	{Line{"Nasi goreng", "Fried rice"}, Line{"Mie goreng", "Fried noodles"}},
	{Line{"Buku", "Books"}, Line{"Podcast", "Podcasts"}},
	{Line{"Musik keras", "Loud music"}, Line{"Sepi", "Quiet"}},
	{Line{"Rencana", "Plans"}, Line{"Spontan", "Spontaneous"}},
	{Line{"Dingin", "Cold"}, Line{"Panas", "Hot"}},
	{Line{"Martabak manis", "Sweet martabak"}, Line{"Martabak telur", "Savory martabak"}},
	{Line{"Bakso", "Meatball soup"}, Line{"Soto", "Soto"}},
	{Line{"Naik motor", "Motorbike"}, Line{"Naik mobil", "Car"}},
	{Line{"Kota", "City"}, Line{"Desa", "Countryside"}},
	{Line{"Es krim", "Ice cream"}, Line{"Cokelat", "Chocolate"}},
	{Line{"Game", "Games"}, Line{"Olahraga", "Sports"}},
	{Line{"Konser", "Concerts"}, Line{"Bioskop", "Cinema"}},
	{Line{"Sarapan", "Breakfast"}, Line{"Makan malam", "Dinner"}},
	{Line{"Foto", "Photos"}, Line{"Video", "Videos"}},
	{Line{"Pesan antar", "Delivery"}, Line{"Masak sendiri", "Cooking"}},
	{Line{"Horor", "Horror"}, Line{"Komedi", "Comedy"}},
	{Line{"Liburan santai", "Lazy holiday"}, Line{"Liburan padat", "Packed holiday"}},
	{Line{"Kerja di kafe", "Working at a café"}, Line{"Kerja di rumah", "Working from home"}},
	{Line{"Gorengan", "Fried snacks"}, Line{"Buah", "Fruit"}},
	{Line{"Hari Senin", "Mondays"}, Line{"Hari Jumat", "Fridays"}},
	{Line{"Nyanyi", "Singing"}, Line{"Nari", "Dancing"}},
	{Line{"Laut", "Sea"}, Line{"Danau", "Lake"}},
	{Line{"Naik kereta", "Train"}, Line{"Naik pesawat", "Plane"}},
	{Line{"Teman sedikit", "A few friends"}, Line{"Teman banyak", "Lots of friends"}},
	{Line{"Teh manis", "Sweet tea"}, Line{"Air putih", "Plain water"}},
	{Line{"Bangun siang", "Sleeping in"}, Line{"Bangun pagi", "Waking early"}},
	{Line{"Sepatu", "Sneakers"}, Line{"Sandal", "Sandals"}},
	{Line{"Pizza", "Pizza"}, Line{"Burger", "Burgers"}},
	{Line{"Luar angkasa", "Outer space"}, Line{"Laut dalam", "Deep sea"}},
	{Line{"Masa lalu", "The past"}, Line{"Masa depan", "The future"}},
	{Line{"Dengerin", "Listening"}, Line{"Ngomong", "Talking"}},
}
