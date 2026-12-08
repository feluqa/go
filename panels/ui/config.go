package ui

import "go.feluqa.numerimondes.com/view"

func init() {
	err := view.Expose(view.Config{
		Frontend: []view.FrontendSource{{
			Framework: "react",
			Package:   "go.feluqa.numerimondes.com/panels/ui",
			Entry:     "src/index.ts",
		}},
	})
	if err != nil {
		panic(err)
	}
}
