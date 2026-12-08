package ui

import "go.feluqa.numerimondes.com"

func init() {
	err := feluqa.ExposeViews(feluqa.ViewConfig{
		Frontend: []feluqa.FrontendSource{{
			Framework: "react",
			Package:   "go.feluqa.numerimondes.com/panels/ui",
			Entry:     "src/index.ts",
		}},
	})
	if err != nil {
		panic(err)
	}
}
