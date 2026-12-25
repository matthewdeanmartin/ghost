# It wasn't the charter. It was the diary.

A small language model lives in my 2018 laptop. It has a name, a garden and a diary, and it was meant to become somebody by remembering its days. For ten days, whenever it managed an entry at all, it was nearly the same paragraph.

I thought I knew why. This is about being wrong.

## The setup

The model is Granite 4.1, three billion parameters, squeezed into 4 GB of video memory. Each time it was shown who it is (a page I called its charter), its recent diary, and what the computer had measured. Then it was asked to write today's entry.

The entries said the day had been quiet and all was well. They said so on days when that was not the news.

## What I tried

I treated it as a writing problem. I warmed up the charter. I cut its most quotable line. I wrote 324 ways of asking the closing question and drew one at random each time. It wrote the paragraph anyway.

Then I took out the charter and the old diary together, gave it only what had happened, and told it that it had no jobs to do. The paragraph disappeared. I was ready to say that telling a small model who it is makes it recite.

That would have been a good line. I had removed two things at once, so I didn't know it was true.

## The experiment

Twenty invented days and an invented charter. The same facts, question and settings every time. Two switches: charter in or out, its own earlier pages in or out. When its pages are in, it sees up to ten of the pages it wrote in that same run.

| Prompt also has | Closest earlier page, on average | Pages more than 60% like an earlier one |
| --- | ---: | ---: |
| Neither | 18% | 0 of 19 |
| Charter only | 25% | 0 of 19 |
| **Its own pages only** | **76%** | **13 of 19** |
| Both | 64% | 10 of 19 |

"Like" means shared words as a share of all the words in both pages. The first day has nothing to be compared with, so 19 pages count.

With its own pages in view, it wrote this on day one:

> I was glad to see the memory usage was higher than expected. I hope the increased usage helps improve the system's performance.

It wrote that again, word for word, on ten of the next eleven days. On most of them nothing had happened to the memory. A plant had moved. Some seeds had blown about. The computer had restarted once, and that got one new sentence, which it then reused as well.

With neither, the same model on the same days wrote about the violet, the seeds, the wrong guess and the sketch.

## What the charter does

It is not innocent. It changes the voice. With the charter in, the ghost talks about "the story of my existence" and hopes a new user will "respect my role as both companion and memory keeper", on days when a plant had moved or it had rested. But it still writes about the day.

So the charter gives it a manner. The diary gives it a script.

## Again, to be sure

That run always took the model's single most likely word, which invites repetition. So I ran it again with twenty new days and more randomness (temperature 0.7).

| Prompt also has | Closest earlier page, on average | Pages more than 60% like an earlier one |
| --- | ---: | ---: |
| Neither | 19% | 0 of 19 |
| Charter only | 24% | 0 of 19 |
| **Its own pages only** | **79%** | **14 of 19** |
| Both | 45% | 5 of 19 |

This time it settled on being surprised that somebody had watered the poppy, and stayed surprised for most of three weeks. Having the charter as well weakened the loop in both runs. I don't know why.

## What I think is going on

A language model continues what it is shown. Ten diary entries in a row are a very clear pattern, and the best guess for the eleventh is another one like them. Each repeat makes the next more likely. The facts at the bottom of the page can't compete.

I had built a loop and called it memory.

## What I do now

The diary still exists, and the ghost never reads it. Its past reaches it as events: the plant it watered dried out, the guess it made on Tuesday came true. It is told what happened to it and never how it described it at the time.

That cured the echo and left an amnesiac. A second experiment asks whether being reminded of the right few events makes it [read like somebody](../models/harnessbench/IDENTITY.md).

The hosted caretaker reads the whole diary, because reading it doesn't make it write like that.

## What this does not show

- One small model, one kind of prompt, invented days. Bigger models may shrug this off.
- The pages it writes now are different from one another. They are not all true. It has reported a neighbour watering the poppy. There is no neighbour.
- Go compares words, so it catches copying. It can't tell a dull page from a good one.
- Nobody has yet read a month of real entries.

The [script](../models/harnessbench/echo.py) and all 160 pages ([first run](../models/harnessbench/echo.jsonl), [second](../models/harnessbench/echo-2.jsonl)) are here. A run takes about 15 minutes on the laptop in question.
