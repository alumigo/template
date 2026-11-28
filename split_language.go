package template

import "golang.org/x/text/language"

func SplitLanguage(
	parent Template,
	includeParent bool,
) (map[language.Tag]Template, error) {

	templates := Split(parent, includeParent)

	mapped := make(map[language.Tag]Template, len(templates))

	for _, template := range templates {

		name := template.Name()

		tag, err := language.Parse(name)
		if err != nil {
			return nil, err
		}

		mapped[tag] = template
	}

	return mapped, nil
}
