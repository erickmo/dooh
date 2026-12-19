package server

// Storage quota API. A client buys storage packs from its wallet, for one month at a time. The developer sets the free
// storage, the largest video allowed (for later use) and the packs in the console.

import (
	"errors"
	"net/http"

	"promodisplay/internal/store"
)

type storageSettingsDTO struct {
	FreeStorageMB int                 `json:"free_storage_mb"`
	VideoCapMB    int                 `json:"video_cap_mb"`
	Packs         []store.StoragePack `json:"packs"`
}

// buyStorageQuota: the client buys some packs of storage for one month, paid from its wallet.
func (s *Server) buyStorageQuota(w http.ResponseWriter, r *http.Request) {
	var in struct {
		PackID   int64 `json:"pack_id"`
		Quantity int   `json:"quantity"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Quantity < 1 || in.Quantity > 20 {
		writeError(w, http.StatusUnprocessableEntity, "Choose from 1 to 20 packs.")
		return
	}
	_, err := s.store.BuyStoragePack(r.Context(), clientID(r), in.PackID, in.Quantity)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusUnprocessableEntity, "That storage pack is not for sale.")
	case errors.Is(err, store.ErrNotEnoughCredit):
		writeError(w, http.StatusPaymentRequired, "Not enough credit. Ask your provider to add credit first.")
	case err != nil:
		s.fail(w, err)
	default:
		s.replyBilling(w, r, clientID(r))
	}
}

// getStorageSettings: the developer reads the free storage, the video cap and the packs.
func (s *Server) getStorageSettings(w http.ResponseWriter, r *http.Request) {
	freeMB, videoMB, err := s.store.GetStorageAllowance(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	packs, err := s.store.ListStoragePacks(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, storageSettingsDTO{FreeStorageMB: freeMB, VideoCapMB: videoMB, Packs: packs})
}

// saveStorageSettings: the developer replaces the free storage, the video cap and the whole list of packs.
func (s *Server) saveStorageSettings(w http.ResponseWriter, r *http.Request) {
	var in storageSettingsDTO
	if !decode(w, r, &in) {
		return
	}
	if in.FreeStorageMB < 0 || in.FreeStorageMB > 10000 {
		writeError(w, http.StatusUnprocessableEntity, "Enter free storage from 0 to 10000 MB.")
		return
	}
	if in.VideoCapMB < 1 || in.VideoCapMB > 10000 {
		writeError(w, http.StatusUnprocessableEntity, "Enter a video size cap from 1 to 10000 MB.")
		return
	}
	if len(in.Packs) > 20 {
		writeError(w, http.StatusUnprocessableEntity, "Keep at most 20 storage packs.")
		return
	}
	for _, p := range in.Packs {
		if p.SizeMB < 1 || p.SizeMB > 100000 {
			writeError(w, http.StatusUnprocessableEntity, "Each pack needs a size from 1 to 100000 MB.")
			return
		}
		if p.PricePerMonth < 1 || p.PricePerMonth > 100000000 {
			writeError(w, http.StatusUnprocessableEntity, "Each pack needs a price from 1 to 100000000 rupiah a month.")
			return
		}
	}
	if err := s.store.SaveStorageAllowance(r.Context(), in.FreeStorageMB, in.VideoCapMB); err != nil {
		s.fail(w, err)
		return
	}
	if err := s.store.SaveStoragePacks(r.Context(), in.Packs); err != nil {
		s.fail(w, err)
		return
	}
	s.getStorageSettings(w, r)
}
