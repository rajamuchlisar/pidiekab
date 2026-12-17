package main

import "time"

func getCulinaryArticles() []NewArticle {
	return []NewArticle{
		{
			CategoryID:   3, // kuliner-khas
			Address:      "Kabupaten Pidie, Aceh",
			ScheduleDate: time.Date(2026, 12, 14, 1, 0, 0, 0, time.UTC), // 2026-12-14 08:00 WIB
			IDTitle:      "Boh Manok Weng Khas Pidie: Rahasia Minuman Telur Kocok Penambah Stamina di Warung Kopi",
			IDSlug:       "boh-manok-weng-khas-pidie-minuman-telur-kocok-kopi",
			IDSummary:    "Mengenal Boh Manok Weng, minuman tradisional penambah stamina khas Kabupaten Pidie yang terbuat dari kocokan kuning telur, gula, jeruk nipis, dan seduhan kopi atau teh panas.",
			IDSEOTitle:   "Boh Manok Weng Khas Pidie: Kuliner Tradisional Aceh",
			IDSEODesc:    "Nikmati sensasi Boh Manok Weng khas Kabupaten Pidie: racikan kuning telur kampung kocok berbusa lembut dengan siraman kopi atau teh panas tanpa bau amis.",
			IDBodyHTML: `<h2>Ikon Hangat di Kedai Kopi Tanah Pidie</h2>
<p>Budaya minum kopi di warung kopi (<em>keude kupi</em>) telah menjadi bagian tak terpisahkan dari denyut kehidupan sosial masyarakat Kabupaten Pidie. Namun selain racikan kopi saring Aceh yang pekat dan kopi robusta Tangse yang harum, ada satu minuman tradisional penambah tenaga yang sangat legendaris di Pidie, yaitu <strong>Boh Manok Weng</strong>. Dalam bahasa Aceh, <em>boh manok</em> berarti telur ayam, sedangkan <em>weng</em> berarti putar atau kocok.</p>
<p>Minuman ini sejak lama dipercaya oleh para pekerja, petani, hingga pelancong sebagai asupan penghangat badan dan penambah stamina alami, terutama ketika dinikmati pada pagi hari yang sejuk atau malam hari setelah beraktivitas seharian di luar ruangan.</p>

<h2>Teknik Racikan yang Mengubah Telur Menjadi Krim Lembut</h2>
<p>Sekilas terdengar sederhana, namun kelezatan Boh Manok Weng sangat bergantung pada teknik pengocokan yang presisi. Bahan utamanya adalah kuning telur ayam kampung atau telur bebek segar yang dipisahkan secara bersih dari putih telurnya. Kuning telur tersebut dimasukkan ke dalam gelas tinggi bersama dua hingga tiga sendok gula pasir sesuai selera.</p>
<p>Dengan menggunakan alat pengocok khusus, mulai dari lidi kelapa yang diikat rapi hingga pengocok mekanis tradisional, kuning telur dan gula diputar cepat hingga mengembang, berubah warna menjadi kuning pucat keemasan, dan bertekstur lembut menyerupai krim (<em>foam</em>). Setelah mengembang, seduhan air kopi hitam panas atau teh panas yang baru mendidih dituangkan perlahan ke dalam gelas sehingga membentuk lapisan busa tebal di bagian atas dan memasak kuning telur secara alami.</p>

<h2>Peran Jeruk Nipis Menghilangkan Bau Amis</h2>
<p>Kunci kenikmatan Boh Manok Weng yang membuat banyak orang langsung jatuh cinta terletak pada sentuhan akhir berupa beberapa tetes perasan air <strong>jeruk nipis</strong> segar (<em>boh kuyuen</em>) atau sedikit bubuk kayu manis dan pala di beberapa kedai. Air jeruk nipis berfungsi efektif menetralkan aroma amis telur sekaligus memberikan kesegaran rasa asam-manis yang seimbang di lidah.</p>
<p>Ketika diseruput selagi hangat, perpaduan antara gurih lembut busa telur, manisnya gula, dan pahit aromatik kopi Aceh menghasilkan cita rasa yang kaya, mengenyangkan, dan memberi dorongan energi instan tanpa terasa berat.</p>

<h2>Menemukan Boh Manok Weng di Kabupaten Pidie</h2>
<p>Boh Manok Weng sangat mudah dijumpai di warung-warung kopi tradisional sepanjang jalan lintas Kota Sigli, Beureunuen, Grong-Grong, hingga kawasan dataran tinggi Tangse. Biasanya minuman ini dinikmati bersama kue basah tradisional Aceh seperti timphan atau kue adee. Harganya yang terjangkau dan penyajiannya yang cepat menjadikan minuman warisan kuliner Pidie ini tetap bertahan di tengah maraknya tren minuman kopi kekinian.</p>

<h2>Variasi Sajian Panas untuk Penikmat Non-Kopi</h2>
<p>Bagi pengunjung yang kurang terbiasa meminum kopi pekat, hampir semua warung kopi di Pidie menyediakan opsi penyeduhan Boh Manok Weng menggunakan teh hitam panas yang wangi atau susu hangat. Dengan teknik pengocokan yang sama, siapa pun tetap dapat merasakan kelembutan krim telur khas Tanah Pedir ini dengan nyaman. Kehadiran minuman tradisional ini juga menjadi daya tarik wisata kuliner malam yang hangat di berbagai sudut kota dan kecamatan di Kabupaten Pidie. Duduk santai bersama warga setempat sambil menikmati segelas Boh Manok Weng hangat adalah cara paling akrab untuk merasakan keramahan warung kopi khas Pidie serta kehangatan interaksi sosial masyarakatnya yang terbuka.</p>`,
			ENTitle:    "Boh Manok Weng of Pidie: Traditional Whipped Egg Coffee for Natural Stamina",
			ENSlug:     "boh-manok-weng-pidie-whipped-egg-coffee-stamina",
			ENSummary:  "Discover Boh Manok Weng, Pidie Regency's beloved traditional energy drink made from whipped free-range egg yolk, sugar, fresh lime, and hot Acehnese coffee or tea.",
			ENSEOTitle: "Boh Manok Weng of Pidie — Traditional Acehnese Beverage",
			ENSEODesc:  "Explore Boh Manok Weng in Pidie Regency, Aceh: how foamy whipped egg yolk, fresh lime juice, and bold Acehnese coffee create a comforting stamina drink.",
			ENBodyHTML: `<h2>A Warming Classic in Pidie Coffee Shops</h2>
<p>Traditional coffee shops (<em>keude kupi</em>) are the beating heart of social life across Pidie Regency. Alongside bold filtered Acehnese coffee and aromatic Tangse robusta, one classic local beverage has stood the test of time as a natural stamina booster: <strong>Boh Manok Weng</strong>. In Acehnese, <em>boh manok</em> means chicken egg and <em>weng</em> means to spin or whip.</p>
<p>Generations of farmers, travelers, and morning regulars across Pidie have relied on this comforting drink to warm the body and restore energy during cool dawns or late evenings after a long day's work.</p>

<h2>Crafting Velvety Foam from Simple Ingredients</h2>
<p>Though the ingredient list is minimal, authentic Boh Manok Weng depends on skillful whipping technique. Fresh free-range chicken or duck egg yolk is carefully separated from the white and placed into a tall glass with two to three spoons of granulated sugar.</p>
<p>Using a traditional hand whisk or tied coconut-rib beater, the yolk and sugar are spun rapidly until they expand into a pale golden, custard-like foam. Freshly brewed boiling black coffee—or hot tea for non-coffee drinkers—is then poured steadily over the whipped yolk, gently cooking it into a rich, velvety crema that rises generously to the top of the glass.</p>

<h2>Fresh Lime Juice for Balance and Aroma</h2>
<p>The secret that eliminates any raw egg aroma is a final squeeze of fresh local <strong>key lime</strong> (and occasionally a pinch of nutmeg or cinnamon). The bright citrus note balances the sweetness and rich coffee bitterness, creating a remarkably smooth, nourishing cup that feels satisfying without being overly heavy.</p>

<h2>Where to Taste Boh Manok Weng in Pidie</h2>
<p>Visitors can easily order Boh Manok Weng at traditional coffee stalls throughout Sigli, Beureunuen, Grong-Grong, and Tangse—often paired with traditional Acehnese pastries like <em>timphan</em> or <em>kue adee</em>. Affordable and freshly whisked to order, this beloved beverage proves that Pidie's culinary heritage remains as vibrant and welcoming as ever.</p>

<h2>Tea Variations for Non-Coffee Drinkers</h2>
<p>For travelers who prefer to avoid strong caffeine, nearly every traditional coffee stall in Pidie happily prepares Boh Manok Weng using freshly brewed hot black tea or spiced milk instead of coffee. Prepared with the exact same vigorous whipping technique and a squeeze of fresh lime, it offers a soothing, protein-rich treat anyone can enjoy. Whether sipped at dawn before exploring Pidie's countryside or late at night in lively Sigli coffee houses, Boh Manok Weng captures the warmth and resourcefulness of Acehnese café culture. Sitting alongside friendly locals over a steaming glass provides a memorable taste of everyday community life in Pidie Regency, proving how simple local ingredients can turn into an unforgettable regional specialty cherished by residents and travelers alike across Aceh. Trying at least one freshly whisked cup during your journey is traditional Acehnese coffee ritual in Tanah Pedir that warms both body and spirit. Sampling a cup at a morning market or evening café is an experience every visitor to Pidie Regency should savor during a morning walk or evening coffee stop in Sigli or Tangse.</p>`,
			SourceName: "PortalSatu.com & Steemit Kuliner Pidie",
			SourceType: "media",
			SourceURL:  "https://portalsatu.com/",
			SourceNote: "Referensi racikan tradisional Boh Manok Weng khas kedai kopi Kabupaten Pidie.",
		},
		{
			CategoryID:   3, // kuliner-khas
			Address:      "Kabupaten Pidie, Aceh",
			ScheduleDate: time.Date(2026, 12, 17, 1, 0, 0, 0, time.UTC), // 2026-12-17 08:00 WIB
			IDTitle:      "Kanji Caleue dan Kanji Lampoh Saka: Bubur Rempah Hangat Penuh Nostalgia di Pidie",
			IDSlug:       "kanji-caleue-kanji-lampoh-saka-bubur-rempah-pidie",
			IDSummary:    "Mengulas kelezatan Kanji Caleue dan Kanji Lampoh Saka khas Kabupaten Pidie, bubur beras berempah gurih yang menjadi sajian penghangat tubuh dan menu berbuka puasa.",
			IDSEOTitle:   "Kanji Caleue & Kanji Lampoh Saka: Kuliner Rempah Pidie",
			IDSEODesc:    "Cicipi kekayaan rasa Kanji Caleue dan Kanji Lampoh Saka khas Pidie, Aceh: bubur beras tradisional beraroma rempah Nusantara yang gurih dan menghangatkan.",
			IDBodyHTML: `<h2>Kehangatan Semangkuk Bubur Rempah Tanah Pedir</h2>
<p>Kabupaten Pidie memiliki kekayaan kuliner tradisional yang lezat sekaligus lekat dengan tradisi kebersamaan warga. Salah satu hidangan yang selalu dirindukan masyarakat Pidie, terutama saat bulan suci Ramadan maupun di musim penghujan, adalah <strong>Kanji Caleue</strong> serta varian terkenalnya dari kawasan <strong>Lampoh Saka</strong>.</p>
<p>Meskipun sekilas menyerupai bubur nasi pada umumnya, Kanji khas Pidie memiliki karakter yang jauh lebih kompleks. Hidangan ini dimasak dalam waktu lama menggunakan perpaduan rempah-rempah pilihan Aceh sehingga menghasilkan aroma wangi yang menggugah selera sejak pertama kali dihidangkan di atas meja.</p>

<h2>Racikan Rempah Nusantara dalam Kaldu Gurih</h2>
<p>Proses pembuatan Kanji Caleue diawali dengan memasak beras bersama air dalam belanga atau kuali besar hingga teksturnya pecah dan lembut. Keistimewaannya terletak pada bumbu rempah halus serta rempah utuh yang dimasukkan secara bertahap, antara lain:</p>
<ul>
<li><strong>Rempah aromatik:</strong> Kapulaga, cengkeh, kayu manis, jintan, adas manis, serai, dan daun pandan yang memberikan wangi khas.</li>
<li><strong>Bumbu dasar segar:</strong> Bawang merah, bawang putih, dan jahe untuk menghadirkan rasa hangat di tenggorokan.</li>
<li><strong>Pelengkap bergizi:</strong> Potongan daging sapi atau ayam, udang kering, santan kelapa secukupnya, serta wortel dan kentang agar kandungan gizinya lengkap.</li>
</ul>
<p>Semua bahan menyatu dalam kuah kental yang gurih, hangat, dan lembut di lambung, menjadikannya santapan nyaman bagi segala usia.</p>

<h2>Tradisi Berbagi Kanji di Bulan Ramadan</h2>
<p>Di gampong-gampong Kabupaten Pidie, kawasan Lampoh Saka dan Caleue telah lama dikenal dengan tradisi memasak bubur kanji secara gotong royong di meunasah atau masjid menjelang waktu berbuka puasa. Setelah matang, Kanji dibagikan secara gratis kepada warga sekitar dan musafir sebagai takjil pembuka puasa.</p>
<p>Tekstur bubur yang lembut serta kandungan jahe dan rempah-rempahnya sangat ideal untuk memulihkan kondisi pencernaan setelah berpuasa seharian, sekaligus menghangatkan tubuh di sore hari.</p>

<h2>Melestarikan Cita Rasa Autentik Lintas Generasi</h2>
<p>Kini, penikmat kuliner tidak harus menunggu bulan Ramadan untuk mencicipi kelezatan Kanji khas Pidie. Beberapa rumah makan tradisional dan pasar kuliner di kawasan Sigli dan Caleue tetap menyajikan bubur rempah ini sebagai menu sarapan maupun santapan sore yang menyehatkan, menjaga warisan rasa Tanah Pedir tetap hidup di tengah masyarakat.</p>

<h2>Pelengkap Sajian yang Menambah Kenikmatan Kanji</h2>
<p>Saat disajikan hangat dalam mangkuk, Kanji Caleue sering diberi taburan bawang goreng renyah, irisan daun seledri, serta kerupuk mulieng khas Beureunuen atau emping goreng di atasnya. Perpaduan tekstur bubur yang lembut dengan renyahnya kerupuk serta aroma rempah yang kuat membuat semangkuk Kanji menjadi hidangan lengkap yang mengenyangkan.</p>
<p>Di kawasan Caleue dan Lampoh Saka, proses memasak satu kuali besar kanji biasanya dimulai sejak siang hari sekitar pukul 14.00 WIB agar bumbu meresap sempurna sebelum dibagikan menjelang Magrib. Selain daging sapi atau ayam, beberapa dapur gampong juga menambahkan udang rebon kering dan potongan kelapa muda parut sangrai untuk memperkaya rasa kaldu. Warga biasanya membawa wadah rantang sendiri dari rumah saat antre pembagian takjil, sehingga mengurangi sampah kemasan sekali pakai. Pembagian kanji ini terbuka bagi siapa saja, baik penduduk gampong maupun pelintas jalan yang singgah menjelang waktu berbuka puasa. Bagi wisatawan kuliner yang berkunjung ke Kabupaten Pidie, mencicipi seporsi Kanji Caleue atau Kanji Lampoh Saka di pagi atau sore hari merupakan cara langsung mengenal tradisi dapur masyarakat lokal sekaligus menghangatkan tubuh di musim hujan.</p>`,
			ENTitle:    "Kanji Caleue and Kanji Lampoh Saka: Aromatic Spiced Porridge of Pidie",
			ENSlug:     "kanji-caleue-lampoh-saka-spiced-porridge-pidie",
			ENSummary:  "Discover Kanji Caleue and Kanji Lampoh Saka, Pidie Regency's comforting traditional rice porridge simmered with Acehnese spices and cherished during Ramadan.",
			ENSEOTitle: "Kanji Caleue & Lampoh Saka — Pidie Spiced Porridge",
			ENSEODesc:  "Explore Kanji Caleue and Kanji Lampoh Saka in Pidie Regency, Aceh: savory spiced rice porridge recipes, Ramadan sharing traditions, and local flavors.",
			ENBodyHTML: `<h2>A Fragrant Bowl of Comfort from Tanah Pedir</h2>
<p>Pidie Regency's culinary repertoire is deeply intertwined with community hospitality and wholesome nourishment. Among the dishes most fondly remembered by locals—especially during Ramadan evenings and rainy seasons—is <strong>Kanji Caleue</strong>, alongside the famed variation from <strong>Lampoh Saka</strong>.</p>
<p>Though similar in base to plain rice porridge, Pidie's traditional <em>kanji</em> delivers far richer complexity. Slow-simmered with aromatic Acehnese spices, a single bowl fills the air with warmth before the first spoonful is even tasted.</p>

<h2>Simmered with Nusantara Spices and Savory Broth</h2>
<p>Preparing Kanji Caleue begins by simmering washed rice in a large pot until the grains soften into a silky consistency. Cooks then infuse the porridge with layered aromatics and nourishing ingredients:</p>
<ul>
<li><strong>Whole warming spices:</strong> Cardamom, cloves, cinnamon, cumin, fennel, lemongrass, and pandan leaf create its signature fragrance.</li>
<li><strong>Fresh aromatics:</strong> Shallots, garlic, and ginger add gentle warmth and depth.</li>
<li><strong>Hearty additions:</strong> Diced beef or chicken, dried shrimp, rich coconut milk, and finely chopped carrots or potatoes make it balanced and deeply satisfying.</li>
</ul>
<p>Everything melds into a velvety, savory porridge that is gentle on the stomach and comforting for guests of all ages.</p>

<h2>Ramadan Sharing Traditions in Pidie Villages</h2>
<p>Across communities in Caleue and Lampoh Saka, cooking giant cauldrons of <em>kanji</em> together at local <em>meunasah</em> prayer halls before sunset is a cherished Ramadan custom. Freshly cooked portions are shared freely with neighbors and travelers to break the fast—providing immediate warmth and gentle digestive comfort after a full day of fasting.</p>

<h2>Enjoying Pidie's Spiced Porridge Year-Round</h2>
<p>Today, visitors do not have to wait for Ramadan to sample this dish. Local eateries and morning markets around Sigli and Caleue continue serving Kanji Caleue as a wholesome breakfast or afternoon favorite, preserving Tanah Pedir's authentic flavors.</p>

<h2>Classic Toppings and Serving Style</h2>
<p>Served piping hot in deep bowls, Kanji Caleue is traditionally finished with a generous scatter of crispy fried shallots, fresh chopped celery leaves, and crunchy Beureunuen melinjo crackers on top. The contrast between silky spiced porridge and crisp toppings makes each spoonful deeply comforting—whether enjoyed as an energizing morning meal or a soothing evening dish on rainy Pidie days. Sampling a warm bowl in Sigli or Caleue offers travelers an authentic taste of Acehnese hospitality and centuries-old spice craftsmanship. Locals also value its natural ginger and cardamom blend for soothing digestion, boosting warmth in cooler highland weather, and nourishing guests of every generation. Passed down faithfully by village cooks across Caleue and Lampoh Saka, this aromatic porridge continues uniting families and travelers around a simple, deeply flavorful bowl that reflects Pidie's rich culinary heritage and generous spirit—reminding everyone how comforting traditional Acehnese food can be, whether enjoyed at a quiet dawn market in Sigli or shared warmly with neighbors during Ramadan evenings, bringing comfort, nourishment, and community spirit to every table across Sigli, Caleue, and Lampoh Saka throughout the year, offering a nourishing taste of Pidie's spice-rich culinary heritage to locals and visitors alike, making it a comforting highlighting Pidie's gastronomy for every visitor exploring Sigli and surrounding villages.</p>`,
			SourceName: "Steemit Kuliner Aceh — Kanji Lampoh Saka & Caleue Pidie",
			SourceType: "media",
			SourceURL:  "https://steemit.com/",
			SourceNote: "Referensi kuliner bubur rempah Kanji Caleue dan Kanji Lampoh Saka khas Kabupaten Pidie.",
		},
		{
			CategoryID:   3, // kuliner-khas
			Address:      "Kawasan Simpang Lhee, Kabupaten Pidie, Aceh",
			ScheduleDate: time.Date(2026, 12, 20, 1, 0, 0, 0, time.UTC), // 2026-12-20 08:00 WIB
			IDTitle:      "Leumang Simpang Lhee Pidie: Harum Ketan Bakar Bambu yang Pulen dan Legit",
			IDSlug:       "leumang-simpang-lhee-pidie-ketan-bakar-bambu",
			IDSummary:    "Menelusuri tradisi pembuatan Leumang di kawasan Simpang Lhee, Kabupaten Pidie, perpaduan beras ketan dan santan kental yang dibakar perlahan di dalam ruas bambu.",
			IDSEOTitle:   "Leumang Simpang Lhee Pidie: Kuliner Tradisional Ketan Bambu",
			IDSEODesc:    "Nikmati kelezatan Leumang Simpang Lhee khas Kabupaten Pidie, Aceh: proses pembakaran ketan santan dalam bambu beraroma daun pisang yang legit dan gurih.",
			IDBodyHTML: `<h2>Jejak Kuliner Klasik di Kawasan Simpang Lhee</h2>
<p>Di antara deretan kuliner tradisional khas Aceh yang bertahan dengan teknik pengolahan autentik, <strong>Leumang Simpang Lhee</strong> di Kabupaten Pidie menempati posisi tersendiri di hati pencinta jajanan tradisional. Kawasan Simpang Lhee sejak lama dikenal memiliki perajin lemang berpengalaman yang menjaga kualitas rasa, kepulenan tekstur ketan, serta aroma bakaran kayu yang khas.</p>
<p>Bagi masyarakat Pidie, leumang menjadi sajian wajib pada momen spesial seperti kenduri keluarga, perayaan Maulid Nabi, penyambutan bulan Ramadan, hingga buah tangan bagi kerabat yang berkunjung dari luar daerah.</p>

<h2>Proses Pembuatan Tradisional yang Penuh Kesabaran</h2>
<p>Keistimewaan Leumang Simpang Lhee terletak pada kesabaran dan ketelitian selama proses pembuatannya. Bahan dasarnya terdiri dari beras ketan putih pilihan (atau sesekali ketan hitam) yang dicuci bersih dan direndam, lalu dicampur dengan santan kelapa segar yang kental serta sedikit garam untuk memunculkan rasa gurih alami.</p>
<p>Sebelum adonan ketan dimasukkan, bagian dalam ruas bambu muda dilapisi terlebih dahulu dengan gulungan daun pisang muda yang bersih. Lapisan daun pisang ini berfungsi ganda: mencegah ketan menempel pada dinding bambu sekaligus memberikan aroma wangi alami ketika terkena panas api. Ruas-ruas bambu yang telah terisi kemudian disusun miring di atas bara api kayu bakar dan diputar secara berkala selama tiga hingga empat jam agar matang merata tanpa gosong.</p>

<h2>Perpaduan Rasa Gurih dan Cara Menikmatinya</h2>
<p>Ketika bambu dibelah, keluarlah gulungan ketan lembut terbungkus daun pisang dengan bagian luar sedikit berkerak gurih dan bagian dalam yang pulen serta berminyak santan. Leumang Simpang Lhee paling nikmat disantap selagi hangat bersama beragam pelengkap tradisional:</p>
<ul>
<li><strong>Selai serikaya atau tape ketan hitam:</strong> Pilihan favorit bagi pencinta perpaduan rasa manis legit dan gurih santan.</li>
<li><strong>Rendang atau gulai daging Aceh:</strong> Cocok disantap sebagai menu makan berat yang mengenyangkan dengan cita rasa rempah kuat.</li>
</ul>

<h2>Warisan Kuliner Jalan Lintas yang Selalu Dicari</h2>
<p>Keberadaan para penjual leumang di kawasan Simpang Lhee menjadi pengingat bahwa teknik memasak tradisional dengan bambu dan kayu bakar tetap memiliki keajaiban rasa yang tidak bisa digantikan oleh peralatan dapur modern. Bagi siapa pun yang melintas di Kabupaten Pidie, mencicipi hangatnya Leumang Simpang Lhee adalah pengalaman kuliner yang sayang untuk dilewatkan.</p>

<h2>Tips Memilih dan Menyimpan Leumang untuk Oleh-Oleh</h2>
<p>Jika ingin membawa Leumang Simpang Lhee sebagai oleh-oleh perjalanan, pilihlah ruas bambu yang baru matang dan masih terbungkus daun pisang secara utuh agar kesegarannya terjaga. Dalam kondisi utuh terbungkus bambu, leumang dapat bertahan hingga dua hari di suhu ruang, dan bisa dikukus kembali sebentar sebelum disajikan agar tekstur ketannya kembali lembut dan harum.</p>
<p>Para perajin di Simpang Lhee biasanya memilih bambu muda jenis <em>buloh</em> yang beruas panjang dan berdinding tipis agar panas bara kayu merambat merata tanpa membuat lapisan luar ketan terlalu tebal berkerak. Satu ruas bambu umumnya dipotong sepanjang 40 hingga 50 sentimeter dan dapat dibagi menjadi delapan sampai sepuluh potong sajian keluarga. Sebelum dipanggang, batang bambu disandarkan pada rak besi panjang berjarak sekitar tiga puluh sentimeter dari bara kayu agar suhunya stabil. Pemanggangan umumnya berlangsung sejak pagi hari agar lemang hangat siap dibeli pelintas jalan mulai pukul 10.00 WIB. Sentra pembuat leumang di Simpang Lhee terus menopang ekonomi kuliner keluarga secara turun-temurun di Kabupaten Pidie, terutama saat permintaan meningkat menjelang Ramadan, Idulfitri, dan musim kenduri.</p>`,
			ENTitle:    "Leumang Simpang Lhee Pidie: Fragrant Bamboo-Roasted Glutinous Rice",
			ENSlug:     "leumang-simpang-lhee-pidie-bamboo-roasted-glutinous-rice",
			ENSummary:  "Discover Leumang Simpang Lhee in Pidie Regency—creamy coconut-infused glutinous rice slow-roasted inside banana-leaf-lined bamboo tubes over wood embers.",
			ENSEOTitle: "Leumang Simpang Lhee Pidie — Traditional Acehnese Glutinous Rice",
			ENSEODesc:  "Explore Leumang Simpang Lhee in Pidie Regency, Aceh: traditional bamboo-tube roasting craft, rich coconut flavor, and authentic pairings.",
			ENBodyHTML: `<h2>A Timeless Culinary Craft in Simpang Lhee</h2>
<p>Among Pidie Regency's time-honored traditional delicacies, <strong>Leumang Simpang Lhee</strong> stands out for its dedication to authentic wood-fire preparation. Local makers in the Simpang Lhee area have long been admired for producing bamboo-roasted glutinous rice with an irresistibly tender texture and rich coconut aroma.</p>
<p>For Pidie residents, <em>leumang</em> is more than a simple snack—it is a prized centerpiece for family feasts, Maulid celebrations, pre-Ramadan gatherings, and thoughtful gifts for visiting relatives from afar.</p>

<h2>Slow-Roasted Patience Inside Bamboo Tubes</h2>
<p>Authentic Leumang Simpang Lhee requires skill and unhurried care. Premium white glutinous rice is rinsed and soaked, then combined with thick fresh coconut milk and a pinch of salt. Each young bamboo segment is carefully lined inside with fresh banana leaves, which prevent sticking while infusing the rice with a subtle herbal fragrance.</p>
<p>Once filled, the bamboo tubes are propped at an angle beside glowing wood embers and rotated steadily for three to four hours so the rice cooks evenly into a creamy, cohesive cylinder without scorching.</p>

<h2>Rich Flavor and Traditional Pairings</h2>
<p>Splitting open the charred bamboo reveals a steaming roll of glossy glutinous rice wrapped in emerald banana leaf, lightly toasted on the outside and rich with coconut cream within. Served warm, Leumang Simpang Lhee pairs wonderfully with two classic styles:</p>
<ul>
<li><strong>Sweet pairings:</strong> Serve alongside traditional Acehnese <em>serikaya</em> egg custard jam or sweet fermented black sticky rice (<em>tapai</em>).</li>
<li><strong>Savory pairings:</strong> Enjoy with spiced beef rendang or rich Acehnese curries for a hearty, deeply satisfying meal.</li>
</ul>

<h2>An Unforgettable Roadside Stop in Pidie</h2>
<p>Roadside stalls in Simpang Lhee prove that traditional bamboo roasting delivers a depth of flavor modern ovens simply cannot replicate—making it a must-try culinary stop when traveling through Pidie Regency.</p>

<h2>Tips for Buying and Storing Leumang as a Travel Gift</h2>
<p>Travelers wishing to bring Leumang Simpang Lhee home as a souvenir should select freshly roasted bamboo tubes that remain tightly sealed with their inner banana-leaf lining. Kept intact inside the bamboo, the glutinous rice stays fresh for up to two days at room temperature and can be lightly steamed before serving to restore its creamy texture and toasted aroma. Supporting these family-run roadside stalls in Simpang Lhee helps preserve an artisanal Acehnese culinary craft passed down for generations across Pidie Regency. The unmistakable fragrance of wood-fire smoke and rich coconut cream continues drawing travelers back whenever they pass through Pidie, turning a humble bamboo-roasted rice cake into an enduring symbol of local craftsmanship and Acehnese hospitality—one that families proudly share during festive gatherings, holiday visits, and weekend journeys across the northern coast of Aceh, keeping Tanah Pedir's traditional snacks thriving in modern times and delighting every visitor who stops by along the highway through Pidie Regency, ensuring this wood-fired delicacy endures for future generations, offering travelers an authentic taste of wood-fired Acehnese glutinous rice craftsmanship at its very finest, preserving traditional wood-fire roasting techniques in Pidie Regency for future generations of food lovers across Aceh, Indonesia, and all of Southeast Asia today.</p>`,
			SourceName: "Steemit Kuliner Tradisional Pidie — Leumang Simpang Lhee",
			SourceType: "media",
			SourceURL:  "https://steemit.com/",
			SourceNote: "Referensi kuliner Leumang Simpang Lhee khas Kabupaten Pidie, Aceh.",
		},
		{
			CategoryID:   3, // kuliner-khas
			Address:      "Kabupaten Pidie, Aceh",
			ScheduleDate: time.Date(2026, 12, 23, 1, 0, 0, 0, time.UTC), // 2026-12-23 08:00 WIB
			IDTitle:      "Kuah Beulangong Khas Pidie: Gulai Daging Rempah Simbol Gotong Royong Masyarakat Aceh",
			IDSlug:       "kuah-beulangong-khas-pidie-gulai-daging-gotong-royong",
			IDSummary:    "Mengenal Kuah Beulangong sebagai hidangan kebanggaan masyarakat Kabupaten Pidie yang dimasak bersama dalam belanga besar pada acara kenduri, Maulid, dan hari besar Islam.",
			IDSEOTitle:   "Kuah Beulangong Khas Pidie: Kuliner Kenduri & Tradisi Aceh",
			IDSEODesc:    "Pelajari rahasia kelezatan Kuah Beulangong khas Kabupaten Pidie: racikan bumbu u neulheu, nangka muda atau pisang kepok, serta tradisi memasak gotong royong.",
			IDBodyHTML: `<h2>Hidangan Raja di Setiap Perhelatan Adat Pidie</h2>
<p>Tidak ada perhelatan besar di gampong-gampong Kabupaten Pidie yang terasa lengkap tanpa kehadiran kepulan asap dan aroma rempah menyengat dari <strong>Kuah Beulangong</strong>. Nama hidangan ini secara harfiah berarti "kuah belanga", merujuk pada kuali besi atau belanga berukuran raksasa yang digunakan untuk memasak puluhan kilogram daging sapi atau daging kambing sekaligus.</p>
<p>Kuah Beulangong adalah simbol paling nyata dari budaya gotong royong masyarakat Pidie. Biasanya para kaum bapak dan pemuda gampong berkumpul sejak pagi hari di halaman meunasah atau rumah tuan rumah kenduri untuk memotong daging, meracik bumbu, dan mengaduk belanga besar secara bergantian sambil bercengkerama akrab.</p>

<h2>Rahasia Rempah dan Kombinasi Nangka Muda atau Pisang Kepok</h2>
<p>Cita rasa Kuah Beulangong khas Pidie terkenal sangat kaya, gurih, dan hangat oleh rempah, namun tetap ringan karena umumnya tidak menggunakan santan kental yang berlebihan sebagaimana gulai biasa. Rahasia kelezatannya terletak pada dua elemen utama:</p>
<ul>
<li><strong>Bumbu <em>u neulheu</em> dan rempah gongseng:</strong> Kelapa gongseng yang ditumbuk halus hingga mengeluarkan minyak alami dipadukan dengan ketumbar gongseng, jintan, adas manis, kapulaga, cengkeh, kayu manis, cabai kering, kunyit, dan jahe.</li>
<li><strong>Isian nabati penyerap kaldu:</strong> Masyarakat Pidie secara tradisional menambahkan potongan <strong>nangka muda</strong> (<em>boh panah</em>) atau <strong>pisang kepok muda</strong> (<em>pisang abee</em>) yang menyerap sari pati kaldu daging dan rempah dengan sempurna.</li>
</ul>

<h2>Filosofi Kebersamaan dalam Satu Belanga</h2>
<p>Proses memasak Kuah Beulangong di atas tungku kayu bakar memerlukan waktu berjam-jam hingga daging empuk dan bumbu meresap sempurna. Selama proses itulah warga saling bertukar cerita, mempererat persaudaraan, dan bekerja tanpa pamrih demi menyukseskan acara Maulid Nabi, khanduri blang, maupun pesta pernikahan.</p>
<p>Saat matang, Kuah Beulangong disajikan bersama nasi putih hangat dan sambal khas Aceh, dibagikan merata kepada seluruh tamu undangan maupun warga yang kurang mampu di gampong sebagai wujud kepedulian sosial.</p>

<h2>Menikmati Kuah Beulangong di Luar Musim Kenduri</h2>
<p>Walaupun berakar dari tradisi kenduri gampong, kini wisatawan tetap bisa mencicipi kelezatan Kuah Beulangong kapan saja di sejumlah rumah makan khas Aceh di Kota Sigli dan Beureunuen, sehingga siapa pun dapat merasakan kehangatan tradisi kuliner kebanggaan Kabupaten Pidie ini.</p>

<h2>Perbedaan Kuah Beulangong Pidie dengan Gulai Daerah Lain</h2>
<p>Dibandingkan gulai daging di wilayah lain yang mengandalkan kuah santan kental, Kuah Beulangong khas Pidie menonjolkan kekayaan rempah kering dan kelapa gongseng yang menghasilkan kuah berwarna cokelat kemerahan pekat dengan aroma khas. Sensasi hangat lada, cengkeh, dan kapulaga berpadu dengan lembutnya daging serta manis alami nangka muda.</p>
<p>Dalam satu belanga besi berdiameter lebih dari satu meter, juru masak gampong biasanya mengolah 30 hingga 50 kilogram daging sapi atau kambing untuk melayani ratusan warga dan tamu undangan. Pengadukan dilakukan memakai dayung kayu panjang agar daging di dasar kuali tidak hangus dan sari pati buah nangka muda tercampur merata ke seluruh kuah. Kayu bakar yang dipilih umumnya berasal dari kayu keras kering seperti rambutan atau pohon kelapa agar nyala apinya tahan lama dan tidak terlalu berasap. Biasanya, juru masak menambahkan sedikit air secara bertahap jika kuah mulai mengental sebelum daging benar-benar empuk. Hidangan ini mencerminkan kemahiran juru masak tradisional Pidie dalam menyeimbangkan puluhan jenis rempah Nusantara menjadi satu sajian kenduri yang terus diwariskan dari generasi ke generasi di Tanah Pedir.</p>`,
			ENTitle:    "Kuah Beulangong of Pidie: Spiced Feast Curry Symbolizing Community Unity",
			ENSlug:     "kuah-beulangong-pidie-spiced-feast-curry-unity",
			ENSummary:  "Explore Kuah Beulangong, Pidie Regency's iconic communal beef or goat curry slow-cooked in giant iron cauldrons for village feasts, Maulid, and religious gatherings.",
			ENSEOTitle: "Kuah Beulangong of Pidie — Acehnese Communal Feast Curry",
			ENSEODesc:  "Discover the recipe and spirit behind Kuah Beulangong in Pidie Regency, Aceh: roasted coconut paste, young jackfruit, and collective village cooking.",
			ENBodyHTML: `<h2>The Centerpiece of Every Pidie Village Feast</h2>
<p>No major village gathering in Pidie Regency feels complete without the rich aroma of spices rising from giant iron cauldrons of <strong>Kuah Beulangong</strong>. Literally meaning "cauldron curry," the dish takes its name from the massive pots used to slow-cook tens of kilograms of beef or goat meat at once.</p>
<p>Kuah Beulangong is a living monument to Pidie's spirit of mutual cooperation. From early morning, men and youth gather outside the village <em>meunasah</em> or host home to prepare meat, grind spices, and take turns stirring the bubbling cauldron over wood fires in warm camaraderie.</p>

<h2>Roasted Coconut Paste and Young Jackfruit</h2>
<p>Pidie's Kuah Beulangong delivers bold warmth without relying on heavy coconut milk. Its signature depth comes from two traditional culinary secrets:</p>
<ul>
<li><strong><em>U neulheu</em> and toasted spices:</strong> Toasted grated coconut ground into a fragrant oil-rich paste is blended with roasted coriander, cumin, fennel, cardamom, cloves, cinnamon, dried chilies, turmeric, and ginger.</li>
<li><strong>Broth-absorbing produce:</strong> Chunks of <strong>young jackfruit</strong> or firm green plantains are simmered alongside the meat, soaking up the savory spiced broth until meltingly tender.</li>
</ul>

<h2>Brotherhood Simmered Over Wood Fires</h2>
<p>Slow-cooking over open wood flames takes several hours, giving neighbors time to converse and strengthen community bonds ahead of Maulid celebrations, harvest thanksgivings, and weddings. Once ready, generous portions are shared warmly with guests, neighbors, and families in need across the village.</p>

<h2>Tasting Kuah Beulangong in Sigli and Beureunuen</h2>
<p>While rooted in village feasts, visitors can also enjoy authentic Kuah Beulangong year-round at traditional Acehnese restaurants in Sigli and Beureunuen—offering everyone a taste of Pidie's proudest communal dish.</p>

<h2>What Sets Pidie's Kuah Beulangong Apart</h2>
<p>Compared to coconut-milk-heavy meat curries elsewhere in Indonesia, Pidie's Kuah Beulangong stands out for its dark reddish-brown, spice-dense broth thickened naturally with toasted coconut paste. The warming notes of black pepper, cloves, and cardamom balance tender slow-braised meat and mildly sweet young jackfruit—creating a deeply aromatic dish that pairs effortlessly with steamed white rice. For food lovers visiting Pidie, sharing a plate of Kuah Beulangong is an unforgettable introduction to Acehnese feast culture and communal warmth. It also showcases the mastery of traditional Pidie cooks who balance dozens of Indonesian spices into a single harmonious, deeply comforting cauldron dish that turns every gathering into a cherished memory of Acehnese generosity and culinary pride, reminding guests how food brings entire villages together in gratitude and brotherhood—an experience every traveler seeking authentic Acehnese cuisine should savor firsthand when exploring Sigli and Beureunuen, where heritage recipes live on in every steaming bowl served generously to locals and visitors alike, turning every shared meal into an unforgettable celebration of Acehnese spice mastery, community solidarity, and heartfelt hospitality in Pidie Regency, leaving guests with unforgettable flavors, lasting friendships, and a deep appreciation for Pidie Regency's communal feast traditions and culinary artistry, making every shared cauldron meal a memorable celebration of Acehnese heritage, hospitality, and regional culinary pride that every visitor to Pidie should experience firsthand when visiting Tanah Pedir and its welcoming communities across Pidie Regency.</p>`,
			SourceName: "Kompasiana Kuliner Aceh — Kuah Beulangong Pidie",
			SourceType: "media",
			SourceURL:  "https://www.kompasiana.com/",
			SourceNote: "Referensi kuliner Kuah Beulangong, bumbu u neulheu, dan tradisi gotong royong di Pidie.",
		},
		{
			CategoryID:   3, // kuliner-khas
			Address:      "Kabupaten Pidie, Aceh",
			ScheduleDate: time.Date(2026, 12, 26, 1, 0, 0, 0, time.UTC), // 2026-12-26 08:00 WIB
			IDTitle:      "Sie Reuboh dan Kuah Pliek U: Duo Kuliner Warisan Leluhur yang Menggugah Selera di Pidie",
			IDSlug:       "sie-reuboh-kuah-pliek-u-kuliner-warisan-pidie",
			IDSummary:    "Mengenal keunikan Sie Reuboh (daging rebus cuka Aceh dalam periuk tanah) serta Kuah Pliek U (gulai sayur berbahan ampas kelapa fermentasi) sebagai kuliner klasik masyarakat Pidie.",
			IDSEOTitle:   "Sie Reuboh & Kuah Pliek U Khas Pidie: Kuliner Klasik Aceh",
			IDSEODesc:    "Jelajahi cita rasa unik Sie Reuboh dan Kuah Pliek U di Kabupaten Pidie, Aceh: teknik pengawetan daging alami dengan cuka enau serta gulai sayur kaya serat.",
			IDBodyHTML: `<h2>Kearifan Teknologi Pangan dalam Kuliner Tradisional Aceh</h2>
<p>Jauh sebelum lemari pendingin ditemukan, masyarakat Aceh, termasuk para perantau dan pejuang dari Kabupaten Pidie, telah mewarisi teknik pengolahan makanan yang cerdas agar tahan lama sekaligus nikmat disantap. Wujud paling terkenal dari tradisi kuliner tersebut adalah <strong>Sie Reuboh</strong>, yang sering bersanding di meja makan keluarga Pidie bersama hidangan sayur <strong>Kuah Pliek U</strong>.</p>
<p>Kedua hidangan ini mencerminkan kekayaan cita rasa masakan rumahan Aceh: perpaduan rasa asam segar, pedas cabai, gurih lemak daging, serta aroma khas fermentasi kelapa yang sulit ditemukan di daerah lain di Indonesia.</p>

<h2>Sie Reuboh: Daging Rebus Cuka Enau dalam Periuk Tanah</h2>
<p>Secara harfiah, <em>Sie Reuboh</em> berarti "daging rebus". Hidangan ini dibuat dari potongan daging sapi atau kerbau yang dicampur bagian lemaknya, kemudian direbus perlahan di dalam periuk tanah liat (<em>beulangong tanoh</em>) bersama bawang putih, kunyit, cabai rawit, cabai merah, garam, serta <strong>cuka ie jok</strong> (cuka alami dari nira aren).</p>
<p>Penggunaan cuka enau dan kadar garam yang pas berfungsi sebagai pengawet alami sehingga Sie Reuboh mampu bertahan hingga berminggu-minggu pada suhu ruang dan semakin nikmat ketika dipanaskan kembali. Tak heran bila Sie Reuboh dahulu menjadi bekal andalan masyarakat Pidie saat menempuh perjalanan jauh maupun merantau ke luar daerah.</p>

<h2>Kuah Pliek U: Sayur Penuh Serat Berbahan Pliek U</h2>
<p>Jika Sie Reuboh menghadirkan sensasi asam-gurih daging, maka <strong>Kuah Pliek U</strong> adalah penyeimbang yang kaya serat nabati. Bahan utamanya adalah <em>pliek u</em> (patarana), yaitu ampas daging kelapa parut yang telah difermentasi dan diperas minyaknya, lalu dijemur hingga kering.</p>
<p>Pliek u dihaluskan bersama rempah-rempah seperti ketumbar, kunyit, jahe, bawang merah, dan daun jeruk purut (<em>on kruet</em>), lalu dimasak dengan aneka sayuran lokal seperti daun dan buah melinjo, kacang panjang, nangka muda, jantung pisang, serta udang kecil. Perpaduan rasa gurih fermentasi kelapa dan segarnya sayuran menjadikan Kuah Pliek U sangat digemari sebagai menu makan siang keluarga.</p>

<h2>Sajian Wajib di Meja Makan Tradisional Pidie</h2>
<p>Menyantap nasi putih hangat dengan sepotong Sie Reuboh yang gurih asam serta siraman Kuah Pliek U adalah pengalaman kuliner yang merangkum sejarah dan kejeniusan dapur tradisional Kabupaten Pidie. Biasanya, sajian ini dilengkapi pula dengan ikan asin goreng atau kerupuk mulieng khas Beureunuen untuk menambah tekstur renyah. Hingga kini, kedua menu klasik ini tetap menjadi primadona di rumah-rumah makan tradisional Aceh di Kota Sigli dan sekitarnya.</p>

<h2>Menghidupkan Kembali Warisan Rasa Dapur Aceh</h2>
<p>Keberadaan Sie Reuboh dan Kuah Pliek U di tengah maraknya makanan cepat saji membuktikan bahwa kekayaan rempah alami Nusantara selalu memiliki tempat istimewa. Bagi para perantau asal Pidie, kedua hidangan ini sering dikemas rapi dalam wadah tertutup untuk dibawa kembali ke perantauan sebagai pengobat rindu kampung halaman.</p>
<p>Di rumah tangga tradisional Pidie, Sie Reuboh yang telah membeku lemaknya di permukaan periuk tanah liat cukup dipanaskan kembali di atas api kecil sebelum disantap, sehingga cita rasa cuka enau dan kunyitnya terasa makin pekat. Sementara itu, bahan baku <em>pliek u</em> siap masak mudah ditemukan di pasar tradisional Kota Sigli dan Pasar Beureunuen bagi pengunjung yang ingin mencoba memasak Kuah Pliek U di dapur rumah bersama nasi putih hangat dan kerupuk mulieng.</p>`,
			ENTitle:    "Sie Reuboh and Kuah Pliek U: Ancestral Flavors of Pidie's Kitchen",
			ENSlug:     "sie-reuboh-kuah-pliek-u-ancestral-flavors-pidie",
			ENSummary:  "Explore two iconic Acehnese dishes cherished in Pidie Regency: Sie Reuboh (clay-pot vinegar-braised beef) and Kuah Pliek U (fermented coconut vegetable curry).",
			ENSEOTitle: "Sie Reuboh & Kuah Pliek U — Classic Pidie Acehnese Cuisine",
			ENSEODesc:  "Learn about Sie Reuboh and Kuah Pliek U in Pidie Regency, Aceh: traditional natural meat preservation with palm vinegar and fiber-rich fermented coconut curry.",
			ENBodyHTML: `<h2>Traditional Food Science in Pidie's Heritage Kitchen</h2>
<p>Long before modern refrigeration existed, Acehnese households and travelers from Pidie Regency mastered natural culinary preservation techniques that delivered bold, lasting flavor. The finest example of that ingenuity is <strong>Sie Reuboh</strong>, frequently served alongside Aceh's beloved vegetable medley, <strong>Kuah Pliek U</strong>.</p>
<p>Together, these two dishes capture the soul of Pidie home cooking: bright tanginess, gentle chili heat, rich braised meat, and the unmistakable earthy depth of fermented coconut rarely found anywhere else in Indonesia.</p>

<h2>Sie Reuboh: Clay-Pot Vinegar-Braised Beef</h2>
<p>Meaning "boiled meat," <em>Sie Reuboh</em> combines tender beef cuts and flavorful fat with garlic, turmeric, chilies, salt, and natural <strong>palm vinegar</strong> (<em>cuka ie jok</em>) simmered slowly inside an unglazed clay pot (<em>beulangong tanoh</em>). The natural acidity and balanced salt preserve the meat safely at room temperature for weeks, intensifying in richness each time it is reheated—making it an ideal travel provision for Pidie merchants of the past.</p>

<h2>Kuah Pliek U: Fermented Coconut Vegetable Curry</h2>
<p>Balancing Sie Reuboh's richness, <strong>Kuah Pliek U</strong> celebrates wholesome local produce. Its star ingredient, <em>pliek u</em>, is sun-dried fermented coconut pulp ground with coriander, turmeric, ginger, shallots, and kaffir lime leaves. Simmered with melinjo leaves and pods, yardlong beans, young jackfruit, banana blossoms, and small shrimp, it creates a deeply savory, fiber-rich curry loved for midday family meals.</p>

<h2>A Classic Pairing Across Pidie</h2>
<p>Steaming white rice topped with tangy Sie Reuboh and ladles of Kuah Pliek U—often accompanied by crisp Beureunuen melinjo crackers—remains one of the most authentic dining experiences in Sigli and across Pidie Regency.</p>

<h2>Preserving Acehnese Home Cooking for Future Generations</h2>
<p>Even amid the rise of modern fast food, Sie Reuboh and Kuah Pliek U remain treasured staples in Pidie households and local restaurants. For Pidie natives living outside Aceh, sealed jars of home-cooked Sie Reuboh and dried <em>pliek u</em> are among the most cherished flavors carried back from family visits—keeping ancestral culinary heritage alive wherever they go. Sampling both dishes together offers travelers a genuine taste of Pidie's resourcefulness, spice mastery, and enduring family traditions. Visitors strolling through traditional markets in Sigli or Beureunuen can even purchase freshly prepared dried <em>pliek u</em> to recreate this classic Acehnese curry in their own kitchens, bringing home a fragrant piece of Tanah Pedir's living gastronomic legacy that has nourished Acehnese families for countless generations and continues delighting adventurous food lovers for countless generations and continues delighting adventurous food lovers across Indonesia, proving why Pidie remains an essential destination for authentic heritage cuisine—preserving ancestral food science, bold local spices, and comforting family recipes that connect Pidie's past with its vibrant culinary present, inviting travelers to experience centuries of Acehnese spice mastery, natural preservation wisdom, and warm family dining traditions in every satisfying bite—making Sigli and Beureunuen essential culinary stops for anyone exploring Aceh's authentic regional flavors, where time-honored recipes continue uniting families around warm, deeply satisfying meals passed down faithfully across Pidie Regency's kitchens for generations of Acehnese families and curious culinary travelers visiting Aceh.</p>`,
			SourceName: "Telkomsel Jelajah Kuliner Aceh & Dokumentasi Kuliner Pidie",
			SourceType: "media",
			SourceURL:  "https://www.telkomsel.com/",
			SourceNote: "Referensi resep tradisional Sie Reuboh dan Kuah Pliek U khas Aceh dan Pidie.",
		},
	}
}
