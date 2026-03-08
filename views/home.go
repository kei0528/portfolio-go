package views

import (
	"fmt"

	"kei0528/portfolio-go/statics"

	"github.com/a-h/templ"
)

func HomePage() templ.Component {
	contents := statics.GetContents()

	fmt.Println("Contents: %v\n", contents)

	return Home(contents)
}
