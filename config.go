package feluqa

import "feluqa/config"

type Config = config.Config
type Source = config.Source

func Build(sources ...Source) (Config, error) { return config.Build(sources...) }
