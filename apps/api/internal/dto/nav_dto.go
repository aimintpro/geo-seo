package dto

type NavItemDTO struct {
	ID       uint        `json:"id"`
	Label    string      `json:"label"`
	Path     string      `json:"path"`
	Icon     string      `json:"icon"`
	Order    int         `json:"order"`
	Status   string      `json:"status"`
	ParentID *uint       `json:"parent_id,omitempty"`
	Type     string      `json:"type"`
	Children []NavItemDTO `json:"children,omitempty"`
}

type CreateNavRequest struct {
	Label    string `json:"label" binding:"required"`
	Path     string `json:"path"`
	Icon     string `json:"icon"`
	Order    int    `json:"order"`
	Status   string `json:"status"`
	ParentID *uint  `json:"parent_id"`
	Type     string `json:"type"`
}

type UpdateNavRequest struct {
	Label    string `json:"label"`
	Path     string `json:"path"`
	Icon     string `json:"icon"`
	Order    int    `json:"order"`
	Status   string `json:"status"`
	ParentID *uint  `json:"parent_id"`
	Type     string `json:"type"`
}

type ReorderNavRequest struct {
	Items []NavItemOrder `json:"items" binding:"required"`
}

type NavItemOrder struct {
	ID       uint  `json:"id" binding:"required"`
	Order    int   `json:"order"`
	ParentID *uint `json:"parent_id"`
}
