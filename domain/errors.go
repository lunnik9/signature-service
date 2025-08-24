package domain

import "errors"

// In the potential future of our service we definitely want to refine our errors,
// but for this task I think it is plausible to keep simple errors.New errors.
// Right now it is enough to know the fact that there was a problem, but not specific details.
// Because we don't have a UI mockup or business requirements for detailed error messages we want to display on front.
var (
	ErrorDeviceAlreadyExists = errors.New("device with given ID already exists")
	ErrorDeviceNotFound      = errors.New("device not found")
	ErrorDeviceKeysNil       = errors.New("device keys are nil")
)
