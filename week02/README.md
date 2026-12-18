# Week 2 — Book Catalog

The slice keeps the books in the order they were added. The map connects each book ID to its position in the slice, so we can find a book or check for a duplicate without going through the whole slice. When I add a new book, I append it to the slice and store its position in the map. Each book is stored in one place.

Run the catalog from `week02` with `go run .`.
Run B1-B4 with `go run ./basic`.
