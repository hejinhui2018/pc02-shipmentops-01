package api

import (
	"fmt"
	"net/http"
	"time"

	"github.com/hejinhui2018/pc02-shipmentops-01/internal/app"
	"github.com/hejinhui2018/pc02-shipmentops-01/internal/domain"
)

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"time":   time.Now().UTC(),
	})
}

func (s *Server) listShipments(w http.ResponseWriter, r *http.Request) {
	filter := domain.ShipmentFilter{
		Hub:             r.URL.Query().Get("hub"),
		ServiceLevel:    r.URL.Query().Get("service_level"),
		DestinationZone: r.URL.Query().Get("zone"),
		Tag:             r.URL.Query().Get("tag"),
	}
	if raw := r.URL.Query().Get("status"); raw != "" {
		filter.Status = domain.ShipmentStatus(raw)
	}
	shipments, err := s.service.List(filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, shipments)
}

func (s *Server) createShipment(w http.ResponseWriter, r *http.Request) {
	var input app.CreateShipmentInput
	if err := readJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	shipment, err := s.service.CreateShipment(input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, shipment)
}

func (s *Server) getShipment(w http.ResponseWriter, r *http.Request) {
	shipment, err := s.service.Shipment(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, shipment)
}

func (s *Server) scanPackage(w http.ResponseWriter, r *http.Request) {
	shipmentID := r.PathValue("id")
	var input app.ScanInput
	if err := readJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if input.ShipmentID == "" {
		input.ShipmentID = shipmentID
	}
	if input.ShipmentID != shipmentID {
		writeError(w, http.StatusBadRequest, fmt.Errorf("path shipment id does not match body"))
		return
	}
	shipment, err := s.service.ScanPackage(input.ShipmentID, input.PackageID, input.Operator)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, shipment)
}

func (s *Server) dispatchShipment(w http.ResponseWriter, r *http.Request) {
	shipmentID := r.PathValue("id")
	var input app.DispatchInput
	if err := readJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if input.ShipmentID == "" {
		input.ShipmentID = shipmentID
	}
	if input.ShipmentID != shipmentID {
		writeError(w, http.StatusBadRequest, fmt.Errorf("path shipment id does not match body"))
		return
	}
	result, err := s.service.Dispatch(input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) markException(w http.ResponseWriter, r *http.Request) {
	shipmentID := r.PathValue("id")
	var input app.ExceptionInput
	if err := readJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if input.ShipmentID == "" {
		input.ShipmentID = shipmentID
	}
	if input.ShipmentID != shipmentID {
		writeError(w, http.StatusBadRequest, fmt.Errorf("path shipment id does not match body"))
		return
	}
	if err := s.service.MarkException(input); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "exception_recorded"})
}
