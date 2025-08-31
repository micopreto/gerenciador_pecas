package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"gerenciador_pecas/database"
	"gerenciador_pecas/models"
	"gerenciador_pecas/utils"

	"golang.org/x/crypto/bcrypt" // Adicione esta importação
)

// LoginHandler processa a requisição POST de login.
func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.SendJSONError(w, "Método não permitido.", http.StatusMethodNotAllowed)
		return
	}

	var credentials models.User
	if err := json.NewDecoder(r.Body).Decode(&credentials); err != nil {
		utils.SendJSONError(w, "Dados inválidos: "+err.Error(), http.StatusBadRequest)
		return
	}

	var storedUser models.User
	// A consulta agora busca o campo 'nome'
	err := database.DB.QueryRow("SELECT id, nome, senha, tipo_de_acesso FROM usuarios WHERE nome = ?", credentials.Nome).
		Scan(&storedUser.ID, &storedUser.Nome, &storedUser.Senha, &storedUser.TipoDeAcesso)

	if err != nil {
		if err == sql.ErrNoRows {
			utils.SendJSONError(w, "Nome de usuário ou senha incorretos.", http.StatusUnauthorized)
			return
		}
		utils.SendJSONError(w, "Erro no servidor: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// COMPARANDO SENHAS COM HASHEAMENTO (bcrypt)
	// Compara a senha digitada com o hash salvo no banco de dados
	err = bcrypt.CompareHashAndPassword([]byte(storedUser.Senha), []byte(credentials.Senha))
	if err != nil {
		utils.SendJSONError(w, "Nome de usuário ou senha incorretos.", http.StatusUnauthorized)
		return
	}

	// Se chegou aqui, o login foi bem-sucedido.
	tokenString, err := utils.GenerateAuthToken()
	if err != nil {
		utils.SendJSONError(w, "Erro ao gerar token de autenticação.", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    tokenString,
		Expires:  time.Now().Add(24 * time.Hour),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
	})

	utils.SendJSONResponse(w, map[string]string{"message": "Login bem-sucedido!"})
}
