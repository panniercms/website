# panniercms.com

The website of [Pannier](https://github.com/panniercms/pannier), built with Pannier
v0.6.0 as any site would be: it depends on the release from the Go module proxy, with no
`replace`. The home page, the starters, About and Privacy, the menus and every phrase of
the templates are content in Pannier's admin; the guides and the changelog are Pannier's
own Markdown, copied into `guides/` and rendered by the site.

| Path | What |
| --- | --- |
| `/` | The home page: one record of the `home` collection |
| `/guides`, `/guides/<name>` | Pannier's guides, in the groups of `guides/groups.go` |
| `/guides/search?q=` | Search over every section of the guides; results as you type with JavaScript |
| `/changelog`, `/changelog/<version>` | Pannier's releases, from its CHANGELOG.md |
| `/starters` | The starters, from the `starters` collection |
| `/about`, `/privacy` | Pages of the `pages` collection |
| `/admin` | Pannier's admin |

## Running it

You need Go 1.27.

```sh
make dev        # .env, the tables, the site's content, an admin; serves http://localhost:8490
```

`make setup` prints the admin's password once (`go run . pannier:user admin@example.com --reset`
makes a reset link if you lose it). The admin is at <http://localhost:8490/admin>.

## Changing the home page

Everything on the home page is in **Content → Home page** in the admin: the badge, heading
and introduction, the pictures of the admin (light and dark), the tour, the code's heading
and what it gives, the starters' heading, the facts, the steps and the note on the beta.
Each part is a card of the editor; the home page has drafts, so **Save** keeps a working
copy and **Save and publish** puts it on the site. **Preview** shows the page beside the
form as you type.

The starters shown on the home page and at `/starters` are under **Content → Starters**
(the one marked **Show large** is the lead). Menus, redirects, Site settings (the name,
the description for search engines and the shared-link picture) and **Site strings**
(every phrase the templates write, such as "Search the guides") are under **Site**.

The code on the home page is not typed in the admin: it is Go in `samples/`, compiled with
the site against the Pannier in `go.mod`, so it always works. The editor picks which example
to show (**For developers → Code**). To add one, add a file to `samples/` with the lines to
show between `// sample:start` and `// sample:end`, and list it in `samples.All`.

The content the site starts with is in `seed/` (`Seed{Own: true}`): `go run . pannier:seed`
loads it into an empty database. After that the admin is where it changes; running the seed
again leaves what an editor changed alone.

## Updating the guides at a release

When Pannier has a new release:

```sh
go get github.com/panniercms/pannier@v0.7.0 && go mod tidy
go run . site:guides           # copies docs/, docs/security/, docs/images and CHANGELOG.md of v0.7.0
go test ./...                  # every guide grouped, every link and anchor, the samples, every page
```

`site:guides` writes `guides/source.json`, which says which version the guides are; links to
ADRs, source and other files go to GitHub at that version. A guide Pannier added fails
`TestEveryGuideIsGrouped` until `guides/groups.go` says where it goes. `--from <checkout>`
copies from a Pannier checkout instead, which is what this copy is (`v0.6.0-1-gdb881032`),
since `collections.md` and `application.md` came after v0.6.0; `guides/first-site.md` is the
site's own until Pannier's docs have it. Commit `guides/`, which is embedded in the binary.

## Checks

```sh
make check      # scripts/check.sh: gofmt, vet, go test, and the site in Chromium
```

The browser part runs when `PLAYWRIGHT_MODULES` names a `node_modules` directory with
`@playwright/test` and `@axe-core/playwright` (a Pannier checkout's `admin/node_modules`
after `npm ci`): axe (WCAG 2.2 AA) on every kind of page in light and dark at 390 and 1440
pixels, the keyboard, no sideways scroll, no cookie, no request to another site, the weight
sent before images (under 200 KB), and search with and without JavaScript. `SHOTS=<dir>`
saves screenshots. It takes about 40 seconds.

What the site promises its visitors, and the tests check: no cookies, no trackers, nothing
asked of another site, fonts served by the site, a Content-Security-Policy without
`unsafe-inline`, pages that work without JavaScript, ETags with `Cache-Control: no-cache`
on pages (a deployment shows at once) and a year on the versioned styles, script and fonts.

## Deploying

A push to `main` runs the tests, then publishes the image `ghcr.io/panniercms/website` for
amd64 and arm64 (`.github/workflows/site.yml`), tagged `latest` and with the commit. The
binary holds everything the site serves; `/data` holds the SQLite database, the media
library's files and the backups, so give it a volume.

The container looks after itself (`scripts/start.sh`): on every start it updates the
tables and brings in what changed in `seed/` (what an editor changed in the admin always
stays), on the first one it creates the admin, and beside the site it runs the scheduler, which also makes a backup every night. Its health check asks
`/up`.

| Variable | |
| --- | --- |
| `APP_KEY` | Required. `go run . key:generate --show` makes one; keep it for good, apart from the backups. |
| `APP_URL` | Required. `https://panniercms.com` |
| `SITE_ADMIN_EMAIL` | The first admin. Their password is in the first start's log, once: change it after signing in. |

```sh
docker build -t panniercms .
docker run -d -p 8000:8000 -v panniercms:/data --env-file .env.production panniercms
```

Put a TLS proxy in front (Coolify brings one). `APP_ENV=production`, the image's default,
lets search engines index the site and serves `llms.txt`. `site pannier:doctor` in the
container says what still needs setting up, such as email.

## Backups

The database and the media files are all the state there is. The container writes both to
one archive every night, in `/data/storage/backups`, and keeps the newest 14; copy them off
the server too. `site pannier:backup` makes one at any time and `site pannier:restore`
brings one back: see the [backups guide](https://panniercms.com/guides/backups). Encrypted
settings cannot be read without `APP_KEY`.

## Layout

As Pannier's starters (`docs/starters.md`, "Writing a starter"):

```
main.go, bootstrap/      the application
content/                 the collections, site strings and Pannier's configuration
handlers/                the pages, the files, search, headers, cookies, compression
routes/web.go            the routes
resources/views/         the templates
public/                  styles, script, fonts and logos, embedded and served at /assets/
guides/                  Pannier's guides as copied, their groups, and their rendering
internal/markdown        Markdown to HTML: GitHub's anchors, tables, highlighting
internal/search          the search index
internal/guidesync       what site:guides does
samples/                 the code the home page shows
seed/                    the site's own content
tests/feature/           every page, headers, redirects, the seed
scripts/                 check.sh and the browser checks
```

`CREDITS.md` lists the fonts and pictures.

## License

The site is under the [Apache License 2.0](LICENSE), like Pannier; the fonts have their own
licences, beside them.
