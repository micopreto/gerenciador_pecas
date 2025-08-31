package handlers

import (
	"encoding/json"
	"gerenciador_pecas/database"
	"gerenciador_pecas/models"
	"gerenciador_pecas/utils"
	"net/http"
	"regexp"
	"strconv"

	"github.com/gorilla/mux"
)

// AddUserHandler adiciona um novo usuário ao banco de dados, com a senha hasheada.
func AddUserHandler(w http.ResponseWriter, r *http.Request) {
	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		utils.SendJSONError(w, "Dados inválidos: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Validações
	if user.TipoDeAcesso != "admin" && user.TipoDeAcesso != "padrão" {
		utils.SendJSONError(w, "Tipo de acesso inválido. Use 'admin' ou 'padrão'.", http.StatusBadRequest)
		return
	}

	whatsappRegex := regexp.MustCompile(`^\d{10}$`)
	if user.WhatsUp != "" && !whatsappRegex.MatchString(user.WhatsUp) {
		utils.SendJSONError(w, "Formato de WhatsApp inválido. O número deve ter 10 dígitos.", http.StatusBadRequest)
		return
	}

	if user.UnidadeFederativa == "" || user.UnidadeFederativa == "Selecione..." {
		utils.SendJSONError(w, "Unidade Federativa é um campo obrigatório.", http.StatusBadRequest)
		return
	}

	// NOVO: Hasheia a senha antes de salvar
	hashedPassword, err := utils.HashPassword(user.Senha)
	if err != nil {
		utils.SendJSONError(w, "Erro ao processar a senha.", http.StatusInternalServerError)
		return
	}

	_, err = database.DB.Exec(`
        INSERT INTO usuarios (nome, tipo_de_acesso, email, whats_up, senha, unidade_federativa)
        VALUES (?, ?, ?, ?, ?, ?)`,
		user.Nome, user.TipoDeAcesso, user.Email, user.WhatsUp, hashedPassword, user.UnidadeFederativa)

	if err != nil {
		utils.SendJSONError(w, "Erro ao adicionar usuário: "+err.Error(), http.StatusInternalServerError)
		return
	}

	utils.SendJSONResponse(w, map[string]string{"message": "Usuário adicionado com sucesso."})
}

// GetUsersHandler retorna a lista de todos os usuários.
func GetUsersHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query("SELECT id, nome, tipo_de_acesso, email, whats_up, senha, unidade_federativa FROM usuarios")
	if err != nil {
		utils.SendJSONError(w, "Erro ao buscar usuários: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Nome, &user.TipoDeAcesso, &user.Email, &user.WhatsUp, &user.Senha, &user.UnidadeFederativa); err != nil {
			utils.SendJSONError(w, "Erro ao ler dados do usuário: "+err.Error(), http.StatusInternalServerError)
			return
		}
		users = append(users, user)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

// EditUserHandler edita um usuário existente no banco de dados.
func EditUserHandler(w http.ResponseWriter, r *http.Request) {
	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		utils.SendJSONError(w, "Dados inválidos: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Validações (mantidas do seu código original)
	if user.TipoDeAcesso != "admin" && user.TipoDeAcesso != "padrão" {
		utils.SendJSONError(w, "Tipo de acesso inválido. Use 'admin' ou 'padrão'.", http.StatusBadRequest)
		return
	}
	whatsappRegex := regexp.MustCompile(`^\d{10}$`)
	if user.WhatsUp != "" && !whatsappRegex.MatchString(user.WhatsUp) {
		utils.SendJSONError(w, "Formato de WhatsApp inválido. O número deve ter 10 dígitos.", http.StatusBadRequest)
		return
	}
	if user.UnidadeFederativa == "" || user.UnidadeFederativa == "Selecione..." {
		utils.SendJSONError(w, "Unidade Federativa é um campo obrigatório.", http.StatusBadRequest)
		return
	}

	// --- LÓGICA DE ATUALIZAÇÃO REVISADA ---
	// Inicia a query de atualização com os campos obrigatórios
	query := `UPDATE usuarios SET nome=?, tipo_de_acesso=?, email=?, whats_up=?, unidade_federativa=?`
	params := []interface{}{user.Nome, user.TipoDeAcesso, user.Email, user.WhatsUp, user.UnidadeFederativa}

	// Se a senha não estiver vazia, significa que o usuário quer alterá-la.
	if user.Senha != "" {
		// Hasheia a nova senha
		hashedPassword, err := utils.HashPassword(user.Senha)
		if err != nil {
			utils.SendJSONError(w, "Erro ao processar a nova senha.", http.StatusInternalServerError)
			return
		}
		// Adiciona o campo 'senha' e o novo hash à query e aos parâmetros
		query += `, senha=?`
		params = append(params, hashedPassword)
	}

	// Finaliza a query com a cláusula WHERE
	query += ` WHERE id=?`
	params = append(params, user.ID)

	// Executa a query
	_, err := database.DB.Exec(query, params...)
	if err != nil {
		utils.SendJSONError(w, "Erro ao editar usuário: "+err.Error(), http.StatusInternalServerError)
		return
	}

	utils.SendJSONResponse(w, map[string]string{"message": "Usuário editado com sucesso."})
}

// DeleteUserHandler exclui um usuário do banco de dados.
func DeleteUserHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Extrair o ID do usuário da URL usando mux.Vars
	vars := mux.Vars(r)
	idStr := vars["id"]

	// 2. Converter o ID de string para inteiro
	userID, err := strconv.Atoi(idStr)
	if err != nil {
		utils.SendJSONError(w, "ID de usuário inválido", http.StatusBadRequest)
		return
	}

	// 3. Executar a consulta SQL para excluir o usuário pelo ID
	_, err = database.DB.Exec(`DELETE FROM usuarios WHERE id=?`, userID)
	if err != nil {
		utils.SendJSONError(w, "Erro ao excluir usuário: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// 4. Enviar uma resposta de sucesso
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Usuário excluído com sucesso."})
}
