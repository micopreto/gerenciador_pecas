package auth

import (
	"net/http"
)

// O AuthMiddleware é um middleware que verifica se o usuário está autenticado
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verifique se a requisição tem um token de autenticação
		// Exemplo: Checa um cookie de sessão ou um header 'Authorization'
		// Nota: A lógica abaixo é um esqueleto. Você precisará adaptá-la
		// para o seu sistema de autenticação (cookies, JWT, etc.).

		// Exemplo com cookie:
		sessionCookie, err := r.Cookie("session_token")
		if err != nil || sessionCookie.Value == "" {
			// Se o cookie não existir, o usuário não está autenticado.
			// Redirecione para a página de login.
			http.Redirect(w, r, "/login", http.StatusFound)
			return
		}

		// TODO: Adicione aqui a lógica real de validação do token
		// Exemplo:
		// if !isTokenValid(sessionCookie.Value) {
		//   http.Redirect(w, r, "/login", http.StatusFound)
		//   return
		// }

		// Se a validação for bem-sucedida, a requisição pode prosseguir.
		next.ServeHTTP(w, r)
	})
}

// TODO: Você precisará implementar a sua função de validação de token
// func isTokenValid(token string) bool {
//    // Lógica para validar se o token existe e não expirou
//    // Por exemplo, checar no banco de dados, decodificar um JWT, etc.
//    return true // Exemplo simplificado
// }
