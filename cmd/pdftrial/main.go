// Command pdftrial converts PDFs into the internal book and reports how well that worked.
// It is a trial for P1 and not part of the app. The findings are in docs/pdf-trial.md.
package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	out := flag.String("out", "trial-books/output", "folder for the previews")
	flag.Parse()
	if flag.NArg() == 0 {
		log.Fatal("usage: pdftrial [-out folder] file.pdf ...")
	}
	if err := run(*out, flag.Args()); err != nil {
		log.Fatal(err)
	}
}

func run(out string, paths []string) (err error) {
	reader, err := newPDFReader()
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, reader.close()) }()

	for _, path := range paths {
		if err := try(reader, path, out); err != nil {
			fmt.Printf("%s: FAILED: %v\n", filepath.Base(path), err)
		}
	}
	return nil
}

func try(reader *pdfReader, path, out string) (err error) {
	dir := filepath.Join(out, strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))
	if err := os.MkdirAll(filepath.Join(dir, "images"), 0o700); err != nil {
		return err
	}
	start := time.Now()
	doc, err := reader.open(path)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, doc.close()) }()

	pages, err := doc.readPages()
	if err != nil {
		return err
	}
	readTime := time.Since(start)
	converted := convert(pages, doc.outline())
	if err := doc.saveRegions(converted.blocks, filepath.Join(dir, "images")); err != nil {
		return err
	}
	printReport(filepath.Base(path), pages, converted, readTime, time.Since(start))
	return writePreview(dir, converted)
}
