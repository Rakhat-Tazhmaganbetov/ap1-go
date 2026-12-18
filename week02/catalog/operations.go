package catalog

import "strings"

// The index stores only positions, so a rename changes just the book.
func (c *Catalog) Rename(id int, title string) error {
	i, ok := c.byID[id]
	if !ok {
		return ErrNotFound
	}
	c.books[i].Title = title
	return nil
}

func (c *Catalog) Search(q string) []Book {
	q = strings.ToLower(q)
	var matches []Book
	for _, book := range c.books {
		if strings.Contains(strings.ToLower(book.Title), q) {
			matches = append(matches, book)
		}
	}
	return matches
}

func (c *Catalog) Remove(id int) error {
	i, ok := c.byID[id]
	if !ok {
		return ErrNotFound
	}
	c.books = append(c.books[:i], c.books[i+1:]...)
	delete(c.byID, id)
	for j := i; j < len(c.books); j++ {
		c.byID[c.books[j].ID] = j
	}
	return nil
}
