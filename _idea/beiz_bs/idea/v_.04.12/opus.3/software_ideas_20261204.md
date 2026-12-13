# software ideas - 2026-12-04

focus: automation and pipelines, not business

# list
1. Inbox Triage - email classified, summarized and drafted on a schedule
2. Receipt Collector - invoices from email and portals into a monthly ledger
3. Cloud Janitor - finds and stops idle AWS resources, cost alerts
4. Repo Janitor - nightly agent updates deps, fixes lint, opens PRs
5. Reading Digest - saved links into a weekly summary and review cards
6. Step Catalog - versioned library of reusable flow steps
7. Run Timeline - terminal timeline view for flow runs
8. Doc Sync - keeps CLAUDE.md and docs in step with code changes
9. Personal Data Lake - own exports into sqlite with natural language queries
10. API Sandbox Lab - recorded example runs for Google and Meta APIs
11. Family Calendar Merger - school emails and events into one calendar
12. Machine Bootstrap - one pipeline to set up a new dev machine
13. Model Price Watch - tracks model prices and limits, updates routing config

# details

### 1. Inbox Triage
- what: pipeline runs every hour, labels mail, summarizes threads, drafts replies for review
- steps: fetch, classify, summarize, draft, notify
- learn: cheap model for classification, strong model only for drafts

### 2. Receipt Collector
- what: pulls invoices from email attachments and supplier portals, extracts amounts, files them by month
- steps: fetch, OCR, extract, categorize, export to sheet
- learn: browser automation plus document extraction

### 3. Cloud Janitor
- what: scans AWS accounts for idle instances, old snapshots, unused IPs, stops or reports them
- steps: scan, score, notify, act with approval
- learn: safe automation with approval gates

### 4. Repo Janitor
- what: nightly agent across own repos, updates dependencies, runs tests, opens small PRs
- steps: checkout, update, test, fix, PR
- learn: running Claude Code headless inside the own pipeline

### 5. Reading Digest
- what: saved links and bookmarks summarized weekly, key points turned into review cards
- steps: collect, fetch, summarize, group, send
- learn: scheduling and batching cost

### 6. Step Catalog
- what: reusable steps for the own flow engine with versions, inputs, outputs and tests
- steps: define, test, publish, import into flows
- learn: step contracts and versioning in the flow design

### 7. Run Timeline
- what: TUI showing each flow run as a timeline with cost, time and model per step
- steps: read run logs, render, drill into step
- learn: observability for the flow engine

### 8. Doc Sync
- what: on each commit checks changed code against docs and CLAUDE.md, proposes updates
- steps: diff, map to docs, draft edit, PR
- learn: git hooks plus agent review

### 9. Personal Data Lake
- what: imports exports from Google, bank, fitness and other apps into sqlite, ask questions in plain text
- steps: import, normalize, index, query
- learn: schema design and text to SQL

### 10. API Sandbox Lab
- what: scripts against Google Ads and Meta test accounts, every call recorded as a reusable example
- steps: call, record, annotate, replay
- learn: supports the marketing API learning path

### 11. Family Calendar Merger
- what: reads school and club emails, extracts dates, adds them to a shared calendar
- steps: fetch, extract dates, dedupe, sync
- learn: extraction quality and dedupe rules

### 12. Machine Bootstrap
- what: one command sets up tools, dotfiles, keys and repos on a new machine
- steps: detect OS, install, configure, verify
- learn: idempotent pipeline steps

### 13. Model Price Watch
- what: tracks model price, speed and limit changes, updates cost and routing config in the flow engine
- steps: fetch, compare, update config, notify
- learn: feeds the cost, speed and model config work
