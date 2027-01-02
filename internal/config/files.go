package config

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/cplieger/go/filesafe"
	"go.escarcelle.dev/potence/internal/documents"
	"go.escarcelle.dev/potence/internal/vocab"
)

// RepositoryFile is the name of the repository configuration at the target root.
const RepositoryFile = "potence.json"

// Document is one configuration document: the file it was read from, which every
// provenance entry the document supplies names, and its contents. Data is nil when
// no document exists at Path.
type Document struct {
	Path string
	Data []byte
}

// ReadDocuments reads the configuration documents one invocation names: the
// repository configuration at the target root, read as [documents.Read] reads
// a document there, which may be absent, and the central configuration at
// central, which is read when central is not empty and must then exist. A
// document over [vocab.DocumentMaxBytes] is an [*Error], and so is a target
// that still holds a settings file under the name deadset read.
func ReadDocuments(ctx context.Context, target, central string) (repository, centralDocument Document, err error) {
	if refused := refuseFormer(target); refused != nil {
		return Document{}, Document{}, refused
	}
	repository = Document{Path: filepath.Join(target, RepositoryFile)}
	repository.Data, err = documents.Read(ctx, target, RepositoryFile)
	if errors.Is(err, fs.ErrNotExist) {
		repository.Data, err = nil, nil
	}
	if err != nil {
		return repository, Document{}, readError(repository.Path, err)
	}
	if central == "" {
		return repository, Document{}, nil
	}
	centralDocument = Document{Path: central}
	centralDocument.Data, err = readNamed(ctx, central)
	if err != nil {
		return repository, centralDocument, readError(central, err)
	}
	return repository, centralDocument, nil
}

// refuseFormer refuses a target that holds a settings file of deadset, as
// potence was called, without the one that took its place: overlooked, every
// decision it records would be lost without a word.
func refuseFormer(target string) error {
	for _, ending := range []string{".json", "-ignore.json", "-baseline.json", "-edges.json"} {
		former, now := "deadset"+ending, "potence"+ending
		if _, err := os.Lstat(filepath.Join(target, former)); err != nil {
			continue
		}
		if _, err := os.Lstat(filepath.Join(target, now)); errors.Is(err, fs.ErrNotExist) {
			return &Error{Message: fmt.Sprintf("%s: deadset is called potence now and reads %s; https://github.com/escarcelle/potence/blob/dev/docs/migrating.md says how to change this file", former, now)}
		}
	}
	return nil
}

// readNamed reads the document at a path the invocation names, a relative
// path from the working directory, since [filesafe.ReadBounded] takes only an
// absolute one.
func readNamed(ctx context.Context, path string) ([]byte, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	return filesafe.ReadBounded(ctx, absolute, vocab.DocumentMaxBytes)
}

// readError is the error reading the configuration at path failed with, naming
// path. A cause that is itself an [*fs.PathError], as an open's is, is reduced
// to its reason, so the file is named once; filesafe's causes name no file. A
// cause that wraps a path error keeps its whole text.
func readError(path string, err error) error {
	if errors.Is(err, filesafe.ErrFileTooLarge) {
		return &Error{Message: fmt.Sprintf("%s: the configuration is larger than the %d bytes one may hold", path, vocab.DocumentMaxBytes)}
	}
	if pathErr, held := err.(*fs.PathError); held {
		err = pathErr.Err
	}
	return fmt.Errorf("read the configuration %s: %w", path, err)
}
