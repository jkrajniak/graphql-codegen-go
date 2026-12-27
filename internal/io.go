package internal

import (
	"fmt"
	"go/format"
	"os"
	"path/filepath"
)

type Outputer interface {
	Write(s string) error
	Writeln(s string) error
	Close() error
	Flush() error
}

type STDOutput struct {
	buff []byte
}

func NewSTDOutput() *STDOutput {
	return &STDOutput{buff: []byte{}}
}

func (o *STDOutput) Write(s string) error {
	o.buff = append(o.buff, []byte(s)...)
	return nil
}
func (o *STDOutput) Writeln(s string) error {
	o.buff = append(o.buff, []byte(s)...)
	o.buff = append(o.buff, []byte("\n")...)
	return nil
}

func (o *STDOutput) Flush() error {
	out, err := format.Source(o.buff)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Failed to format the source", err)
		fmt.Fprintln(os.Stderr, string(o.buff))
		return err
	}
	fmt.Print(string(out))
	return nil
}

func (o *STDOutput) Close() error {
	return o.Flush()
}

type FileOutput struct {
	path string
	buff []byte
}

// NewOutput returns an output writing to the file at path, or to stdout if path is empty.
func NewOutput(path string) (Outputer, error) {
	if path == "" {
		return NewSTDOutput(), nil
	}
	return NewFileOutput(path)
}

func NewFileOutput(fName string) (*FileOutput, error) {
	if err := os.MkdirAll(filepath.Dir(fName), 0777); err != nil {
		return nil, err
	}
	return &FileOutput{path: fName, buff: []byte{}}, nil
}
func (o *FileOutput) Write(s string) error {
	o.buff = append(o.buff, []byte(s)...)
	return nil
}
func (o *FileOutput) Writeln(s string) error {
	o.buff = append(o.buff, []byte(s)...)
	o.buff = append(o.buff, []byte("\n")...)
	return nil
}

func (o *FileOutput) Close() error {
	return o.Flush()
}

// Flush formats the buffered source and only then replaces the file,
// so a failed run leaves an existing file untouched.
func (o *FileOutput) Flush() error {
	out, err := format.Source(o.buff)
	if err != nil {
		return err
	}
	return os.WriteFile(o.path, out, 0666)
}
