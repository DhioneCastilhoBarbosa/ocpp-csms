// internal/ocpp/handler.go
package ocpp

import (
	"log"
	"time"

	"github.com/lorenzodonini/ocpp-go/ocpp1.6/core"
	"github.com/lorenzodonini/ocpp-go/ocpp1.6/types"

	"github.com/DhioneCastilhoBarbosa/ocpp-csms/internal/store"
)

type CoreHandler struct {
	store store.Store
}

// chargePointId é o identificador lógico do ponto de carga
func NewCoreHandler(store store.Store) *CoreHandler {
	return &CoreHandler{store: store}
}

func (h *CoreHandler) OnAuthorize(chargePointId string, req *core.AuthorizeRequest) (*core.AuthorizeConfirmation, error) {
	log.Printf("[Authorize] CP=%s IdTag=%s", chargePointId, req.IdTag)

	idTagInfo := &types.IdTagInfo{
		Status: types.AuthorizationStatusAccepted,
	}
	return core.NewAuthorizationConfirmation(idTagInfo), nil
}

func (h *CoreHandler) OnBootNotification(chargePointId string, req *core.BootNotificationRequest) (*core.BootNotificationConfirmation, error) {
	log.Printf("[BootNotification] CP=%s Vendor=%s Model=%s",
		chargePointId, req.ChargePointVendor, req.ChargePointModel)

	const heartbeatInterval = 60 // segundos

	return core.NewBootNotificationConfirmation(
		types.NewDateTime(time.Now().UTC()),
		heartbeatInterval,
		core.RegistrationStatusAccepted,
	), nil
}

func (h *CoreHandler) OnDataTransfer(chargePointId string, req *core.DataTransferRequest) (*core.DataTransferConfirmation, error) {
	log.Printf("[DataTransfer] CP=%s VendorId=%s MessageId=%s Data=%v",
		chargePointId, req.VendorId, req.MessageId, req.Data)

	return core.NewDataTransferConfirmation(core.DataTransferStatusAccepted), nil
}

func (h *CoreHandler) OnHeartbeat(chargePointId string, req *core.HeartbeatRequest) (*core.HeartbeatConfirmation, error) {
	log.Printf("[Heartbeat] CP=%s", chargePointId)
	return core.NewHeartbeatConfirmation(types.NewDateTime(time.Now().UTC())), nil
}

func (h *CoreHandler) OnMeterValues(chargePointId string, req *core.MeterValuesRequest) (*core.MeterValuesConfirmation, error) {
	log.Printf("[MeterValues] CP=%s ConnectorId=%d MeterValues=%+v",
		chargePointId, req.ConnectorId, req.MeterValue)

	// No futuro: salvar curva de medição
	return core.NewMeterValuesConfirmation(), nil
}

func (h *CoreHandler) OnStatusNotification(chargePointId string, req *core.StatusNotificationRequest) (*core.StatusNotificationConfirmation, error) {
	log.Printf("[StatusNotification] CP=%s ConnectorId=%d Status=%s ErrorCode=%s",
		chargePointId, req.ConnectorId, req.Status, req.ErrorCode)

	return core.NewStatusNotificationConfirmation(), nil
}

func (h *CoreHandler) OnStartTransaction(chargePointId string, req *core.StartTransactionRequest) (*core.StartTransactionConfirmation, error) {
	log.Printf("[StartTransaction] CP=%s ConnectorId=%d IdTag=%s MeterStart=%d Ts=%s",
		chargePointId, req.ConnectorId, req.IdTag, req.MeterStart, req.Timestamp)

	// cria sessão no banco
	ts := req.Timestamp.Time
	if ts.IsZero() {
		ts = time.Now().UTC()
	}

	session, err := h.store.CreateSessionFromStart(
		chargePointId,
		req.ConnectorId,
		req.IdTag,
		int64(req.MeterStart),
		ts,
		0, // usa tarifa default
	)
	if err != nil {
		log.Printf("erro ao criar sessão: %v", err)
		return nil, err
	}

	// usamos o ID da sessão como transactionId OCPP
	transactionId := int(session.ID)

	idTagInfo := &types.IdTagInfo{
		Status: types.AuthorizationStatusAccepted,
	}

	return core.NewStartTransactionConfirmation(idTagInfo, transactionId), nil
}

func (h *CoreHandler) OnStopTransaction(chargePointId string, req *core.StopTransactionRequest) (*core.StopTransactionConfirmation, error) {
	log.Printf("[StopTransaction] CP=%s TransactionId=%d MeterStop=%d Ts=%s",
		chargePointId, req.TransactionId, req.MeterStop, req.Timestamp)

	ts := req.Timestamp.Time
	if ts.IsZero() {
		ts = time.Now().UTC()
	}

	session, err := h.store.CloseSessionFromStop(
		chargePointId,
		req.TransactionId,
		int64(req.MeterStop),
		ts,
	)
	if err != nil {
		log.Printf("erro ao fechar sessão: %v", err)
		return nil, err
	}

	if session.AmountCents != nil {
		log.Printf("[Billing] Sessão %d: energyWh=%d amount=R$ %.2f",
			session.ID,
			*session.EnergyWh,
			float64(*session.AmountCents)/100.0,
		)
	}

	return core.NewStopTransactionConfirmation(), nil
}
