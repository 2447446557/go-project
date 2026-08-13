package tools

import (
	"archive/tar"
	"compress/gzip"
	"io"
	"os"
	"strings"
)

// Ungzip 解压
func Ungzip(gzipFile string, destDir string) error {
	srcFile, err := os.Open(gzipFile)
	if err != nil {
		return err
	}
	defer os.Remove(gzipFile)
	gr, err := gzip.NewReader(srcFile)
	if err != nil {
		return err
	}
	defer gr.Close()
	tr := tar.NewReader(gr)
	for {
		hdr, e := tr.Next()
		if e != nil {
			if e == io.EOF {
				break
			} else {
				return e
			}
		}
		filename := destDir + "/" + hdr.Name
		file, e := createFile(filename)
		if e != nil {
			return e
		}
		io.Copy(file, tr)
	}
	return nil
}

func createFile(name string) (*os.File, error) {
	err := os.MkdirAll(string([]rune(name)[0:strings.LastIndex(name, "/")]), 0755)
	if err != nil {
		return nil, err
	}
	f, err := os.Create(name)
	if err != nil {
		return nil, err
	}
	err = os.Chmod(name, 0666)
	if err != nil {
		return nil, err
	}
	return f, nil
}

// Gzip 压缩
func Gzip(files []*os.File, dest string) error {
	d, _ := os.Create(dest)
	defer d.Close()
	gw := gzip.NewWriter(d)
	defer gw.Close()
	tw := tar.NewWriter(gw)
	defer tw.Close()
	for _, file := range files {
		err := compress(file, "", tw)
		if err != nil {
			return err
		}
	}
	return nil
}

func compress(file *os.File, prefix string, tw *tar.Writer) error {
	info, err := file.Stat()
	if err != nil {
		return err
	}
	if info.IsDir() {
		prefix = prefix + "/" + info.Name()
		fileInfos, err := file.Readdir(-1)
		if err != nil {
			return err
		}
		for _, fi := range fileInfos {
			f, err := os.Open(file.Name() + "/" + fi.Name())
			if err != nil {
				return err
			}
			err = compress(f, prefix, tw)
			if err != nil {
				return err
			}
		}
	} else {
		header, err := tar.FileInfoHeader(info, "")
		if len(prefix) > 0 {
			header.Name = prefix + "/" + header.Name
		}
		if err != nil {
			return err
		}
		err = tw.WriteHeader(header)
		if err != nil {
			return err
		}
		_, err = io.Copy(tw, file)
		file.Close()
		if err != nil {
			return err
		}
	}
	return nil
}
