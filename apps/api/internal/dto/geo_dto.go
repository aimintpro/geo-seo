package dto

type GeoDataDTO struct {
	Title          string       `json:"title"`
	Summary        string       `json:"summary"`
	KeyTakeaways   []string     `json:"key_takeaways"`
	TargetAudience string       `json:"target_audience,omitempty"`
	ReadingTime    int          `json:"reading_time"`
	FAQ            []FAQItemDTO `json:"faq"`
	Entities       []EntityDTO  `json:"entities"`
	Outline        *OutlineDTO  `json:"outline,omitempty"`
}

type EntityDTO struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type OutlineDTO struct {
	Title   string         `json:"title"`
	Sections []SectionDTO  `json:"sections"`
}

type SectionDTO struct {
	Heading string `json:"heading"`
	Level   int    `json:"level"`
}
