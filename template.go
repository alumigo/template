package template

import (
	"io"
	"io/fs"
	"text/template"
)

type Template interface {
	Unwrap() any
	Base[Template]
}

type Base[Type any] interface {
	Name() string
	Execute(w io.Writer, data any) error
	ExecuteTemplate(w io.Writer, name string, data any) error
	Templates() []Type
	Parse(text string) (Type, error)
	ParseFS(fs fs.FS, patterns ...string) (Type, error)
	ParseFiles(filenames ...string) (Type, error)
	ParseGlob(pattern string) (Type, error)
	Funcs(fm template.FuncMap) Type
	Option(opt ...string) Type
	New(name string) Type
	Delims(left, right string) Type
	Lookup(name string) Type
	Clone() (Type, error)
}
