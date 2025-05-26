package models

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

const PagePathFormat = "data/%s.txt"

type Page struct {
	Title string
	Body  []byte
}

func NewPage(name string) Page {
	p := Page{
		Title: name,
		Body:  make([]byte, 0),
	}

	return p
}

func (p *Page) Load() error {
	filename := filepath.Clean(fmt.Sprintf(PagePathFormat, p.Title))

	body, err := os.ReadFile(filename)
	if err != nil {
		return err
	}

	p.Body = body

	return nil
}

func (p *Page) Save() error {
	if err := os.Mkdir("data", 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}

	filename := filepath.Clean(fmt.Sprintf(PagePathFormat, p.Title))

	f, err := os.Create(filename)
	if err != nil {
		return err
	}

	defer f.Close()

	if _, err := f.Write(p.Body); err != nil {
		return err
	}

	return nil
}
