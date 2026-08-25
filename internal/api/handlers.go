package api

import (
	"net/http"

	"blasius-cf/internal/local"
	"blasius-cf/internal/params"
	"blasius-cf/internal/plate"
	"blasius-cf/internal/thickness"
)

func (s *Server) handleLocal(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	var req params.LocalInput
	if err := readJSON(r, &req); err != nil {
		httpError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := params.ValidateLocal(req); err != nil {
		httpError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	rex := reLocal(req.U, req.Nu, req.X)
	cf := local.Cf(req.U, req.Nu, req.X)
	delta := local.Delta(req.U, req.Nu, req.X)
	dstar := thickness.Displacement(req.U, req.Nu, req.X)
	theta := thickness.Momentum(req.U, req.Nu, req.X)
	ratio := thickness.Ratio(req.U, req.Nu, req.X)
	cf, delta, dstar, theta, ratio = local.HoldStationLive(cf, delta, dstar, theta, ratio)
	writeJSON(w, params.LocalResult{
		U:         req.U,
		Nu:        req.Nu,
		X:         req.X,
		ReX:       rex,
		Cf:        cf,
		Delta:     delta,
		DeltaStar: dstar,
		Theta:     theta,
		Ratio:     ratio,
	})
}

func (s *Server) handlePlate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	var req params.PlateInput
	if err := readJSON(r, &req); err != nil {
		httpError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := params.ValidatePlate(req); err != nil {
		httpError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	reL, cf, laminar, err := plate.Summary(req.U, req.Nu, req.L, s.threshReL)
	if err != nil {
		httpError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, params.PlateResult{
		U:         req.U,
		Nu:        req.Nu,
		L:         req.L,
		ReL:       reL,
		CF:        cf,
		Laminar:   laminar,
		Threshold: s.threshReL,
	})
}

func reLocal(U, nu, x float64) float64 {
	return U * x / nu
}
