package cenas

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/config"
)

type cenaGameOver struct {
	cenaBase
}

func novaCenaGameOver(dt *DadosTransicao, progresso *config.ProgressoJogo) (*cenaGameOver, error) {
	var cor rl.Color

	switch dt.Vitoria {
	case true:
		cor = rl.DarkGreen
		dt.ProximaCenaTipo = JOGO

	case false:
		cor = rl.Red
		dt.ProximaCenaTipo = MENU
		progresso.NivelAtual = 0
	}

	return &cenaGameOver{
		cenaBase: cenaBase{
			cenaTipo:   GAMEOVER,
			corFundo:   cor,
			dt:         dt,
			progresso:  progresso,
			sairDaCena: false,
		},
	}, nil
}

func (c *cenaGameOver) ControleEntradas() {
	c.cenaBase.ControleEntradas()
	if rl.WindowShouldClose() || rl.IsKeyPressed(rl.KeyEscape) {
		c.sairDaCena = true
		c.dt.ProximaCenaTipo = SAIR
	}

	//debug proxima cena
	if rl.IsKeyPressed(rl.KeyEnter) {

		c.sairDaCena = true
		rl.TraceLog(rl.LogDebug, "Proxima Cena %s: ", c.dt.ProximaCenaTipo.String())

	}
}

func (c *cenaGameOver) DesenhoCena() {
	switch c.dt.Vitoria {
	case true:

		rl.BeginDrawing()
		rl.ClearBackground(c.corFundo)
		rl.DrawText("PARABENS! VOCÊ VENCEU", 20, 100, 60, rl.White)
		rl.DrawText("[ENTER]  = continuar", 20, 260, 40, rl.White)
		rl.DrawText("[ESC]    = sair", 20, 300, 40, rl.White)
		rl.EndDrawing()

	case false:

		rl.BeginDrawing()
		rl.ClearBackground(c.corFundo)
		rl.DrawText("VOCÊ PERDEU", 20, 100, 60, rl.White)
		rl.DrawText("[ENTER]  = próxima cena ", 20, 260, 40, rl.White)
		rl.DrawText("[ESC]    = sair", 20, 300, 40, rl.White)
		rl.EndDrawing()

	}
}
