package template

import (
	"io/fs"
	"text/template"
)

type CompatibleWrapper[Type any] struct {
	Base[Type]
	WrapperCallback func(Type) Template
}

func NewCompatibleWrapper[Type any](
	base Base[Type],
	wrapperCallback func(Type) Template,
) *CompatibleWrapper[Type] {

	return &CompatibleWrapper[Type]{
		Base:            base,
		WrapperCallback: wrapperCallback,
	}
}

func (t *CompatibleWrapper[Type]) Unwrap() any {

	return t.Base
}

func (t *CompatibleWrapper[Type]) WrapError(target Type, err error) (Template, error) {

	if err != nil {
		return nil, err
	}
	return t.WrapperCallback(target), nil
}

func (t *CompatibleWrapper[Type]) Parse(text string) (Template, error) {

	return t.WrapError(t.Base.Parse(text))
}

func (t *CompatibleWrapper[Type]) ParseFS(fs fs.FS, patterns ...string) (Template, error) {

	return t.WrapError(t.Base.ParseFS(fs, patterns...))
}

func (t *CompatibleWrapper[Type]) ParseFiles(filenames ...string) (Template, error) {

	return t.WrapError(t.Base.ParseFiles(filenames...))
}

func (t *CompatibleWrapper[Type]) ParseGlob(pattern string) (Template, error) {

	return t.WrapError(t.Base.ParseGlob(pattern))
}

func (t *CompatibleWrapper[Type]) Templates() []Template {

	templates := t.Base.Templates()

	results := make([]Template, 0, len(templates))

	for _, val := range templates {

		results = append(results, t.WrapperCallback(val))
	}

	return results
}

func (t *CompatibleWrapper[Type]) Funcs(fm template.FuncMap) Template {

	return t.WrapperCallback(t.Base.Funcs(fm))
}

func (t *CompatibleWrapper[Type]) Option(opt ...string) Template {

	return t.WrapperCallback(t.Base.Option(opt...))
}

func (t *CompatibleWrapper[Type]) New(name string) Template {

	return t.WrapperCallback(t.Base.New(name))
}

func (t *CompatibleWrapper[Type]) Delims(left, right string) Template {

	return t.WrapperCallback(t.Base.Delims(left, right))
}

func (t *CompatibleWrapper[Type]) Lookup(name string) Template {

	return t.WrapperCallback(t.Base.Lookup(name))
}

func (t *CompatibleWrapper[Type]) Clone() (Template, error) {

	return t.WrapError(t.Base.Clone())
}
