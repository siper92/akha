# book club site

create a site with a backend and an api for a book club called "Shelf"
 - the goal is to keep a shared list of books with reviews
 - visitors can read everything, only members can change data

## pages
- books: list of all the books with search
- book: details and reviews of one book
- add book: form for members
- login and register

## data
- user: name, email, password
- book: title, author, year, description
- review: book, user, rating from 1 to 5, text

## api
- register, login and logout
- list, search, read, create, update and delete books
- list, create and delete reviews

## style
- simple and modern, works on mobile and desktop

## rules
- go server with gin, sqlite3 and sqlc
- html, css and js frontend that uses the api
- members can change only the books and reviews they created
