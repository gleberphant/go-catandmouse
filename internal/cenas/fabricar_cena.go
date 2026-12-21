package cenas

import (
	"fmt"

	"github.com/gleberphant/go-cat-and-mouse/internal/config"
)

func FabricarCena(dto *DadosTransicao, progresso *config.ProgressoJogo) (ICena, error) {

	if dto == nil || progresso == nil {
		return nil, fmt.Errorf("Contexto do jogo não pode ser nulo")
	}

	switch dto.ProximaCenaTipo {
	case INTRO:
		return novaCenaIntro(dto, progresso)
	case MENU:
		return novaCenaMenu(dto, progresso)
	case JOGO:
		return novaCenaJogo(dto, progresso)
	case GAMEOVER:
		return novaCenaGameOver(dto, progresso)
	default:
		return nil, fmt.Errorf("tipo de cena desconhecido: %s", dto.ProximaCenaTipo)
	}

}

// checa se as interfaces estao implementadas
var (
	_ ICena = (*cenaIntro)(nil)
	_ ICena = (*cenaMenu)(nil)
	_ ICena = (*cenaJogo)(nil)
	_ ICena = (*cenaGameOver)(nil)
)
