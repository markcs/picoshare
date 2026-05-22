package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/gorilla/mux"

	"github.com/mtlynch/picoshare/handlers/parse"
	"github.com/mtlynch/picoshare/picoshare"
)

type FriendlyLinkPostResponse struct {
	FriendlyName string `json:"friendlyName"`
}

func (s Server) friendlyLinksPost() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fl, err := s.friendlyLinkFromRequest(r)
		if err != nil {
			http.Error(w, fmt.Sprintf("Invalid request: %v", err), http.StatusBadRequest)
			return
		}

		fl.Created = s.clock.Now()

		if err := s.getDB(r).InsertFriendlyLink(fl); err != nil {
			log.Printf("failed to save friendly link: %v", err)
			http.Error(w, fmt.Sprintf("Failed to save friendly link: %v", err), http.StatusInternalServerError)
			return
		}

		respondJSON(w, FriendlyLinkPostResponse{FriendlyName: string(fl.FriendlyName)})
	}
}

func (s Server) friendlyLinkFromRequest(r *http.Request) (picoshare.FriendlyLink, error) {
	var payload struct {
		FriendlyName   string  `json:"friendlyName"`
		EntryID        string  `json:"entryID"`
		Label          string  `json:"label"`
		UrlExpiration  string  `json:"urlExpirationTime"`
		FileExpiration string  `json:"fileLifetime"`
		MaxFileBytes   *uint64 `json:"maxFileBytes"`
		MaxFileUploads *int    `json:"maxFileUploads"`
	}
	err := json.NewDecoder(r.Body).Decode(&payload)
	if err != nil {
		log.Printf("failed to decode JSON request: %v", err)
		return picoshare.FriendlyLink{}, err
	}

	friendlyName, err := parse.FriendlyName(payload.FriendlyName)
	if err != nil {
		return picoshare.FriendlyLink{}, err
	}

	entryID, err := parseEntryID(payload.EntryID)
	if err != nil {
		return picoshare.FriendlyLink{}, err
	}

	label, err := parse.GuestLinkLabel(payload.Label)
	if err != nil {
		return picoshare.FriendlyLink{}, err
	}

	urlExpiration, err := parse.Expiration(payload.UrlExpiration, s.clock.Now())
	if err != nil {
		return picoshare.FriendlyLink{}, err
	}

	fileExpiration, err := parse.FileLifetimeFromString(payload.FileExpiration)
	if err != nil {
		return picoshare.FriendlyLink{}, err
	}

	maxFileBytes, err := parseMaxFileBytes(payload.MaxFileBytes)
	if err != nil {
		return picoshare.FriendlyLink{}, err
	}

	maxFileUploads, err := parseUploadCountLimit(payload.MaxFileUploads)
	if err != nil {
		return picoshare.FriendlyLink{}, err
	}

	return picoshare.FriendlyLink{
		FriendlyName:    friendlyName,
		EntryID:         entryID,
		Label:           label,
		UrlExpires:      urlExpiration,
		MaxFileLifetime: fileExpiration,
		MaxFileBytes:    maxFileBytes,
		MaxFileUploads:  maxFileUploads,
	}, nil
}

func (s Server) friendlyLinksDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name, err := parse.FriendlyName(mux.Vars(r)["friendlyName"])
		if err != nil {
			http.Error(w, fmt.Sprintf("Invalid friendly name: %v", err), http.StatusBadRequest)
			return
		}

		if err := s.getDB(r).DeleteFriendlyLink(name); err != nil {
			log.Printf("failed to delete friendly link: %v", err)
			http.Error(w, fmt.Sprintf("Failed to delete friendly link: %v", err), http.StatusInternalServerError)
			return
		}
	}
}

func (s *Server) friendlyLinksEnableDisable() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name, err := parse.FriendlyName(mux.Vars(r)["friendlyName"])
		if err != nil {
			http.Error(w, fmt.Sprintf("Invalid friendly name: %v", err), http.StatusBadRequest)
			return
		}

		fl, err := s.getDB(r).GetFriendlyLink(name)
		if err != nil {
			log.Printf("failed to get friendly link %s: %v", name, err)
			http.Error(w, fmt.Sprintf("Friendly link with name %s not found: %v", name, err), http.StatusNotFound)
			return
		}

		if strings.HasSuffix(r.URL.Path, "/enable") {
			fl.IsDisabled = false
		} else {
			fl.IsDisabled = true
		}

		if err := s.getDB(r).UpdateFriendlyLink(fl); err != nil {
			log.Printf("failed to change friendly link enabled state: %v", err)
			http.Error(w, fmt.Sprintf("Failed to change friendly link enabled state: %v", err), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
