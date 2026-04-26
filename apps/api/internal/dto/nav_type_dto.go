package dto

type NavTypeDTO struct {
	ID          uint         `json:"id"`
	Name        string       `json:"name"`
	Slug        string       `json:"slug"`
	Description string       `json:"description"`
	Icon        string       `json:"icon"`
	Color       string       `json:"color"`
	Order       int          `json:"order"`
	Links       []NavLinkDTO `json:"links,omitempty"`
}

type NavLinkDTO struct {
	ID          uint   `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	URL         string `json:"url"`
	Logo        string `json:"logo"`
	NavTypeID   uint   `json:"nav_type_id"`
	Status      string `json:"status"`
	Order       int    `json:"order"`
}

type CreateNavTypeRequest struct {
	Name        string `json:"name" binding:"required"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Color       string `json:"color"`
	Order       int    `json:"order"`
}

type UpdateNavTypeRequest struct {
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Color       string `json:"color"`
	Order       int    `json:"order"`
}

type CreateNavLinkRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
	URL         string `json:"url" binding:"required"`
	Logo        string `json:"logo"`
	NavTypeID   uint   `json:"nav_type_id" binding:"required"`
	Status      string `json:"status"`
	Order       int    `json:"order"`
}

type UpdateNavLinkRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	URL         string `json:"url"`
	Logo        string `json:"logo"`
	Status      string `json:"status"`
	Order       int    `json:"order"`
}
