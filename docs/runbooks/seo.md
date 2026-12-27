# Runbook: page content and SEO for creatorbe.com

All page content lives in `internal/site/content.go`. The template is
`internal/site/templates/index.html` and the stylesheet is
`internal/site/static/style.css`.

## What to edit when the profile changes

| Content | Source |
|---|---|
| Name, role, location, meta description | `profile` in `internal/site/content.go` |
| Intro paragraphs | `profile.Intro` |
| Jobs and organisations | `roles` |
| Public projects | `work` |
| Contact links (CV, LinkedIn, WhatsApp, YouTube) | `links` |
| Blog posts | `blogPosts` |
| Closing quote | `quote` |
| Greeting of the hello terminal | `hello` |
| Apps listed by the `ls` line | `apps` |

## SEO rules in use

1. One `h1` per page, holding the site name.
2. The `title` carries the name and the role, 50-60 characters.
3. The meta description is 120-160 characters and names the searchable terms
   (name, role, city, kind of work).
4. `link rel=canonical` points at the production URL without parameters.
5. Open Graph and Twitter Card reuse the same title, description, and image.
6. The JSON-LD `Person` block holds the real name, the alias, the role, the city,
   and the profile links (it must stay valid JSON, there is a test for it).
7. `robots.txt` points at `sitemap.xml`, and the sitemap always lists the main URL
   with today's `lastmod`.
8. The page stays light: one HTML document, one stylesheet, one script, no web
   fonts, no third-party requests except the avatar image from GitHub.

## Changing the meta description

`profile.Description` feeds the meta description, Open Graph, Twitter Card, the
JSON-LD block, and the RSS feed, so one field is enough. Alternatives:

1. "Hasan Basri (creatorbe) is a software engineer and author. Fullstack developer, IT generalist and DevOps engineer building web, mobile and infrastructure systems."
2. "Hasan Basri, software engineer and fullstack developer based in Bogor, Indonesia. Web, mobile, Go, Rust, and infrastructure work, open to remote roles."
3. "Hasan IT, the personal site of Hasan Basri: fullstack and Go development, Rust and C experiments, IT infrastructure, and notes from the terminal."

After editing, run `go test ./...` (the SEO test checks the meta content) and
redeploy.

## Checklist before publishing

```bash
go test ./...
go vet ./...
bash scripts/build.sh
```

Then check by hand:

- [ ] One `h1`, sensible heading order (h1, then h2, then h3).
- [ ] Meta description between 120 and 160 characters.
- [ ] Canonical and `og:url` point at the production domain.
- [ ] Every project and blog link resolves.
- [ ] The layout fits 360 px with no horizontal scroll.
- [ ] The theme toggle switches between dark and light and survives a reload.
- [ ] `robots.txt` and `sitemap.xml` are reachable.
