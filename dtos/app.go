package dtos

type AppInfo struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Address string `json:"address"`
	Status  string `json:"status"`

	Products []ProductInfo `json:"products"`
}

type ProductInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Image       string `json:"image"`
	Price       int    `json:"price"`
	Volume      int    `json:"volume"`
	TasteNotes  string `json:"taste_notes"`
	Description string `json:"description"`
}
