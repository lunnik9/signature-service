# Signature Service

This project is a Go-based API service that allows clients to create and manage virtual signature devices. These devices can be used to cryptographically sign transaction data, creating a verifiable and tamper-evident chain of signatures, in line with compliance requirements like Germany's KassenSichV.

# Project Structure

```
signature-service/
├── api/
│   ├── device.go            // Contains HTTP handlers for device-related endpoints (/devices).
│   ├── dto.go               // Defines Data Transfer Objects (DTOs) for API request/response bodies.
│   ├── health.go            // Provides a simple health check endpoint for the service.
│   ├── server.go            // Configures and runs the HTTP server.
│   └── signature.go         // Contains HTTP handlers for signature creation endpoints.
├── cmd/
│   └── main.go              // The main entry point of the application.
├── crypto/
│   ├── algorithm.go         // Defines the supported signature algorithm types (e.g., RSA, ECC).
│   ├── ecdsa.go             // Implements ECDSA key-pair logic, including marshaling and unmarshaling.
│   ├── errors.go            // Defines crypto-specific error types.
│   ├── generation.go        // Defines the KeyGenerator interface and factories for key generation.
│   ├── rsa.go               // Implements RSA key-pair logic, including marshaling and unmarshaling.
│   └── signer.go            // Defines the Signer interface and the factories for creating signers.
├── domain/
│   ├── device.go            // Defines the Device struct, the central entity of the service.
│   ├── errors.go            // Defines domain-specific, structured error types (e.g., ErrDeviceNotFound).
│   └── signature.go         // Defines the Signature struct.
├── persistence/
│   ├── device.go            // Defines the repository interface and in-memory implementation for devices.
│   └── signature.go         // Defines the repository interface and in-memory implementation for signatures.
├── service/
│   ├── lock.go              // Implements the granular, device-specific locking mechanism for concurrency.
│   ├── signature.go         // The main service file, containing core business logic.
│   └── signature_test.go    // Contains tests for the signature service, including concurrency tests.
├── go.mod                   // Defines the project's module path and dependencies.
├── go.sum                   // Contains the checksums of the direct and indirect dependencies.
└── README.md                // This file.
```

Comments in the code give broader understanding and context of why these decisions were made 

# QA
The service was explicitly tested for correct handle of concurrent access specified in task. Besides that the project contains other unit tests

# Logging
The server uses simplest log library without any add-ons for simplicity cause.

# AI
*Google AI studio* is used for generating tests, Makefile and README.md

*Tabnine extension* used for minor code completions