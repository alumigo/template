package template

func Split(
	parent Template,
	includeParent bool,
) []Template {

	subTemplates := parent.Templates()

	results := make([]Template, 0, len(subTemplates))

	parentName := parent.Name()

	for _, v := range subTemplates {

		name := v.Name()
		if !includeParent {
			if name == parentName {
				continue
			}
		}

		results = append(results, v)
	}

	return results
}
