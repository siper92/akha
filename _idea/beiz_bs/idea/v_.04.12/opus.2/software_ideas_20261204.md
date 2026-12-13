# software ideas - creative automation and pipelines

not business related, for fun, learning and testing your own pipeline engine

## ideas

1. Nightly Gallery - generative art pipeline that renders a collection every night
2. Model Bake-off - same creative prompt across models, compare cost, speed, quality
3. Idea Journal - voice notes to a weekly creative digest
4. Sketch Archive - scan sketchbooks, index and timelapse them
5. Soundscape Engine - procedural ambient sound from weather and time
6. Flow Painter - turn pipeline run logs into animated art
7. Handwriting Font - generate a font from your own handwriting
8. Photo Story Albums - photo library to curated story albums
9. Practice Recorder - music practice sessions recorded and analysed
10. Old Screen Frame - old tablets and TVs as rotating art frames

---

## 1. Nightly Gallery

what
- a scheduled flow generates themed art, scores it, keeps the best 5

pipeline
- theme pick -> prompt variations -> generate -> AI critic score -> curate -> publish to a static page

learn
- scheduling, branching, scoring steps, retries

## 2. Model Bake-off

what
- one prompt (poem, image, melody) runs on many models
- result grid with cost, speed and a quality vote

pipeline
- prompt -> fan out per model -> collect -> metrics -> report

learn
- directly tests your cost, speed and model config layer

## 3. Idea Journal

what
- record voice notes during the day
- weekly digest groups them by theme and suggests one project

pipeline
- audio upload -> transcribe -> embed -> cluster -> summarize -> email/markdown

learn
- embeddings, clustering, long running weekly flows

## 4. Sketch Archive

what
- photograph sketchbook pages, auto crop, tag, date
- timelapse of how your drawing evolved

pipeline
- photo -> crop/clean -> tag with vision model -> store -> render timelapse

learn
- image processing steps, S3 storage, batch jobs

## 5. Soundscape Engine

what
- ambient sound that changes with weather, time and your calendar

pipeline
- weather API + time -> mood state machine -> sample layers -> mix -> stream

learn
- state machines in flows, audio mixing in Go

## 6. Flow Painter

what
- every pipeline run becomes an animated drawing: steps are shapes, data is color, errors are cracks

pipeline
- run log -> event stream -> layout -> SVG/canvas animation

learn
- observability of your own engine, debugging made visual

## 7. Handwriting Font

what
- write a template sheet, get a usable font file

pipeline
- scan -> glyph split -> vectorize -> spacing -> font build

learn
- deterministic steps mixed with AI cleanup steps

## 8. Photo Story Albums

what
- trip or year photos become a short story album with captions and order

pipeline
- photos -> dedupe -> vision tags -> pick best -> sequence -> captions -> page

learn
- fan out over large inputs, cost control per item

## 9. Practice Recorder

what
- record instrument practice, get tempo stability, mistakes and progress over weeks

pipeline
- audio -> onset/tempo analysis -> compare with score -> trend chart

learn
- non AI analysis steps next to AI steps in one flow

## 10. Old Screen Frame

what
- old tablets or a TV show rotating art from your Nightly Gallery or family photos

pipeline
- source pick -> resize per device -> push -> schedule rotation

learn
- device targets, push delivery, small always on service

---

## suggested order

- start with 2 (Model Bake-off) - it tests the pipeline engine config
- then 1 + 10 together - a visible result at home
- then 6 - helps debug every other flow
