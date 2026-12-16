package site

type Profile struct {
	SiteName     string
	SiteURL      string
	Title        string
	Description  string
	RealName     string
	Handle       string
	Role         string
	Location     string
	Availability string
	TypingSpeed  string
	Avatar       string
	GitHubURL    string
	BlogURL      string
	Intro        []string
}

type Role struct {
	Title   string
	Org     string
	OrgURL  string
	Details []string
}

type Work struct {
	Name    string
	Stack   string
	Summary string
	URL     string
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

type PageData struct {
	Profile   Profile
	Roles     []Role
	Work      []Work
	Links     []Link
	BlogPosts []BlogPost
	Quote     Quote
}

var profile = Profile{
	SiteName:     "Hasan IT",
	Title:        "Hasan IT - Software Engineer, Fullstack Developer and IT Generalist",
	Description:  "Hasan Basri (creatorbe) is a software engineer and author. Fullstack developer, IT generalist and DevOps engineer building web, mobile and infrastructure systems.",
	RealName:     "Hasan Basri",
	Handle:       "creatorbe",
	Role:         "Software Engineer and Author",
	Location:     "Bogor, Indonesia",
	Availability: "Open to remote work and relocation opportunities",
	TypingSpeed:  "around 80 WPM",
	Avatar:       "https://avatars.githubusercontent.com/u/6529730?v=4",
	GitHubURL:    "https://github.com/CreatorB",
	BlogURL:      "https://creatorbe.github.io",
	Intro: []string{
		"Software engineer and author at creatorbe.github.io, working across web, mobile, and infrastructure since long before the tools got comfortable.",
		"I build the whole stack myself: servers, networks, backends, and the applications that run on them.",
		"My daily driver is the terminal, a fast keyboard, and shipping solutions that stay maintainable after the deadline.",
	},
}

var roles = []Role{
	{
		Title:  "Fullstack Developer",
		Org:    "Solve8",
		OrgURL: "https://solve8.co.id/",
		Details: []string{
			"Telkomsel product dashboard - NextJS, TypeScript, Laravel",
			"Umrah and Hajj smartwatch tracker - Go, NextJS, Flutter",
		},
	},
	{
		Title:  "Programmer",
		Org:    "HydSoft",
		OrgURL: "https://hydsoft.id/",
		Details: []string{
			"Islamic product suite - Hyd Script (eTango), Go",
		},
	},
	{
		Title:  "IT Generalist",
		Org:    "Ma'had al-Imam asy-Syathiby",
		OrgURL: "https://syathiby.id/",
		Details: []string{
			"IT infrastructure - hardware, software, image runner, Raspberry Pi, RFID, MikroTik, UniFi, PABX, IT teaching",
			"Islamic boarding school apps - Flutter",
			"Syathiby.id - WordPress, PSB admissions - native PHP",
			"KIAS Arabic course - TALL stack, Ma'had Aly university site - NextJS and TypeScript",
		},
	},
	{
		Title:  "Mobile Developer",
		Org:    "Wolftagon",
		OrgURL: "https://wolftagon.com/",
		Details: []string{
			"Medical manufacturers platform - NextJS, AdonisJS, Flutter",
			"Kolektibles card collectors - Go, Flutter",
		},
	},
	{
		Title:  "DevOps",
		Org:    "Yayasan Omnisains Indonesia",
		OrgURL: "https://omnisains.id/",
		Details: []string{
			"Operations for every fullstack system I have shipped",
		},
	},
	{
		Title:  "AI Orchestrator",
		Org:    "Indoplatform",
		OrgURL: "https://indoplatform.id/",
		Details: []string{
			"CTO of a tiny business building useful things",
			"How I built an agentic coding workflow - h4ck",
		},
	},
	{
		Title:  "AI Engineer",
		Org:    "",
		OrgURL: "",
		Details: []string{
			"Fuzzy search and chat bot - Drupal with AI models",
		},
	},
}

var work = []Work{
	{
		Name:    "h4ck",
		Stack:   "PHP, Shell",
		Summary: "Remote access toolkit for my own devices: SSH, VNC, SMB repair, web terminal, and WebDAV file sharing. Every tool installs from a single command.",
		URL:     "https://github.com/CreatorB/h4ck",
	},
	{
		Name:    "ak-45",
		Stack:   "Kotlin",
		Summary: "Android app that helps parents monitor device usage responsibly.",
		URL:     "https://github.com/CreatorB/ak-45",
	},
	{
		Name:    "creatorbe.com",
		Stack:   "Go",
		Summary: "This site: a single Go binary serving the whole landing page, embedded templates, and no third-party runtime dependency.",
		URL:     "https://github.com/CreatorB/creatorbe.com",
	},
	{
		Name:    "drupal-ai",
		Stack:   "Drupal, AI models",
		Summary: "Fuzzy search and chat bot for Drupal sites.",
		URL:     "https://github.com/CreatorB/drupal-ai",
	},
	{
		Name:    "kias_syathiby",
		Stack:   "TALL stack",
		Summary: "Islamic and Arabic course platform for KIAS Syathiby.",
		URL:     "https://github.com/CreatorB/kias_syathiby",
	},
	{
		Name:    "twibbon-rodja",
		Stack:   "Vite",
		Summary: "Twibbon generator for Rodja TV greetings.",
		URL:     "https://github.com/CreatorB/twibbon-rodja",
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

func pageData(baseURL string) PageData {
	data := profile
	data.SiteURL = baseURL
	return PageData{
		Profile:   data,
		Roles:     roles,
		Work:      work,
		Links:     links,
		BlogPosts: blogPosts,
		Quote:     quote,
	}
}
