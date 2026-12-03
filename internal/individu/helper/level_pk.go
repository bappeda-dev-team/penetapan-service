package helper

import (
	"fmt"

	"github.com/bappeda-dev-team/penetapan-service/internal/common"
)

func FindLevelPkByLevelPegawai(levelPegawai string) (int, error) {
	switch levelPegawai {
	case "level_1":
		return 4, nil
	case "level_2":
		return 5, nil
	case "level_3":
		return 6, nil
	case "level_4":
		return 7, nil
	default:
		return 0, common.NewValidation(fmt.Sprintf("level pegawai tidak valid: %s", levelPegawai))
	}
}
