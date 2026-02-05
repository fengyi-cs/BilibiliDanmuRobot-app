package diag

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"time"
)

type ExportOptions struct {
	ConfigPaths []string
	LogDir      string
	MaxLogBytes int64
}

func Export(opts ExportOptions) ([]byte, error) {
	buf := &bytes.Buffer{}
	zw := zip.NewWriter(buf)

	for _, cfg := range opts.ConfigPaths {
		_ = addFile(zw, cfg, "config/"+filepath.Base(cfg))
	}
	if opts.LogDir != "" {
		_ = addDir(zw, opts.LogDir, "logs", opts.MaxLogBytes)
	}

	_ = addMetadata(zw)
	_ = zw.Close()
	return buf.Bytes(), nil
}

func addMetadata(zw *zip.Writer) error {
	name := "meta/created.txt"
	writer, err := zw.Create(name)
	if err != nil {
		return err
	}
	_, err = writer.Write([]byte(time.Now().Format(time.RFC3339)))
	return err
}

func addFile(zw *zip.Writer, path, name string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	writer, err := zw.Create(name)
	if err != nil {
		return err
	}
	_, err = writer.Write(data)
	return err
}

func addDir(zw *zip.Writer, dir, prefix string, maxBytes int64) error {
	return filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		if maxBytes > 0 && info.Size() > maxBytes {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return nil
		}
		name := filepath.ToSlash(filepath.Join(prefix, rel))
		writer, err := zw.Create(name)
		if err != nil {
			return nil
		}
		file, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer file.Close()
		_, _ = io.Copy(writer, file)
		return nil
	})
}
