// internal/store/store.go
package store

import (
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type SessionStatus string

const (
	SessionStatusOpen   SessionStatus = "open"
	SessionStatusClosed SessionStatus = "closed"
)

// Session representa uma sessão de recarga OCPP
type Session struct {
	ID                 uint          `gorm:"primaryKey" json:"id"`
	CreatedAt          time.Time     `json:"created_at"`
	UpdatedAt          time.Time     `json:"updated_at"`
	ChargePointID      string        `gorm:"index" json:"charge_point_id"`
	ConnectorID        int           `json:"connector_id"`
	TransactionID      int           `gorm:"index" json:"transaction_id"`
	IdTag              string        `json:"id_tag"`
	MeterStart         int64         `json:"meter_start_wh"`
	MeterStop          *int64        `json:"meter_stop_wh"`
	StartTimestamp     time.Time     `json:"start_timestamp"`
	StopTimestamp      *time.Time    `json:"stop_timestamp"`
	EnergyWh           *int64        `json:"energy_wh"`            // meterStop - meterStart
	TariffCentsPerKWh  int64         `json:"tariff_cents_per_kwh"`  // ex: 200 = R$ 2,00/kWh
	AmountCents        *int64        `json:"amount_cents"`          // valor calculado no stop
	Status             SessionStatus `gorm:"index" json:"status"`   // open / closed
}

// Store define operações que vamos usar no handler OCPP
type Store interface {
	CreateSessionFromStart(chargePointID string, connectorID int, idTag string, meterStart int64, ts time.Time, tariffCents int64) (*Session, error)
	CloseSessionFromStop(chargePointID string, transactionID int, meterStop int64, ts time.Time) (*Session, error)
	GetSession(id uint) (*Session, error)
}

// GormStore implementa Store com GORM
type GormStore struct {
	db             *gorm.DB
	defaultTariffC int64
}

func NewGormStore(connStr string, defaultTariffCents int64) (*GormStore, error) {
  if connStr == "" {
      return nil, fmt.Errorf("string de conexão do Postgres não pode ser vazia")
  }

  db, err := gorm.Open(postgres.Open(connStr), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("erro ao abrir banco: %w", err)
	}

	if err := db.AutoMigrate(&Session{}); err != nil {
		return nil, fmt.Errorf("erro ao migrar banco: %w", err)
	}

	log.Printf("Banco inicializado com string de conexão: %s", connStr)

	return &GormStore{
		db:             db,
		defaultTariffC: defaultTariffCents,
	}, nil
}

func (s *GormStore) CreateSessionFromStart(chargePointID string, connectorID int, idTag string, meterStart int64, ts time.Time, tariffCents int64) (*Session, error) {
	if tariffCents <= 0 {
		tariffCents = s.defaultTariffC
	}

	session := &Session{
		ChargePointID:     chargePointID,
		ConnectorID:       connectorID,
		IdTag:             idTag,
		MeterStart:        meterStart,
		StartTimestamp:    ts,
		TariffCentsPerKWh: tariffCents,
		Status:            SessionStatusOpen,
	}

	if err := s.db.Create(session).Error; err != nil {
		return nil, err
	}

	return session, nil
}

func (s *GormStore) CloseSessionFromStop(chargePointID string, transactionID int, meterStop int64, ts time.Time) (*Session, error) {
	var session Session
	if err := s.db.
		Where("charge_point_id = ? AND transaction_id = ? AND status = ?", chargePointID, transactionID, SessionStatusOpen).
		First(&session).Error; err != nil {
		return nil, err
	}

	session.MeterStop = &meterStop
	session.StopTimestamp = &ts
	session.Status = SessionStatusClosed

	// cálculo de energia
	energyWh := meterStop - session.MeterStart
	if energyWh < 0 {
		energyWh = 0
	}
	session.EnergyWh = &energyWh

	// cálculo de valor (simples: wh -> kwh e multiplica pela tarifa)
	energyKWh := float64(energyWh) / 1000.0
	amount := int64(energyKWh * float64(session.TariffCentsPerKWh))
	session.AmountCents = &amount

	if err := s.db.Save(&session).Error; err != nil {
		return nil, err
	}

	return &session, nil
}

func (s *GormStore) GetSession(id uint) (*Session, error) {
	var session Session
	if err := s.db.First(&session, id).Error; err != nil {
		return nil, err
	}
	return &session, nil
}

// Helper para ler tarifa do ambiente, com fallback
func LoadTariffFromEnv() int64 {
	val := os.Getenv("OCPP_TARIFF_CENTS_PER_KWH")
	if val == "" {
		// default R$ 2,00/kWh
		return 200
	}
	var parsed int64
	_, err := fmt.Sscanf(val, "%d", &parsed)
	if err != nil || parsed <= 0 {
		return 200
	}
	return parsed
}
