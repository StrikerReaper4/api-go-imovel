package service

import (
	"apiGo/repository"
	"database/sql"
	"errors"
)

var (
	ErrExcluirASiMesmo   = errors.New("você não pode excluir a sua própria conta")
	ErrUltimoAdmin       = errors.New("não é possível excluir o último administrador geral")
	ErrAdminInexistente  = errors.New("conta não encontrada")
	ErrPapelInvalido     = errors.New("tipo de conta inválido")
	ErrImovelInexistente = errors.New("imóvel não encontrado")
	ErrImovelDeOutro     = errors.New("este imóvel é de outro corretor")
)

// Papéis aceitos ao criar uma conta do painel.
const (
	PapelAdmin    = "admin"
	PapelCorretor = "corretor"
)

func ListEquipeService() ([]repository.MembroEquipe, error) {
	return repository.ListEquipe()
}

// DeleteMembroService exclui a conta `alvo` a pedido do admin geral `quemPede`.
// apagarImoveis decide o destino dos imóveis dela: false → passam para quem
// excluiu; true → são apagados. Devolve quantos imóveis foram afetados.
func DeleteMembroService(quemPede, alvo int, apagarImoveis bool) (int64, error) {
	if alvo == quemPede {
		return 0, ErrExcluirASiMesmo
	}
	equipe, err := repository.ListEquipe()
	if err != nil {
		return 0, err
	}

	var membro *repository.MembroEquipe
	admins := 0
	for i := range equipe {
		if equipe[i].Papel == PapelAdmin {
			admins++
		}
		if equipe[i].Id == alvo {
			membro = &equipe[i]
		}
	}
	if membro == nil {
		return 0, ErrAdminInexistente
	}
	if membro.Papel == PapelAdmin && admins <= 1 {
		return 0, ErrUltimoAdmin
	}
	return repository.DeleteMembro(alvo, quemPede, apagarImoveis)
}

// PodeMexerNoImovel: o admin geral mexe em qualquer imóvel; o corretor, só nos
// que ele mesmo cadastrou.
func PodeMexerNoImovel(userId int, papel string, imovelId int) error {
	dono, err := repository.DonoImovel(imovelId)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrImovelInexistente
	}
	if err != nil {
		return err
	}
	if papel != PapelAdmin && dono != userId {
		return ErrImovelDeOutro
	}
	return nil
}
