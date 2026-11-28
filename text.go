package template

import "text/template"

func NewText(t *template.Template) Template {

	return NewCompatibleWrapper[*template.Template](t, NewText)
}
