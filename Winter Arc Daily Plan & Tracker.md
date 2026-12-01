# Winter Arc: Daily Plan & Tracker

Nov 30, 2026 · @Pluto

The day-to-day companion to Doc: what to do each day, and whether it got done. The curriculum doc holds the 14-week plan, skill tree definitions and the exam.

## Daily shape

Every weekday is 4 Go Pomodoros, a long break, then 2–4 Pomodoros on one branch. That's 3 to 4.5 hours in total.

| Block | Pomodoros | Time with breaks | What |
| --- | --- | --- | --- |
| Go | 4 (fixed) | \~2 h | This week's curriculum topic and checkpoint |
| Long break | — | 20–30 min | Eat, walk, get away from the screen |
| Branch | 2 (minimum) to 4 | 1–2 h | One branch per day, never split |

**Rules**

- **Ramp up:** do 6 Pomodoros a day for the first 10 sessions. Only after 10 completed sessions do you unlock days of 7–8 Pomodoros.
- **The floor:** on a bad day, the minimum is 1 Go Pomodoro and 1 commit. It still counts as a session, so it doesn't break the streak.
- **Never miss twice:** you can miss one day, but if you missed yesterday, today you do at least the floor.
- **One objective per day:** write it at the top of `NEXT.md` as *"By the end of today I can…"*. The day is done when that sentence is true.
- **No AI** in any session. Docs, books and search only.

## Weekly rhythm

Each of the five branches gets its own weekday, so every branch moves forward every week.

| Day | Go (4 Pomodoros) | Branch | 2 Pomodoros gets you about… |
| --- | --- | --- | --- |
| Mon | Curriculum | Linux | 2–3 [Bandit](https://overthewire.org/wargames/bandit/) levels; from week 9, VM work |
| Tue | Curriculum | CS fundamentals | 2 Exercism or NeetCode problems, explained back to yourself |
| Wed | Curriculum | Networking | 1 chapter of [HPBN](https://hpbn.co), with notes |
| Thu | Curriculum | Data | 4–5 [SQLBolt](https://sqlbolt.com) lessons; from week 5, the Postgres tutorial |
| Fri | Finish the checkpoint | Concurrency from week 4; a second Linux day before that | Go blog posts and experiments, or more Bandit |
| Sat | Catch-up only | Optional: try a level test | — |
| Sun | Rest | Weekly review (20 min) | Ask Claude for next week's objectives |

## Week 1: 30 Nov – 6 Dec

The week 1 checkpoint is a working `wc` clone. With 4 Go Pomodoros a day you'll also get through slices, which is part of week 2's material.

| Day | Go (4 Pomodoros) | Branch (2 Pomodoros) | By the end of today I can… |
| --- | --- | --- | --- |
| Mon 30 Nov | Install Go and VS Code with the Go extension, and turn off AI autocomplete. Create the `winter-arc` repo. [Tour of Go](https://go.dev/tour): Basics and Flow control | **Linux:** Bandit levels 0 → 2 (first SSH login, reading files) | …run a Go program I wrote and push it to GitHub |
| Tue 1 Dec | Tour of Go: More types (structs, slices, maps, closures). [LGWT](https://quii.gitbook.io/learn-go-with-tests): Hello World chapter | **CS:** read what Big-O means, then do Exercism "Hello World" plus 1 easy problem | …write a function and a passing test, and explain O(n) |
| Wed 2 Dec | LGWT: Integers, Iteration (with benchmarks), Arrays & slices | **Networking:** HPBN chapter 1 (latency and bandwidth). Run `curl -v https://go.dev` and read every line | …explain slice vs array, and what latency is |
| Thu 3 Dec | Start `wc`: open a file with `os`, read it with `bufio.Scanner`, count lines and words | **Data:** SQLBolt lessons 1–5 | …count lines and words in any file from the terminal |
| Fri 4 Dec | Finish `wc`: byte count, `-l -w -c` flags with `flag`, table-driven tests, README | **Linux:** Bandit levels 3 → 5. Attempt the **Go level 1** test | …hand the `wc` clone to someone else, and it just works |
| Sat 5 Dec | Catch-up only | Optional: more Bandit | — |
| Sun 6 Dec | Rest | Weekly review + ask for week 2 | — |

## Week 1 tracker

Fill this in at the end of each session (or copy it to paper). The target is 6 Pomodoros a day: 4 Go and 2 branch.

| Day | Go Pomodoros (/4) | Branch Pomodoros (/2) | Objective met? | Note |
| --- | --- | --- | --- | --- |
| Mon 30 Nov |  |  |  |  |
| Tue 1 Dec |  |  |  |  |
| Wed 2 Dec |  |  |  |  |
| Thu 3 Dec |  |  |  |  |
| Fri 4 Dec |  |  |  |  |
| Sat 5 Dec |  |  |  |  |
| **Week total** | /20 | /10 | /5 |  |

**Sunday review:** what got done, what didn't and why, and one thing to change next week.

## Skill levels

You're at level 0 in every branch as of 30 Nov 2026. When you pass a level's test, write the date in that box (the tests are in the curriculum doc's skill tree).

| Branch | Current | Lv 1 | Lv 2 | Lv 3 | Lv 4 | Lv 5 | Winter target |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Go language | 0 |  |  |  |  |  | 3 |
| Concurrency | 0 |  |  |  |  |  | 3 |
| Networking | 0 |  |  |  |  |  | 3 |
| Data & databases | 0 |  |  |  |  |  | 3 |
| Linux & deployment | 0 |  |  |  |  |  | 3 |
| CS fundamentals | 0 |  |  |  |  |  | 2 |

## Upcoming weeks

Each new week gets added every Sunday, above the previous one. To get it, tell Claude your week's totals and how it went, and ask for next week's plan. Each week brings a day-by-day plan and a fresh tracker.

- [ ] Week 2 (7 – 13 Dec): planned on Sun 6 Dec
