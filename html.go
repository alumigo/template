package template

import "html/template"

func NewHtml(t *template.Template) Template {

	return NewCompatibleWrapper[*template.Template](t, NewHtml)
}
