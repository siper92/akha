# software ideas - 2026-12-04

- not business related, focus on automation and pipelines
- each idea is small enough to build as one or a few akha flows

# idea list

## 1. code and repository automation

- 1.1 Repo Gardener - nightly dependency updates with tests and ready pull requests
- 1.2 Doc Drift - finds docs and specs that no longer match the code
- 1.3 Changelog Writer - commits and merged work turned into release notes
- 1.4 Test Data Forge - generates realistic fixtures from schemas
- 1.5 Flaky Hunter - reruns tests, finds and ranks the unstable ones

## 2. infrastructure and operations

- 2.1 Cost Digest - daily AWS and model spend summary with anomalies
- 2.2 Backup Verifier - restores backups in a sandbox and proves they work
- 2.3 Cert and Domain Watch - expiry tracking for certificates, domains and tokens
- 2.4 Log Distiller - raw logs compressed into a daily incident summary
- 2.5 Run Replay - replays a recorded pipeline run with another model or config

## 3. data and web pipelines

- 3.1 Page Watcher - tracks changes on chosen web pages and explains the difference
- 3.2 API Change Watch - follows API changelogs and flags breaking changes
- 3.3 Site to Dataset - turns a website section into a clean structured dataset
- 3.4 Feed Mixer - many sources merged, deduplicated and ranked into one feed
- 3.5 Table Cleaner - messy CSV and spreadsheet files normalised by rules plus AI

## 4. personal automation

- 4.1 Inbox Sorter - mail turned into tasks, calendar entries and archive
- 4.2 Paper Trail - scanned documents and receipts read, named and filed
- 4.3 Reading Queue - saved links summarised into a weekly digest
- 4.4 Learning Drill - study cards generated from what was read this week
- 4.5 Meeting Miner - call recordings turned into decisions and action items

# details

## 1. code and repository automation

### 1.1 Repo Gardener

- what: every night checks dependencies, applies updates on a branch, runs tests and opens a pull request with a risk note
- pipeline: list repos -> check updates -> apply -> test -> summarise -> open PR
- why: removes a boring recurring chore, good test of agent flows on real code

### 1.2 Doc Drift

- what: compares docs, specs and README files with the code and lists statements that are no longer true
- pipeline: collect docs -> extract claims -> check against code -> report
- why: useful for akha itself (spec is the source of truth)

### 1.3 Changelog Writer

- what: reads commits and merged branches since the last tag and writes release notes grouped by change type
- pipeline: git log -> classify -> group -> write -> save
- why: small, quick to build, used on every release

### 1.4 Test Data Forge

- what: reads db schemas and proto definitions and produces realistic, consistent fixture data
- pipeline: read schema -> plan relations -> generate rows -> validate -> export
- why: fits the sqlc and protobuf definitions already in use

### 1.5 Flaky Hunter

- what: runs the test suite many times, records which tests fail sometimes, ranks them and suggests the cause
- pipeline: run N times -> collect results -> rank -> analyse failures -> report
- why: keeps agent-written code trustworthy

## 2. infrastructure and operations

### 2.1 Cost Digest

- what: one daily message with AWS spend and model spend, per service and per flow, with anything unusual marked
- pipeline: pull billing data -> pull run costs -> compare to baseline -> write digest
- why: direct use of the cost and model config work

### 2.2 Backup Verifier

- what: takes the latest backup, restores it in a throwaway environment, runs checks and reports pass or fail
- pipeline: fetch backup -> start sandbox -> restore -> run checks -> destroy -> report
- why: a backup that was never restored is unknown

### 2.3 Cert and Domain Watch

- what: keeps a list of certificates, domains, API tokens and keys with their expiry dates and warns ahead of time
- pipeline: scan sources -> read expiry -> compare dates -> notify
- why: cheap to build, prevents avoidable outages

### 2.4 Log Distiller

- what: reads the day's logs from several services, groups similar errors and writes a short summary with first occurrence and count
- pipeline: collect logs -> cluster -> summarise -> link to samples
- why: works with the slog output akha already produces

### 2.5 Run Replay

- what: stores inputs and outputs of each pipeline step so a run can be replayed with another model, prompt or config and compared
- pipeline: record run -> pick step or full flow -> replay -> diff output, cost and time
- why: makes model and prompt changes measurable instead of guessed

## 3. data and web pipelines

### 3.1 Page Watcher

- what: visits chosen pages on a schedule, stores snapshots and explains in one line what changed
- pipeline: fetch -> normalise -> diff -> explain -> notify
- why: reusable base step for many other flows

### 3.2 API Change Watch

- what: follows changelogs and docs of the APIs in use (Google, Meta, model providers) and flags deprecations and breaking changes
- pipeline: fetch changelogs -> detect new entries -> classify impact -> notify
- why: supports the API learning plan

### 3.3 Site to Dataset

- what: given a site section and a target schema, crawls the pages and outputs clean structured records
- pipeline: crawl -> extract by schema -> validate -> deduplicate -> export
- why: generic building block, good cost-per-page benchmark

### 3.4 Feed Mixer

- what: merges RSS, newsletters and site updates into one feed, removes duplicates and ranks by personal interest rules
- pipeline: collect -> deduplicate -> score -> publish feed
- why: daily personal use, simple to extend

### 3.5 Table Cleaner

- what: fixes messy tabular files - headers, dates, units, duplicates, encodings - and writes a log of every change
- pipeline: profile file -> propose rules -> apply -> validate -> export with change log
- why: a common first step before any data work

## 4. personal automation

### 4.1 Inbox Sorter

- what: reads incoming mail, extracts tasks and dates, files the rest and prepares draft replies for approval
- pipeline: fetch mail -> classify -> extract -> create tasks and events -> archive
- why: integrates AI into daily life, the stated goal

### 4.2 Paper Trail

- what: scans or photos of documents and receipts are read, named, tagged and stored in a searchable archive
- pipeline: watch folder -> OCR -> classify -> rename and tag -> index
- why: steady personal value, simple pipeline

### 4.3 Reading Queue

- what: saved links are fetched, summarised and sent as one weekly digest, optionally as audio
- pipeline: collect links -> fetch -> summarise -> assemble digest -> send
- why: reduces the unread pile

### 4.4 Learning Drill

- what: builds question cards from the articles and docs read during the week and schedules reviews
- pipeline: collect sources -> extract key facts -> write cards -> schedule -> quiz
- why: supports learning marketing and the ad platforms

### 4.5 Meeting Miner

- what: transcribes call recordings and outputs decisions, open questions and action items per person
- pipeline: transcribe -> segment -> extract decisions and actions -> write notes -> create tasks
- why: reuses the transcription step from other flows
