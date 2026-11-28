package model

type Pessoa struct {
	Id    int    `json:"id"`
	Nome  string `json:"nome"`
	Email string `json:"email"`
	Senha string `json:"senha"`
	Role  string `json:"role"`
}

type Imovel struct {
	Id         int      `json:"ind"`
	Tipo       string   `json:"tipo"`
	Rua        string   `json:"rua"`
	Numero     string   `json:"numero"`
	Bairro     string   `json:"bairro"`
	Cidade     string   `json:"cidade"`
	Estado     string   `json:"estado"`
	Cep        string   `json:"cep"`
	Pais       string   `json:"pais"`
	Area       int      `json:"area"`
	Quartos    int      `json:"quartos"`
	Banheiros  int      `json:"banheiros"`
	Suites     int      `json:"suites"`
	Vagas      int      `json:"vagas"`
	Andar      int      `json:"andar"`
	Valor      int      `json:"valor"`
	Situacao   string   `json:"situacao"`
	Disponivel bool     `json:"disponivel"`
	Descricao  string   `json:"descricao"`
	Imagem     [][]byte `json:"imagem"`
	ImagemType []string `json:"imagem_type"`
	IdPessoa   int      `json:"id_pessoa"`
}

type Login struct {
	Email string `json:"email"`
	Senha string `json:"senha"`
}

type TokenResponse struct {
	Token string `json:"token"`
}

type Filtro struct {
	Id        int    `json:"id_imovel"`
	IdPessoa  int    `json:"id_pessoa"` // painel do corretor: só os imóveis dele
	Pais      string `json:"pais"`
	Situacao  string `json:"situacao"`
	Tipo      string `json:"tipo"`
	Estado    string `json:"estado"`
	Cidade    string `json:"cidade"`
	Bairro    string `json:"bairro"`
	De        int    `json:"de"`
	Ate       int    `json:"ate"`
	Quartos   int    `json:"quartos"`
	Vagas     int    `json:"vagas"`
	Banheiros int    `json:"banheiros"`
	// Paginação: Page começa em 1, Limit define quantos retornar por vez
	Page  int `json:"page"`
	Limit int `json:"limit"`
	// Thumb: quando true, retorna apenas a PRIMEIRA imagem de cada imóvel.
	// Usado na listagem — a página de detalhe não envia e recebe todas.
	Thumb bool `json:"thumb"`
	// WithTotal: quando true, a resposta vira {items, total} em vez de array puro.
	WithTotal bool `json:"with_total"`
}

type AtualizarImovel struct {
	IdImovel   int      `json:"id"`
	Situacao   string   `json:"situacao"`
	Tipo       string   `json:"tipo"`
	Rua        string   `json:"rua"`
	Numero     string   `json:"numero"`
	Bairro     string   `json:"bairro"`
	Cidade     string   `json:"cidade"`
	Estado     string   `json:"estado"`
	Cep        string   `json:"cep"`
	Pais       string   `json:"pais"`
	Area       int      `json:"area"`
	Quartos    int      `json:"quartos"`
	Banheiros  int      `json:"banheiros"`
	Vagas      int      `json:"vagas"`
	Valor      int      `json:"valor"`
	Descricao  string   `json:"descricao"`
	Imagem     [][]byte `json:"imagem"`
	ImagemType []string `json:"imagem_type"`
}

type DeletarImovel struct {
	Id int `json:"id_imovel"`
}
