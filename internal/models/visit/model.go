package visit

type Visit struct {
	ID               int64   `json:"id"`
	DocumentType     string  `json:"document_type"`
	IdentityNumber   string  `json:"identity_number"`
	Name             string  `json:"name"`
	BirthPlace       string  `json:"birth_place"`
	BirthDate        string  `json:"birth_date"`
	Gender           string  `json:"gender"`
	Address          string  `json:"address"`
	Category         string  `json:"category"`
	Company          string  `json:"company"`
	Host             string  `json:"host"`
	WorkPermitNumber string  `json:"work_permit_number"`
	Purpose          string  `json:"purpose"`
	Photo            string  `json:"-"`
	VerifierID       int64   `json:"-"`
	Verifier         string  `json:"verifier"`
	Status           string  `json:"status"`
	CheckedInAt      string  `json:"checked_in_at"`
	CheckedOutAt     *string `json:"checked_out_at"`
}

type Summary struct {
	ID             int64   `json:"id"`
	DocumentType   string  `json:"document_type"`
	IdentityNumber string  `json:"identity_number"`
	Name           string  `json:"name"`
	Category       string  `json:"category"`
	Company        string  `json:"company"`
	Host           string  `json:"host"`
	Purpose        string  `json:"purpose"`
	Status         string  `json:"status"`
	CheckedInAt    string  `json:"checked_in_at"`
	CheckedOutAt   *string `json:"checked_out_at"`
}
