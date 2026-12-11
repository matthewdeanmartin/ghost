# S52 · A free science-fiction shelf

Ghost looks after a local Calibre-Web library and occasionally writes its user a reading letter. The laptop user chooses which books to add. Genre is the only taste preference the chore needs.

## Install Calibre-Web

Use Docker Desktop with Linux containers. From the Ghost repository, run the following in PowerShell. Set `$reference` to your upstream Calibre-Web checkout. The checkout supplies an empty Calibre database for a new library. Docker runs the published LinuxServer image. [Image documentation](https://docs.linuxserver.io/images/docker-calibre-web/) · [Upstream repository](https://github.com/janeczku/calibre-web)

```powershell
$reference = '..\calibre-web'
$library = Join-Path ([Environment]::GetFolderPath('MyDocuments')) 'Books'
$service = Join-Path $env:LOCALAPPDATA 'Ghost\CalibreWeb'
New-Item -ItemType Directory -Force $service, $library | Out-Null
$metadata = Join-Path $library 'metadata.db'
if (!(Test-Path -LiteralPath $metadata)) {
    Copy-Item (Join-Path $reference 'library\metadata.db') $metadata -ErrorAction Stop
}
Copy-Item ops\calibre-web\compose.yaml $service -ErrorAction Stop
docker pull lscr.io/linuxserver/calibre-web:latest
if ($LASTEXITCODE) { throw 'Image pull failed' }
$digest = docker image inspect lscr.io/linuxserver/calibre-web:latest --format '{{index .RepoDigests 0}}'
if ($LASTEXITCODE -or !$digest) { throw 'Image digest unavailable' }
@("CALIBRE_IMAGE=$digest", "CALIBRE_BOOKS=$($library.Replace('\', '/'))") |
    Set-Content (Join-Path $service '.env') -Encoding utf8
Push-Location $service
try { docker compose up -d --pull never calibre-web } finally { Pop-Location }
```

Open the local site, sign in with the image's initial credentials, change the administrator password, and set the Calibre database location to `/books`. Enable uploads in Basic Configuration to add an EPUB you want to keep. Windows stores the collection under Documents in `Books`. The Compose volume retains Calibre-Web accounts and settings across container recreation. [Open the library](http://127.0.0.1:8083/)

The Ghost admin site's **Books** page shows the configured Windows library folder, the location to enter in Calibre-Web, the catalogue count and the latest reading letter. If you install Calibre desktop, choose the existing Windows library folder in the wizard. [Open Books](https://ghost.local/books)

## Enable the Ghost chores

Add the following property to the ignored `config.local.json`, using the actual absolute value of `$library` for `library`. The existing user and model settings apply to reading letters.

```json
"books": {
  "enabled": true,
  "genre": "Science fiction",
  "library": "D:/Documents/Books"
}
```

- **Service care.** The Docker page shows container state, whether the sign-in form answers on loopback, the installed image version and the latest LinuxServer release. Ghost can propose recreating a stopped or unresponsive container. Approval, a fresh service reading and memory commit below 80% are required. The repair uses the installed image digest and persistent mounts. A later wake records the result. A port exposed beyond loopback goes to the laptop user for attention.
- **Discovery.** Once a week Go reads English-language entries in the Project Gutenberg catalog and the Standard Ebooks new-release feed. It matches genre against catalog subjects and shelves. Gutenberg supplies subject headings and a publisher book ID. Standard Ebooks supplies tags, a US public-domain statement and an EPUB enclosure. Reading links go to the publisher's book page. One accessible source can supply the shelf if the other is down. [Gutenberg catalog](https://www.gutenberg.org/ebooks/offline_catalogs.html) · [Standard Ebooks feed](https://standardebooks.org/feeds/atom/new-releases)
- **Variety.** Go reads owned titles from Calibre's database in read-only mode, skips those and previously mailed titles, rotates candidates each week, alternates sources and admits each author credit once per shortlist. A mailed author credit takes four weeks off. Changing the configured genre changes the next search.
- **Judgment.** Granite sees up to eight numbered cards and may choose silence or up to three picks with a reason for each. Go resolves the selected numbers to publisher links and delivers one letter through Ghost's local post office. A quiet decision counts as a review. Failed fetches with no usable candidates, a busy model and failed deliveries remain eligible for retry.

Check the service with `ghost probe calibre_web`. Run `ghost books` to try the reading chore with the canary mailbox or `ghost books --prod` for the reader's mailbox. Both respect their instance's weekly history. Ordinary scheduled wakes run the chore after operational mail. To keep a pick, follow the publisher link, download the EPUB and use Calibre-Web's Upload button.

## Acceptance

1. Recreate the service with Ghost's fixed command from its private Compose directory, then sign in and open the authenticated OPDS catalog. The database and account should survive.
2. Run a canary shelf review with the resident model. A letter should contain only selected publisher links and card-based reasons. Silence is also a valid decision.
3. Run the same chore twice in one instance. The second run should report the next review date without fetching or mailing again.

The reading prompt uses the existing household charter and asks an open editorial question. The model can choose silence, the cards it prefers and its own reasons. The numbered response gives Go a checkable reference to each book. The prompt introduces no new persona or claims about the model. [Prompt rubric](../PROMPT-RUBRIC.md)
