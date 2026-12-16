package site

type Profile struct {
	SiteName    string
	SiteURL     string
	Title       string
	Description string
	RealName    string
	GitHubName  string
	Role        string
	Location    string
	Since       string
	Avatar      string
	GitHubURL   string
	BlogURL     string
	Contact     string
	Highlights  []string
	Stats       []Stat
}

type Stat struct {
	Value string
	Label string
}

type Project struct {
	Name     string
	Language string
	Summary  string
	URL      string
	Stars    string
	Kind     string
}

type BlogPost struct {
	Title    string
	URL      string
	Category string
	Date     string
}

type BlogCategory struct {
	Name string
	URL  string
}

type Tool struct {
	Name   string
	Detail string
	Repo   string
}

type PageData struct {
	Profile    Profile
	Projects   []Project
	Tools      []Tool
	BlogPosts  []BlogPost
	Categories []BlogCategory
}

var profile = Profile{
	SiteName:    "Hasan IT",
	Title:       "Hasan IT - Fullstack Developer & IT Generalist",
	Description: "Hasan IT - Fullstack Developer & IT Generalist di Bogor. Portofolio, perkakas akses jarak jauh, dan 60+ proyek open source.",
	RealName:    "Hasan Basri",
	GitHubName:  "CreatorB",
	Role:        "Fullstack Developer & IT Generalist",
	Location:    "Bogor, Indonesia",
	Since:       "2014",
	Avatar:      "https://avatars.githubusercontent.com/u/6529730?v=4",
	GitHubURL:   "https://github.com/CreatorB",
	BlogURL:     "https://creatorbe.github.io",
	Contact:     "https://creatorbe.github.io/contact/",
	Highlights: []string{
		"Membangun web, aplikasi Android, sampai perkakas sistem yang dipakai sendiri di jaringan rumah.",
		"Banyak yang dikerjakan dengan satu orang: dari server, jaringan, sampai basis data.",
		"Kode dibuka di GitHub supaya orang lain bisa belajar, memakai, dan mengembangkannya.",
	},
	Stats: []Stat{
		{Value: "64", Label: "repo publik"},
		{Value: "52", Label: "gist"},
		{Value: "119", Label: "pengikut"},
		{Value: "12+", Label: "tahun coding"},
	},
}

var projects = []Project{
	{
		Name:     "h4ck",
		Language: "PHP",
		Summary:  "Perkakas akses jarak jauh untuk perangkat sendiri: SSH, VNC, perbaikan SMB, web terminal, dan folder sharing WebDAV.",
		URL:      "https://github.com/CreatorB/h4ck",
		Kind:     "Perkakas",
	},
	{
		Name:     "ak-45",
		Language: "Kotlin",
		Summary:  "Aplikasi Android untuk membantu orang tua memantau pemakaian perangkat anak secara bertanggung jawab.",
		URL:      "https://github.com/CreatorB/ak-45",
		Stars:    "6 star",
		Kind:     "Aplikasi",
	},
	{
		Name:     "creatorbe.com",
		Language: "Go",
		Summary:  "Situs ini: landing page dengan server Go tanpa dependensi, SEO rapi, dan halaman ringan.",
		URL:      "https://github.com/CreatorB/creatorbe.com",
		Kind:     "Web",
	},
	{
		Name:     "flutter_syathiby",
		Language: "Dart",
		Summary:  "Aplikasi Ma'had Tahfizh Al-Qur'an Al-Imam Asy-Syathiby: absensi, jadwal, dan informasi Guards.",
		URL:      "https://github.com/CreatorB/flutter_syathiby",
		Stars:    "1 star",
		Kind:     "Aplikasi",
	},
	{
		Name:     "NextJS-mahadaly",
		Language: "TypeScript",
		Summary:  "Sistem penerimaan siswa baru (PMB) Ma'had Aly Al-Imam Asy-Syathiby.",
		URL:      "https://github.com/CreatorB/NextJS-mahadaly",
		Kind:     "Web",
	},
	{
		Name:     "tiny-container-panel-htop",
		Language: "C",
		Summary:  "Panel htop mini untuk memantau trafik pada container kecil.",
		URL:      "https://github.com/CreatorB/tiny-container-panel-htop",
		Kind:     "Perkakas",
	},
	{
		Name:     "tiny-container-camera",
		Language: "Python",
		Summary:  "Kamera Android dipakai sebagai webcam di Firefox untuk Tiny Container dan proot Linux.",
		URL:      "https://github.com/CreatorB/tiny-container-camera",
		Kind:     "Perkakas",
	},
	{
		Name:     "Postman",
		Language: "Shell",
		Summary:  "Pemasangan Postman di Ubuntu dan Linux lewat apt-get.",
		URL:      "https://github.com/CreatorB/Postman",
		Stars:    "5 star",
		Kind:     "Perkakas",
	},
}

var tools = []Tool{
	{Name: "Web terminal", Detail: "Shell browser untuk shared hosting tanpa SSH.", Repo: "https://github.com/CreatorB/h4ck/tree/main/web"},
	{Name: "Server SSH", Detail: "Aktifkan OpenSSH Server beserta autostart dan firewallnya.", Repo: "https://github.com/CreatorB/h4ck/tree/main/ssh"},
	{Name: "Server VNC", Detail: "Pasang TightVNC sekali jalan, sandi langsung disetel.", Repo: "https://github.com/CreatorB/h4ck/tree/main/vnc"},
	{Name: "Perbaikan SMB", Detail: "Buka share Windows tanpa kredensial di jaringan tepercaya.", Repo: "https://github.com/CreatorB/h4ck/tree/main/fix"},
}

var blogPosts = []BlogPost{
	{
		Title:    "Cara membangun situs portofolio dengan Next.js dan Vercel",
		URL:      "https://creatorbe.github.io/programming/2025/12/23/how-to-build-portfolio-website-with-next-js-and-vercel.html",
		Category: "Programming",
		Date:     "23 Desember 2025",
	},
	{
		Title:    "Handbook infrastruktur IT",
		URL:      "https://creatorbe.github.io/fullstack-it/2025/11/03/it-infrastructure-handbook.html",
		Category: "Fullstack IT",
		Date:     "3 November 2025",
	},
	{
		Title:    "AnsShot: rekam layar Android lewat ADB",
		URL:      "https://creatorbe.github.io/en/programming/android/minds/2017/04/06/ansshot-creatorbe.html",
		Category: "Programming",
		Date:     "6 April 2017",
	},
	{
		Title:    "Qailulah: catatan gaya hidup muslim",
		URL:      "https://creatorbe.github.io/islam/2017/04/01/qailulah-muslim-lifestyle-creatorbe.html",
		Category: "Islam",
		Date:     "1 April 2017",
	},
}

var blogCategories = []BlogCategory{
	{Name: "Fullstack IT", URL: "https://creatorbe.github.io/fullstack-it/"},
	{Name: "Programming", URL: "https://creatorbe.github.io/programming/"},
	{Name: "Kuliah", URL: "https://creatorbe.github.io/kuliah/"},
	{Name: "Islam", URL: "https://creatorbe.github.io/islam/"},
}

func pageData(baseURL string) PageData {
	data := profile
	data.SiteURL = baseURL
	return PageData{
		Profile:    data,
		Projects:   projects,
		Tools:      tools,
		BlogPosts:  blogPosts,
		Categories: blogCategories,
	}
}
