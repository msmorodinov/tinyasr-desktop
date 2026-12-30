// Install an optional model explicitly, outside the offline app.
package main

import (
	"compress/gzip"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
	"tinyasr-desktop/internal/config"
	"tinyasr-desktop/internal/models"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: go run ./cmd/install-language de")
	}
	dir, err := config.Dir()
	if err != nil {
		log.Fatal(err)
	}
	if err := Install(context.Background(), dir, os.Args[1], func(n int) { fmt.Printf("\r%d%%", n) }); err != nil {
		log.Fatal(err)
	}
	fmt.Println()
}

type pack struct {
	size   int64
	digest string
}

func Install(ctx context.Context, dir, code string, progress func(int)) error {
	url, size, digest := models.DownloadInfo(code)
	if url == "" || models.Bundled(code) {
		return errors.New("invalid download")
	}
	if models.Installed(dir, code) {
		return nil
	}
	return (pack{size, digest}).download(ctx, url, models.Path("", dir, code), progress)
}

var ErrIntegrity = errors.New("language pack failed integrity check")

// Verify compressed bytes against the pinned LFS digest before unpacking.
// Only a complete, closed file is ever visible at the recognizer's path.
func (p pack) download(ctx context.Context, url, dest string, progress func(int)) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept-Encoding", "identity")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("model server: %s", resp.Status)
	}
	if resp.ContentLength >= 0 && resp.ContentLength != p.size {
		return ErrIntegrity
	}
	dir := filepath.Dir(dest)
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	compressed, err := os.CreateTemp(dir, ".download-*")
	if err != nil {
		return err
	}
	defer os.Remove(compressed.Name())
	defer compressed.Close()
	hash := sha256.New()
	dst := io.MultiWriter(compressed, hash)
	last := 0
	buf := make([]byte, 64*1024)
	var total int64
	for {
		n, e := resp.Body.Read(buf)
		if n > 0 {
			if _, err = dst.Write(buf[:n]); err != nil {
				return err
			}
			total += int64(n)
			if total > p.size {
				return ErrIntegrity
			}
			if percent := int(total * 100 / p.size); percent != last {
				last = percent
				progress(min(100, percent))
			}
		}
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
	}
	if total != p.size || fmt.Sprintf("%x", hash.Sum(nil)) != p.digest {
		return ErrIntegrity
	}
	if _, err = compressed.Seek(0, 0); err != nil {
		return err
	}
	reader, err := gzip.NewReader(compressed)
	if err != nil {
		return err
	}
	defer reader.Close()
	out, err := os.CreateTemp(dir, ".unpack-*")
	if err != nil {
		return err
	}
	defer os.Remove(out.Name())
	size, err := io.Copy(out, io.LimitReader(reader, 128<<20))
	closeErr := out.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if size == 0 || size >= 128<<20 {
		return ErrIntegrity
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	return os.Rename(out.Name(), dest)
}
