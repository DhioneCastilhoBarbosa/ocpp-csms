// internal/ocpp/server.go
package ocpp

import (
	"log"

	ocpp16 "github.com/lorenzodonini/ocpp-go/ocpp1.6"
	"github.com/lorenzodonini/ocpp-go/ocppj"
	"github.com/lorenzodonini/ocpp-go/ws"
)

// CSMS encapsula o CentralSystem OCPP 1.6
type CSMS struct {
	csms ocpp16.CentralSystem
}

// NewServer cria o CSMS usando WebSocket simples (WS, sem TLS).
// TLS/WSS fica a cargo do Traefik/Dokploy na borda.
func NewServer(handler *CoreHandler) *CSMS {
	// Servidor WebSocket (sem TLS)
	wsServer := ws.NewServer()

	// Log de erros de WebSocket (útil pra debugar problema de conexão)
	go func() {
		for err := range wsServer.Errors() {
			log.Printf("[WS ERROR] %v", err)
		}
	}()

	// Endpoint OCPP-J rodando em cima do WebSocket server
	endpoint := ocppj.NewServer(wsServer, nil, nil)

	// Central System OCPP 1.6 usando o endpoint e o wsServer
	csms := ocpp16.NewCentralSystem(endpoint, wsServer)

	// Registra handler core (Authorize, Boot, Start/Stop, MeterValues etc.)
	csms.SetCoreHandler(handler)

	// Log de conexão de charge point
	csms.SetNewChargePointHandler(func(conn ocpp16.ChargePointConnection) {
		log.Printf("[Connect] ChargePoint conectado: id=%s remote=%v",
			conn.ID(), conn.RemoteAddr())
	})

	// Log de desconexão de charge point
	csms.SetChargePointDisconnectedHandler(func(conn ocpp16.ChargePointConnection) {
		log.Printf("[Disconnect] ChargePoint desconectado: id=%s remote=%v",
			conn.ID(), conn.RemoteAddr())
	})

	return &CSMS{csms: csms}
}

// Start inicia o servidor OCPP na porta e path informados.
// Exemplo: port=8443, path="/ocpp/{ws}"
func (s *CSMS) Start(port int, path string) {
	log.Printf("Iniciando CSMS OCPP 1.6J em ws://0.0.0.0:%d%s", port, path)
	s.csms.Start(port, path)
}

// Stop encerra o servidor OCPP.
func (s *CSMS) Stop() {
	log.Println("Encerrando CSMS...")
	s.csms.Stop()
}
