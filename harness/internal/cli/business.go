package cli

import (
	"fmt"
	"io"
	"os"
	"syscall"

	"orq/internal/business"
)

func readBusiness(casePath, resultPath string) (business.Report, error) {
	read := func(path string) ([]byte, error) {
		f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK|syscall.O_NOFOLLOW, 0)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		info, err := f.Stat()
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() || info.Size() > business.MaxBytes {
			return nil, fmt.Errorf("%s: se requiere un archivo regular de hasta %d bytes", path, business.MaxBytes)
		}
		return io.ReadAll(io.LimitReader(f, business.MaxBytes+1))
	}
	cases, err := read(casePath)
	if err != nil {
		return business.Report{}, err
	}
	results, err := read(resultPath)
	if err != nil {
		return business.Report{}, err
	}
	return business.Evaluate(cases, results)
}
