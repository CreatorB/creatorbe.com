package site

import (
	"cmp"
	"slices"
)

type Profile struct {
	SiteName      string
	SiteURL       string
	Title         string
	Description   string
	RealName      string
	DisplayName   string
	Handle        string
	Role          string
	Location      string
	Availability  string
	Tagline       string
	Avatar        string
	GitHubURL     string
	ReleaseURL    string
	BlogURL       string
	BlogLabel     string
	YouTubeURL    string
	ShowcaseImage string
	Intro         []string
}

type Role struct {
	Title    string
	Key      string
	Org      string
	OrgURL   string
	Projects []Project
}

type Project struct {
	Name  string
	URL   string
	Stack string
}

type Link struct {
	Label string
	URL   string
	Note  string
}

type BlogPost struct {
	Title    string
	URL      string
	Category string
	Date     string
}

type Quote struct {
	Text        string
	Translation string
}

type Hello struct {
	Command string
	Lines   []string
}

type App struct {
	Name string
	URL  string
	Note string
}

type PageData struct {
	Profile Profile
	Roles   []Role
	Links   []Link
	Quote   Quote
	Hello   Hello
	Apps    []App
}

var profile = Profile{
	SiteName:      "CreatoRbe",
	Title:         "Hasan IT",
	Description:   "Hasan Basri (creatorbe) is a software engineer and IT generalist. Fullstack developer, DevOps and AI orchestrator building web, mobile and infrastructure systems, and author at creatorbe.github.io.",
	RealName:      "Hasan Basri",
	DisplayName:   "Hasan B",
	Handle:        "creatorbe",
	Role:          "Software Engineer & IT Generalist",
	Location:      "Bogor, Indonesia",
	Availability:  "Open to remote work and relocation opportunities - Saudi Arabia.",
	Tagline:       "Others chase progress - I automate the process",
	Avatar:        "https://avatars.githubusercontent.com/u/6529730?v=4",
	GitHubURL:     "https://github.com/CreatorB",
	ReleaseURL:    "https://github.com/CreatorB/creatorbe.com/releases/latest",
	BlogURL:       "https://creatorbe.github.io",
	BlogLabel:     "creatorbe.github.io",
	YouTubeURL:    "https://www.youtube.com/@HasanBasriCreatorbe",
	ShowcaseImage: "https://raw.githubusercontent.com/CreatorB/creatorb/main/hasan-creatorbe-cctv-obs-streaming.webp",
	Intro: []string{
		"I also enjoy typing strings at a steady pace of around 80 WPM, long before AI made it easier, haha... but crafting impactful solutions is still what gives me a dopamine rush.",
	},
}

var roles = []Role{
	{
		Title:  "Fullstack Developer",
		Key:    "fullstack-developer",
		Org:    "Solve8",
		OrgURL: "https://solve8.co.id/",
		Projects: []Project{
			{Name: "Telkomsel Product", URL: "https://dashboard.digiport.telkomsel.com/", Stack: "NextJS, TypeScript, Laravel"},
			{Name: "Umrah and Hajj smartwatch tracker", URL: "https://nadisafar.tigo.co.id/", Stack: "Go, NextJS, Flutter"},
		},
	},
	{
		Title:  "Programmer",
		Key:    "programmer",
		Org:    "HydSoft",
		OrgURL: "https://hydsoft.id/",
		Projects: []Project{
			{Name: "Islamic Product", URL: "https://hydsoft.id", Stack: "Hyd Script (ETengo), Go"},
		},
	},
	{
		Title:  "IT Generalist",
		Key:    "it-generalist",
		Org:    "Ma'had al-Imam asy-Syathiby",
		OrgURL: "https://syathiby.id",
		Projects: []Project{
			{Name: "IT Infrastructure", URL: "https://creatorbe.github.io/fullstack-it/2025/11/03/it-infrastructure-handbook.html", Stack: "Hardware, ImageRunner, Raspberry Pi, RFID, MikroTik, UniFi, PABX, IT teaching"},
			{Name: "ICT Teacher", URL: "https://creatorbe.github.io/modules/ict/", Stack: "ICT Module for Santri, Grades 7-12, Indonesian and English"},
			{Name: "Islamic Boarding School Apps", URL: "https://play.google.com/store/apps/developer?id=BIN+ABBAS", Stack: "Flutter"},
			{Name: "Syathiby.id", URL: "https://syathiby.id", Stack: "WordPress"},
			{Name: "PSB Syathiby", URL: "https://psb.syathiby.id", Stack: "Native PHP"},
			{Name: "Rodja Twibbon", URL: "https://github.com/CreatorB/twibbon-rodja", Stack: "Vite"},
			{Name: "Daurah Syaikh Management", URL: "https://github.com/CreatorB/laravel-daurah", Stack: "Laravel"},
			{Name: "KIAS - Islamic and Arabic Course", URL: "https://github.com/CreatorB/kias_syathiby", Stack: "TALL Stack"},
			{Name: "Ma'had Aly - University Site", URL: "https://github.com/CreatorB/NextJS-mahadaly", Stack: "NextJS, TypeScript"},
		},
	},
	{
		Title:  "Mobile Developer",
		Key:    "mobile-developer",
		Org:    "Wolftagon",
		OrgURL: "https://wolftagon.com",
		Projects: []Project{
			{Name: "Medical Manufacturers Platform", URL: "https://med-map.org", Stack: "NextJS, AdonisJS, Flutter"},
			{Name: "Kolektibles Card Collectors", URL: "https://kolektibles.com", Stack: "Go, Flutter"},
		},
	},
	{
		Title:  "DevOps",
		Key:    "devops",
		Org:    "Yayasan Omnisains Indonesia",
		OrgURL: "https://omnisains.id",
		Projects: []Project{
			{Name: "Every full-stack system I have developed", Stack: "Hidden information"},
		},
	},
	{
		Title:  "AI Orchestrator",
		Key:    "ai-orchestrator",
		Org:    "Indoplatform",
		OrgURL: "https://indoplatform.id",
		Projects: []Project{
			{Name: "CTO of a tiny business, building useful things"},
			{Name: "How I built an agentic coding workflow - h4ck", URL: "https://github.com/CreatorB/h4ck"},
		},
	},
	{
		Title: "AI Engineer",
		Key:   "ai-engineer",
		Org:   "Hidden information",
		Projects: []Project{
			{Name: "Fuzzy Search and Chat Bot", URL: "https://github.com/CreatorB/drupal-ai", Stack: "Drupal, AI models"},
		},
	},
}

var links = []Link{
	{Label: "Curriculum Vitae", URL: "https://drive.google.com/drive/folders/1oveQMGdYK6KNpTYmZ5OlkjvRroiQ9Qx4", Note: "Google Drive"},
	{Label: "LinkedIn", URL: "https://www.linkedin.com/in/creatorbe/", Note: "in/creatorbe"},
	{Label: "WhatsApp", URL: "https://wa.me/6289619060672", Note: "+62 896 1906 0672"},
	{Label: "YouTube", URL: "https://www.youtube.com/@HasanBasriCreatorbe", Note: "@HasanBasriCreatorbe"},
	{Label: "GitHub", URL: "https://github.com/CreatorB", Note: "CreatorB"},
	{Label: "Blog", URL: "https://creatorbe.github.io", Note: "creatorbe.github.io"},
}

var blogPosts = []BlogPost{
	{
		Title:    "How to build a portfolio website with Next.js and Vercel",
		URL:      "https://creatorbe.github.io/programming/2025/12/23/how-to-build-portfolio-website-with-next-js-and-vercel.html",
		Category: "Programming",
		Date:     "23 December 2025",
	},
	{
		Title:    "IT infrastructure handbook",
		URL:      "https://creatorbe.github.io/fullstack-it/2025/11/03/it-infrastructure-handbook.html",
		Category: "Fullstack IT",
		Date:     "3 November 2025",
	},
	{
		Title:    "AnsShot: capture an Android screen over ADB",
		URL:      "https://creatorbe.github.io/en/programming/android/minds/2017/04/06/ansshot-creatorbe.html",
		Category: "Programming",
		Date:     "6 April 2017",
	},
}

var quote = Quote{
	Text:        "المؤمنُ يَأْلَفُ ويُؤْلَفُ، ولا خيرَ فيمَنْ لا يألَفُ ولا يُؤلَفُ، وخيرُ الناسِ أنفعُهم للناسِ",
	Translation: "The believer loves people and is loved by people. There is no good in one who is neither loved nor loving. The best of people are those who are most beneficial to others.",
}

var hello = Hello{
	Command: "gcc hi.c -o hi && ./hi",
	Lines: []string{
		"Ahlan wa sahlan - glad you stopped by.",
		"Feel free to use the apps below, may they be useful for you.",
		"Contributions are welcome - jazakumullahu khayran wa barakallahufiikum.",
	},
}

var apps = []App{
	{Name: "be-cleanr-markdown", URL: "https://creatorbe.github.io/tools/be-cleanr-markdown/", Note: "Clean up Markdown text in the browser"},
	{Name: "game-be-mathr", URL: "https://creatorbe.github.io/games/be-mathr/", Note: "Number practice game for kids"},
	{Name: "game-be-readr", URL: "https://creatorbe.github.io/games/be-readr/", Note: "Practice reading hadith and good manners aloud"},
}

var openTargets = func() map[string]string {
	targets := make(map[string]string, len(apps))
	for _, app := range apps {
		targets[app.Name] = app.URL
	}
	return targets
}()

var openReadrTiers = []string{"easy", "medium", "hard"}
var openReadrSources = []string{"mix", "hadith", "ayat"}
var openOperatorNames = []string{"add", "subtract", "multiply", "divide"}
var openAnswerModes = []string{"each", "end"}
var openAnswerFormats = []string{"choice", "essay"}
var openTimerModes = []string{"off", "count", "up"}
var openTimerLimits = []int{60, 120, 180, 300}

const (
	openReadrCountMin = 1
	openReadrCountMax = 20
	openRangeMin      = 1
	openRangeMax      = 100
)

func pageData(baseURL string) PageData {
	data := profile
	data.SiteURL = baseURL
	sorted := append([]App(nil), apps...)
	slices.SortFunc(sorted, func(a, b App) int {
		return cmp.Compare(a.Name, b.Name)
	})
	return PageData{
		Profile: data,
		Roles:   roles,
		Links:   links,
		Quote:   quote,
		Hello:   hello,
		Apps:    sorted,
	}
}
