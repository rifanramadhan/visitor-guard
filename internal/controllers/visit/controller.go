package visit

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"os"

	dto "visitor-guard/internal/dto/visit"
	"visitor-guard/internal/middleware"
	srv "visitor-guard/internal/services/visit"
	"visitor-guard/internal/utils/photo"
	"visitor-guard/internal/utils/request"
	"visitor-guard/internal/utils/response"
)

const maxUpload = photo.MaxSize + 1<<20

type Controller struct {
	service srv.Service
}

func NewController(service srv.Service) *Controller {
	return &Controller{service}
}

func (c *Controller) Search(w http.ResponseWriter, r *http.Request) error {
	var req dto.FilterRequest
	if err := response.Decode(w, r, &req); err != nil {
		return err
	}
	result, err := c.service.FindAll(r.Context(), req)
	if err != nil {
		return err
	}
	return response.JSON(w, http.StatusOK, result)
}

func (c *Controller) Export(w http.ResponseWriter, r *http.Request) error {
	var req dto.FilterRequest
	if err := response.Decode(w, r, &req); err != nil {
		return err
	}
	var file bytes.Buffer
	if err := c.service.Export(r.Context(), middleware.Actor(r), req, &file); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(file.Bytes())
	return nil
}

func (c *Controller) FindByID(w http.ResponseWriter, r *http.Request) error {
	id, err := request.ID(r)
	if err != nil {
		return err
	}
	result, err := c.service.FindByID(r.Context(), middleware.Actor(r), id)
	if err != nil {
		return err
	}
	return response.JSON(w, http.StatusOK, result)
}

func (c *Controller) Photo(w http.ResponseWriter, r *http.Request) error {
	id, err := request.ID(r)
	if err != nil {
		return err
	}
	path, err := c.service.PhotoPath(r.Context(), middleware.Actor(r), id)
	if err != nil {
		return err
	}
	if _, err := os.Stat(path); err != nil {
		return response.NotFound("Foto tidak ditemukan.")
	}
	w.Header().Set("Cache-Control", "no-store")
	http.ServeFile(w, r, path)
	return nil
}

func (c *Controller) CheckIn(w http.ResponseWriter, r *http.Request) error {
	req, err := parseCheckIn(w, r)
	if err != nil {
		return err
	}
	visit, err := c.service.CheckIn(r.Context(), middleware.Actor(r), req)
	if err != nil {
		return err
	}
	return response.JSON(w, http.StatusCreated, dto.CheckInResponse{ID: visit.ID, WorkPermitNumber: visit.WorkPermitNumber})
}

func (c *Controller) CheckOut(w http.ResponseWriter, r *http.Request) error {
	id, err := request.ID(r)
	if err != nil {
		return err
	}
	if err := c.service.CheckOut(r.Context(), middleware.Actor(r), id); err != nil {
		return err
	}
	return response.NoContent(w)
}

func parseCheckIn(w http.ResponseWriter, r *http.Request) (dto.CheckInRequest, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUpload)
	if err := r.ParseMultipartForm(maxUpload); err != nil {
		return dto.CheckInRequest{}, response.BadRequest("Data tidak valid atau foto lebih dari 5 MB.")
	}
	defer r.MultipartForm.RemoveAll()
	data, err := readPhoto(r)
	return dto.CheckInRequest{
		DocumentType: r.FormValue("document_type"), IdentityNumber: r.FormValue("identity_number"),
		Name: r.FormValue("name"), BirthPlace: r.FormValue("birth_place"), BirthDate: r.FormValue("birth_date"),
		Gender: r.FormValue("gender"), Address: r.FormValue("address"), Category: r.FormValue("category"),
		Company: r.FormValue("company"), Host: r.FormValue("host"),
		Purpose:  r.FormValue("purpose"),
		Verified: r.FormValue("verified") == "true", Photo: data,
	}, err
}

func readPhoto(r *http.Request) ([]byte, error) {
	file, _, err := r.FormFile("photo")
	if errors.Is(err, http.ErrMissingFile) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return io.ReadAll(file)
}
