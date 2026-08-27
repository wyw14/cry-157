package api

import (
	"io"
	"net/http"

	"github.com/google/uuid"
)

func (s *Server) listFormulas(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, s.runtime.Formulas())
}

func (s *Server) importFormulas(writer http.ResponseWriter, request *http.Request) {
	data, err := io.ReadAll(http.MaxBytesReader(writer, request.Body, 1024*1024))
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	count, err := s.runtime.ImportFormulas(data)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	writeJSON(writer, http.StatusCreated, map[string]int{"imported": count})
}

func (s *Server) equipment(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, s.runtime.Equipment())
}

func (s *Server) quality(writer http.ResponseWriter, request *http.Request) {
	runID, err := uuid.Parse(request.URL.Query().Get("run_id"))
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	values, err := s.runtime.Quality(runID)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	writeJSON(writer, http.StatusOK, values)
}

func (s *Server) incidents(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, s.runtime.Incidents())
}
