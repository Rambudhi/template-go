package utils

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"

	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

var ISO8601DateRegexString = regexp.MustCompile(`^\\d{4}(-\\d\\d(-\\d\\d(T\\d\\d:\\d\\d(:\\d\\d)?(\\.\\d+)?(([+-]\\d\\d:\\d\\d)|Z)?)?)?)?$`)

func Validate(c *gin.Context, s any) (err error) {
	if err = c.ShouldBind(s); err != nil {
		c.Set("invalid-format", true)
		c.Error(err)
		c.Abort()
		return
	}

	return
}

func ValidateMessage(m *message.Message, s any) error {
	if err := json.Unmarshal(m.Payload, s); err != nil {
		return fmt.Errorf("error bind message kafka: %w", err)
	}

	return nil
}

// ISO8601Date is a custom validator used to validate ISO8601 date format.
// Register this to your server engine. (see internal/server/http/custom_validator.go)
func ISO8601Date(fl validator.FieldLevel) bool {
	return ISO8601DateRegexString.MatchString(fl.Field().String())
}

func IsEmptyStruct(structValue any, structOrigin any) bool {
	return reflect.DeepEqual(structValue, structOrigin)
}
