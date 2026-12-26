package domain

import (
	"errors"
	"math"
	"time"
)

// MaxLevel rejects readings no sensor can legitimately produce.
const MaxLevel uint = 100_000

var (
	ErrInvalidSensor = errors.New("sensor id must be between 1 and 9223372036854775807")
	ErrInvalidLevel  = errors.New("level must be between 1 and 100000 ppm")
)

type Measurement struct {
	ID         uint
	SensorID   uint
	Level      uint
	RecordedAt time.Time
}

func NewMeasurement(sensorID, level uint, at time.Time) (Measurement, error) {
	// Ids are stored as a signed 64-bit integer.
	if sensorID == 0 || uint64(sensorID) > math.MaxInt64 {
		return Measurement{}, ErrInvalidSensor
	}

	if level == 0 || level > MaxLevel {
		return Measurement{}, ErrInvalidLevel
	}

	return Measurement{SensorID: sensorID, Level: level, RecordedAt: at}, nil
}

func (m Measurement) Unhealthy() bool { return m.Level > WarnLevel }
