package helper

import (
	"fmt"

	"github.com/bappeda-dev-team/penetapan-service/internal/common"
)

func FindLevelPkByLevelPegawai(levelPegawai string) ([]int, error) {
	switch levelPegawai {
	case "level_1":
		return []int{4}, nil
	case "level_2":
		return []int{5}, nil
	case "level_3":
		return []int{6}, nil
	case "level_4":
		return []int{6, 7}, nil
	default:
		return nil, common.NewValidation(fmt.Sprintf("level pegawai tidak valid: %s", levelPegawai))
	}
}
