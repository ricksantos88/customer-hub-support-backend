package company

import (
	"time"

	"github.com/google/uuid"
)

type Type string

const (
	TypeMatriz Type = "matriz"
	TypeFilial Type = "filial"
)

type Address struct {
	Street       string `json:"logradouro"`
	Number       string `json:"numero"`
	Complement   string `json:"complemento,omitempty"`
	Neighborhood string `json:"bairro"`
	City         string `json:"cidade"`
	State        string `json:"estado"`
	ZipCode      string `json:"cep"`
}

type Company struct {
	ID                 uuid.UUID  `json:"id"`
	Type               Type       `json:"type"`
	ParentCompanyID    *uuid.UUID `json:"parent_company_id,omitempty"`
	CNPJ               string     `json:"cnpj"`
	RazaoSocial        string     `json:"razao_social"`
	NomeFantasia       string     `json:"nome_fantasia,omitempty"`
	InscricaoEstadual  string     `json:"inscricao_estadual,omitempty"`
	InscricaoMunicipal string     `json:"inscricao_municipal,omitempty"`
	EmailContato       string     `json:"email_contato"`
	Telefone           string     `json:"telefone,omitempty"`
	Address            Address    `json:"endereco"`
	Active             bool       `json:"active"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}
