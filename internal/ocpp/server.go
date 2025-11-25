// internal/ocpp/server.go
package ocpp

import (
	"crypto/tls"
	"log"

	ocpp16 "github.com/lorenzodonini/ocpp-go/ocpp1.6"
	"github.com/lorenzodonini/ocpp-go/ws"
)

type CSMS struct {
	csms ocpp16.CentralSystem
}

// WSS direto no Go
func NewWSServer(certFile, keyFile string, handler *CoreHandler) *CSMS {
	// Carrega certificado
	cert, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		log.Fatalf("erro ao carregar certificado TLS: %v", err)
	}

	// Config TLS básica
	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
	}

	// WebSocket server COM TLS
	wsServer := ws.NewTLSServer(certFile, keyFile, tlsConfig)

	// Deixa a lib criar o ocppj.Server padrão internamente
	// (endpoint = nil, server = wsServer)
	csms := ocpp16.NewCentralSystem(nil, wsServer)

	// Handler core (Authorize, Boot, MeterValues etc.)
	csms.SetCoreHandler(handler)

	// Log de connect
	csms.SetNewChargePointHandler(func(conn ocpp16.ChargePointConnection) {
		log.Printf("[Connect] ChargePoint conectado: id=%s remote=%v",
			conn.ID(), conn.RemoteAddr())
	})

	// Log de disconnect
	csms.SetChargePointDisconnectedHandler(func(conn ocpp16.ChargePointConnection) {
		log.Printf("[Disconnect] ChargePoint desconectado: id=%s remote=%v",
			conn.ID(), conn.RemoteAddr())
	})

	return &CSMS{csms: csms}
}

func (s *CSMS) Start(port int, path string) {
	log.Printf("Iniciando CSMS OCPP 1.6J em wss://0.0.0.0:%d%s", port, path)
	s.csms.Start(port, path)
}

func (s *CSMS) Stop() {
	log.Println("Encerrando CSMS...")
	s.csms.Stop()
}
