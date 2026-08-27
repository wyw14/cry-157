package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type errorResponse struct {
	Error string `json:"error"`
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(value)
}

func writeError(writer http.ResponseWriter, status int, err error) {
	if err == nil {
		err = errors.New("unknown error")
	}
	writeJSON(writer, status, errorResponse{Error: err.Error()})
}

func runIDFromRequest(request *http.Request) (uuid.UUID, error) {
	return uuid.Parse(chi.URLParam(request, "runID"))
}

func decodeJSON(request *http.Request, value any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(nil, request.Body, 1024*1024))
	decoder.DisallowUnknownFields()
	return decoder.Decode(value)
}

func (s *Server) health(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, s.runtime.Health())
}

func (s *Server) getRun(writer http.ResponseWriter, request *http.Request) {
	runID, err := runIDFromRequest(request)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	value, err := s.runtime.Run(runID)
	if err != nil {
		writeError(writer, http.StatusNotFound, err)
		return
	}
	writeJSON(writer, http.StatusOK, value)
}

func (s *Server) runEvents(writer http.ResponseWriter, request *http.Request) {
	runID, err := runIDFromRequest(request)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	writeJSON(writer, http.StatusOK, s.runtime.Events(runID))
}
