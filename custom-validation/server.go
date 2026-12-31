package main

import (
	"errors"
	"net/http"
	"reflect"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

// Booking contains binded and validated data.
type Booking struct {
	CheckIn  time.Time `form:"check_in"  binding:"required,bookabledate"    time_format:"2006-01-02"`
	CheckOut time.Time `form:"check_out" binding:"required,gtfield=CheckIn" time_format:"2006-01-02"`
}

var bookableDate validator.Func = func(fl validator.FieldLevel) bool {
	date, ok := reflect.TypeAssert[time.Time](fl.Field())
	if ok {
		today := time.Now()
		if today.After(date) {
			return false
		}
	}
	return true
}

// errorMessage returns an application specific message for a failed validation.
func errorMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "this field is required"
	case "bookabledate":
		return "must be a future date"
	case "gtfield":
		return "must be later than the check-in date"
	default:
		return "invalid value"
	}
}

// errorResponse converts a binding error to the body returned to the client.
func errorResponse(err error) gin.H {
	validationErrs, ok := errors.AsType[validator.ValidationErrors](err)
	if !ok {
		// Not a validation error, for example a date that can't be parsed.
		return gin.H{"error": "invalid request parameters"}
	}

	fields := make(map[string]string, len(validationErrs))
	for _, fe := range validationErrs {
		fields[fe.Field()] = errorMessage(fe)
	}
	return gin.H{"errors": fields}
}

func setupRouter() *gin.Engine {
	route := gin.Default()

	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		_ = v.RegisterValidation("bookabledate", bookableDate)

		// Report the name used in the request (check_in) instead of the name of
		// the struct field (CheckIn).
		v.RegisterTagNameFunc(func(field reflect.StructField) string {
			return field.Tag.Get("form")
		})
	}

	route.GET("/bookable", getBookable)
	return route
}

func main() {
	route := setupRouter()
	_ = route.Run(":8085")
}

func getBookable(c *gin.Context) {
	var b Booking
	if err := c.ShouldBindWith(&b, binding.Query); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Booking dates are valid!"})
}
