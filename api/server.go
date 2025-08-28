package api

import (
	"encoding/json"
	"net/http"

	"fiskaly/signature-service/crypto"
	"fiskaly/signature-service/domain"
)

// Response is the generic API response container.
type Response struct {
	Data interface{} `json:"data"`
}

// ErrorResponse is the generic error API response container.
type ErrorResponse struct {
	Errors []string `json:"errors"`
}

// Server manages HTTP requests and dispatches them to the appropriate services.
type Server struct {
	listenAddress    string
	signatureService signatureService
}

type signatureService interface {
	CreateDevice(label string, algorithm crypto.Algorithm) (domain.Device, error)
	Sign(deviceID string, data []byte) (domain.Signature, error)
	ListDevices() ([]domain.Device, error)
	ListSignatures(deviceID string) ([]domain.Signature, error)
}

// NewServer is a factory to instantiate a new Server.
func NewServer(listenAddress string, signatureService signatureService) *Server {
	return &Server{
		listenAddress:    listenAddress,
		signatureService: signatureService,
	}
}

// Run registers all HandlerFuncs for the existing HTTP routes and starts the Server.
func (s *Server) Run() error {
	mux := http.NewServeMux()

	mux.Handle("/api/v0/health", http.HandlerFunc(s.Health))

	mux.Handle("/api/v0/devices", methodNotAllowedHandler(http.MethodPost, http.HandlerFunc(s.CreateDevice)))
	mux.Handle("/api/v0/devices/list", methodNotAllowedHandler(http.MethodGet, http.HandlerFunc(s.ListDevices)))

	mux.Handle("/api/v0/signatures/sign/", methodNotAllowedHandler(http.MethodPost, http.HandlerFunc(s.Sign)))
	mux.Handle("/api/v0/signatures/{deviceID}", methodNotAllowedHandler(http.MethodGet, http.HandlerFunc(s.ListSignatures)))

	return http.ListenAndServe(s.listenAddress, mux)
}

// WriteInternalError writes a default internal error message as an HTTP response.
func WriteInternalError(w http.ResponseWriter) {
	w.WriteHeader(http.StatusInternalServerError)
	w.Write([]byte(http.StatusText(http.StatusInternalServerError)))
}

// WriteErrorResponse takes an HTTP status code and a slice of errors
// and writes those as an HTTP error response in a structured format.
func WriteErrorResponse(w http.ResponseWriter, code int, errors []string) {
	w.WriteHeader(code)

	errorResponse := ErrorResponse{
		Errors: errors,
	}

	bytes, err := json.Marshal(errorResponse)
	if err != nil {
		WriteInternalError(w)
	}

	w.Write(bytes)
}

// WriteAPIResponse takes an HTTP status code and a generic data struct
// and writes those as an HTTP response in a structured format.
func WriteAPIResponse(w http.ResponseWriter, code int, data interface{}) {
	w.WriteHeader(code)

	response := Response{
		Data: data,
	}

	bytes, err := json.MarshalIndent(response, "", "  ")
	if err != nil {
		WriteInternalError(w)
	}

	w.Write(bytes)
}
