package database

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB() error {
	dbPath := "./gerenciador_pecas.db"
	var err error

	isNewDB := false
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		log.Println("Banco de dados não encontrado, será criado.")
		isNewDB = true
	}

	DB, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		return err
	}

	if err := createTables(); err != nil {
		return err
	}

	if err := migrateDB(); err != nil {
		return err
	}

	if isNewDB {
		return createDefaultAdminUser()
	}

	return nil
}

func createTables() error {
	// Tabela de usuários
	createUsuariosTableSQL := `
	CREATE TABLE IF NOT EXISTS usuarios (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		nome TEXT NOT NULL UNIQUE,
		tipo_de_acesso TEXT NOT NULL,
		email TEXT UNIQUE,
		whats_up TEXT,
		senha TEXT NOT NULL,
		unidade_federativa TEXT
	);`

	log.Println("Verificando/Criando tabela 'usuarios'...")
	_, err := DB.Exec(createUsuariosTableSQL)
	if err != nil {
		return err
	}

	log.Println("Tabela 'usuarios' está presente.")

	// Tabela de serviços
	createServicosTableSQL := `
	CREATE TABLE IF NOT EXISTS servicos (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		descricao_do_servico TEXT NOT NULL UNIQUE,
		prazo_em_km INTEGER,
		prazo_em_meses INTEGER
	);`

	log.Println("Verificando/Criando tabela 'servicos'...")
	_, err = DB.Exec(createServicosTableSQL)
	if err != nil {
		return err
	}

	log.Println("Tabela 'servicos' está presente.")

	// Tabela de veículos
	createVeiculosTableSQL := `
	CREATE TABLE IF NOT EXISTS veiculos (
		placa TEXT PRIMARY KEY,
		km_atual INTEGER,
		unidade_federativa TEXT
	);`

	log.Println("Verificando/Criando tabela 'veiculos'...")
	_, err = DB.Exec(createVeiculosTableSQL)
	if err != nil {
		return err
	}

	log.Println("Tabela 'veiculos' está presente.")

	// Tabela de ligação entre serviços e veículos (servico_veiculos)
	createServicoVeiculosTableSQL := `
	CREATE TABLE IF NOT EXISTS servico_veiculos (
    placa TEXT NOT NULL,
    servico_id INTEGER NOT NULL,
    km_ultimo_servico INTEGER NOT NULL DEFAULT 0,
    km_servico_atual INTEGER NOT NULL DEFAULT 0,
    data_ultimo_servico TEXT NOT NULL DEFAULT '0001-01-01',
    data_servico_atual TEXT NOT NULL DEFAULT '0001-01-01',
    km_servico_ativo INTEGER NOT NULL DEFAULT 0, -- NOVO CAMPO
    data_servico_ativo TEXT NOT NULL DEFAULT '0001-01-01', -- NOVO CAMPO
    status_servico_monitorado BOOLEAN NOT NULL DEFAULT 0,
    FOREIGN KEY (placa) REFERENCES veiculos(placa),
    FOREIGN KEY (servico_id) REFERENCES servicos(id),
    PRIMARY KEY (placa, servico_id)
);`

	log.Println("Verificando/Criando tabela 'servico_veiculos'...")
	_, err = DB.Exec(createServicoVeiculosTableSQL)
	if err != nil {
		return err
	}

	log.Println("Tabela 'servico_veiculos' está presente.")

	return nil
}

func migrateDB() error {
	log.Println("Iniciando migração do banco de dados para adicionar colunas faltantes...")

	// Migração para a tabela 'usuarios'
	var hasWhatsUp bool
	err := DB.QueryRow("SELECT EXISTS(SELECT 1 FROM pragma_table_info('usuarios') WHERE name='whats_up')").Scan(&hasWhatsUp)
	if err != nil {
		return err
	}

	if !hasWhatsUp {
		log.Println("Coluna 'whats_up' não encontrada. Adicionando...")
		_, err := DB.Exec("ALTER TABLE usuarios ADD COLUMN whats_up TEXT")
		if err != nil {
			return err
		}
		log.Println("Coluna 'whats_up' adicionada.")
	} else {
		log.Println("Coluna 'whats_up' já existe.")
	}

	var hasSenha bool
	err = DB.QueryRow("SELECT EXISTS(SELECT 1 FROM pragma_table_info('usuarios') WHERE name='senha')").Scan(&hasSenha)
	if err != nil {
		return err
	}

	if !hasSenha {
		log.Println("Coluna 'senha' não encontrada. Adicionando...")
		_, err := DB.Exec("ALTER TABLE usuarios ADD COLUMN senha TEXT NOT NULL DEFAULT ''")
		if err != nil {
			return err
		}
		log.Println("Coluna 'senha' adicionada.")
	} else {
		log.Println("Coluna 'senha' já existe.")
	}

	// --- NOVA MIGRAÇÃO: PARA A TABELA 'servico_veiculos' ---
	var hasStatus bool
	err = DB.QueryRow("SELECT EXISTS(SELECT 1 FROM pragma_table_info('servico_veiculos') WHERE name='status')").Scan(&hasStatus)
	if err != nil {
		return err
	}

	if !hasStatus {
		log.Println("Coluna 'status' não encontrada em 'servico_veiculos'. Adicionando...")
		_, err := DB.Exec("ALTER TABLE servico_veiculos ADD COLUMN status TEXT DEFAULT 'desativo'")
		if err != nil {
			return err
		}
		log.Println("Coluna 'status' adicionada à tabela 'servico_veiculos'.")
	} else {
		log.Println("Coluna 'status' já existe na tabela 'servico_veiculos'.")
	}

	return nil
}

func createDefaultAdminUser() error {
	_, err := DB.Exec(`
		INSERT INTO usuarios (nome, tipo_de_acesso, email, whats_up, senha, unidade_federativa)
		VALUES (?, ?, ?, ?, ?, ?)
	`, "admin", "admin", "admin@default.com", "5551987654321", "$2a$14$NKi1ljCwKBY121mQHOhzuu3oKOtQkbBP3F74vWyS1wIeyw168.gOO", "RS")

	if err != nil {
		log.Printf("Erro ao criar usuário admin padrão: %v", err)
		return err
	}

	log.Println("Usuário admin padrão criado com sucesso.")
	return nil
}

func CloseDB() {
	if DB != nil {
		DB.Close()
		log.Println("Conexão com o banco de dados fechada.")
	}
}
