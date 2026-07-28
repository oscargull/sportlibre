package structs

type Stream struct {
	P2P  bool   `json:"p2p"`
	Name string `json:"name"`
	Lang string `json:"lang"`
	Type string `json:"type"`
	Kbps string `json:"kbps"`
	URL  string `json:"url"`
}

type SportsEvent struct {
	StartISO    string   `json:"start"`       // from meta[itemprop=startDate]
	Sport       string   `json:"sport"`       // from .menutitle span.en, e.g. "Football", "Tennis"
	Competition string   `json:"competition"` // from menutitle, e.g. "UEFA Champions League", "ATP Los Cabos"
	Title       string   `json:"title"`       // itemprop=name
	Streams     []Stream `json:"streams"`
}
