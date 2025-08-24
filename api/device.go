package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"fiskaly/signature-service/crypto"
	"fiskaly/signature-service/domain"
)

func (s *Server) CreateDevice(response http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		WriteErrorResponse(response, http.StatusMethodNotAllowed, []string{
			http.StatusText(http.StatusMethodNotAllowed),
		})
		return
	}

	var req CreateDeviceRequest

	if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
		WriteErrorResponse(response, http.StatusBadRequest, []string{
			"Invalid device request",
		})
		return
	}

	log.Printf("Received request to create device: %+v\n", req)

	device, err := s.signatureService.CreateDevice(req.Label, crypto.Algorithm(req.Algorithm))
	if err != nil {
		if errors.Is(err, domain.ErrorDeviceAlreadyExists) {
			WriteErrorResponse(response, http.StatusConflict, []string{
				err.Error(),
			})
			return
		} else {
			WriteErrorResponse(response, http.StatusInternalServerError, []string{
				"Failed to create device",
			})
		}

		log.Printf("Error creating device: %+v\n", err)

		return
	}

	deviceDTO, err := deviceToDTO(device)
	if err != nil {
		WriteInternalError(response)
		return
	}

	WriteAPIResponse(response, http.StatusCreated, deviceDTO)
}

func (s *Server) ListDevices(response http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		WriteErrorResponse(response, http.StatusMethodNotAllowed, []string{
			http.StatusText(http.StatusMethodNotAllowed),
		})
		return
	}

	log.Print("Received request to list devices")

	devices, err := s.signatureService.ListDevices()
	if err != nil {
		WriteErrorResponse(response, http.StatusInternalServerError, []string{
			"Failed to get device",
		})

		log.Printf("Error getting device: %+v\n", err)

		return
	}

	res := make([]*DeviceDTO, len(devices))

	for i, device := range devices {
		resDTO, err := deviceToDTO(device)
		if err != nil {
			WriteInternalError(response)
			return
		}
		res[i] = resDTO
	}

	WriteAPIResponse(response, http.StatusOK, res)
}
