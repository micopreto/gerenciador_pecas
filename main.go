package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gerenciador_pecas/auth"
	"gerenciador_pecas/database"
	"gerenciador_pecas/handlers"

	"github.com/go-co-op/gocron/v2"
	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	"github.com/mdp/qrterminal/v3"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"

	_ "github.com/mattn/go-sqlite3"
)

var baseURL string
var waClient *whatsmeow.Client

func eventHandler(evt interface{}) {
	switch v := evt.(type) {
	case *events.Message:
		fmt.Println("📩 Mensagem recebida de", v.Info.Sender)
	case *events.Connected:
		fmt.Println("✅ WhatsApp conectado com sucesso!")
	}
}

func initWhatsApp(ctx context.Context) *whatsmeow.Client {
	dbLog := waLog.Stdout("Database", "INFO", true)
	container, err := sqlstore.New(ctx, "sqlite3", "file:whatsmeow.db?_foreign_keys=on", dbLog)
	if err != nil {
		log.Printf("Aviso: Erro ao criar store do WhatsApp: %v", err)
		return nil
	}
	device, err := container.GetFirstDevice(ctx)
	if err != nil {
		log.Printf("Aviso: Erro ao pegar device do WhatsApp: %v", err)
		return nil
	}
	clientLog := waLog.Stdout("Client", "INFO", true)
	client := whatsmeow.NewClient(device, clientLog)
	client.AddEventHandler(eventHandler)

	if client.Store.ID == nil {
		qrChan, _ := client.GetQRChannel(ctx)
		go func() {
			for evt := range qrChan {
				if evt.Event == "code" {
					fmt.Println("📱 Escaneie este QR Code com o WhatsApp Business:")
					qrterminal.GenerateHalfBlock(evt.Code, qrterminal.L, os.Stdout)
				} else {
					fmt.Println("Evento QR:", evt.Event)
				}
			}
		}()
	}

	err = client.Connect()
	if err != nil {
		log.Printf("Aviso: Erro ao conectar no WhatsApp: %v", err)
		return nil
	}
	return client
}

func main() {
	baseURL = os.Getenv("BASE_URL")
	if baseURL == "" {
		// Se a variável de ambiente não existir, usa o localhost como padrão
		baseURL = "http://localhost:8080"
	}
	if err := godotenv.Load(); err != nil {
		log.Println("Aviso: .env não encontrado. Usando variáveis do sistema.")
	}

	if err := database.InitDB(); err != nil {
		log.Fatal("Erro ao iniciar banco:", err)
	}
	defer database.CloseDB()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Inicialização do WhatsApp (opcional - não crítico para a aplicação)
	waClient = initWhatsApp(ctx)
	if waClient != nil {
		handlers.SetWhatsAppClient(waClient)
		log.Println("✅ WhatsApp inicializado")
	} else {
		log.Println("⚠️  WhatsApp não inicializado - funcionalidade limitada")
	}

	// Agendador de tarefas
	s, err := gocron.NewScheduler(gocron.WithLocation(time.FixedZone("America/Sao_Paulo", -3*3600)))
	if err != nil {
		log.Fatalf("Erro ao criar scheduler: %v", err)
	}
	defer s.Shutdown()

	// Agendamento das tarefas
	s.NewJob(
		gocron.CronJob("0 10 * * 1", true), // Toda segunda às 10h
		//gocron.CronJob("* * * * *", true),
		gocron.NewTask(func() {
			log.Println("⏰ Rodando tarefa agendada: envio de e-mails")
			handlers.SendNotificationEmails()
		}),
	)

	s.NewJob(
		gocron.CronJob("0 10 * * 1", true), // Toda segunda às 10h
		//gocron.CronJob("* * * * *", true),
		gocron.NewTask(func() {
			log.Println("⏰ Rodando tarefa agendada: envio de WhatsApp")
			handlers.SendNotificationWhatsApp()
		}),
	)

	s.Start()

	// Configuração do roteador
	r := mux.NewRouter()

	// Arquivos estáticos
	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("./frontend/static"))))

	// Rotas públicas
	r.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "frontend/login/login.html")
	})
	r.HandleFunc("/api/login", handlers.LoginHandler).Methods("POST")
	r.HandleFunc("/api/servico-realizado", handlers.HandlePostConfirmarServico).Methods("PUT")
	// 🔓 Rotas públicas
	r.HandleFunc("/api/confirmar-servico", handlers.HandlePostConfirmarServico).Methods("GET")
	r.HandleFunc("/api/cancelar-servico", handlers.CancelarServicoHandler).Methods("PUT")
	//r.HandleFunc("/confirmar-servico", handlers.HandleGetConfirmarServico).Methods("GET")
	r.HandleFunc("/confirmar-servico", handlers.ConfirmarServicoPageHandler)

	//r.HandleFunc("/confirmar-servico", handlers.handlePostConfirmarServico)
	//r.HandleFunc("/api/confirmar-servico", handlers.).Methods("GET", "POST")

	// Middleware de autenticação
	protectedRouter := r.PathPrefix("/").Subrouter()
	protectedRouter.Use(auth.AuthMiddleware)

	// Rotas protegidas - Páginas HTML
	protectedRouter.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "frontend/usuarios/usuarios.html")
	})
	protectedRouter.HandleFunc("/upload-analise", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "frontend/upload_analise.html")
	})
	protectedRouter.HandleFunc("/veiculos", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "frontend/veiculos.html")
	})
	protectedRouter.HandleFunc("/servicos", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "frontend/servicos/servicos.html")
	})
	protectedRouter.HandleFunc("/usuarios", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "frontend/usuarios/usuarios.html")
	})
	protectedRouter.HandleFunc("/servicos-desativados", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "frontend/servicos_desativados.html")
	})
	protectedRouter.HandleFunc("/servicos-ativos", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "frontend/servicos_ativos.html")
	})

	// Rotas protegidas - APIs
	protectedRouter.HandleFunc("/api/servicos-ativos", handlers.ServicosAtivosHandler).Methods("GET")
	protectedRouter.HandleFunc("/api/servicos-desativados", handlers.GetServicosDesativadosHandler).Methods("GET")
	protectedRouter.HandleFunc("/api/cancelar-servico", handlers.CancelarServicoHandler).Methods("PUT")
	protectedRouter.HandleFunc("/api/servico-realizado", handlers.RealizarServicoHandler).Methods("PUT")
	protectedRouter.HandleFunc("/api/desativar-servico", handlers.DesativarServicoHandler).Methods("PUT")
	protectedRouter.HandleFunc("/api/servico/realizar", handlers.RealizarServicoHandler).Methods("POST")
	protectedRouter.HandleFunc("/api/servico/desativar", handlers.DesativarServicoHandler).Methods("POST")
	protectedRouter.HandleFunc("/api/servico/ativar", handlers.AtivarServicoHandler).Methods("POST")
	protectedRouter.HandleFunc("/api/servico/cancelar", handlers.CancelarServicoHandler).Methods("POST")
	protectedRouter.HandleFunc("/api/ativar-servico", handlers.AtivarServicoHandler).Methods("PUT")
	protectedRouter.HandleFunc("/api/upload-km", handlers.UploadKMHandler).Methods("POST")
	protectedRouter.HandleFunc("/api/analise-combustivel", handlers.AnaliseCombustivelHandler).Methods("POST")
	protectedRouter.HandleFunc("/api/users", handlers.GetUsersHandler).Methods("GET")
	protectedRouter.HandleFunc("/api/user/add", handlers.AddUserHandler).Methods("POST")
	protectedRouter.HandleFunc("/api/user/edit", handlers.EditUserHandler).Methods("PUT")
	protectedRouter.HandleFunc("/api/user/{id}", handlers.DeleteUserHandler).Methods("DELETE")
	protectedRouter.HandleFunc("/api/servicos", handlers.GetServicosHandler).Methods("GET")
	protectedRouter.HandleFunc("/api/servicos/add", handlers.AddServicoHandler).Methods("POST")
	protectedRouter.HandleFunc("/api/servicos/edit", handlers.EditServicoHandler).Methods("PUT")
	protectedRouter.HandleFunc("/api/servicos/delete", handlers.DeleteServicoHandler).Methods("DELETE")
	protectedRouter.HandleFunc("/api/veiculos", handlers.GetVeiculosHandler).Methods("GET")
	protectedRouter.HandleFunc("/api/veiculos/add", handlers.AddVeiculoHandler).Methods("POST")
	protectedRouter.HandleFunc("/api/veiculos/edit", handlers.EditVeiculoHandler).Methods("PUT")
	protectedRouter.HandleFunc("/api/veiculos/delete", handlers.DeleteVeiculoHandler).Methods("DELETE")
	protectedRouter.HandleFunc("/api/servico_veiculos", handlers.GetServicoVeiculosHandler).Methods("GET")
	protectedRouter.HandleFunc("/api/servico_veiculos/add", handlers.AddServicoVeiculoHandler).Methods("POST")
	protectedRouter.HandleFunc("/api/servico_veiculos/edit", handlers.EditServicoVeiculoHandler).Methods("PUT")
	protectedRouter.HandleFunc("/api/servico_veiculos/delete", handlers.DeleteServicoVeiculoHandler).Methods("DELETE")

	// Configuração do servidor
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	// Inicialização do servidor em goroutine
	go func() {
		// A log agora usa a variável global 'baseURL'
		log.Printf("🌐 Servidor iniciado em %s", baseURL)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Erro ao iniciar o servidor: %v", err)
		}
	}()

	// Canal para sinais de término
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	// Espera o sinal de término
	<-stop
	log.Println("👋 Recebido sinal de desligamento...")

	// Shutdown graceful
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	// Para o servidor HTTP
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Erro no shutdown do servidor: %v", err)
	}

	// Desconecta o WhatsApp se estiver conectado
	if waClient != nil && waClient.IsConnected() {
		waClient.Disconnect()
		log.Println("📱 WhatsApp desconectado")
	}

	// Para o agendador
	if err := s.Shutdown(); err != nil {
		log.Printf("Erro ao parar agendador: %v", err)
	}

	log.Println("✅ Aplicação encerrada corretamente")
}
