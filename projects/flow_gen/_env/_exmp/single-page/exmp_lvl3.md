# coffee shop landing page

create a single page site for a small coffee shop called "Morning Bean"
 - the goal is to make people visit the shop
 - the visitors are locals and tourists, mostly on a phone
 - the content rarely changes and is edited by hand in the html

## files
- `index.html` - all the content
- `css/style.css` - all the styles
- `js/main.js` - menu toggle, menu filter and the open now label

## sections
- header
  - shop name on the left, links to the sections on the right
  - sticky on scroll, collapses to a toggle button under 768px
- hero
  - title: "Morning Bean"
  - slogan: "Good coffee, slow mornings"
  - button "Find us" scrolls to the location section
- menu
  - filter buttons: all, coffee, tea, pastries
  - coffee: espresso 2.00, cappuccino 3.20, flat white 3.50, filter coffee 3.00
  - tea: green tea 2.50, earl grey 2.50, mint tea 2.80
  - pastries: croissant 2.40, cinnamon roll 3.10, banana bread 2.90
  - prices are in EUR
- about
  - opened in 2015 by two friends, beans are roasted in the shop every Monday
- location
  - address: 12 Example Street, Sampletown
  - Monday to Friday 07:30 - 18:00, Saturday 09:00 - 16:00, Sunday closed
  - label "open now" or "closed", calculated from the visitor local time
- footer
  - phone: 555 0100, email: hello@example.com
  - placeholder links for instagram and facebook

## style
- colors: background #faf5ee, text #2f2119, primary #7a4b2a, accent #d99b5f
- fonts: Georgia for titles, system sans-serif for text
- spacing scale: 4px, 8px, 16px, 32px, 64px
- max content width 1080px
- all colors, fonts, sizes and spacing are css variables
- no images, use css shapes and colors for decoration

## behaviour
- smooth scroll, disabled when the visitor prefers reduced motion
- all the content is readable when js is disabled
- all controls work with a keyboard and have a visible focus

## rules
- static html, css and js, no build and no backend
- no libraries, no external fonts and no external requests

## expected result
- `index.html` opens directly from the disk and works
- no horizontal scroll at 320px width
- valid semantic html with one h1
