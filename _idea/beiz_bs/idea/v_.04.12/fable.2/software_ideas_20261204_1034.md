# software ideas - 2026-12-04 10:34

- not business related, focus on automation and pipelines
- 4 groups, 20 ideas, all new compared to opus.1-3 and fable.1
- each idea is small enough for one or a few akha flows

# idea list

## 1. flow engine tooling

- 1.1 Chaos Step - injects failures into a flow to test retries and state handling
- 1.2 Dry Run Stage - runs a flow against fake services with recorded answers
- 1.3 Budget Fuse - stops a run when cost or time passes a limit
- 1.4 Flow Diff - shows what changed between two versions of a flow in plain words
- 1.5 Eval Set Miner - builds test cases from real run logs

## 2. code automation

- 2.1 Script Fuzzer - random `.ak` scripts against the lexer, parser and checker
- 2.2 Issue Reproducer - bug report in, failing test out
- 2.3 Commit Splitter - one large working tree split into logical commits
- 2.4 Migration Rehearsal - runs db migrations on a copy of real data first
- 2.5 Secret Sweep - finds leaked keys in repos and history

## 3. data and web pipelines

- 3.1 Webhook Recorder - captures, stores and replays incoming webhooks
- 3.2 Screenshot Index - all screenshots read and made searchable
- 3.3 Link Rot Archive - saves a copy of every bookmarked page before it dies
- 3.4 Video Notes - watch-later videos turned into notes with timestamps
- 3.5 Open Data Tap - public datasets pulled daily into one local sqlite

## 4. daily life

- 4.1 Meal Loop - weekly meal plan and shopping list from what is at home
- 4.2 Subscription Audit - finds recurring charges in bank exports
- 4.3 Trip Folder - booking mails turned into one itinerary
- 4.4 Home Pulse - daily health digest for router, NAS and home devices
- 4.5 Language Loop - daily language practice built from your own reading

# suggested order

- 1.3 Budget Fuse and 1.2 Dry Run Stage first - they make every later flow cheap and safe to test
- 2.1 Script Fuzzer next - hardens the interpreter with little code
- 3.1 Webhook Recorder - needed for any store or ads integration
- one idea from group 4 for daily use

# details

## 1. flow engine tooling

### 1.1 Chaos Step

- what: wraps a service or step and makes it fail, time out or return garbage by a set rate
- pipeline: pick target -> choose failure -> run flow -> record how the state machine reacted -> report
- why: proves retries and state changes before a real outage does

### 1.2 Dry Run Stage

- what: swaps real services for fakes that answer from recorded runs, so a flow runs end to end at no model cost
- pipeline: record once -> store answers -> run with fakes -> compare states
- why: fast tests for flows, fits the service provider design of flow -> step -> task

### 1.3 Budget Fuse

- what: a guard with limits for cost, tokens, time and step count, it halts the flow and saves the state when a limit is hit
- pipeline: read limits -> meter each step -> trip -> save state -> notify
- why: part of the cost, speed and model config work

### 1.4 Flow Diff

- what: compares two versions of a flow and explains the difference in steps, services, models and expected cost
- pipeline: parse both -> align steps -> diff -> explain -> estimate cost change
- why: makes flow reviews quick

### 1.5 Eval Set Miner

- what: picks interesting real runs (failures, slow, expensive, edge inputs) and turns them into test cases with expected output for approval
- pipeline: scan run logs -> select -> strip private data -> draft case -> approve -> add to suite
- why: test sets grow from real use, not from guesses

## 2. code automation

### 2.1 Script Fuzzer

- what: generates valid and broken `.ak` scripts from the grammar and feeds them to the lexer, parser and static check, keeps every crash as a golden file
- pipeline: read grammar -> generate -> run -> catch panic or hang -> shrink -> save case
- why: finds interpreter bugs without writing cases by hand

### 2.2 Issue Reproducer

- what: reads a bug report and writes the smallest failing test that shows it
- pipeline: read report -> locate code -> write test -> run -> confirm it fails for the stated reason
- why: a failing test is the best start for any fix

### 2.3 Commit Splitter

- what: takes a large set of uncommitted changes and proposes a series of small commits by purpose, each one building
- pipeline: read diff -> group by intent -> order -> build each -> propose
- why: clean history after long agent sessions

### 2.4 Migration Rehearsal

- what: copies the database, applies the pending migration, checks row counts, constraints and query results, reports time and risk
- pipeline: copy db -> migrate -> run checks -> compare -> report
- why: works with the sqlite and sqlc setup

### 2.5 Secret Sweep

- what: scans working trees, git history and config files for keys and tokens, lists what to rotate
- pipeline: scan -> classify -> check if still valid -> report
- why: cheap protection for backend tokens and JWT keys

## 3. data and web pipelines

### 3.1 Webhook Recorder

- what: a small endpoint that stores every incoming webhook and can replay it to a local flow
- pipeline: receive -> store -> list -> replay -> compare result
- why: lets integrations be built without waiting for real events

### 3.2 Screenshot Index

- what: reads text and content of every screenshot, tags it and makes it searchable by words
- pipeline: watch folder -> read image -> tag -> index -> search
- why: tests vision cost per item on a real batch

### 3.3 Link Rot Archive

- what: saves a readable copy of each bookmarked page and reports links that died
- pipeline: collect links -> fetch -> store copy -> recheck monthly -> report
- why: simple scheduled flow with storage

### 3.4 Video Notes

- what: takes saved videos, transcribes them and writes notes with timestamps and the key points
- pipeline: list -> fetch audio -> transcribe -> outline -> save
- why: a long-input flow, good for chunking and model choice tests

### 3.5 Open Data Tap

- what: pulls public data (weather, transport, prices, statistics) each day into one sqlite file with a stable schema
- pipeline: fetch -> normalise -> load -> check freshness
- why: a ready data source for other flows

## 4. daily life

### 4.1 Meal Loop

- what: plans a week of meals from pantry content, preferences and past weeks, outputs one shopping list
- pipeline: read pantry -> plan -> check variety -> list -> send
- why: AI in daily life, used every week

### 4.2 Subscription Audit

- what: reads bank and card exports, finds recurring charges, marks price rises and unused ones
- pipeline: import -> detect recurring -> compare months -> report
- why: runs fully local on private data

### 4.3 Trip Folder

- what: collects booking mails for a trip and builds one itinerary with times, addresses and documents
- pipeline: find mails -> extract -> order by time -> build page -> add to calendar
- why: good extraction test with clear right and wrong answers

### 4.4 Home Pulse

- what: checks router, NAS, backups, disks and smart devices and sends one short morning status
- pipeline: probe -> compare with yesterday -> summarise -> send
- why: an always-on flow, tests schedules and quiet failure handling

### 4.5 Language Loop

- what: takes words and phrases from what was read this week and builds a short daily exercise in the language being learned
- pipeline: collect texts -> pick phrases -> write exercise -> check answers -> track progress
- why: a flow with memory across days
