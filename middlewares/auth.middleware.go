package middlewares

import (
	"apiGo/repository"
	"apiGo/utils"
	"context"
	"net/http"
	"strings"
)

type ctxKey string

// UserIdKey guarda no contexto da requisição o id de quem está logado.
const UserIdKey ctxKey = "user_id"

// PapelKey guarda o papel de quem está logado ("admin" ou "corretor").
const PapelKey ctxKey = "papel"

// Papéis do painel:
//   - admin    → admin geral (a dona do site): faz tudo.
//   - corretor → parceiro: só mexe nos próprios imóveis.
const (
	PapelAdmin    = "admin"
	PapelCorretor = "corretor"
)

// NormalizarPapel deixa o papel em minúsculas e sem espaços.
func NormalizarPapel(p string) string {
	return strings.ToLower(strings.TrimSpace(p))
}

// exigirPapel deixa passar só quem estiver logado com um dos papéis pedidos.
// O papel que vale é o do BANCO, não o do token: assim, se a conta for
// excluída ou rebaixada, o acesso cai na hora, sem esperar o token expirar.
func exigirPapel(permitidos ...string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			authReader := r.Header.Get("Authorization")
			if authReader == "" {
				http.Error(w, "token não fornecido", http.StatusUnauthorized)
				return
			}

			claims, err := utils.ValidateToken(strings.TrimPrefix(authReader, "Bearer "))
			if err != nil {
				http.Error(w, "token inválido", http.StatusUnauthorized)
				return
			}

			// jwt decodifica números como float64
			userId, _ := claims["user_id"].(float64)

			p, err := repository.FindById(int(userId))
			if err != nil {
				http.Error(w, "conta sem acesso", http.StatusUnauthorized)
				return
			}
			papel := NormalizarPapel(p.Role)

			ok := false
			for _, permitido := range permitidos {
				if papel == permitido {
					ok = true
					break
				}
			}
			if !ok {
				http.Error(w, "acesso inválido", http.StatusForbidden)
				return
			}

			ctx := context.WithValue(r.Context(), UserIdKey, int(userId))
			ctx = context.WithValue(ctx, PapelKey, papel)
			next(w, r.WithContext(ctx))
		}
	}
}

// AuthMiddleware: só o admin geral (gestão de equipe e configurações).
func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return exigirPapel(PapelAdmin)(next)
}

// AuthPainel: admin geral ou corretor (cadastro e edição de imóveis).
// Quem pode mexer em QUAL imóvel é decidido no controller.
func AuthPainel(next http.HandlerFunc) http.HandlerFunc {
	return exigirPapel(PapelAdmin, PapelCorretor)(next)
}

// Quem retorna o id e o papel de quem está logado.
func Quem(r *http.Request) (int, string) {
	id, _ := r.Context().Value(UserIdKey).(int)
	papel, _ := r.Context().Value(PapelKey).(string)
	return id, papel
}
