package library

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/matthewyoungjr/preface/internal/importer"
	"github.com/matthewyoungjr/preface/internal/importer/pdf"
	"github.com/matthewyoungjr/preface/internal/store"
)

// backupName starts the name of the backup of a repair. The usual cleanup of backups does not touch this name.
const backupName = "library-before-repair"

// Repair tells how far the app is with the PDFs that an older version of it converted.
type Repair struct {
	// Current is the number of the book that is being converted. Total is 0 when there is nothing to do.
	Current int `json:"current"`
	Total   int `json:"total"`
	// Problem tells why no book can be converted. It is empty when all is well.
	Problem string `json:"problem"`
}

type repairState struct {
	mutex sync.Mutex
	now   Repair
}

func (r *repairState) set(now Repair) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.now = now
}

func (l *Library) Repair() Repair {
	l.repair.mutex.Lock()
	defer l.repair.mutex.Unlock()
	return l.repair.now
}

// LostHighlights returns the highlights that the repair did not find, until the reader has seen them.
func (l *Library) LostHighlights(ctx context.Context) ([]store.LostHighlight, error) {
	return l.store.LostHighlights(ctx)
}

func (l *Library) ForgetLost(ctx context.Context) error {
	return l.store.ForgetLost(ctx)
}

// RepairPDFs converts every PDF again that an older version of the app converted. It can take minutes.
// When ctx ends, the next call continues with the books that are left.
func (l *Library) RepairPDFs(ctx context.Context, freeSpace func(folder string) (int64, error), report func(Repair)) error {
	left, err := l.store.FindOutdated(ctx, string(importer.PDF), pdf.Version)
	if err != nil || len(left) == 0 {
		return err
	}
	tell := func(now Repair) {
		l.repair.set(now)
		report(now)
	}
	tell(Repair{Current: 1, Total: len(left)})
	if err := l.backUpForRepair(ctx, left, freeSpace); err != nil {
		tell(Repair{Problem: problemOf(err)})
		return err
	}
	for total := len(left); len(left) > 0; {
		tell(Repair{Current: total - len(left) + 1, Total: total})
		if left, err = l.repairNext(ctx, left); err != nil {
			return err
		}
	}
	tell(Repair{})
	return nil
}

// repairNext returns the books that are left. A book that opens during its conversion stays in the list.
func (l *Library) repairNext(ctx context.Context, left []string) ([]string, error) {
	id, err := l.open.waitForClosed(ctx, left)
	if err != nil {
		return nil, err
	}
	err = l.convertAgain(ctx, id)
	if errors.Is(err, errBookOpen) {
		return left, nil
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	// The reader can remove a book during its conversion.
	if err != nil && !errors.Is(err, store.ErrNoBook) {
		slog.Error("convert book again", "book", id, "error", err)
		if err := l.store.MarkFailed(ctx, id, pdf.Version); err != nil {
			return nil, err
		}
	}
	return slices.DeleteFunc(left, func(other string) bool { return other == id }), nil
}

type spaceError struct{ needed int64 }

func (e spaceError) Error() string {
	return fmt.Sprintf("the repair needs %d bytes of free disk space", e.needed)
}

func problemOf(err error) string {
	if noSpace, ok := errors.AsType[spaceError](err); ok {
		return fmt.Sprintf("Your PDFs can’t be improved yet. This needs %.0f MB of free disk space.", math.Ceil(float64(noSpace.needed)/1e6))
	}
	return "Your PDFs can’t be improved yet, because the backup failed. The app tries again at the next start."
}

// backUpForRepair makes one backup for each version of the converter. A repair that continues keeps the first one.
func (l *Library) backUpForRepair(ctx context.Context, bookIDs []string, freeSpace func(string) (int64, error)) error {
	hasBackup, err := l.store.HasRepairBackup(ctx, pdf.Version)
	if err != nil || hasBackup {
		return err
	}
	unfinished := filepath.Join(l.dataDir, backupName+".unfinished")
	// An earlier start can end during the backup.
	if err := os.RemoveAll(unfinished); err != nil {
		return fmt.Errorf("remove unfinished backup: %w", err)
	}
	if err := l.checkSpace(ctx, bookIDs, freeSpace); err != nil {
		return err
	}
	if err := l.copyBooks(ctx, bookIDs, unfinished); err != nil {
		return errors.Join(err, os.RemoveAll(unfinished))
	}
	name := backupName + time.Now().Format("-2006-01-02-150405")
	if err := os.Rename(unfinished, filepath.Join(l.dataDir, name)); err != nil {
		return fmt.Errorf("name backup: %w", err)
	}
	return l.store.SaveRepairBackup(ctx, pdf.Version)
}

// checkSpace counts everything twice: once for the backup, and once for the new version of the books.
func (l *Library) checkSpace(ctx context.Context, bookIDs []string, freeSpace func(string) (int64, error)) error {
	needed, err := l.store.Size(ctx)
	if err != nil {
		return err
	}
	for _, id := range bookIDs {
		size, err := folderSize(l.imagesOf(id))
		if err != nil {
			return err
		}
		needed += size
	}
	needed *= 2
	free, err := freeSpace(l.dataDir)
	if err != nil {
		return err
	}
	if free < needed {
		return spaceError{needed}
	}
	return nil
}

func (l *Library) imagesOf(bookID string) string {
	return filepath.Join(l.dataDir, "books", bookID, "images")
}

// copyBooks copies all that a repair changes, with the same paths as in the library. The original files do not change.
func (l *Library) copyBooks(ctx context.Context, bookIDs []string, folder string) error {
	if err := os.Mkdir(folder, 0o700); err != nil {
		return fmt.Errorf("create backup folder: %w", err)
	}
	if err := l.store.CopyTo(ctx, filepath.Join(folder, "library.db")); err != nil {
		return err
	}
	for _, id := range bookIDs {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err := copyFolder(l.imagesOf(id), filepath.Join(folder, "books", id, "images")); err != nil {
			return err
		}
	}
	return nil
}

// copyFolder does nothing when the folder is not there.
func copyFolder(from, to string) error {
	if _, err := os.Stat(from); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err := os.CopyFS(to, os.DirFS(from)); err != nil {
		return fmt.Errorf("copy images: %w", err)
	}
	want, err := folderSize(from)
	if err != nil {
		return err
	}
	got, err := folderSize(to)
	if err != nil {
		return err
	}
	if got != want {
		return fmt.Errorf("the copy of the images has %d bytes, want %d", got, want)
	}
	return nil
}
