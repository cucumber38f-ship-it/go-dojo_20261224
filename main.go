package main

import (
	"context"
	"flag"
	"io/fs"
	"log"
	"os"
	"os/signal"
	"path/filepath"
)

func main() {
	mb := flag.Int64("min", 10, "指定する最小限のバイト数")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	paths := make(chan string)

	go func() {
		defer close(paths)

		// ファイルを再帰検索する
		err := filepath.WalkDir(".", func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			if entry.IsDir() || filepath.Ext(path) != ".txt" {
				return nil
			}
			fi, err := os.Stat(path)
			if err != nil {
				return err
			}
			if fb := fi.Size(); fb < *mb {
				return nil
			}

			select {
			case paths <- path:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		})
		if err != nil {
			log.Fatal(err)
		}
	}()

	for path := range paths {
		log.Print(path)
	}
}
