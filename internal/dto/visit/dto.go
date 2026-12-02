package visit

import "visitor-guard/internal/utils/request"

type CheckInRequest struct {
	DocumentType   string
	IdentityNumber string
	Name           string
	BirthPlace     string
	BirthDate      string
	Gender         string
	Address        string
	Category       string
	Company        string
	Host           string
	Purpose        string
	Verified       bool
	Photo          []byte
}

type CheckInResponse struct {
	ID               int64  `json:"id"`
	WorkPermitNumber string `json:"work_permit_number"`
}

type FilterRequest struct {
	request.Page
	Query    string `json:"query"`
	Category string `json:"category"`
	Status   string `json:"status"`
}
