package readers

import "os"

type LocalReader struct {
	fName string
}

func NewLocalReader(fName string) *LocalReader {
	return &LocalReader{fName: fName}
}

func (l *LocalReader) Read() ([]byte, error) {
	return os.ReadFile(l.fName)
}
