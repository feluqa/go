package panel

import (
	mediapkg "go.feluqa.numerimondes.com/media"
)

// mediaIngestor adapts panel configuration to the media package's ingestion service.
func (p *Panel) mediaIngestor() mediapkg.Ingestor {
	return mediapkg.Ingestor{Config: p.Media, Uploads: p.Uploads}
}
