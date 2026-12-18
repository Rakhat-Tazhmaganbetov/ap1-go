# Week 2 — Book Catalog

The slice keeps the books in the order they were added. The map connects each book ID to its position in the slice, so we can find a book or check for a duplicate without going through the whole slice. When I add a new book, I append it to the slice and store its position in the map. Each book is stored in one place.

## Run from week02

- `go run .` runs the catalog demo, Intermediate (I1-I4) and Advanced (A1-A4).
- `go run ./basic` runs Basic (B1-B4).

## A4: Finding a book among 100,000 books

Catalog is usually faster because the map finds the position by ID in constant time on average. SliceCatalog checks the books one by one and may need to inspect all 100,000 entries.
