package http

import (
	"templateweb/internal/pkg/utils"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

// RegisterCustomValidator register custom validator to the gin.Engine & validator.Validator{} struct.
//
// The validator name is the same as validation tag.
//
// ex:
//   - ISO8601Date => `binding:"required,ISO8601Date"` or `validate:"required,ISO8601Date"`
func RegisterCustomValidator() {
	// *register custom validator
	if validatorEngine, ok := binding.Validator.Engine().(*validator.Validate); ok {
		validatorEngine.RegisterValidation("ISO8601Date", utils.ISO8601Date)
	}
}
