package repository

import (
	"apiGo/config"
	"database/sql"
	"apiGo/model"
	"log"
	"time"
)

// Insere uma nova pessoa no banco
func InsertRepository(p model.Pessoa) (int, error) {
	query := `
		INSERT INTO pessoas (nome, email, senha, role)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`

	var lastId int
	err := config.DB.QueryRow(query, p.Nome, p.Email, p.Senha, p.Role).Scan(&lastId)
	if err != nil {
		return 0, err
	}

	return lastId, nil
}

// Busca pessoa pelo e-mail
func FindByEmail(email string) (model.Pessoa, error) {
	var p model.Pessoa
	row := config.DB.QueryRow(`
		SELECT id, nome, email, senha, role
		FROM pessoas
		WHERE LOWER(email) = LOWER($1)
	`, email)
	log.Println("Usuario encontrado",p)
	err := row.Scan(&p.Id, &p.Nome, &p.Email, &p.Senha, &p.Role)
	if err != nil {
		return model.Pessoa{}, err
	}

	return p, nil
}

// Busca pessoa pelo id
func FindById(id int) (model.Pessoa, error) {
	var p model.Pessoa
	err := config.DB.QueryRow(`
		SELECT id, nome, email, senha, role
		FROM pessoas
		WHERE id = $1
	`, id).Scan(&p.Id, &p.Nome, &p.Email, &p.Senha, &p.Role)
	if err != nil {
		return model.Pessoa{}, err
	}
	return p, nil
}

// Atualiza a senha (já em hash) de uma pessoa
func UpdateSenha(id int, senhaHash string) error {
	_, err := config.DB.Exec(`UPDATE pessoas SET senha = $1 WHERE id = $2`, senhaHash, id)
	return err
}

// ── Recuperação de senha ──────────────────────────────────────────────────────
// Guardamos só o hash (sha256) do token: quem tiver acesso ao banco não consegue
// usar os links que estão na caixa de entrada do admin.

// EnsurePasswordResetTable cria a tabela na primeira execução.
func EnsurePasswordResetTable() error {
	_, err := config.DB.Exec(`
		CREATE TABLE IF NOT EXISTS password_resets (
			token_hash TEXT PRIMARY KEY,
			pessoa_id  INTEGER NOT NULL REFERENCES pessoas(id) ON DELETE CASCADE,
			expires_at TIMESTAMPTZ NOT NULL,
			used       BOOLEAN NOT NULL DEFAULT FALSE
		)
	`)
	return err
}

func InsertPasswordReset(tokenHash string, pessoaId int, expiresAt time.Time) error {
	// Um pedido novo invalida os anteriores da mesma pessoa.
	if _, err := config.DB.Exec(`DELETE FROM password_resets WHERE pessoa_id = $1`, pessoaId); err != nil {
		return err
	}
	_, err := config.DB.Exec(`
		INSERT INTO password_resets (token_hash, pessoa_id, expires_at)
		VALUES ($1, $2, $3)
	`, tokenHash, pessoaId, expiresAt)
	return err
}

// ConsumePasswordReset marca o token como usado e devolve o id da pessoa.
// Falha se o token não existir, já tiver sido usado ou estiver expirado.
func ConsumePasswordReset(tokenHash string) (int, error) {
	var pessoaId int
	err := config.DB.QueryRow(`
		UPDATE password_resets SET used = TRUE
		WHERE token_hash = $1 AND used = FALSE AND expires_at > NOW()
		RETURNING pessoa_id
	`, tokenHash).Scan(&pessoaId)
	return pessoaId, err
}

// ── Equipe do painel (admin geral + corretores) ──────────────────────────────

// MembroEquipe é uma conta do painel, sem a senha, com quantos imóveis tem.
type MembroEquipe struct {
	Id      int    `json:"id"`
	Nome    string `json:"nome"`
	Email   string `json:"email"`
	Papel   string `json:"papel"`
	Imoveis int    `json:"imoveis"`
}

// ListEquipe devolve admins e corretores, admins primeiro.
func ListEquipe() ([]MembroEquipe, error) {
	rows, err := config.DB.Query(`
		SELECT p.id, p.nome, p.email, LOWER(TRIM(p.role)),
		       (SELECT COUNT(*) FROM imoveis i WHERE i.id_pessoa = p.id)
		FROM pessoas p
		WHERE LOWER(TRIM(p.role)) IN ('admin', 'corretor')
		ORDER BY (LOWER(TRIM(p.role)) <> 'admin'), p.nome
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	equipe := []MembroEquipe{}
	for rows.Next() {
		var m MembroEquipe
		if err := rows.Scan(&m.Id, &m.Nome, &m.Email, &m.Papel, &m.Imoveis); err != nil {
			return nil, err
		}
		equipe = append(equipe, m)
	}
	return equipe, rows.Err()
}

// DeleteMembro apaga a conta `alvo` do painel. Antes, os imóveis dela:
//   - apagarImoveis = false → passam para `novoDono` (quem está excluindo);
//   - apagarImoveis = true  → são apagados junto.
//
// Tudo numa transação: ou faz tudo, ou nada. Devolve quantos imóveis foram
// transferidos ou apagados.
func DeleteMembro(alvo, novoDono int, apagarImoveis bool) (int64, error) {
	tx, err := config.DB.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var res sql.Result
	if apagarImoveis {
		res, err = tx.Exec(`DELETE FROM imoveis WHERE id_pessoa = $1`, alvo)
	} else {
		res, err = tx.Exec(`UPDATE imoveis SET id_pessoa = $1 WHERE id_pessoa = $2`, novoDono, alvo)
	}
	if err != nil {
		return 0, err
	}
	afetados, _ := res.RowsAffected()

	if _, err := tx.Exec(`DELETE FROM pessoas WHERE id = $1 AND LOWER(TRIM(role)) IN ('admin', 'corretor')`, alvo); err != nil {
		return 0, err
	}
	return afetados, tx.Commit()
}
