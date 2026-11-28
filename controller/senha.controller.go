package controller

import (
	"apiGo/middlewares"
	"apiGo/model"
	"apiGo/service"
	"apiGo/utils"
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// responde 400 com a mensagem para erros de validação e 500 genérico no resto
func writeServiceError(w http.ResponseWriter, err error) {
	if service.IsUserError(err) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
		return
	}
	log.Println("Erro interno:", err)
	writeJSON(w, http.StatusInternalServerError, map[string]string{"erro": "erro interno, tente novamente"})
}

func onlyPost(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodPost {
		http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
		return false
	}
	return true
}

// POST /admin/criar  (admin geral) — { nome, email, senha, papel }
// papel: "corretor" (padrão) ou "admin" (outro admin geral).
func CreateAdmin(w http.ResponseWriter, r *http.Request) {
	if !onlyPost(w, r) {
		return
	}
	var body struct {
		model.Pessoa
		Papel string `json:"papel"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"erro": "dados inválidos"})
		return
	}
	papel := middlewares.NormalizarPapel(body.Papel)
	if papel == "" {
		papel = service.PapelCorretor
	}
	created, err := service.CreateMembroService(body.Pessoa, papel)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// POST /admin/alterar-senha  (admin logado) — { senha_atual, nova_senha }
func ChangePassword(w http.ResponseWriter, r *http.Request) {
	if !onlyPost(w, r) {
		return
	}
	var body struct {
		SenhaAtual string `json:"senha_atual"`
		NovaSenha  string `json:"nova_senha"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"erro": "dados inválidos"})
		return
	}
	userId, _ := r.Context().Value(middlewares.UserIdKey).(int)
	if err := service.ChangePasswordService(userId, body.SenhaAtual, body.NovaSenha); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"mensagem": "senha alterada"})
}

// POST /senha/esqueci — { email }
// Sempre responde igual para não revelar quais emails são de admin.
func ForgotPassword(w http.ResponseWriter, r *http.Request) {
	if !onlyPost(w, r) {
		return
	}
	var body struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"erro": "dados inválidos"})
		return
	}
	if err := service.ForgotPasswordService(body.Email); err != nil {
		if errors.Is(err, utils.ErrEmailNaoConfigurado) {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"erro": "envio de email ainda não configurado no servidor"})
			return
		}
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"mensagem": "se o email for de um admin, o link foi enviado"})
}

// POST /senha/redefinir — { token, nova_senha }
func ResetPassword(w http.ResponseWriter, r *http.Request) {
	if !onlyPost(w, r) {
		return
	}
	var body struct {
		Token     string `json:"token"`
		NovaSenha string `json:"nova_senha"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"erro": "dados inválidos"})
		return
	}
	if err := service.ResetPasswordService(body.Token, body.NovaSenha); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"mensagem": "senha redefinida"})
}

// POST /admin/listar  (admin geral) — lista a equipe: admins e corretores
func ListAdmins(w http.ResponseWriter, r *http.Request) {
	if !onlyPost(w, r) {
		return
	}
	equipe, err := service.ListEquipeService()
	if err != nil {
		writeServiceError(w, err)
		return
	}
	userId, _ := middlewares.Quem(r)
	writeJSON(w, http.StatusOK, map[string]any{"equipe": equipe, "eu": userId})
}

// POST /admin/excluir  (admin geral) — { id, imoveis: "ficar" | "excluir" }
// "ficar" (padrão): os imóveis da conta passam para quem está excluindo.
// "excluir": os imóveis da conta são apagados junto.
func DeleteAdmin(w http.ResponseWriter, r *http.Request) {
	if !onlyPost(w, r) {
		return
	}
	var body struct {
		Id      int    `json:"id"`
		Imoveis string `json:"imoveis"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"erro": "dados inválidos"})
		return
	}
	if body.Imoveis != "" && body.Imoveis != "ficar" && body.Imoveis != "excluir" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"erro": "escolha 'ficar' ou 'excluir' para os imóveis"})
		return
	}
	apagar := body.Imoveis == "excluir"
	userId, _ := middlewares.Quem(r)
	afetados, err := service.DeleteMembroService(userId, body.Id, apagar)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"mensagem":         "conta excluída",
		"imoveis":          body.Imoveis,
		"imoveis_afetados": afetados,
		"imoveis_apagados": apagar,
	})
}
