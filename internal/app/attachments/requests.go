package attachments

import (
	"errors"
)

type DeleteAttachmentRequest struct {
	Purpose string `json:"purpose"`
}

func (r DeleteAttachmentRequest) Validate() error {
	if r.Purpose == "" {
		return errors.New("purpose cannot be empty")
	}
	return nil
}
