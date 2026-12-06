package feluqa

import "go.feluqa.numerimondes.com/config"

type Config = config.Config
type Source = config.Source

func Build(sources ...Source) (Config, error) { return config.Build(sources...) }
