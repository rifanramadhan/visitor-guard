package dashboard

type Point struct {
	Label    string `json:"label"`
	CheckIn  int    `json:"check_in"`
	CheckOut int    `json:"check_out"`
}

type Totals struct {
	Today      int `json:"today"`
	Active     int `json:"active"`
	CheckedOut int `json:"checked_out"`
	Regular    int `json:"regular"`
	Vendor     int `json:"vendor"`
	DataCenter int `json:"data_center"`
}

type Dashboard struct {
	Totals
	Trend []Point `json:"trend"`
}
