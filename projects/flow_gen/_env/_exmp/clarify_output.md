# Clarification: Travel Guide Website

## General

- Goal
  - Provide a multi-page static website with travel guides for cities.
  - Each city has its own dedicated page with practical and inspirational information for visitors.
- What is missing from the prompt
  - Number of cities and which ones.
  - Language of the content (assumed English).
  - Depth of each guide (assumed medium: overview, highlights, practical info, a short list of places to visit and eat).
  - Who writes the content and where it comes from (assumed to be written as part of this task, based on general knowledge, with no claims that need live verification).
  - Whether there are monetization, analytics, or legal requirements (assumed none).
- Resources available
  - A development environment capable of producing and building a static website.
  - Knowledge to write initial city content.
  - No existing brand, design, logo, or photos. These are assumed to be created or sourced as part of the work.
- What is needed after implementation
  - A deployable set of static files that can be hosted on any static host.
  - Easy addition of new cities later without redesigning anything.
  - Basic documentation for the site owner on how to add or edit a city.
- How the result will be used
  - Public-facing site for travelers to browse and plan trips.
  - Owner updates content occasionally.
- Execution environment
  - Modern web technologies for static sites.
  - A static site generator or equivalent build step producing plain HTML, CSS, and minimal JavaScript.
  - Version control and a simple build command. Hosting is assumed to be any static host, with no server required.

## Site

- Type
  - Static website, fully pre-built, with all content included in the output.
  - Output is ready to be served as-is by any web server or static host.
- Build
  - The site is built once per content or design change, not per user request.
  - Rebuild is triggered manually by the owner, or automatically on each commit if a hosting pipeline exists (assumed manual).
  - Build happens on a developer or owner machine, or in a hosting pipeline. No build happens at runtime.
- Backend
  - None. No API, no database, no server-side rendering on request.
  - No user accounts, no comments, no booking, no contact form that requires a backend.
- Pages
  - Multi-page site, not a single-page application.
  - Pages are separate addresses, each with its own content, so that each city can be found and shared directly.

## Audiences

- First-time visitor
  - Wants to understand what the site offers and quickly find a city of interest.
  - Needs a clear entry point, an overview of cities, and a fast path into a guide.
- Returning visitor
  - Wants to reach a specific city or section quickly, perhaps to check a detail before a trip.
  - Needs stable addresses, easy navigation back to the list, and quick access to practical information.
- Site owner
  - Adds and updates cities and content.
  - Needs a simple, repeatable way to add a city without touching layout logic.
- Not present
  - Members, admins with logins, or any role-based access. Assumed out of scope.

### What the site conveys

- Quick orientation: what the site is and which cities are covered.
- Inspiration: why a city is worth visiting.
- Practical help: when to go, how to get around, what things cost, what to eat, what to see, and what to avoid.
- Shortest path: from landing, to a city, to the needed information, in as few steps as possible.

### What each city page shows

- Short introduction and hero image.
- Quick facts: language, currency, best time to visit, time zone, rough budget level.
- Highlights: the most important sights and experiences.
- Neighborhoods or areas, with a short description of each.
- Food and local specialties.
- Getting there and getting around.
- Practical tips and things to be aware of.
- Suggested itinerary for a short stay (assumed one to three days).
- Links to related or nearby cities.

## Pages and Routing

- Home page
  - Introduction to the site and its purpose.
  - Visible list or grid of all cities, each with a short teaser and image.
  - Optional simple filter or search over cities, implemented client-side on the static output.
- City pages
  - One page per city, reachable directly by its own address.
  - Same structure for every city, so visitors learn the layout once.
  - Navigation to the previous and next city, to related cities, and back to the list.
- Supporting pages (assumed)
  - General travel tips that apply to all cities.
  - About page describing the site and its author.
  - Not found page for unknown addresses.
- Page layout overall
  - Persistent header with site name and main navigation.
  - Main content area.
  - Footer with secondary links and attribution for images.
- Navigation
  - Home links to every city.
  - Each city links back to home and to related cities.
  - Supporting pages are reachable from the header.

### Menu structure

- Cities
  - Lists all cities, either alphabetically or grouped by region (assumed alphabetical).
- Travel tips
- About

## Style

- Overall style
  - Flat, clean, and minimal design.
  - Generous whitespace and large imagery so the cities are the focus.
  - Simple iconography for categories such as food, transport, sights, and practical information.
- Colors
  - Primary: a deep teal or blue, associated with sea, sky, and exploration, used for header, links, and key actions.
  - Accent: a warm coral or orange, associated with sunshine and warmth, used sparingly for calls to action and highlights.
  - Background: a soft off-white.
  - Text: a dark neutral gray, not pure black, for comfortable reading.
  - Contrast: text and interactive elements must meet accessibility contrast guidelines (assumed WCAG AA).
- Idea and color connection
  - Travel suggests discovery and warmth. The cool primary represents calm planning, while the warm accent represents the excitement of arriving somewhere new.
- Typography
  - A single readable sans-serif family for the interface and body text, with a clear hierarchy of headings.
- Responsiveness
  - Mobile-first layout, since travelers often browse on phones.

## Assets

- Images
  - One hero image per city, plus a small gallery of two to four images per city.
  - Source: royalty-free stock images with proper licenses and attribution (assumed).
  - Images must be optimized for web use and provided in responsive sizes.
- Fonts
  - Open-licensed web fonts only.
- Icons
  - A flat, open-licensed icon set covering categories used on city pages.
- Logo
  - Simple text-based logo or wordmark (assumed, since no brand exists).
- Maps
  - Links to an external map service for each city or highlight, rather than embedded interactive maps (assumed, to avoid external scripts and keep the site static and light).
- Text content
  - Written text for each city, following one consistent template.
  - Content kept separate from presentation, so new cities can be added without design changes.

## Assumptions

- The site covers five cities at launch, with the ability to add more later.
- Content is in English only.
- Content is written as general travel information, not live data. Prices, opening hours, and transport details are described as approximate and dated to when they were written.
- No real-time data such as weather feeds, live prices, or availability.
- No user accounts, comments, reviews, booking, or payments.
- No contact form, or a contact method is a simple external link (assumed mailto or social link).
- No analytics or tracking scripts are included by default. No cookie banner is needed as a result.
- Hosting is a generic static host. No server-side features are required.
- The site is built manually by the owner, with an optional automated build on commit.
- Search or filtering, if present, works on the client side over the already-generated content.
- Photos are royalty-free with attribution listed in the footer or on a credits section.
- Maps are external links, not embedded map widgets.
- The logo and brand are created as simple placeholders.
- Accessibility follows common guidelines, including keyboard navigation, alt text for images, and sufficient contrast.
- Performance goal: fast loading on mobile networks, achieved by static output, optimized images, and minimal JavaScript.
- SEO basics are included: a descriptive title and short description per page, and readable addresses for each city.
- The site is not multilingual. Adding languages later is out of scope for now.
- The owner has no existing content management tooling and will edit content through the project's text sources.
- The design is consistent across all city pages, with no per-city custom layouts.
- The site will be maintained by a single owner with basic technical skills.

## Next Step

The next stage is planning: deciding how this will be implemented, including the technology choice, the content model, the components, and the packages needed. Tasks and implementation come after that.