package logging

import (
	"fmt"
	"io"
	"os"
	"sync"
)

type RotatingWriter struct {
	mu       sync.Mutex
	path     string
	max      int64
	retained int
	file     *os.File
	size     int64
}

func New(path string, max int64, retained int) (*RotatingWriter, error) {
	w := &RotatingWriter{path: path, max: max, retained: retained}
	if err := w.open(); err != nil {
		return nil, err
	}
	return w, nil
}
func (w *RotatingWriter) open() error {
	f, err := os.OpenFile(w.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return err
	}
	w.file = f
	w.size = st.Size()
	return nil
}
func (w *RotatingWriter) rotate() error {
	if w.file != nil {
		w.file.Close()
	}
	for i := w.retained - 1; i >= 1; i-- {
		os.Rename(fmt.Sprintf("%s.%d", w.path, i), fmt.Sprintf("%s.%d", w.path, i+1))
	}
	os.Rename(w.path, w.path+".1")
	w.size = 0
	return w.open()
}
func (w *RotatingWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.size+int64(len(p)) > w.max {
		if err := w.rotate(); err != nil {
			return 0, err
		}
	}
	n, err := w.file.Write(p)
	w.size += int64(n)
	return n, err
}
func (w *RotatingWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file == nil {
		return nil
	}
	return w.file.Close()
}

var _ io.WriteCloser = (*RotatingWriter)(nil)
