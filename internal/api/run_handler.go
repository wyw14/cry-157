package api

import (
	"errors"
	"net/http"
	"time"
)

type createRunRequest struct {
	FormulaID string  `json:"formula_id"`
	MassKg    float64 `json:"mass_kg"`
}

type emergencyRequest struct {
	Reason string `json:"reason"`
}

func (s *Server) listRuns(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, s.runtime.Runs())
}

func (s *Server) createRun(writer http.ResponseWriter, request *http.Request) {
	var input createRunRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	value, err := s.runtime.CreateRun(request.Context(), input.FormulaID, input.MassKg, time.Now())
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusCreated, value)
}

func (s *Server) cycleRun(writer http.ResponseWriter, request *http.Request) {
	runID, err := runIDFromRequest(request)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	if err = s.runtime.Cycle(request.Context(), runID, time.Now()); err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	value, err := s.runtime.Run(runID)
	if err != nil {
		writeError(writer, http.StatusNotFound, err)
		return
	}
	writeJSON(writer, http.StatusOK, value)
}

func (s *Server) emergencyRun(writer http.ResponseWriter, request *http.Request) {
	runID, err := runIDFromRequest(request)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	var input emergencyRequest
	if err = decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	if input.Reason == "" {
		writeError(writer, http.StatusBadRequest, errors.New("emergency reason is required"))
		return
	}
	if err = s.runtime.Emergency(runID, input.Reason, time.Now()); err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}
