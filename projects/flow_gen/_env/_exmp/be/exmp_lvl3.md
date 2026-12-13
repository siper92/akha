# book club site

create a site with a backend and an api for a book club called "Shelf"
 - the goal is to keep a shared list of books with reviews
 - up to 100 members, one server, one sqlite3 file
 - visitors can read everything, only members can change data

## layout of the project
- `cmd/` - cobra commands: `serve` and `migrate`
- `config.yaml` - addr, db path and session ttl, read with viper
- `db/schema.sql` and `db/queries.sql` - sqlc input
- `internal/` - handlers, services and the generated sqlc code
- `web/` - html, css and js, served by the go server

## data
- user
  - id, name, email (unique), password_hash, created_at
- session
  - token_hash (primary key), user_id, expires_at
- book
  - id, title, author, year, description, created_by, created_at
  - title and author are unique together
- review
  - id, book_id, user_id, rating, text, created_at
  - one review per user for a book
  - deleted together with the book

## api
- `POST /api/register` - name, email, password
- `POST /api/login` - email, password, sets the session cookie
- `POST /api/logout` - removes the session
- `GET /api/me` - the current user
- `GET /api/books?q=&page=` - search in title and author, 20 per page, with average rating
- `GET /api/books/:id` - one book with average rating
- `POST /api/books` - members only
- `PUT /api/books/:id` - only the member who created it
- `DELETE /api/books/:id` - only the member who created it
- `GET /api/books/:id/reviews` - newest first
- `POST /api/books/:id/reviews` - members only
- `DELETE /api/reviews/:id` - only the member who created it

## api rules
- request and response are json
- errors are `{"error": "message"}`
- status codes: 400 invalid input, 401 no session, 403 not the owner, 404 missing, 409 duplicate
- validation
  - name 2 to 50 characters, password 10 to 72 bytes, valid email
  - title and author 1 to 200 characters, year 0 to the current year
  - rating 1 to 5, review text up to 2000 characters

## security
- passwords are hashed with a salt, the method must be available with the allowed packages
- session cookie is HttpOnly and SameSite=Lax, Secure is set from the config
- the session token is random, only its hash is stored
- write requests are accepted only with the json content type
- user content is always inserted in the page as text, never as html

## pages
- books `/`
  - search field, list with title, author, year and average rating, paging
- book `/books/:id`
  - details, reviews and a review form for members
  - edit and delete buttons only for the owner
- add and edit book `/books/new`, `/books/:id/edit`
  - form with field errors
- login `/login` and register `/register`
  - return to the books page on success

## style
- colors: background #f7f7fa, surface #ffffff, text #22223b, primary #4a4e9e, error #b3261e
- fonts: system sans-serif, 16px base size
- spacing scale: 4px, 8px, 16px, 24px, 40px
- max content width 960px
- all colors, fonts, sizes and spacing are css variables

## behaviour
- loading, empty and error states for all the lists
- delete asks for a confirmation
- all forms work with a keyboard and have labels

## rules
- go server with gin, data from sqlite3 accessed with sqlc
- pure js and css, no libraries and no external requests
- no emails, no file uploads and no admin panel

## expected result
- `migrate` creates the DB, `serve` starts the site and the api on one address
- a new member can register, login, add a book and review it
- a member can not change the data of another member
- the data is kept after a restart
