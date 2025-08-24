package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"fiskaly/signature-service/domain"
)

func (s *Server) Sign(response http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		WriteErrorResponse(response, http.StatusMethodNotAllowed, []string{
			http.StatusText(http.StatusMethodNotAllowed),
		})
		return
	}

	var req SignRequest

	if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
		WriteErrorResponse(response, http.StatusBadRequest, []string{
			"Invalid sign request",
		})
		return
	}

	log.Printf("Received request to sign data: %+v\n", req)

	signature, err := s.signatureService.Sign(req.DeviceID, []byte(req.Data))
	if err != nil {
		if errors.Is(err, domain.ErrorDeviceNotFound) {
			WriteErrorResponse(response, http.StatusNotFound, []string{
				err.Error(),
			})
			return
		} else {
			WriteErrorResponse(response, http.StatusInternalServerError, []string{
				"Failed to get device",
			})
			return
		}
	}

	WriteAPIResponse(response, http.StatusOK, signatureToDTO(signature))
}

func (s *Server) ListSignatures(response http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		WriteErrorResponse(response, http.StatusMethodNotAllowed, []string{
			http.StatusText(http.StatusMethodNotAllowed),
		})
		return
	}

	log.Printf("Received request to list signatures")

	deviceID := request.URL.Query().Get("device_id")
	if deviceID == "" {
		WriteErrorResponse(response, http.StatusBadRequest, []string{
			"Missing device_id query parameter",
		})
		return
	}

	signatures, err := s.signatureService.ListSignatures(deviceID)
	if err != nil {
		if errors.Is(err, domain.ErrorDeviceNotFound) {
			WriteErrorResponse(response, http.StatusNotFound, []string{
				err.Error(),
			})
			return
		} else {
			WriteErrorResponse(response, http.StatusInternalServerError, []string{
				"Failed to get device",
			})
			return
		}
	}

	res := make([]*SignatureDTO, len(signatures))

	for i, device := range signatures {
		resDTO := signatureToDTO(device)

		res[i] = resDTO
	}

	WriteAPIResponse(response, http.StatusOK, res)
}
