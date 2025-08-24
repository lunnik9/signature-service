package domain

import "time"

type Signature struct {
	ID        string
	DeviceID  string
	Data      string
	Signature string
	Timestamp time.Time
}
