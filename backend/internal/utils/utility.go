package utils

import (
	"github.com/google/uuid"
)

func GenerateUUID() string {
	uu_id := uuid.New()
	return uu_id.String()
}
