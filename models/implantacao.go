package models

type Implantacao struct {
	ID uint `gorm:"primaryKey"`

	SiteID      string
	Cliente     string
	Responsavel string
	StatusPrazo string
	Status      string
	Municipio   string
	UF          string

	CircuitoGeral string
	Endereco      string
	Observacoes   string
	OSTelebras    string
	OSFechada     string
}
