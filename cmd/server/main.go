package main

import (
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/DhioneCastilhoBarbosa/ocpp-csms/internal/ocpp"
	"github.com/DhioneCastilhoBarbosa/ocpp-csms/internal/store"
)

func main() {
	// 1) Tenta carregar .env se existir (dev)
	// Em produção, normalmente não terá .env e isso é OK.
	if err := godotenv.Load(); err != nil {
		log.Println("Aviso: .env não encontrado, usando variáveis de ambiente do sistema")
	}

	// 2) Config básica
	certFile := "certs/server.crt"
	keyFile := "certs/server.key"
	ocppPort := 8443
	ocppPath := "/ocpp/{ws}"
	httpPort := 8080

	// 3) Tarifa default (centavos por kWh)
	defaultTariff := store.LoadTariffFromEnv()

	// 4) Conexão com Postgres
	conn := os.Getenv("DATABASE_URL")
	if conn == "" {
		log.Fatal("DATABASE_URL não definida. Verifique se está no .env (dev) ou no ambiente (produção).")
	}
	log.Printf("DATABASE_URL carregada: %s", conn)

	s, err := store.NewGormStore(conn, defaultTariff)
	if err != nil {
		log.Fatalf("erro ao iniciar store: %v", err)
	}

	// 5) Handler OCPP
	coreHandler := ocpp.NewCoreHandler(s)

	// 6) Servidor OCPP WSS
	csms := ocpp.NewWSServer(certFile, keyFile, coreHandler)
	go csms.Start(ocppPort, ocppPath)

	// 7) API HTTP para consultar sessões
	router := gin.Default()

	router.GET("/sessions/:id", func(c *gin.Context) {
		idStr := c.Param("id")
		id64, err := strconv.ParseUint(idStr, 10, 64)
		if err != nil {
			c.JSON(400, gin.H{"error": "id inválido"})
			return
		}

		session, err := s.GetSession(uint(id64))
		if err != nil {
			c.JSON(404, gin.H{"error": "sessão não encontrada"})
			return
		}

		c.JSON(200, session)
	})

	go func() {
		addr := ":" + strconv.Itoa(httpPort)
		log.Printf("API HTTP em http://0.0.0.0%s", addr)
		if err := router.Run(addr); err != nil {
			log.Fatalf("erro ao subir HTTP: %v", err)
		}
	}()

	// 8) Espera sinal para encerrar
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	<-sigCh

	csms.Stop()
}
