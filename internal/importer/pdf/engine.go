// Package pdf reads PDF files with PDFium, which runs as WebAssembly and has no access to the disk or the network.
package pdf

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/klippa-app/go-pdfium"
	pdfiumerrors "github.com/klippa-app/go-pdfium/errors"
	"github.com/klippa-app/go-pdfium/references"
	"github.com/klippa-app/go-pdfium/requests"
	"github.com/klippa-app/go-pdfium/webassembly"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/experimental"

	"github.com/matthewyoungjr/preface/internal/importer"
)

const (
	// One file is open for reading and one for an import. The third is spare.
	maxOpenFiles = 3
	// A WebAssembly page has 64 KB, so this is 1 GB for each file.
	memoryPages = 16_384
	openTimeout = 30 * time.Second
)

// Engine starts PDFium when the first file opens.
type Engine struct {
	cacheDir string
	mutex    sync.Mutex
	pool     pdfium.Pool
}

// NewEngine keeps the compiled PDFium in cacheDir. Without it, each start of the app takes a second longer.
func NewEngine(cacheDir string) *Engine {
	return &Engine{cacheDir: cacheDir}
}

func (e *Engine) start() (pdfium.Pool, error) {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	if e.pool != nil {
		return e.pool, nil
	}
	cache, err := wazero.NewCompilationCacheWithDir(e.cacheDir)
	if err != nil {
		return nil, fmt.Errorf("open pdfium cache: %w", err)
	}
	pool, err := webassembly.Init(webassembly.Config{
		MaxTotal: maxOpenFiles,
		// The default gives PDFium the whole disk.
		FSConfig: wazero.NewFSConfig(),
		RuntimeConfig: wazero.NewRuntimeConfig().
			WithCoreFeatures(api.CoreFeaturesV2 | experimental.CoreFeaturesExceptionHandling).
			WithMemoryLimitPages(memoryPages).
			WithCompilationCache(cache),
	})
	if err != nil {
		return nil, errors.Join(fmt.Errorf("start pdfium: %w", err), cache.Close(context.Background()))
	}
	e.pool = pool
	return pool, nil
}

// File is an open PDF. It has a PDFium of its own, so closing it frees all its memory.
// Use it from one goroutine at a time.
type File struct {
	source   *os.File
	pdfium   pdfium.Pdfium
	document references.FPDF_DOCUMENT
}

func (e *Engine) Open(path string) (*File, error) {
	pool, err := e.start()
	if err != nil {
		return nil, err
	}
	source, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open pdf: %w", err)
	}
	instance, err := pool.GetInstance(openTimeout)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("start pdfium: %w", err), source.Close())
	}
	f := &File{source: source, pdfium: instance}
	if err := f.load(); err != nil {
		return nil, errors.Join(err, f.Close())
	}
	return f, nil
}

// load lets PDFium read the parts it needs, so a large file does not fill the memory.
func (f *File) load() error {
	info, err := f.source.Stat()
	if err != nil {
		return fmt.Errorf("read file details: %w", err)
	}
	if info.Size() == 0 {
		return fmt.Errorf("%w: empty file", importer.ErrDamaged)
	}
	opened, err := f.pdfium.OpenDocument(&requests.OpenDocument{FileReader: f.source, FileReaderSize: info.Size()})
	switch {
	case errors.Is(err, pdfiumerrors.ErrPassword):
		return importer.ErrPassword
	case errors.Is(err, pdfiumerrors.ErrSecurity):
		return importer.ErrProtected
	case err != nil:
		return fmt.Errorf("%w: %w", importer.ErrDamaged, err)
	}
	f.document = opened.Document
	return nil
}

func (f *File) Close() error {
	return errors.Join(f.pdfium.Close(), f.source.Close())
}
