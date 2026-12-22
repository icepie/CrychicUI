package navigation

import "fmt"

// tabs checks a tab component's labels and active index.
func tabs(component, label string, names []string, active *int) {
	if label == "" || len(names) == 0 || active == nil || !valid(*active, len(names)) {
		panic(fmt.Sprintf("navigation: %s needs a label, tabs and an active index", component))
	}
}
