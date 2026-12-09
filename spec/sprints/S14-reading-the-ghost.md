# S14 — reading the ghost

PI1. Asked for on 2026-12-09:

> we need for wakings and other conversation display a visual "map" of the
> conversation (in addtion to the textual part). Also, plain text scroll box
> should be a diagnostic popup, not the normal display. We should have some
> markdown display & think about robustness in case the MD is weird.

## Conversation maps (`internal/web/convmap.go`)

The maps are inline SVG drawn by Go on the server, because the site runs no
JavaScript.

- **Waking map:** what the bot was told (sensor, prompt size, voice, grammar),
  then each attempt with its temperature and the reason it was accepted or
  refused, then what came of it.
- **Run map:** the new page `/run/{id}`, linked from runs and wakings. It
  shows the sensors read, every perception waking with its attempt chain and
  any finding, reflection and the Reckoning, and finally the letter, the
  diary entry and the digest. Every box links to its conversation.
- **Colour says who wrote the box**, the same rule as the bylines: Go, the
  model accepted, the model refused, nothing returned, the outcome.
- **No model text is ever drawn.** Labels are Go's: names, numbers and refusal
  kinds, all escaped. A test plants `<script>` in an answer and checks it
  reaches neither the page nor the SVG.

## Markdown by default, raw text in a popup (`internal/md`)

`md.Render` handles a safe subset: headings, lists, quotes, emphasis, code,
fences and site-relative links. `md.Pretty` shows `key: value` answers
(perception, reflection) as a small table. How it stays robust:

- **Everything is escaped first.** Raw HTML in the input shows as text.
  Off-site links show as text. There are no images.
- **Plain text degrades gracefully.** Line breaks are kept. Space-aligned
  columns (the letters' fact tables) stay preformatted.
- **It's bounded.** Over 512 KB, or on a panic, the text is shown raw.
- **`FuzzRender`** holds the property that only this package's tags appear,
  with no stray angle brackets and no off-site links. It found one real bug: an
  `<em>` tag inside an `href`. That input is kept in `testdata/` as a
  regression case.

Next to every rendering, a **raw text** link opens the stored text exactly as
saved, in an overlay. It uses `<details>` and CSS, no JavaScript. The grammar
is shown only that way.

`TestEveryPageRendersCompletely` checks that each page reaches `</html>`. A
template error stops output halfway with status 200, which is how the tasks
page broke in S13.
