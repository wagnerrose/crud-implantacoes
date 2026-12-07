package imports

import (
	"crud-implantacoes/database"
	"crud-implantacoes/models"

	"github.com/xuri/excelize/v2"
)

func ImportarExcel(caminho string) error {

	f, err := excelize.OpenFile(caminho)
	if err != nil {
		return err
	}

	rows, err := f.GetRows("2026")
	if err != nil {
		return err
	}

	for i, row := range rows {

		if i == 0 {
			continue
		}

		imp := models.Implantacao{}

		if len(row) > 0 {
			imp.SiteID = row[0]
		}

		if len(row) > 3 {
			imp.Cliente = row[3]
		}

		if len(row) > 1 {
			imp.Responsavel = row[1]
		}

		if len(row) > 8 {
			imp.StatusPrazo = row[8]
		}

		if len(row) > 31 {
			imp.Status = row[31]
		}

		if len(row) > 12 {
			imp.Municipio = row[12]
		}

		if len(row) > 13 {
			imp.UF = row[13]
		}

		database.DB.Create(&imp)
	}

	return nil
}
