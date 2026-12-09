package panel

import (
	"fmt"
	querydata "go.feluqa.numerimondes.com/data"
)

func pageWindow(page, perPage int) querydata.Window {
	return querydata.Window{Offset: (max(page, 1) - 1) * perPage, Limit: perPage}
}

func errDriver(endpoint string) error {
	return fmt.Errorf("panel: %s needs a data.QueryDriver: set Panel.Driver or Table.Driver", endpoint)
}
