package domain

import "context"

type SensorRepository interface {
	// ByID returns ErrNotFound when the sensor is unknown. Inside a UnitOfWork
	// it also holds the sensor until the work ends, serialising its readings.
	ByID(ctx context.Context, id uint) (Sensor, error)
	// Register inserts the sensor and leaves one that already exists untouched.
	Register(ctx context.Context, sensor Sensor) error
	// Save inserts the sensor or updates the status of an existing one.
	Save(ctx context.Context, sensor Sensor) error
}

type MeasurementRepository interface {
	// Add persists m and fills in its ID.
	Add(ctx context.Context, m *Measurement) error
	// Recent returns at most limit measurements, newest first.
	Recent(ctx context.Context, sensorID uint, limit int) ([]Measurement, error)
}

type AlertRepository interface {
	Add(ctx context.Context, a *Alert) error
	// BySensor returns at most limit alerts, newest first.
	BySensor(ctx context.Context, sensorID uint, limit int) ([]Alert, error)
}

// UnitOfWork runs fn atomically. Repositories called with the context fn
// receives join the same transaction.
type UnitOfWork interface {
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}
