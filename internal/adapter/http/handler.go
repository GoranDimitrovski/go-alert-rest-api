package http

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"

	"github.com/GoranDimitrovski/go-alert-rest-api/internal/app"
	"github.com/GoranDimitrovski/go-alert-rest-api/internal/domain"
)

const (
	maxBodyBytes = 4 << 10 // a reading is well under 100 bytes
	defaultLimit = 100
	maxLimit     = 1000
)

type handler struct {
	measurements *app.MeasurementService
	alerts       *app.AlertService
	sensors      *app.SensorService
}

func (h *handler) recordMeasurement(c *gin.Context) {
	var req MeasurementRequest

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)

	if err := c.ShouldBindJSON(&req); err != nil {
		var tooLarge *http.MaxBytesError

		if errors.As(err, &tooLarge) {
			c.JSON(
				http.StatusRequestEntityTooLarge,
				ErrorResponse{Error: "request body too large"},
			)
			return
		}

		// The validator's message names internal fields; keep it in the log.
		log.Debug().Err(err).Msg("rejected measurement payload")
		c.JSON(
			http.StatusBadRequest,
			ErrorResponse{Error: `body must be {"sensor_id": <uint>, "level": <uint>}`},
		)
		return
	}

	measurement, err := h.measurements.Record(c.Request.Context(), req.Command())

	if err != nil {
		fail(c, err)
		return
	}

	c.JSON(http.StatusCreated, newMeasurementResponse(measurement))
}

func (h *handler) listMeasurements(c *gin.Context) {
	sensorID, ok := sensorIDParam(c)

	if !ok {
		return
	}

	limit, ok := limitQuery(c)

	if !ok {
		return
	}

	measurements, err := h.measurements.BySensor(c.Request.Context(), sensorID, limit)

	if err != nil {
		fail(c, err)
		return
	}

	c.JSON(http.StatusOK, newMeasurementResponses(measurements))
}

func (h *handler) listAlerts(c *gin.Context) {
	sensorID, ok := sensorIDParam(c)

	if !ok {
		return
	}

	limit, ok := limitQuery(c)

	if !ok {
		return
	}

	alerts, err := h.alerts.BySensor(c.Request.Context(), sensorID, limit)

	if err != nil {
		fail(c, err)
		return
	}

	c.JSON(http.StatusOK, newAlertResponses(alerts))
}

func (h *handler) getSensor(c *gin.Context) {
	sensorID, ok := sensorIDParam(c)

	if !ok {
		return
	}

	sensor, err := h.sensors.ByID(c.Request.Context(), sensorID)

	if err != nil {
		fail(c, err)
		return
	}

	c.JSON(http.StatusOK, newSensorResponse(sensor))
}

// sensorIDParam parses the path parameter and answers the request itself when
// it is malformed.
func sensorIDParam(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("sensor_id"), 10, 63) // the range NewMeasurement accepts

	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: domain.ErrInvalidSensor.Error()})
		return 0, false
	}

	return uint(id), true
}

// limitQuery parses the optional ?limit= and, like sensorIDParam, answers the
// request itself when it is malformed.
func limitQuery(c *gin.Context) (int, bool) {
	limit, err := strconv.Atoi(c.DefaultQuery("limit", strconv.Itoa(defaultLimit)))

	if err != nil || limit < 1 || limit > maxLimit {
		c.JSON(
			http.StatusBadRequest,
			ErrorResponse{Error: fmt.Sprintf("limit must be between 1 and %d", maxLimit)},
		)
		return 0, false
	}

	return limit, true
}
